package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// Crash auto-restart and log retention.
//
// The process package has no exit callback (the reaper in
// internal/process/manager.go only flips status to "stopped"), so crash
// detection here is a lightweight poller: watchInstanceCrash observes the
// running -> stopped transition. Integration points for the coordinator:
//
//   - after a successful start/restart: s.startCrashWatcher(instanceID)
//   - before a manual stop/restart:     s.markInstanceStopExpected(instanceID)
//     (otherwise a manual stop looks exactly like a crash)
//   - optionally on start/stop handlers: s.notifyEvent("start"|"stop", id, ...)
//
// Per-instance settings persist in the data directory
// (auto-restart.json, map of instance ID -> settings).

const (
	autoRestartFile         = "auto-restart.json"
	autoRestartDefaultMax   = 3
	autoRestartDefaultWin   = 10 // minutes
	autoRestartPollInterval = 2 * time.Second
	// autoRestartExpectedStopTTL is how long a marked manual stop
	// suppresses crash handling; generous because Stop can take ~10s.
	autoRestartExpectedStopTTL = 60 * time.Second
)

type autoRestartSettings struct {
	Enabled       bool `json:"enabled"`
	MaxRestarts   int  `json:"maxRestarts"`
	WindowMinutes int  `json:"windowMinutes"`
}

func defaultAutoRestartSettings() autoRestartSettings {
	return autoRestartSettings{
		Enabled:       false,
		MaxRestarts:   autoRestartDefaultMax,
		WindowMinutes: autoRestartDefaultWin,
	}
}

// normalizeAutoRestartSettings fills zero fields with defaults so a partial
// PUT (e.g. only {"enabled":true}) keeps sane limits.
func normalizeAutoRestartSettings(settings autoRestartSettings) autoRestartSettings {
	if settings.MaxRestarts == 0 {
		settings.MaxRestarts = autoRestartDefaultMax
	}
	if settings.WindowMinutes == 0 {
		settings.WindowMinutes = autoRestartDefaultWin
	}
	return settings
}

func validateAutoRestartSettings(settings autoRestartSettings) error {
	if settings.MaxRestarts < 1 || settings.MaxRestarts > 20 {
		return errors.New("maxRestarts must be between 1 and 20")
	}
	if settings.WindowMinutes < 1 || settings.WindowMinutes > 1440 {
		return errors.New("windowMinutes must be between 1 and 1440")
	}
	return nil
}

var autoRestartMu sync.Mutex

func (s *Server) loadAutoRestartSettings() (map[string]autoRestartSettings, error) {
	all := map[string]autoRestartSettings{}
	if err := readDataJSON(s.dataDir, autoRestartFile, &all); err != nil {
		return nil, err
	}
	if all == nil {
		all = map[string]autoRestartSettings{}
	}
	return all, nil
}

// autoRestartFor returns the effective settings for one instance.
func (s *Server) autoRestartFor(instanceID string) autoRestartSettings {
	autoRestartMu.Lock()
	defer autoRestartMu.Unlock()
	all, err := s.loadAutoRestartSettings()
	if err != nil {
		return defaultAutoRestartSettings()
	}
	if settings, ok := all[instanceID]; ok {
		return normalizeAutoRestartSettings(settings)
	}
	return defaultAutoRestartSettings()
}

// getAutoRestart handles GET /api/instances/{id}/auto-restart.
func (s *Server) getAutoRestart(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if _, err := s.manager.Get(id); err != nil {
		mapManagerError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, s.autoRestartFor(id))
}

// putAutoRestart handles PUT /api/instances/{id}/auto-restart.
func (s *Server) putAutoRestart(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if _, err := s.manager.Get(id); err != nil {
		mapManagerError(w, err)
		return
	}
	var input autoRestartSettings
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	input = normalizeAutoRestartSettings(input)
	if err := validateAutoRestartSettings(input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	autoRestartMu.Lock()
	all, err := s.loadAutoRestartSettings()
	if err == nil {
		all[id] = input
		err = writeDataJSONAtomic(s.dataDir, autoRestartFile, all)
	}
	autoRestartMu.Unlock()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not save auto-restart settings")
		return
	}
	writeJSON(w, http.StatusOK, input)
}

// shouldAutoRestart decides whether another restart is allowed: attempts
// inside the sliding window must stay below MaxRestarts. It returns the
// pruned attempt list (only attempts inside the window) for the caller to
// keep. Pure; tested directly.
func shouldAutoRestart(attempts []time.Time, now time.Time, settings autoRestartSettings) (bool, []time.Time) {
	if !settings.Enabled {
		return false, attempts
	}
	cutoff := now.Add(-time.Duration(settings.WindowMinutes) * time.Minute)
	kept := make([]time.Time, 0, len(attempts))
	for _, attempt := range attempts {
		if attempt.After(cutoff) {
			kept = append(kept, attempt)
		}
	}
	return len(kept) < settings.MaxRestarts, kept
}

// restartBackoff grows with consecutive attempts, capped at 30s.
func restartBackoff(attempt int) time.Duration {
	if attempt < 1 {
		attempt = 1
	}
	backoff := time.Duration(attempt) * 2 * time.Second
	if backoff > 30*time.Second {
		backoff = 30 * time.Second
	}
	return backoff
}

// crashWatchState tracks watchers and expected stops per Server.
type crashWatchState struct {
	mu           sync.Mutex
	cancels      map[string]context.CancelFunc
	expectedStop map[string]time.Time
}

// crashWatchStates maps *Server -> *crashWatchState.
var crashWatchStates sync.Map

func (s *Server) crashWatch() *crashWatchState {
	state, _ := crashWatchStates.LoadOrStore(s, &crashWatchState{
		cancels:      make(map[string]context.CancelFunc),
		expectedStop: make(map[string]time.Time),
	})
	return state.(*crashWatchState)
}

// markInstanceStopExpected tells the crash watcher that the next stop of
// this instance is intentional (manual stop/restart/update), so it must not
// be treated as a crash. Call it before manager.Stop/Restart.
func (s *Server) markInstanceStopExpected(instanceID string) {
	state := s.crashWatch()
	state.mu.Lock()
	state.expectedStop[instanceID] = time.Now()
	state.mu.Unlock()
}

func (s *Server) consumeExpectedStop(instanceID string) bool {
	state := s.crashWatch()
	state.mu.Lock()
	defer state.mu.Unlock()
	marked, ok := state.expectedStop[instanceID]
	if !ok {
		return false
	}
	delete(state.expectedStop, instanceID)
	return time.Since(marked) < autoRestartExpectedStopTTL
}

// startCrashWatcher launches watchInstanceCrash for the instance unless one
// is already running. Call it after a successful start. It returns whether
// a new watcher was started.
func (s *Server) startCrashWatcher(instanceID string) bool {
	state := s.crashWatch()
	state.mu.Lock()
	if _, running := state.cancels[instanceID]; running {
		state.mu.Unlock()
		return false
	}
	ctx, cancel := context.WithCancel(context.Background())
	state.cancels[instanceID] = cancel
	state.mu.Unlock()
	go func() {
		defer func() {
			state.mu.Lock()
			delete(state.cancels, instanceID)
			state.mu.Unlock()
			cancel()
		}()
		s.watchInstanceCrash(ctx, instanceID)
	}()
	return true
}

// stopCrashWatcher cancels the instance's watcher, if any (e.g. on delete).
func (s *Server) stopCrashWatcher(instanceID string) {
	state := s.crashWatch()
	state.mu.Lock()
	cancel := state.cancels[instanceID]
	delete(state.cancels, instanceID)
	state.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

// watchInstanceCrash polls the instance status and restarts it after an
// unexpected stop, bounded by the instance's auto-restart settings. It
// returns when ctx is cancelled, the instance disappears, auto-restart is
// disabled at crash time, a manual stop is observed, or the restart budget
// for the window is exhausted.
func (s *Server) watchInstanceCrash(ctx context.Context, instanceID string) {
	var attempts []time.Time
	wasRunning := false
	ticker := time.NewTicker(autoRestartPollInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		item, err := s.manager.Get(instanceID)
		if err != nil {
			return // instance deleted
		}
		switch item.Status {
		case "running", "starting":
			// "starting" (process up, RCON not answering yet) counts
			// as up: a crash during startup is still a crash.
			wasRunning = true
			continue
		case "stopping", "updating":
			// Transitional states are never crashes; keep waiting so a
			// later "stopped" is judged with the expected-stop mark.
			continue
		}
		// Status is "stopped" (or unknown).
		if !wasRunning {
			// Never observed running (watcher started too early or the
			// instance was already down); nothing to recover.
			continue
		}
		wasRunning = false
		if s.consumeExpectedStop(instanceID) {
			return // manual stop: watcher job done until next start
		}
		settings := s.autoRestartFor(instanceID)
		s.notifyEvent("crash", instanceID, "instance crashed or exited unexpectedly")
		allowed, kept := shouldAutoRestart(attempts, time.Now(), settings)
		attempts = kept
		if !allowed {
			if settings.Enabled {
				s.notifyEvent("crash", instanceID, fmt.Sprintf(
					"auto-restart budget exhausted (%d restarts in %d minutes); not restarting",
					settings.MaxRestarts, settings.WindowMinutes))
			}
			return
		}
		attempts = append(attempts, time.Now())
		select {
		case <-ctx.Done():
			return
		case <-time.After(restartBackoff(len(attempts))):
		}
		if _, err := s.manager.Start(instanceID); err != nil {
			s.notifyEvent("crash", instanceID, "auto-restart failed: "+err.Error())
			return
		}
		s.notifyEvent("restart", instanceID, fmt.Sprintf("instance auto-restarted (attempt %d)", len(attempts)))
		wasRunning = true
	}
}

// rotateInstanceLogs keeps the newest keep *.log files (by modification
// time) in dir and deletes the rest. Non-recursive; other files are left
// alone. A missing directory is not an error. Pure filesystem function,
// tested directly.
func rotateInstanceLogs(dir string, keep int) error {
	if keep < 0 {
		return errors.New("keep must not be negative")
	}
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	type logFile struct {
		path    string
		modTime time.Time
	}
	var logs []logFile
	for _, entry := range entries {
		if entry.IsDir() || !strings.EqualFold(filepath.Ext(entry.Name()), ".log") {
			continue
		}
		info, err := entry.Info()
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		logs = append(logs, logFile{path: filepath.Join(dir, entry.Name()), modTime: info.ModTime()})
	}
	sort.Slice(logs, func(i, j int) bool {
		if logs[i].modTime.Equal(logs[j].modTime) {
			return logs[i].path > logs[j].path
		}
		return logs[i].modTime.After(logs[j].modTime)
	})
	var errs []error
	for _, log := range logs[min(keep, len(logs)):] {
		if err := os.Remove(log.path); err != nil && !errors.Is(err, os.ErrNotExist) {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}
