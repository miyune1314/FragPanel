package process

import (
	"os"
	"path/filepath"
	runtimepkg "runtime"
	"testing"
	"time"

	"github.com/zakonet/FragPanel/internal/instance"
	"github.com/zakonet/FragPanel/internal/store"
)

func TestStartStopLifecycle(t *testing.T) {
	if runtimepkg.GOOS == "windows" {
		t.Skip("uses a POSIX shell executable")
	}
	root := t.TempDir()
	data := filepath.Join(root, "data")
	gameDir := filepath.Join(root, "game")
	if err := os.MkdirAll(gameDir, 0700); err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(gameDir, "server.sh")
	script := "#!/bin/sh\ntrap 'echo stopped; exit 0' TERM INT\necho started\nwhile :; do sleep 0.1; done\n"
	if err := os.WriteFile(exe, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	st, err := store.New(data)
	if err != nil {
		t.Fatal(err)
	}
	manager, err := NewManager(st)
	if err != nil {
		t.Fatal(err)
	}
	item, err := manager.Create(instance.Instance{Name: "test", Dir: gameDir, Executable: exe})
	if err != nil {
		t.Fatal(err)
	}
	started, err := manager.Start(item.ID)
	if err != nil {
		t.Fatal(err)
	}
	if started.Status != "running" || started.PID == 0 || started.StartedAt == nil {
		t.Fatalf("unexpected start response: %#v", started)
	}
	lines, updates, err := manager.Subscribe(item.ID, 1000)
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Unsubscribe(item.ID, updates)
	startedLine := false
	for _, line := range lines {
		if line.Line == "started" {
			startedLine = true
		}
	}
	if !startedLine {
		select {
		case line := <-updates:
			startedLine = line.Line == "started"
		case <-time.After(2 * time.Second):
			t.Fatal("process output was not captured")
		}
	}
	if !startedLine {
		t.Fatal("expected process start output")
	}
	if _, err := manager.Start(item.ID); err != ErrConflict {
		t.Fatalf("second start error = %v, want ErrConflict", err)
	}
	if err := manager.Delete(item.ID); err != ErrConflict {
		t.Fatalf("delete running instance error = %v, want ErrConflict", err)
	}
	stopped, err := manager.Stop(item.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stopped.Status != "stopped" || stopped.PID != 0 || stopped.StartedAt != nil {
		t.Fatalf("unexpected stop response: %#v", stopped)
	}
}
