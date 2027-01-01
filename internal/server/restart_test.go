package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestShouldAutoRestartWindow(t *testing.T) {
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	settings := autoRestartSettings{Enabled: true, MaxRestarts: 3, WindowMinutes: 10}

	allowed, kept := shouldAutoRestart(nil, now, settings)
	if !allowed || len(kept) != 0 {
		t.Fatalf("fresh: allowed=%v kept=%v", allowed, kept)
	}
	recent := []time.Time{now.Add(-9 * time.Minute), now.Add(-5 * time.Minute), now.Add(-time.Minute)}
	allowed, kept = shouldAutoRestart(recent, now, settings)
	if allowed || len(kept) != 3 {
		t.Fatalf("budget full: allowed=%v kept=%v", allowed, kept)
	}
	// Old attempts fall out of the window.
	old := []time.Time{now.Add(-30 * time.Minute), now.Add(-11 * time.Minute), now.Add(-time.Minute)}
	allowed, kept = shouldAutoRestart(old, now, settings)
	if !allowed || len(kept) != 1 {
		t.Fatalf("window slide: allowed=%v kept=%v", allowed, kept)
	}
	settings.Enabled = false
	if allowed, _ := shouldAutoRestart(nil, now, settings); allowed {
		t.Fatal("disabled settings allowed restart")
	}
}

func TestValidateAutoRestartSettings(t *testing.T) {
	if err := validateAutoRestartSettings(normalizeAutoRestartSettings(autoRestartSettings{Enabled: true})); err != nil {
		t.Fatalf("defaults rejected: %v", err)
	}
	for _, settings := range []autoRestartSettings{
		{Enabled: true, MaxRestarts: 21, WindowMinutes: 10},
		{Enabled: true, MaxRestarts: -1, WindowMinutes: 10},
		{Enabled: true, MaxRestarts: 3, WindowMinutes: 2000},
		{Enabled: true, MaxRestarts: 3, WindowMinutes: -5},
	} {
		if err := validateAutoRestartSettings(normalizeAutoRestartSettings(settings)); err == nil {
			t.Fatalf("invalid accepted: %+v", settings)
		}
	}
	if restartBackoff(1) != 2*time.Second || restartBackoff(100) != 30*time.Second {
		t.Fatalf("backoff: %v %v", restartBackoff(1), restartBackoff(100))
	}
}

func TestAutoRestartHandlersPersist(t *testing.T) {
	dataDir := t.TempDir()
	app, _, err := New(dataDir, "test-password")
	if err != nil {
		t.Fatal(err)
	}
	created, err := app.manager.Create(metricTestInstance())
	if err != nil {
		t.Fatal(err)
	}

	get := func(app *Server, id string) (int, autoRestartSettings) {
		req := httptest.NewRequest(http.MethodGet, "/api/instances/"+id+"/auto-restart", nil)
		req.SetPathValue("id", id)
		rec := httptest.NewRecorder()
		app.getAutoRestart(rec, req)
		var settings autoRestartSettings
		_ = json.Unmarshal(rec.Body.Bytes(), &settings)
		return rec.Code, settings
	}

	code, settings := get(app, created.ID)
	if code != http.StatusOK || settings.Enabled || settings.MaxRestarts != autoRestartDefaultMax {
		t.Fatalf("default GET = %d %+v", code, settings)
	}
	if code, _ := get(app, "missing"); code != http.StatusNotFound {
		t.Fatalf("missing GET status = %d", code)
	}

	put := httptest.NewRequest(http.MethodPut, "/api/instances/"+created.ID+"/auto-restart",
		strings.NewReader(`{"enabled":true,"maxRestarts":5,"windowMinutes":30}`))
	put.SetPathValue("id", created.ID)
	rec := httptest.NewRecorder()
	app.putAutoRestart(rec, put)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT status = %d body %s", rec.Code, rec.Body)
	}
	if _, err := os.Stat(filepath.Join(dataDir, autoRestartFile)); err != nil {
		t.Fatal(err)
	}

	// Settings survive a fresh Server on the same data dir.
	restarted, _, err := New(dataDir, "ignored")
	if err != nil {
		t.Fatal(err)
	}
	code, settings = get(restarted, created.ID)
	if code != http.StatusOK || !settings.Enabled || settings.MaxRestarts != 5 || settings.WindowMinutes != 30 {
		t.Fatalf("persisted GET = %d %+v", code, settings)
	}

	bad := httptest.NewRequest(http.MethodPut, "/api/instances/"+created.ID+"/auto-restart",
		strings.NewReader(`{"enabled":true,"maxRestarts":99,"windowMinutes":30}`))
	bad.SetPathValue("id", created.ID)
	rec = httptest.NewRecorder()
	app.putAutoRestart(rec, bad)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid PUT status = %d", rec.Code)
	}
}

func TestRotateInstanceLogs(t *testing.T) {
	dir := t.TempDir()
	base := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	names := []string{"a.log", "b.log", "c.log", "d.LOG"}
	for i, name := range names {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte("x"), 0600); err != nil {
			t.Fatal(err)
		}
		mtime := base.Add(time.Duration(i) * time.Hour)
		if err := os.Chtimes(path, mtime, mtime); err != nil {
			t.Fatal(err)
		}
	}
	// Non-log files and subdirectories are untouched.
	if err := os.WriteFile(filepath.Join(dir, "keep.txt"), []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "sub.log"), 0750); err != nil {
		t.Fatal(err)
	}

	if err := rotateInstanceLogs(dir, 2); err != nil {
		t.Fatal(err)
	}
	for _, gone := range []string{"a.log", "b.log"} {
		if _, err := os.Stat(filepath.Join(dir, gone)); !os.IsNotExist(err) {
			t.Fatalf("%s should be rotated away", gone)
		}
	}
	for _, kept := range []string{"c.log", "d.LOG", "keep.txt", "sub.log"} {
		if _, err := os.Stat(filepath.Join(dir, kept)); err != nil {
			t.Fatalf("%s should be kept: %v", kept, err)
		}
	}

	if err := rotateInstanceLogs(filepath.Join(dir, "missing"), 2); err != nil {
		t.Fatalf("missing dir: %v", err)
	}
	if err := rotateInstanceLogs(dir, -1); err == nil {
		t.Fatal("negative keep accepted")
	}
	if err := rotateInstanceLogs(dir, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "c.log")); !os.IsNotExist(err) {
		t.Fatal("keep=0 should remove all logs")
	}
}
