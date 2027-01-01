package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zakonet/FragPanel/internal/instance"
)

func TestParseStatusPlayersClassic(t *testing.T) {
	output := strings.Join([]string{
		"hostname: FragPanel Test",
		"map     : de_dust2",
		"players : 2 humans, 1 bots (3/10 max)",
		"# userid name uniqueid connected ping loss state rate adr",
		`#  2 "Alice A" STEAM_1:0:12345678 05:23 42 0 active 786432 192.168.1.2:27005`,
		`#  3 "BOT Bob" BOT active`,
		`#  4 "Carol" [U:1:987654] 1:02:03 7 0 active 786432 10.0.0.9:27005`,
		"#end",
	}, "\n")
	players := parseStatusPlayers(output)
	if len(players) != 3 {
		t.Fatalf("players = %#v, want 3", players)
	}
	alice := players[0]
	if alice.Name != "Alice A" || alice.SteamID != "STEAM_1:0:12345678" || alice.Ping != 42 ||
		alice.ConnectedSeconds != 323 || alice.Address != "192.168.1.2:27005" ||
		alice.UserID != 2 || alice.Loss != 0 || alice.State != "active" || alice.IsBot {
		t.Fatalf("alice = %#v", alice)
	}
	bot := players[1]
	if bot.Name != "BOT Bob" || bot.SteamID != "" || bot.Ping != 0 ||
		bot.UserID != 3 || !bot.IsBot || bot.State != "active" {
		t.Fatalf("bot = %#v", bot)
	}
	carol := players[2]
	if carol.SteamID != "[U:1:987654]" || carol.ConnectedSeconds != 3723 || carol.Ping != 7 {
		t.Fatalf("carol = %#v", carol)
	}
}

func TestParseStatusPlayersCS2(t *testing.T) {
	output := strings.Join([]string{
		"hostname: FragPanel Test",
		"players : 2 humans, 0 bots (2/10 max) (not hibernating)",
		"---------players--------",
		"  id     time ping loss      state   rate adr name",
		"   0    12:34   45    0     active 786432 192.168.1.2:27005 'Alice A'",
		"   1  1:00:05    8    0     active 786432 loopback 'Local Player'",
		"#end",
	}, "\n")
	players := parseStatusPlayers(output)
	if len(players) != 2 {
		t.Fatalf("players = %#v, want 2", players)
	}
	if players[0].Name != "Alice A" || players[0].Ping != 45 || players[0].ConnectedSeconds != 754 ||
		players[0].Address != "192.168.1.2:27005" || players[0].UserID != 0 ||
		players[0].Loss != 0 || players[0].State != "active" || players[0].IsBot {
		t.Fatalf("players[0] = %#v", players[0])
	}
	if players[1].Name != "Local Player" || players[1].Address != "" || players[1].ConnectedSeconds != 3605 {
		t.Fatalf("players[1] = %#v", players[1])
	}
	if got := parseStatusPlayers(""); len(got) != 0 {
		t.Fatalf("empty status players = %#v", got)
	}
}

func TestPlayerCommandValidation(t *testing.T) {
	if command, err := buildKickCommand("Alice", "team killing"); err != nil || command != `kick "Alice" "team killing"` {
		t.Fatalf("kick = %q, %v", command, err)
	}
	for _, bad := range []string{`Alice"; quit`, "Alice;quit", `Al\ice`, "Al`ice", "Al\nice", ""} {
		if _, err := buildKickCommand(bad, ""); err == nil {
			t.Fatalf("buildKickCommand(%q) succeeded, want error", bad)
		}
	}
	if _, err := buildKickCommand("Alice", `x"; quit`); err == nil {
		t.Fatal("kick with injected reason succeeded")
	}
	if command, err := buildBanCommand("STEAM_1:1:42", 60); err != nil || command != "banid 60 STEAM_1:1:42 kick" {
		t.Fatalf("ban = %q, %v", command, err)
	}
	if _, err := buildBanCommand("76561198000000000", 0); err != nil {
		t.Fatalf("permanent ban by SteamID64: %v", err)
	}
	for _, bad := range []string{"", "STEAM_9:9:1", "Alice", "STEAM_1:0:1;quit", "[U:1:abc]"} {
		if _, err := buildBanCommand(bad, 60); err == nil {
			t.Fatalf("buildBanCommand(%q) succeeded, want error", bad)
		}
		if _, err := buildUnbanCommand(bad); err == nil {
			t.Fatalf("buildUnbanCommand(%q) succeeded, want error", bad)
		}
	}
	if _, err := buildBanCommand("STEAM_1:0:1", -1); err == nil {
		t.Fatal("negative ban minutes accepted")
	}
	if _, err := buildBanCommand("STEAM_1:0:1", 525600); err != nil {
		t.Fatalf("one-year ban rejected: %v", err)
	}
	if _, err := buildBanCommand("STEAM_1:0:1", 525601); err == nil {
		t.Fatal("oversized ban minutes accepted")
	}
	if command, err := buildUnbanCommand("[U:1:42]"); err != nil || command != "removeid [U:1:42]" {
		t.Fatalf("unban = %q, %v", command, err)
	}
}

func TestActiveBansDropsExpired(t *testing.T) {
	now := time.Now()
	past := now.Add(-time.Hour)
	future := now.Add(time.Hour)
	records := []banRecord{
		{SteamID: "STEAM_1:0:1", BannedAt: now.Add(-2 * time.Hour), ExpiresAt: &past},
		{SteamID: "STEAM_1:0:2", BannedAt: now.Add(-time.Hour), ExpiresAt: &future},
		{SteamID: "STEAM_1:0:3", BannedAt: now},
	}
	active := activeBans(records, now)
	if len(active) != 2 || active[0].SteamID != "STEAM_1:0:3" || active[1].SteamID != "STEAM_1:0:2" {
		t.Fatalf("active = %#v", active)
	}
}

func playerTestServer(t *testing.T) (*Server, instance.Instance) {
	t.Helper()
	app, _, err := New(t.TempDir(), "test-password")
	if err != nil {
		t.Fatal(err)
	}
	item, err := app.manager.Create(instance.Instance{
		Name: "players", Dir: filepath.Join(t.TempDir(), "instance"),
	})
	if err != nil {
		t.Fatal(err)
	}
	return app, item
}

func playerRequest(id, body string) *http.Request {
	request := httptest.NewRequest(http.MethodPost, "/api/instances/"+id+"/players", strings.NewReader(body))
	request.SetPathValue("id", id)
	return request
}

func TestListPlayersNotRunning(t *testing.T) {
	app, item := playerTestServer(t)
	recorder := httptest.NewRecorder()
	app.listPlayers(recorder, playerRequest(item.ID, ""))
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", recorder.Code, recorder.Body.String())
	}
	var body struct {
		Players []playerEntry `json:"players"`
		Running bool          `json:"running"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Running || len(body.Players) != 0 {
		t.Fatalf("body = %#v", body)
	}

	missing := httptest.NewRecorder()
	app.listPlayers(missing, playerRequest("does-not-exist", ""))
	if missing.Code != http.StatusNotFound {
		t.Fatalf("missing instance status = %d", missing.Code)
	}
}

func TestBanListUnbanPersistence(t *testing.T) {
	app, item := playerTestServer(t)

	ban := httptest.NewRecorder()
	app.banPlayer(ban, playerRequest(item.ID, `{"steamId":"STEAM_1:0:42","name":"Alice","minutes":60,"reason":"griefing"}`))
	if ban.Code != http.StatusOK {
		t.Fatalf("ban status = %d: %s", ban.Code, ban.Body.String())
	}
	var banBody struct {
		Applied bool      `json:"applied"`
		Ban     banRecord `json:"ban"`
	}
	if err := json.Unmarshal(ban.Body.Bytes(), &banBody); err != nil {
		t.Fatal(err)
	}
	if banBody.Applied || banBody.Ban.SteamID != "STEAM_1:0:42" || banBody.Ban.ExpiresAt == nil {
		t.Fatalf("ban body = %#v", banBody)
	}

	list := httptest.NewRecorder()
	app.listBans(list, playerRequest(item.ID, ""))
	var listBody struct {
		Bans []banRecord `json:"bans"`
	}
	if err := json.Unmarshal(list.Body.Bytes(), &listBody); err != nil {
		t.Fatal(err)
	}
	if len(listBody.Bans) != 1 || listBody.Bans[0].Reason != "griefing" {
		t.Fatalf("bans = %#v", listBody.Bans)
	}

	badBan := httptest.NewRecorder()
	app.banPlayer(badBan, playerRequest(item.ID, `{"steamId":"x;quit","minutes":60}`))
	if badBan.Code != http.StatusBadRequest {
		t.Fatalf("injected ban status = %d", badBan.Code)
	}

	unban := httptest.NewRecorder()
	app.unbanPlayer(unban, playerRequest(item.ID, `{"steamId":"STEAM_1:0:42"}`))
	if unban.Code != http.StatusOK {
		t.Fatalf("unban status = %d: %s", unban.Code, unban.Body.String())
	}
	list = httptest.NewRecorder()
	app.listBans(list, playerRequest(item.ID, ""))
	listBody.Bans = nil
	if err := json.Unmarshal(list.Body.Bytes(), &listBody); err != nil {
		t.Fatal(err)
	}
	if len(listBody.Bans) != 0 {
		t.Fatalf("bans after unban = %#v", listBody.Bans)
	}
}

func TestKickPlayerValidation(t *testing.T) {
	app, item := playerTestServer(t)
	cases := []struct {
		body string
		want int
	}{
		{`{}`, http.StatusBadRequest},
		{`{"steamId":"not-a-steamid"}`, http.StatusBadRequest},
		{`{"name":"Alice"}`, http.StatusConflict}, // not running
		{`{"steamId":"STEAM_1:0:42"}`, http.StatusConflict},
	}
	for _, tc := range cases {
		recorder := httptest.NewRecorder()
		app.kickPlayer(recorder, playerRequest(item.ID, tc.body))
		if recorder.Code != tc.want {
			t.Fatalf("kick %s status = %d, want %d: %s", tc.body, recorder.Code, tc.want, recorder.Body.String())
		}
	}
}

func TestBanWithoutSteamIDChineseError(t *testing.T) {
	if _, err := buildBanCommand("", 60); err == nil ||
		!strings.Contains(err.Error(), "没有可用的 SteamID") {
		t.Fatalf("empty steamId ban error = %v", err)
	}
	app, item := playerTestServer(t)
	recorder := httptest.NewRecorder()
	app.banPlayer(recorder, playerRequest(item.ID, `{"steamId":"","name":"BOT Bob","minutes":60}`))
	if recorder.Code != http.StatusBadRequest ||
		!strings.Contains(recorder.Body.String(), "没有可用的 SteamID") {
		t.Fatalf("ban without steamId = %d: %s", recorder.Code, recorder.Body.String())
	}
}

// TestParseStatusPlayersCS2Bots uses the real CS2 bot table rows: "BOT"
// in the time column and no address column.
func TestParseStatusPlayersCS2Bots(t *testing.T) {
	output := "---------players--------\n" +
		"  id     time ping loss      state   rate adr name\n" +
		"   0      BOT    0    0     active      0 'Mangos'\n" +
		"   1      BOT    0    0     active      0 'Rezan'\n" +
		"#end\n"
	players := parseStatusPlayers(output)
	if len(players) != 2 {
		t.Fatalf("players = %#v, want 2 bots", players)
	}
	if players[0].Name != "Mangos" || !players[0].IsBot || players[0].State != "active" || players[0].Address != "" {
		t.Fatalf("players[0] = %#v", players[0])
	}
	if players[1].Name != "Rezan" || !players[1].IsBot || players[1].UserID != 1 {
		t.Fatalf("players[1] = %#v", players[1])
	}
}
