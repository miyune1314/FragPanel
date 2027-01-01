package process

import (
	"os"
	"path/filepath"
	runtimepkg "runtime"
	"strings"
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

func newUpdateTestManager(t *testing.T, dir, steamCMD string) (*Manager, instance.Instance) {
	t.Helper()
	st, err := store.New(filepath.Join(t.TempDir(), "data"))
	if err != nil {
		t.Fatal(err)
	}
	manager, err := NewManager(st)
	if err != nil {
		t.Fatal(err)
	}
	item, err := manager.Create(instance.Instance{Name: "update test", Dir: dir, SteamCMDPath: steamCMD})
	if err != nil {
		t.Fatal(err)
	}
	return manager, item
}

func fakeSteamCMD(t *testing.T, root string) string {
	t.Helper()
	if runtimepkg.GOOS == "windows" {
		t.Skip("uses a POSIX shell executable")
	}
	path := filepath.Join(root, "steamcmd.sh")
	if err := os.WriteFile(path, []byte("#!/bin/sh\nexit 0\n"), 0700); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestUpdateFilesFreshInstallRejectsLowDiskSpace(t *testing.T) {
	root := t.TempDir()
	existingDir := filepath.Join(root, "existing")
	if err := os.MkdirAll(existingDir, 0750); err != nil {
		t.Fatal(err)
	}
	instanceDir := filepath.Join(existingDir, "not-created", "instance")
	manager, item := newUpdateTestManager(t, instanceDir, "steamcmd")

	oldFreeBytes := freeBytes
	t.Cleanup(func() { freeBytes = oldFreeBytes })
	var checkedPath string
	freeBytes = func(path string) (uint64, bool) {
		checkedPath = path
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("free space was checked on a missing path %q: %v", path, err)
		}
		return firstInstallMinFreeBytes - 1, true
	}

	_, err := manager.UpdateFiles(item.ID)
	if err == nil {
		t.Fatal("UpdateFiles succeeded with less than 20 GiB free")
	}
	message := strings.ToLower(err.Error())
	if !strings.Contains(message, "disk") || !strings.Contains(message, "20 gb") || !strings.Contains(message, "clean the disk") || !strings.Contains(message, "move the instance directory") {
		t.Fatalf("unexpected low disk error: %v", err)
	}
	if checkedPath != existingDir {
		t.Fatalf("free space checked at %q, want nearest existing ancestor %q", checkedPath, existingDir)
	}
	if _, statErr := os.Stat(instanceDir); !os.IsNotExist(statErr) {
		t.Fatalf("instance directory was created before preflight passed: stat error = %v", statErr)
	}
	current, getErr := manager.Get(item.ID)
	if getErr != nil {
		t.Fatal(getErr)
	}
	if current.Status != "stopped" {
		t.Fatalf("status after rejected update = %q, want stopped", current.Status)
	}
	lines, updates, subErr := manager.Subscribe(item.ID, 10)
	if subErr != nil {
		t.Fatal(subErr)
	}
	defer manager.Unsubscribe(item.ID, updates)
	logged := false
	for _, line := range lines {
		if strings.Contains(strings.ToLower(line.Line), "20 gb") {
			logged = true
			break
		}
	}
	if !logged {
		t.Fatal("expected the low disk error to be appended to the instance log")
	}
}

func TestUpdateFilesInstalledGameSkipsDiskCheck(t *testing.T) {
	root := t.TempDir()
	instanceDir := filepath.Join(root, "instance")
	if err := os.MkdirAll(instanceDir, 0750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(instanceDir, "cs2"), []byte("installed"), 0600); err != nil {
		t.Fatal(err)
	}
	steamCMD := fakeSteamCMD(t, root)
	manager, item := newUpdateTestManager(t, instanceDir, steamCMD)

	oldFreeBytes := freeBytes
	t.Cleanup(func() { freeBytes = oldFreeBytes })
	called := false
	freeBytes = func(string) (uint64, bool) {
		called = true
		return 0, true
	}

	_, err := manager.UpdateFiles(item.ID)
	if called {
		t.Fatal("free space was checked for an installed game")
	}
	if err != nil && (strings.Contains(strings.ToLower(err.Error()), "disk") || strings.Contains(strings.ToLower(err.Error()), "space")) {
		t.Fatalf("installed game was blocked by disk space: %v", err)
	}
	if err == nil {
		waitForUpdateStopped(t, manager, item.ID)
	}
}

// waitForUpdateStopped blocks until the asynchronous update process has
// finished and persisted its final state. Tests that start an update must
// wait for this before returning, otherwise the update goroutine can still
// be writing to the store while t.TempDir cleanup removes it.
func waitForUpdateStopped(t *testing.T, manager *Manager, id string) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for {
		current, err := manager.Get(id)
		if err != nil {
			t.Fatal(err)
		}
		if current.Status == "stopped" {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("fake SteamCMD process did not finish")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestUpdateFilesUnknownDiskSpaceDoesNotBlockFreshInstall(t *testing.T) {
	root := t.TempDir()
	instanceDir := filepath.Join(root, "instance")
	steamCMD := fakeSteamCMD(t, root)
	manager, item := newUpdateTestManager(t, instanceDir, steamCMD)

	oldFreeBytes := freeBytes
	t.Cleanup(func() { freeBytes = oldFreeBytes })
	var checkedPath string
	freeBytes = func(path string) (uint64, bool) {
		checkedPath = path
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("free space was checked on a missing path %q: %v", path, err)
		}
		return 0, false
	}

	_, err := manager.UpdateFiles(item.ID)
	if checkedPath == "" {
		t.Fatal("expected unknown free space to be checked")
	}
	if _, statErr := os.Stat(instanceDir); statErr != nil {
		t.Fatalf("instance directory was not created after preflight passed: %v", statErr)
	}
	if err != nil && (strings.Contains(strings.ToLower(err.Error()), "disk") || strings.Contains(strings.ToLower(err.Error()), "space")) {
		t.Fatalf("unknown free space blocked the update: %v", err)
	}
	if err == nil {
		waitForUpdateStopped(t, manager, item.ID)
	}
}

func TestSteamCMDUpdateArgsOrder(t *testing.T) {
	got := steamCMDUpdateArgs("/srv/cs2")
	want := []string{"+force_install_dir", "/srv/cs2", "+login", "anonymous", "+app_update", "730", "validate", "+quit"}
	if len(got) != len(want) {
		t.Fatalf("steamCMDUpdateArgs = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("steamCMDUpdateArgs = %v, want %v", got, want)
		}
	}
}
