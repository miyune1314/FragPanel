package process

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/zakonet/FragPanel/internal/instance"
)

// CS2 exposes no score/round/phase cvars over RCON (mp_score and
// friends do not exist), and the console stdout carries no match
// events either. The only source is the server log file
// (game/csgo/logs/*.log, needs sv_logfile + "log on"), whose lines
// look like:
//
//	L 01/01/2027 - 06:33:19: World triggered "Match_Start" on "de_dust2"
//	L 01/01/2027 - 06:35:00: Team "CT" scored "1" with "5" players
//	L 01/01/2027 - 06:35:07: World triggered "Round_Start"
//
// The panel enables logging once per run and folds the newest log
// file's tail into the instance on every status refresh.

var (
	scoredPattern    = regexp.MustCompile(`Team "(CT|TERRORIST)" scored "(\d+)"`)
	gameOverPattern  = regexp.MustCompile(`Game Over: \S+ \S+ score (\d+):(\d+)`)
	roundStartMarker = `World triggered "Round_Start"`
	matchStartMarker = `World triggered "Match_Start"`
)

// applyMatchLogLine folds one server log line into the instance's
// match fields. Unrecognised lines leave the state untouched.
func applyMatchLogLine(i *instance.Instance, line string) {
	switch {
	case strings.Contains(line, matchStartMarker):
		ct, t, one := 0, 0, 1
		i.ScoreCT, i.ScoreT, i.Round = &ct, &t, &one
		i.MatchPhase = "live"
	case strings.Contains(line, `World triggered "Warmup_Start"`) ||
		strings.Contains(line, "Warmup period"):
		i.MatchPhase = "warmup"
	case strings.Contains(line, `World triggered "Intermission_Start"`) ||
		strings.Contains(line, "Intermission"):
		if i.MatchPhase == "live" {
			i.MatchPhase = "halftime"
		}
	case strings.Contains(line, roundStartMarker):
		if i.ScoreCT != nil && i.ScoreT != nil {
			round := *i.ScoreCT + *i.ScoreT + 1
			i.Round = &round
		}
		i.MatchPhase = "live"
	default:
		if match := scoredPattern.FindStringSubmatch(line); match != nil {
			score, err := strconv.Atoi(match[2])
			if err != nil {
				return
			}
			if match[1] == "CT" {
				i.ScoreCT = &score
			} else {
				i.ScoreT = &score
			}
			if i.MatchPhase == "" || i.MatchPhase == "warmup" {
				i.MatchPhase = "live"
			}
			return
		}
		if match := gameOverPattern.FindStringSubmatch(line); match != nil {
			ct, errCT := strconv.Atoi(match[1])
			t, errT := strconv.Atoi(match[2])
			if errCT == nil && errT == nil {
				i.ScoreCT, i.ScoreT = &ct, &t
			}
			i.MatchPhase = "ended"
		}
	}
}

// foldMatchLog reads the tail of the newest server log file under
// the instance dir and applies every match event in order, so the
// last event wins. Missing logs are not an error: score/phase
// simply stay unknown until a match produces events.
func foldMatchLog(i *instance.Instance) {
	dir := filepath.Join(i.Dir, "game", "csgo", "logs")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	var logs []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".log") {
			logs = append(logs, entry.Name())
		}
	}
	if len(logs) == 0 {
		return
	}
	sort.Strings(logs) // timestamped names sort chronologically
	path := filepath.Join(dir, logs[len(logs)-1])
	info, err := os.Stat(path)
	if err != nil {
		return
	}
	const tailBytes = 512 << 10
	start := info.Size() - tailBytes
	if start < 0 {
		start = 0
	}
	file, err := os.Open(path)
	if err != nil {
		return
	}
	defer file.Close()
	buf := make([]byte, info.Size()-start)
	if _, err := file.ReadAt(buf, start); err != nil && len(buf) == 0 {
		return
	}
	// Only events from the current run count: a log file left by a
	// previous run would resurrect an old score. The file name
	// carries its creation time; compare mtimes instead — a file
	// untouched since before this run started is stale.
	if i.StartedAt != nil && info.ModTime().Before(*i.StartedAt) {
		return
	}
	for _, line := range strings.Split(string(buf), "\n") {
		applyMatchLogLine(i, line)
	}
}

// argIntValue returns the integer following flag in launch args
// ("+game_type 0", "-maxplayers_override 10", "+game_type=0").
func argIntValue(args []string, flag string) *int {
	for idx, arg := range args {
		if arg == flag && idx+1 < len(args) {
			if v, err := strconv.Atoi(args[idx+1]); err == nil {
				return &v
			}
		}
		if strings.HasPrefix(arg, flag+"=") {
			if v, err := strconv.Atoi(strings.TrimPrefix(arg, flag+"=")); err == nil {
				return &v
			}
		}
	}
	return nil
}
