package process

import (
	"encoding/binary"
	"io"
	"net"
	"os"
	"path/filepath"
	runtimepkg "runtime"
	"strings"
	"testing"
	"time"

	"github.com/zakonet/FragPanel/internal/instance"
	"github.com/zakonet/FragPanel/internal/rcon"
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
	// Start reports "starting" until the first RCON status succeeds;
	// this fake server has no RCON, so it stays starting.
	if started.Status != "starting" || started.PID == 0 || started.StartedAt == nil {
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

// fakeRCONServer speaks just enough Source RCON for RefreshStatus:
// auth, then each command answered CS2-style (output under the
// sentinel ID, then the end marker). statusOutput is returned for
// every command; close the listener to simulate RCON going away.
func fakeRCONServer(t *testing.T, statusOutput string) (port int, closeFn func()) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go func(conn net.Conn) {
				defer conn.Close()
				for {
					packet, err := readRCONPacket(conn)
					if err != nil {
						return
					}
					switch packet.Type {
					case 3: // auth
						_, _ = conn.Write(rcon.EncodePacket(rcon.Packet{ID: packet.ID, Type: 0}))
						_, _ = conn.Write(rcon.EncodePacket(rcon.Packet{ID: packet.ID, Type: 2}))
					case 2: // exec command; sentinel follows
						sentinel, err := readRCONPacket(conn)
						if err != nil {
							return
						}
						_, _ = conn.Write(rcon.EncodePacket(rcon.Packet{ID: sentinel.ID, Type: 0, Payload: statusOutput}))
						_, _ = conn.Write(rcon.EncodePacket(rcon.Packet{ID: sentinel.ID, Type: 0}))
						_, _ = conn.Write(rcon.EncodePacket(rcon.Packet{ID: sentinel.ID, Type: 0, Payload: "\x00\x01"}))
					}
				}
			}(conn)
		}
	}()
	return listener.Addr().(*net.TCPAddr).Port, func() { _ = listener.Close() }
}

func readRCONPacket(conn net.Conn) (rcon.Packet, error) {
	var header [4]byte
	if _, err := io.ReadFull(conn, header[:]); err != nil {
		return rcon.Packet{}, err
	}
	n := int(binary.LittleEndian.Uint32(header[:]))
	data := make([]byte, 4+n)
	copy(data[:4], header[:])
	if _, err := io.ReadFull(conn, data[4:]); err != nil {
		return rcon.Packet{}, err
	}
	return rcon.DecodePacket(data)
}

func TestRefreshStatusStartingToRunningAndLastKnown(t *testing.T) {
	status := "hostname: Arena\nversion : 1.40.5.2/14052 1 secure (secure mode enabled)\n" +
		"map     : de_mirage\nplayers : 3 humans, 2 bots (16 max)\n"
	port, closeServer := fakeRCONServer(t, status)
	st, err := store.New(filepath.Join(t.TempDir(), "data"))
	if err != nil {
		t.Fatal(err)
	}
	manager, err := NewManager(st)
	if err != nil {
		t.Fatal(err)
	}
	item, err := manager.Create(instance.Instance{
		Name: "refresh", Dir: t.TempDir(), Port: port, RCONPassword: "pw",
	})
	if err != nil {
		t.Fatal(err)
	}
	manager.mu.Lock()
	manager.items[item.ID].instance.Status = "starting"
	manager.mu.Unlock()

	got, err := manager.RefreshStatus(item.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != "running" || !got.RCONOK || got.StatusUpdatedAt == nil {
		t.Fatalf("after first status: %#v", got)
	}
	if got.Players == nil || *got.Players != 5 || got.Humans == nil || *got.Humans != 3 ||
		got.Bots == nil || *got.Bots != 2 || got.Map == nil || *got.Map != "de_mirage" ||
		got.Hostname == nil || *got.Hostname != "Arena" ||
		got.ServerVersion == nil || *got.ServerVersion != "1.40.5.2/14052" ||
		got.VACActive == nil || !*got.VACActive {
		t.Fatalf("parsed status fields: %#v", got)
	}

	// RCON goes away: last-known values stay, rconOk flips false.
	closeServer()
	rcon.CloseAll()
	got, err = manager.RefreshStatus(item.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.RCONOK {
		t.Fatalf("rconOk should be false after failure: %#v", got)
	}
	if got.Players == nil || *got.Players != 5 || got.Map == nil || *got.Map != "de_mirage" ||
		got.Status != "running" || got.StatusUpdatedAt == nil {
		t.Fatalf("last-known status not kept: %#v", got)
	}
}

func TestListTriggersAsyncRefresh(t *testing.T) {
	port, closeServer := fakeRCONServer(t, "map     : de_dust2\nplayers : 1 humans, 0 bots (10 max)\n")
	defer closeServer()
	defer rcon.CloseAll()
	st, err := store.New(filepath.Join(t.TempDir(), "data"))
	if err != nil {
		t.Fatal(err)
	}
	manager, err := NewManager(st)
	if err != nil {
		t.Fatal(err)
	}
	item, err := manager.Create(instance.Instance{
		Name: "async", Dir: t.TempDir(), Port: port, RCONPassword: "pw",
	})
	if err != nil {
		t.Fatal(err)
	}
	manager.mu.Lock()
	manager.items[item.ID].instance.Status = "starting"
	manager.mu.Unlock()

	// List itself must not block on RCON; the refresh lands async.
	_ = manager.List()
	deadline := time.Now().Add(5 * time.Second)
	for {
		got, err := manager.get(item.ID, false)
		if err != nil {
			t.Fatal(err)
		}
		if got.Status == "running" && got.Players != nil && *got.Players == 1 {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("async refresh never landed: %#v", got)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestUpdatePreservesRedactedSecrets(t *testing.T) {
	st, err := store.New(filepath.Join(t.TempDir(), "data"))
	if err != nil {
		t.Fatal(err)
	}
	manager, err := NewManager(st)
	if err != nil {
		t.Fatal(err)
	}
	item, err := manager.Create(instance.Instance{
		Name: "secrets", Dir: t.TempDir(), Port: 27015,
		RCONPassword: "rcon-1", GSLT: "gslt-1",
		Args: []string{"-dedicated", "+sv_setsteamaccount", "gslt-1", "+rcon_password", "rcon-1"},
	})
	if err != nil {
		t.Fatal(err)
	}
	// Edit-form round trip: payload built from the redacted response.
	payload := item
	payload.Name = "secrets-renamed"
	payload.GSLT = instance.RedactedPlaceholder
	payload.RCONPassword = ""
	payload.Args = item.Public().Args
	updated, err := manager.Update(item.ID, payload)
	if err != nil {
		t.Fatal(err)
	}
	if updated.GSLT != "gslt-1" || updated.RCONPassword != "rcon-1" {
		t.Fatalf("redacted update overwrote secrets: %#v", updated)
	}
	if strings.Join(updated.Args, " ") != "-dedicated +sv_setsteamaccount gslt-1 +rcon_password rcon-1" {
		t.Fatalf("args after redacted update: %v", updated.Args)
	}
	// A real change and an explicit clear both pass through.
	payload = updated
	payload.GSLT = "gslt-2"
	payload.Args = []string{"-dedicated", "+sv_setsteamaccount", "gslt-2"}
	updated, err = manager.Update(item.ID, payload)
	if err != nil {
		t.Fatal(err)
	}
	if updated.GSLT != "gslt-2" {
		t.Fatalf("gslt change not stored: %#v", updated)
	}
	payload = updated
	payload.GSLT = ""
	updated, err = manager.Update(item.ID, payload)
	if err != nil {
		t.Fatal(err)
	}
	if updated.GSLT != "" {
		t.Fatalf("gslt clear not stored: %#v", updated)
	}
}

func TestNewManagerClearsPersistedRuntimeStatus(t *testing.T) {
	dataDir := filepath.Join(t.TempDir(), "data")
	st, err := store.New(dataDir)
	if err != nil {
		t.Fatal(err)
	}
	manager, err := NewManager(st)
	if err != nil {
		t.Fatal(err)
	}
	item, err := manager.Create(instance.Instance{Name: "stale", Dir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	manager.mu.Lock()
	rt := manager.items[item.ID]
	players, maxPlayers := 7, 16
	currentMap := "de_nuke"
	now := time.Now()
	rt.instance.Status = "running"
	rt.instance.Players, rt.instance.MaxPlayers, rt.instance.Map = &players, &maxPlayers, &currentMap
	rt.instance.StatusUpdatedAt, rt.instance.RCONOK = &now, true
	if err := manager.persistLocked(); err != nil {
		manager.mu.Unlock()
		t.Fatal(err)
	}
	manager.mu.Unlock()

	st2, err := store.New(dataDir)
	if err != nil {
		t.Fatal(err)
	}
	reloaded, err := NewManager(st2)
	if err != nil {
		t.Fatal(err)
	}
	got, err := reloaded.get(item.ID, false)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != "stopped" || got.Players != nil || got.MaxPlayers != nil ||
		got.Map != nil || got.StatusUpdatedAt != nil || got.RCONOK {
		t.Fatalf("persisted runtime status resurrected: %#v", got)
	}
}
