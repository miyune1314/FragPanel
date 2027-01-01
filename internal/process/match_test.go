package process

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/zakonet/FragPanel/internal/instance"
)

func TestApplyMatchLogLine(t *testing.T) {
	var i instance.Instance
	applyMatchLogLine(&i, `L 01/01/2027 - 06:33:19: World triggered "Match_Start" on "de_dust2"`)
	if i.MatchPhase != "live" || i.ScoreCT == nil || *i.ScoreCT != 0 || i.Round == nil || *i.Round != 1 {
		t.Fatalf("after match start: %+v", i)
	}
	applyMatchLogLine(&i, `L 01/01/2027 - 06:35:00: Team "CT" scored "3" with "5" players`)
	applyMatchLogLine(&i, `L 01/01/2027 - 06:37:00: Team "TERRORIST" scored "2" with "5" players`)
	applyMatchLogLine(&i, `L 01/01/2027 - 06:37:07: World triggered "Round_Start"`)
	if *i.ScoreCT != 3 || *i.ScoreT != 2 || *i.Round != 6 {
		t.Fatalf("score/round = %d:%d round %d, want 3:2 round 6", *i.ScoreCT, *i.ScoreT, *i.Round)
	}
	applyMatchLogLine(&i, `L 01/01/2027 - 07:00:00: Game Over: competitive de_dust2 score 13:7 after 28 min`)
	if i.MatchPhase != "ended" || *i.ScoreCT != 13 || *i.ScoreT != 7 {
		t.Fatalf("after game over: phase=%q score=%d:%d", i.MatchPhase, *i.ScoreCT, *i.ScoreT)
	}
}

func TestFoldMatchLogIgnoresStaleFile(t *testing.T) {
	dir := t.TempDir()
	logDir := filepath.Join(dir, "game", "csgo", "logs")
	if err := os.MkdirAll(logDir, 0o750); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(logDir, "2027_01_01_060000.log")
	if err := os.WriteFile(path, []byte("Team \"CT\" scored \"9\" with \"5\" players\n"), 0o640); err != nil {
		t.Fatal(err)
	}
	started := time.Now().Add(time.Hour)
	i := instance.Instance{Dir: dir, StartedAt: &started}
	foldMatchLog(&i)
	if i.ScoreCT != nil {
		t.Fatalf("stale log folded: scoreCt=%d", *i.ScoreCT)
	}
	started = time.Now().Add(-time.Hour)
	i.StartedAt = &started
	foldMatchLog(&i)
	if i.ScoreCT == nil || *i.ScoreCT != 9 {
		t.Fatalf("fresh log not folded: %+v", i)
	}
}

func TestArgIntValue(t *testing.T) {
	args := []string{"-dedicated", "-maxplayers_override", "10", "+game_type", "0", "+game_mode=1"}
	if got := argIntValue(args, "-maxplayers_override"); got == nil || *got != 10 {
		t.Fatalf("maxplayers = %v", got)
	}
	if got := argIntValue(args, "+game_mode"); got == nil || *got != 1 {
		t.Fatalf("game_mode = %v", got)
	}
	if got := argIntValue(args, "+map"); got != nil {
		t.Fatalf("map = %v, want nil", got)
	}
}
