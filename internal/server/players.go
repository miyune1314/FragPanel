package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/zakonet/FragPanel/internal/process"
	"github.com/zakonet/FragPanel/internal/rcon"
)

// maxBanMinutes caps a timed ban at one year, matching the
// frontend's ban-duration input (0 = permanent).
const maxBanMinutes = 525600

// playerEntry is one connected player parsed from the RCON "status"
// output. SteamID is empty when the output carries none (CS2's table
// has no SteamID column; bots never have one) — such players can be
// kicked by name but not banned by SteamID.
type playerEntry struct {
	UserID           int    `json:"userId"`
	Name             string `json:"name"`
	SteamID          string `json:"steamId"`
	Ping             int    `json:"ping"`
	Loss             int    `json:"loss"`
	State            string `json:"state"`
	IsBot            bool   `json:"isBot"`
	ConnectedSeconds int64  `json:"connectedSeconds"`
	Address          string `json:"address"`
}

// banRecord is a persisted ban, kept in <dataDir>/bans.json keyed by
// instance ID so the panel can list and lift bans even while the server
// is stopped.
type banRecord struct {
	SteamID   string     `json:"steamId"`
	Name      string     `json:"name,omitempty"`
	Minutes   int        `json:"minutes"`
	Reason    string     `json:"reason,omitempty"`
	BannedAt  time.Time  `json:"bannedAt"`
	ExpiresAt *time.Time `json:"expiresAt,omitempty"`
}

var (
	// Classic Source status line:
	// #  2 "Player Name" STEAM_1:0:12345678 05:23 42 0 active 786432 1.2.3.4:27005
	// #  3 "BOT Bob" BOT active
	statusClassicPattern = regexp.MustCompile(`^#\s*(\d+)\s+"([^"]*)"\s+(\S+)(?:\s+(\d+:\d+(?::\d+)?)\s+(\d+)\s+(\d+)\s+(\S+)|\s+(\S+))?`)
	// CS2 status table lines (verified against a real CS2 server):
	//    0    12:34   45    0     active 786432 1.2.3.4:27005 'Player Name'
	//    0      BOT    0    0     active      0 'Mangos'
	// Bots carry "BOT" in the time column and have no address column.
	statusCS2Pattern = regexp.MustCompile(`^\s*(\d+)\s+(BOT|\d+:\d+(?::\d+)?)\s+(\d+)\s+(\d+)\s+(\S+)\s+\d+(?:\s+(\S+))?\s+'(.*)'\s*$`)
	// SteamID spellings accepted in status output and API input.
	steamIDPattern    = regexp.MustCompile(`^(?:STEAM_[0-5]:[01]:\d{1,10}|\[U:1:\d{1,10}\]|7656\d{13})$`)
	steamIDToken      = regexp.MustCompile(`STEAM_[0-5]:[01]:\d{1,10}|\[U:1:\d{1,10}\]|7656\d{13}`)
	addressPattern    = regexp.MustCompile(`\b\d{1,3}(?:\.\d{1,3}){3}:\d{1,5}\b`)
	connectedDuration = regexp.MustCompile(`^\d+:\d+(?::\d+)?$`)
)

// parseConnectedSeconds converts a status "connected" duration ("05:23" or
// "1:05:23") to seconds. It returns 0 for anything unrecognized.
func parseConnectedSeconds(value string) int64 {
	if !connectedDuration.MatchString(value) {
		return 0
	}
	var total int64
	for _, part := range strings.Split(value, ":") {
		n, err := strconv.ParseInt(part, 10, 64)
		if err != nil {
			return 0
		}
		total = total*60 + n
	}
	return total
}

// parseStatusPlayers extracts players from RCON "status" output. It is a
// pure function and best-effort compatible with both the classic Source
// format and the CS2 players table; unrecognized lines are skipped.
func parseStatusPlayers(output string) []playerEntry {
	players := make([]playerEntry, 0)
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimRight(line, "\r")
		if match := statusClassicPattern.FindStringSubmatch(line); match != nil {
			entry := playerEntry{UserID: atoiOrZero(match[1]), Name: match[2]}
			if steamIDPattern.MatchString(match[3]) {
				entry.SteamID = match[3]
			}
			entry.IsBot = match[3] == "BOT"
			entry.ConnectedSeconds = parseConnectedSeconds(match[4])
			entry.Ping = atoiOrZero(match[5])
			entry.Loss = atoiOrZero(match[6])
			entry.State = match[7]
			if entry.State == "" {
				entry.State = match[8]
			}
			entry.Address = addressPattern.FindString(line)
			players = append(players, entry)
			continue
		}
		if match := statusCS2Pattern.FindStringSubmatch(line); match != nil {
			entry := playerEntry{
				UserID:           atoiOrZero(match[1]),
				Name:             match[7],
				Ping:             atoiOrZero(match[3]),
				Loss:             atoiOrZero(match[4]),
				State:            match[5],
				ConnectedSeconds: parseConnectedSeconds(match[2]),
			}
			entry.IsBot = match[2] == "BOT" || strings.HasPrefix(entry.Name, "BOT ")
			if addressPattern.MatchString(match[6]) {
				entry.Address = match[6]
			}
			// Some builds include a SteamID column; pick it up if present.
			entry.SteamID = steamIDToken.FindString(line)
			players = append(players, entry)
		}
	}
	return players
}

func atoiOrZero(value string) int {
	n, _ := strconv.Atoi(value)
	return n
}

// validSteamID reports whether value is a SteamID in one of the accepted
// spellings (STEAM_X:Y:Z, [U:1:Z], or a 17-digit SteamID64).
func validSteamID(value string) bool {
	return steamIDPattern.MatchString(value)
}

// validatePlayerText applies the same injection rules as command.go's
// commandString to a free-text field that ends up inside a quoted RCON
// argument: no ';', '\\', '"', '`', or control characters.
func validatePlayerText(field, value string, maxLength int, allowEmpty bool) error {
	if !allowEmpty && strings.TrimSpace(value) == "" {
		return fmt.Errorf("%s is required", field)
	}
	if utf8.RuneCountInString(value) > maxLength {
		return fmt.Errorf("%s is too long", field)
	}
	for _, r := range value {
		if r == ';' || r == '\\' || r == '"' || r == '`' || unicode.IsControl(r) {
			return fmt.Errorf("%s contains a forbidden character", field)
		}
	}
	return nil
}

// buildKickCommand builds the RCON command that kicks a player by name.
func buildKickCommand(name, reason string) (string, error) {
	if err := validatePlayerText("name", name, 64, false); err != nil {
		return "", err
	}
	if err := validatePlayerText("reason", reason, 128, true); err != nil {
		return "", err
	}
	if strings.TrimSpace(reason) != "" {
		return fmt.Sprintf(`kick "%s" "%s"`, name, reason), nil
	}
	return fmt.Sprintf(`kick "%s"`, name), nil
}

// buildBanCommand builds the RCON command that bans a SteamID for the given
// number of minutes (0 means permanent) and kicks the player if connected.
func buildBanCommand(steamID string, minutes int) (string, error) {
	if strings.TrimSpace(steamID) == "" {
		return "", errors.New("该玩家没有可用的 SteamID，无法封禁：CS2 的 status 输出不包含 SteamID（机器人也没有），只能踢出该玩家，或手动填写 SteamID 后再封禁")
	}
	if !validSteamID(steamID) {
		return "", errors.New("steamId 格式无效，无法封禁：请填写 STEAM_X:Y:Z、[U:1:Z] 或 17 位 SteamID64")
	}
	if minutes < 0 || minutes > maxBanMinutes {
		return "", fmt.Errorf("封禁时长需在 0 到 %d 分钟之间（0 为永久）", maxBanMinutes)
	}
	return fmt.Sprintf("banid %d %s kick", minutes, steamID), nil
}

// buildUnbanCommand builds the RCON command that lifts a SteamID ban.
func buildUnbanCommand(steamID string) (string, error) {
	if strings.TrimSpace(steamID) == "" {
		return "", errors.New("缺少 SteamID，无法解封")
	}
	if !validSteamID(steamID) {
		return "", errors.New("steamId 格式无效，无法解封：请填写 STEAM_X:Y:Z、[U:1:Z] 或 17 位 SteamID64")
	}
	return "removeid " + steamID, nil
}

// execRCON runs one RCON command and maps failures the same way the rcon
// handler does. It reports false after writing the error response.
func (s *Server) execRCON(w http.ResponseWriter, id, command string) (string, bool) {
	_, output, err := s.manager.RCON(id, command)
	if err == nil {
		return output, true
	}
	switch {
	case errors.Is(err, rcon.ErrCommandTooLong):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, process.ErrConflict):
		writeError(w, http.StatusConflict, "instance is not running")
	case errors.Is(err, process.ErrNotFound):
		writeError(w, http.StatusNotFound, "instance not found")
	default:
		writeError(w, http.StatusBadGateway, "RCON is unreachable")
	}
	return "", false
}

func (s *Server) listPlayers(w http.ResponseWriter, r *http.Request) {
	item, err := s.manager.Get(r.PathValue("id"))
	if err != nil {
		mapManagerError(w, err)
		return
	}
	if !item.Active() {
		writeJSON(w, http.StatusOK, map[string]any{"players": []playerEntry{}, "running": false})
		return
	}
	output, ok := s.execRCON(w, item.ID, "status")
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"players": parseStatusPlayers(output), "running": true})
}

func (s *Server) kickPlayer(w http.ResponseWriter, r *http.Request) {
	item, err := s.manager.Get(r.PathValue("id"))
	if err != nil {
		mapManagerError(w, err)
		return
	}
	var input struct {
		SteamID string `json:"steamId"`
		Name    string `json:"name"`
		Reason  string `json:"reason"`
	}
	if err := decodeOptionalJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	input.SteamID = strings.TrimSpace(input.SteamID)
	input.Name = strings.TrimSpace(input.Name)
	if input.SteamID != "" && !validSteamID(input.SteamID) {
		writeError(w, http.StatusBadRequest, "steamId is invalid")
		return
	}
	if input.Name == "" && input.SteamID == "" {
		writeError(w, http.StatusBadRequest, "steamId or name is required")
		return
	}
	if !item.Active() {
		writeError(w, http.StatusConflict, "instance is not running")
		return
	}
	name := input.Name
	if name == "" {
		// kick works by name, so resolve the SteamID through status first.
		output, ok := s.execRCON(w, item.ID, "status")
		if !ok {
			return
		}
		for _, player := range parseStatusPlayers(output) {
			if player.SteamID == input.SteamID {
				name = player.Name
				break
			}
		}
		if name == "" {
			writeError(w, http.StatusNotFound, "player not found")
			return
		}
	}
	command, err := buildKickCommand(name, input.Reason)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if _, ok := s.execRCON(w, item.ID, command); !ok {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "name": name, "steamId": input.SteamID})
}

// bansPath is the JSON file holding persisted bans for every instance.
func (s *Server) bansPath() string {
	return filepath.Join(s.dataDir, "bans.json")
}

// loadBansLocked reads the persisted bans. Callers must hold featuresMu.
func (s *Server) loadBansLocked() (map[string][]banRecord, error) {
	raw, err := os.ReadFile(s.bansPath())
	if errors.Is(err, os.ErrNotExist) {
		return make(map[string][]banRecord), nil
	}
	if err != nil {
		return nil, err
	}
	all := make(map[string][]banRecord)
	if err := json.Unmarshal(raw, &all); err != nil {
		return nil, err
	}
	return all, nil
}

// saveBansLocked writes the persisted bans atomically. Callers must hold
// featuresMu.
func (s *Server) saveBansLocked(all map[string][]banRecord) error {
	raw, err := json.MarshalIndent(all, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(s.dataDir, 0750); err != nil {
		return err
	}
	tmp := s.bansPath() + ".tmp"
	if err := os.WriteFile(tmp, append(raw, '\n'), 0600); err != nil {
		return err
	}
	return os.Rename(tmp, s.bansPath())
}

// activeBans drops records whose expiry has passed.
func activeBans(records []banRecord, now time.Time) []banRecord {
	out := make([]banRecord, 0, len(records))
	for _, record := range records {
		if record.ExpiresAt != nil && !now.Before(*record.ExpiresAt) {
			continue
		}
		out = append(out, record)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].BannedAt.After(out[j].BannedAt) })
	return out
}

func (s *Server) banPlayer(w http.ResponseWriter, r *http.Request) {
	item, err := s.manager.Get(r.PathValue("id"))
	if err != nil {
		mapManagerError(w, err)
		return
	}
	var input struct {
		SteamID string `json:"steamId"`
		Name    string `json:"name"`
		Minutes int    `json:"minutes"`
		Reason  string `json:"reason"`
	}
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	input.SteamID = strings.TrimSpace(input.SteamID)
	input.Name = strings.TrimSpace(input.Name)
	command, err := buildBanCommand(input.SteamID, input.Minutes)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := validatePlayerText("name", input.Name, 64, true); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := validatePlayerText("reason", input.Reason, 128, true); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	now := time.Now()
	record := banRecord{
		SteamID: input.SteamID, Name: input.Name, Minutes: input.Minutes,
		Reason: input.Reason, BannedAt: now,
	}
	if input.Minutes > 0 {
		expires := now.Add(time.Duration(input.Minutes) * time.Minute)
		record.ExpiresAt = &expires
	}

	s.featuresMu.Lock()
	all, err := s.loadBansLocked()
	if err == nil {
		kept := make([]banRecord, 0, len(all[item.ID])+1)
		for _, existing := range activeBans(all[item.ID], now) {
			if existing.SteamID != record.SteamID {
				kept = append(kept, existing)
			}
		}
		all[item.ID] = append(kept, record)
		err = s.saveBansLocked(all)
	}
	s.featuresMu.Unlock()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	applied := false
	message := ""
	if item.Active() {
		if _, _, err := s.manager.RCON(item.ID, command); err != nil {
			message = "ban recorded but RCON failed: " + err.Error()
		} else {
			applied = true
			// Persist the ban into the server's banned_user.cfg as well.
			_, _, _ = s.manager.RCON(item.ID, "writeid")
		}
	} else {
		message = "instance is not running; ban recorded only"
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok": true, "ban": record, "applied": applied, "message": message,
	})
}

func (s *Server) listBans(w http.ResponseWriter, r *http.Request) {
	item, err := s.manager.Get(r.PathValue("id"))
	if err != nil {
		mapManagerError(w, err)
		return
	}
	now := time.Now()
	s.featuresMu.Lock()
	all, err := s.loadBansLocked()
	var bans []banRecord
	if err == nil {
		bans = activeBans(all[item.ID], now)
		if len(bans) != len(all[item.ID]) {
			all[item.ID] = bans
			err = s.saveBansLocked(all)
		}
	}
	s.featuresMu.Unlock()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"bans": bans})
}

func (s *Server) unbanPlayer(w http.ResponseWriter, r *http.Request) {
	item, err := s.manager.Get(r.PathValue("id"))
	if err != nil {
		mapManagerError(w, err)
		return
	}
	var input struct {
		SteamID string `json:"steamId"`
	}
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	input.SteamID = strings.TrimSpace(input.SteamID)
	command, err := buildUnbanCommand(input.SteamID)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	s.featuresMu.Lock()
	all, err := s.loadBansLocked()
	if err == nil {
		kept := make([]banRecord, 0, len(all[item.ID]))
		for _, existing := range all[item.ID] {
			if existing.SteamID != input.SteamID {
				kept = append(kept, existing)
			}
		}
		all[item.ID] = kept
		err = s.saveBansLocked(all)
	}
	s.featuresMu.Unlock()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	applied := false
	message := ""
	if item.Active() {
		if _, _, err := s.manager.RCON(item.ID, command); err != nil {
			message = "ban removed but RCON failed: " + err.Error()
		} else {
			applied = true
			_, _, _ = s.manager.RCON(item.ID, "writeid")
		}
	} else {
		message = "instance is not running; ban removed from records only"
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok": true, "steamId": input.SteamID, "applied": applied, "message": message,
	})
}
