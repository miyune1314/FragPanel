package server

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/zakonet/FragPanel/internal/configfiles"
	"github.com/zakonet/FragPanel/internal/instance"
	"github.com/zakonet/FragPanel/internal/process"
	"github.com/zakonet/FragPanel/internal/store"
	"github.com/zakonet/FragPanel/internal/webui"
)

// version is injected at release build time via
// -ldflags "-X github.com/zakonet/FragPanel/internal/server.version=<x.y.z>".
// Local/dev builds keep "dev".
var version = "dev"

type session struct {
	username string
	expires  time.Time
}

type Server struct {
	manager    *process.Manager
	store      *store.Store
	dataDir    string
	users      map[string]store.User
	usersMu    sync.RWMutex
	started    time.Time
	settings   store.Settings
	settingsMu sync.RWMutex
	sessionTTL time.Duration
	sessions   map[string]session
	sessionM   sync.Mutex
	steam      *steamCMDManager
	pluginMu   sync.Mutex
	pluginJobs map[string]PluginJob
	// featuresMu guards load-modify-save cycles of the feature JSON files
	// (schedules, workshop, shares, plugin versions) and schedFired.
	featuresMu sync.Mutex
	schedFired map[string]string
}

func New(dataDir, initialPassword string) (*Server, string, error) {
	st, err := store.New(dataDir)
	if err != nil {
		return nil, "", err
	}
	users, err := st.LoadUsers()
	generated := ""
	if err == nil {
		if len(users) == 0 {
			return nil, "", fmt.Errorf("users file contains no users")
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, "", err
	} else {
		legacyHash, legacyErr := st.LoadPasswordHash()
		switch {
		case legacyErr == nil:
			users = []store.User{{Username: "admin", Hash: string(legacyHash), Role: store.RoleAdmin}}
			if err := st.SaveUsers(users); err != nil {
				return nil, "", err
			}
			_ = st.RemovePasswordHash()
		case errors.Is(legacyErr, os.ErrNotExist):
			if initialPassword == "" {
				var raw [24]byte
				if _, err := rand.Read(raw[:]); err != nil {
					return nil, "", err
				}
				generated = base64.RawURLEncoding.EncodeToString(raw[:])
				initialPassword = generated
			}
			hash, err := bcrypt.GenerateFromPassword([]byte(initialPassword), bcrypt.DefaultCost)
			if err != nil {
				return nil, "", err
			}
			users = []store.User{{Username: "admin", Hash: string(hash), Role: store.RoleAdmin}}
			if err := st.SaveUsers(users); err != nil {
				return nil, "", err
			}
		default:
			return nil, "", legacyErr
		}
	}

	userMap := make(map[string]store.User, len(users))
	for _, user := range users {
		userMap[user.Username] = user
	}
	manager, err := process.NewManager(st)
	if err != nil {
		return nil, "", err
	}
	settings, err := st.LoadSettings()
	if errors.Is(err, os.ErrNotExist) {
		settings = store.Settings{PanelName: "FragPanel", SessionTtlHours: 168}
	} else if err != nil {
		return nil, "", err
	}
	if strings.TrimSpace(settings.PanelName) == "" {
		settings.PanelName = "FragPanel"
	}
	if settings.SessionTtlHours < 1 || settings.SessionTtlHours > 8760 {
		settings.SessionTtlHours = 168
	}
	managedPath, err := st.LoadManagedSteamCMD()
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, "", err
	}
	manager.SetManagedSteamCMD(managedPath)
	srv := &Server{
		manager: manager, store: st, dataDir: st.DataDir(), users: userMap,
		started: time.Now(), settings: settings,
		sessionTTL: time.Duration(settings.SessionTtlHours) * time.Hour,
		sessions:   make(map[string]session), steam: &steamCMDManager{path: managedPath, state: "idle"},
		pluginJobs: make(map[string]PluginJob), schedFired: make(map[string]string),
	}
	srv.startScheduler()
	return srv, generated, nil
}

func (s *Server) Handler() http.Handler {
	api := http.NewServeMux()
	api.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "version": version})
	})
	api.HandleFunc("POST /api/login", s.login)
	api.HandleFunc("POST /api/logout", s.logout)
	api.HandleFunc("GET /api/me", s.requireRole(store.RoleViewer, s.me))
	api.HandleFunc("GET /api/system", s.requireRole(store.RoleViewer, s.system))
	api.HandleFunc("GET /api/checklist", s.requireRole(store.RoleViewer, s.checklist))
	api.HandleFunc("GET /api/checklist/report", s.requireRole(store.RoleOperator, s.checklistReport))
	api.HandleFunc("GET /api/update/check", s.requireRole(store.RoleViewer, s.updateCheck))
	api.HandleFunc("GET /api/settings", s.requireRole(store.RoleAdmin, s.getSettings))
	api.HandleFunc("PUT /api/settings", s.requireRole(store.RoleAdmin, s.putSettings))
	api.HandleFunc("POST /api/settings/password", s.requireRole(store.RoleViewer, s.changePassword))
	api.HandleFunc("GET /api/steamcmd", s.requireRole(store.RoleViewer, s.getSteamCMD))
	api.HandleFunc("POST /api/steamcmd/install", s.requireRole(store.RoleAdmin, s.installSteamCMD))
	api.HandleFunc("GET /api/instances", s.requireRole(store.RoleViewer, s.listInstances))
	api.HandleFunc("POST /api/instances", s.requireRole(store.RoleAdmin, s.createInstance))
	api.HandleFunc("GET /api/instances/{id}", s.requireRole(store.RoleViewer, s.getInstance))
	api.HandleFunc("PUT /api/instances/{id}", s.requireRole(store.RoleOperator, s.updateInstance))
	api.HandleFunc("DELETE /api/instances/{id}", s.requireRole(store.RoleAdmin, s.deleteInstance))
	api.HandleFunc("POST /api/instances/{id}/start", s.requireRole(store.RoleOperator, s.startInstance))
	api.HandleFunc("POST /api/instances/{id}/stop", s.requireRole(store.RoleOperator, s.stopInstance))
	api.HandleFunc("POST /api/instances/{id}/restart", s.requireRole(store.RoleOperator, s.restartInstance))
	api.HandleFunc("POST /api/instances/{id}/update", s.requireRole(store.RoleOperator, s.updateFiles))
	api.HandleFunc("GET /api/instances/{id}/status", s.requireRole(store.RoleViewer, s.statusInstance))
	api.HandleFunc("GET /api/instances/{id}/logs", s.requireRole(store.RoleViewer, s.logs))
	api.HandleFunc("POST /api/instances/{id}/rcon", s.requireRole(store.RoleOperator, s.rcon))
	api.HandleFunc("POST /api/instances/{id}/command", s.requireRole(store.RoleOperator, s.command))
	api.HandleFunc("POST /api/instances/{id}/referee", s.requireRole(store.RoleOperator, s.referee))
	api.HandleFunc("GET /api/instances/{id}/referee/status", s.requireRole(store.RoleViewer, s.refereeStatus))
	api.HandleFunc("GET /api/instances/{id}/files", s.requireRole(store.RoleViewer, s.listFiles))
	api.HandleFunc("GET /api/instances/{id}/files/content", s.requireRole(store.RoleViewer, s.readFile))
	api.HandleFunc("PUT /api/instances/{id}/files/content", s.requireRole(store.RoleOperator, s.writeFile))
	api.HandleFunc("POST /api/instances/{id}/setup", s.requireRole(store.RoleOperator, s.setupInstance))
	api.HandleFunc("POST /api/instances/quick-create", s.requireRole(store.RoleAdmin, s.quickCreateInstance))
	api.HandleFunc("GET /api/instances/{id}/plugins", s.requireRole(store.RoleViewer, s.getPlugins))
	api.HandleFunc("POST /api/instances/{id}/plugins/metamod/install", s.requireRole(store.RoleAdmin, s.installMetaMod))
	api.HandleFunc("POST /api/instances/{id}/plugins/counterstrikesharp/install", s.requireRole(store.RoleAdmin, s.installCounterStrikeSharp))
	api.HandleFunc("POST /api/instances/{id}/plugins/upload", s.requireRole(store.RoleAdmin, s.uploadPlugin))
	api.HandleFunc("POST /api/instances/{id}/plugins/{name}/enable", s.requireRole(store.RoleOperator, s.enablePlugin))
	api.HandleFunc("POST /api/instances/{id}/plugins/{name}/disable", s.requireRole(store.RoleOperator, s.disablePlugin))
	api.HandleFunc("DELETE /api/instances/{id}/plugins/{name}", s.requireRole(store.RoleAdmin, s.deletePlugin))
	api.HandleFunc("POST /api/instances/{id}/clone", s.requireRole(store.RoleAdmin, s.cloneInstance))
	api.HandleFunc("GET /api/schedules", s.requireRole(store.RoleViewer, s.listSchedules))
	api.HandleFunc("POST /api/schedules", s.requireRole(store.RoleOperator, s.createSchedule))
	api.HandleFunc("PUT /api/schedules/{id}", s.requireRole(store.RoleOperator, s.updateSchedule))
	api.HandleFunc("DELETE /api/schedules/{id}", s.requireRole(store.RoleOperator, s.deleteSchedule))
	api.HandleFunc("GET /api/instances/{id}/logs/search", s.requireRole(store.RoleViewer, s.searchLogs))
	api.HandleFunc("GET /api/instances/{id}/workshop", s.requireRole(store.RoleViewer, s.getWorkshop))
	api.HandleFunc("POST /api/instances/{id}/workshop", s.requireRole(store.RoleOperator, s.addWorkshop))
	api.HandleFunc("DELETE /api/instances/{id}/workshop/{workshopId}", s.requireRole(store.RoleOperator, s.deleteWorkshop))
	api.HandleFunc("GET /api/instances/{id}/plugins/marketplace", s.requireRole(store.RoleViewer, s.getMarketplace))
	api.HandleFunc("POST /api/instances/{id}/plugins/marketplace/{key}/install", s.requireRole(store.RoleAdmin, s.installMarketplace))
	api.HandleFunc("PUT /api/instances/{id}/plugins/{name}/update-source", s.requireRole(store.RoleAdmin, s.putPluginUpdateSource))
	api.HandleFunc("GET /api/instances/{id}/share", s.requireRole(store.RoleViewer, s.getShare))
	api.HandleFunc("POST /api/instances/{id}/share", s.requireRole(store.RoleOperator, s.createShare))
	api.HandleFunc("DELETE /api/instances/{id}/share", s.requireRole(store.RoleOperator, s.deleteShare))
	api.HandleFunc("GET /api/public/status/{token}", s.publicStatus)
	api.HandleFunc("GET /api/instances/{id}/backup", s.requireRole(store.RoleAdmin, s.getBackup))
	api.HandleFunc("POST /api/instances/import-backup", s.requireRole(store.RoleAdmin, s.importBackup))
	api.HandleFunc("POST /api/instances/{id}/restore", s.requireRole(store.RoleAdmin, s.restoreBackup))
	api.HandleFunc("GET /api/instances/{id}/players", s.requireRole(store.RoleViewer, s.listPlayers))
	api.HandleFunc("POST /api/instances/{id}/players/kick", s.requireRole(store.RoleOperator, s.kickPlayer))
	api.HandleFunc("POST /api/instances/{id}/players/ban", s.requireRole(store.RoleOperator, s.banPlayer))
	api.HandleFunc("GET /api/instances/{id}/bans", s.requireRole(store.RoleViewer, s.listBans))
	api.HandleFunc("POST /api/instances/{id}/players/unban", s.requireRole(store.RoleOperator, s.unbanPlayer))
	api.HandleFunc("GET /api/presets", s.requireRole(store.RoleViewer, s.listPresets))
	api.HandleFunc("POST /api/instances/{id}/preset", s.requireRole(store.RoleOperator, s.applyPreset))
	api.HandleFunc("GET /api/instances/{id}/demos", s.requireRole(store.RoleViewer, s.listDemos))
	api.HandleFunc("POST /api/instances/{id}/demos/start", s.requireRole(store.RoleOperator, s.startDemo))
	api.HandleFunc("POST /api/instances/{id}/demos/stop", s.requireRole(store.RoleOperator, s.stopDemo))
	api.HandleFunc("POST /api/instances/{id}/demos/auto", s.requireRole(store.RoleOperator, s.setDemoAutoRecord))
	api.HandleFunc("GET /api/instances/{id}/demos/{name}/download", s.requireRole(store.RoleViewer, s.downloadDemo))
	api.HandleFunc("DELETE /api/instances/{id}/demos/{name}", s.requireRole(store.RoleOperator, s.deleteDemo))
	api.HandleFunc("GET /api/instances/{id}/metrics", s.requireRole(store.RoleViewer, s.instanceMetrics))
	api.HandleFunc("GET /api/system/metrics", s.requireRole(store.RoleViewer, s.systemMetrics))
	api.HandleFunc("GET /api/settings/webhook", s.requireRole(store.RoleAdmin, s.getWebhookSettings))
	api.HandleFunc("PUT /api/settings/webhook", s.requireRole(store.RoleAdmin, s.putWebhookSettings))
	api.HandleFunc("POST /api/settings/webhook/test", s.requireRole(store.RoleAdmin, s.testWebhook))
	api.HandleFunc("GET /api/instances/{id}/auto-restart", s.requireRole(store.RoleViewer, s.getAutoRestart))
	api.HandleFunc("PUT /api/instances/{id}/auto-restart", s.requireRole(store.RoleOperator, s.putAutoRestart))
	api.HandleFunc("GET /api/nodes", s.requireRole(store.RoleOperator, s.listNodes))
	api.HandleFunc("POST /api/nodes", s.requireRole(store.RoleAdmin, s.createNode))
	api.HandleFunc("PUT /api/nodes/{nodeId}", s.requireRole(store.RoleAdmin, s.updateNode))
	api.HandleFunc("DELETE /api/nodes/{nodeId}", s.requireRole(store.RoleAdmin, s.deleteNode))
	api.HandleFunc("GET /api/nodes/{nodeId}/health", s.requireRole(store.RoleOperator, s.nodeHealth))
	api.HandleFunc("GET /api/nodes/{nodeId}/instances", s.requireRole(store.RoleOperator, s.nodeInstances))
	api.HandleFunc("GET /api/users", s.requireRole(store.RoleAdmin, s.listUsers))
	api.HandleFunc("POST /api/users", s.requireRole(store.RoleAdmin, s.createUser))
	api.HandleFunc("PUT /api/users/{username}", s.requireRole(store.RoleAdmin, s.updateUser))
	api.HandleFunc("DELETE /api/users/{username}", s.requireRole(store.RoleAdmin, s.deleteUser))
	spa := webui.Handler()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/healthz" {
			if r.Method != http.MethodGet {
				w.Header().Set("Allow", http.MethodGet)
				writeError(w, http.StatusMethodNotAllowed, "method not allowed")
				return
			}
			api.ServeHTTP(w, r)
			return
		}
		if r.URL.Path == "/api" || strings.HasPrefix(r.URL.Path, "/api/") {
			if r.URL.Path != "/api/login" && r.URL.Path != "/api/logout" && r.URL.Path != "/api/me" && !strings.HasPrefix(r.URL.Path, "/api/public/") && !s.authenticated(r) {
				writeError(w, http.StatusUnauthorized, "unauthorized")
				return
			}
			api.ServeHTTP(w, r)
			return
		}
		spa.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func decodeJSON(r *http.Request, dest any) error {
	defer r.Body.Close()
	decoder := json.NewDecoder(io.LimitReader(r.Body, 2<<20))
	return decoder.Decode(dest)
}

func (s *Server) newToken() (string, error) {
	var raw [32]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(raw[:]), nil
}

var dummyPasswordHash = []byte("$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy")

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if input.Username == "" {
		input.Username = "admin"
	}
	s.usersMu.RLock()
	user, ok := s.users[input.Username]
	s.usersMu.RUnlock()
	hash := dummyPasswordHash
	if ok {
		hash = []byte(user.Hash)
	}
	validPassword := bcrypt.CompareHashAndPassword(hash, []byte(input.Password)) == nil
	if !ok || !validPassword {
		writeError(w, http.StatusUnauthorized, "invalid username or password")
		return
	}
	s.usersMu.RLock()
	currentUser, exists := s.users[input.Username]
	if !exists || currentUser.Hash != user.Hash {
		s.usersMu.RUnlock()
		writeError(w, http.StatusUnauthorized, "invalid username or password")
		return
	}
	s.sessionM.Lock()
	ttl := s.sessionTTL
	token, err := s.newToken()
	if err != nil {
		s.sessionM.Unlock()
		s.usersMu.RUnlock()
		writeError(w, http.StatusInternalServerError, "could not create session")
		return
	}
	expires := time.Now().Add(ttl)
	for existingToken, existing := range s.sessions {
		if time.Now().After(existing.expires) {
			delete(s.sessions, existingToken)
		}
	}
	s.sessions[token] = session{username: input.Username, expires: expires}
	s.sessionM.Unlock()
	s.usersMu.RUnlock()
	http.SetCookie(w, &http.Cookie{
		Name: "fragpanel_session", Value: token, Path: "/", HttpOnly: true,
		SameSite: http.SameSiteLaxMode, Expires: expires, MaxAge: int(ttl.Seconds()),
	})
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "username": currentUser.Username, "role": currentUser.Role})
}

func (s *Server) requestUser(r *http.Request) (store.User, bool) {
	cookie, err := r.Cookie("fragpanel_session")
	if err != nil || cookie.Value == "" {
		return store.User{}, false
	}
	s.sessionM.Lock()
	entry, ok := s.sessions[cookie.Value]
	if !ok {
		s.sessionM.Unlock()
		return store.User{}, false
	}
	if time.Now().After(entry.expires) {
		delete(s.sessions, cookie.Value)
		s.sessionM.Unlock()
		return store.User{}, false
	}
	s.sessionM.Unlock()
	s.usersMu.RLock()
	user, ok := s.users[entry.username]
	s.usersMu.RUnlock()
	return user, ok
}

func (s *Server) authenticated(r *http.Request) bool {
	_, ok := s.requestUser(r)
	return ok
}

func (s *Server) requireRole(minimum store.Role, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := s.requestUser(r)
		if !ok {
			writeError(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		if !user.Role.AtLeast(minimum) {
			writeError(w, http.StatusForbidden, "forbidden")
			return
		}
		next(w, r)
	}
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie("fragpanel_session"); err == nil {
		s.sessionM.Lock()
		delete(s.sessions, cookie.Value)
		s.sessionM.Unlock()
	}
	http.SetCookie(w, &http.Cookie{
		Name: "fragpanel_session", Value: "", Path: "/", HttpOnly: true,
		SameSite: http.SameSiteLaxMode, MaxAge: -1, Expires: time.Unix(0, 0),
	})
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requestUser(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"authenticated": true, "username": user.Username, "role": user.Role})
}

func (s *Server) system(w http.ResponseWriter, r *http.Request) {
	items := s.manager.List()
	running := 0
	for _, item := range items {
		if item.Status == "running" {
			running++
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"version": version, "uptimeSeconds": int64(time.Since(s.started).Seconds()),
		"instances": len(items), "running": running, "panelName": s.currentSettings().PanelName,
	})
}

func responseItems(items []instance.Instance) []instance.Response {
	out := make([]instance.Response, 0, len(items))
	for _, item := range items {
		out = append(out, item.Public())
	}
	return out
}

func (s *Server) listInstances(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"instances": responseItems(s.manager.List())})
}

func payload(r *http.Request) (instance.Instance, error) {
	var item instance.Instance
	if err := decodeJSON(r, &item); err != nil {
		return item, err
	}
	return item, nil
}

func (s *Server) createInstance(w http.ResponseWriter, r *http.Request) {
	item, err := payload(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	created, err := s.manager.Create(item)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, created.Public())
}

func mapManagerError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, process.ErrNotFound):
		writeError(w, http.StatusNotFound, "instance not found")
	case errors.Is(err, process.ErrConflict):
		writeError(w, http.StatusConflict, "instance state does not allow this operation")
	default:
		writeError(w, http.StatusInternalServerError, err.Error())
	}
}

func (s *Server) getInstance(w http.ResponseWriter, r *http.Request) {
	item, err := s.manager.Get(r.PathValue("id"))
	if err != nil {
		mapManagerError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item.Public())
}

func (s *Server) updateInstance(w http.ResponseWriter, r *http.Request) {
	item, err := payload(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	updated, err := s.manager.Update(r.PathValue("id"), item)
	if err != nil {
		if errors.Is(err, process.ErrNotFound) || errors.Is(err, process.ErrConflict) {
			mapManagerError(w, err)
		} else {
			writeError(w, http.StatusBadRequest, err.Error())
		}
		return
	}
	writeJSON(w, http.StatusOK, updated.Public())
}

func (s *Server) deleteInstance(w http.ResponseWriter, r *http.Request) {
	s.markInstanceStopExpected(r.PathValue("id"))
	s.stopCrashWatcher(r.PathValue("id"))
	if err := s.manager.Delete(r.PathValue("id")); err != nil {
		mapManagerError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) startInstance(w http.ResponseWriter, r *http.Request) {
	item, err := s.manager.Start(r.PathValue("id"))
	if err != nil {
		mapManagerError(w, err)
		return
	}
	s.startCrashWatcher(item.ID)
	s.notifyEvent("start", item.ID, "instance started")
	writeJSON(w, http.StatusOK, item.Public())
}

func (s *Server) stopInstance(w http.ResponseWriter, r *http.Request) {
	s.markInstanceStopExpected(r.PathValue("id"))
	item, err := s.manager.Stop(r.PathValue("id"))
	if err != nil {
		mapManagerError(w, err)
		return
	}
	s.notifyEvent("stop", item.ID, "instance stopped")
	writeJSON(w, http.StatusOK, item.Public())
}

func (s *Server) restartInstance(w http.ResponseWriter, r *http.Request) {
	s.markInstanceStopExpected(r.PathValue("id"))
	item, err := s.manager.Restart(r.PathValue("id"))
	if err != nil {
		mapManagerError(w, err)
		return
	}
	s.startCrashWatcher(item.ID)
	s.notifyEvent("restart", item.ID, "instance restarted")
	writeJSON(w, http.StatusOK, item.Public())
}

func (s *Server) updateFiles(w http.ResponseWriter, r *http.Request) {
	item, err := s.manager.UpdateFiles(r.PathValue("id"))
	if err != nil {
		mapManagerError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item.Public())
}

func (s *Server) statusInstance(w http.ResponseWriter, r *http.Request) {
	item, err := s.manager.RefreshStatus(r.PathValue("id"))
	if err != nil {
		mapManagerError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item.Public())
}

func (s *Server) logs(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	replay, updates, err := s.manager.Subscribe(id, 200)
	if err != nil {
		mapManagerError(w, err)
		return
	}
	defer s.manager.Unsubscribe(id, updates)
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "streaming is not supported")
		return
	}
	for _, line := range replay {
		if !writeEvent(w, line) {
			return
		}
	}
	flusher.Flush()
	keepalive := time.NewTicker(15 * time.Second)
	defer keepalive.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case line := <-updates:
			if !writeEvent(w, line) {
				return
			}
			flusher.Flush()
		case <-keepalive.C:
			if _, err := io.WriteString(w, ": keepalive\n\n"); err != nil {
				return
			}
			flusher.Flush()
		}
	}
}

func writeEvent(w io.Writer, line process.LogLine) bool {
	data, err := json.Marshal(line)
	if err != nil {
		return false
	}
	_, err = fmt.Fprintf(w, "data: %s\n\n", data)
	return err == nil
}

func (s *Server) rcon(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Command string `json:"command"`
	}
	if err := decodeJSON(r, &input); err != nil || strings.TrimSpace(input.Command) == "" {
		writeError(w, http.StatusBadRequest, "command is required")
		return
	}
	_, output, err := s.manager.RCON(r.PathValue("id"), input.Command)
	if errors.Is(err, process.ErrConflict) {
		writeError(w, http.StatusConflict, "instance is not running")
		return
	}
	if err != nil {
		if errors.Is(err, process.ErrNotFound) {
			mapManagerError(w, err)
		} else {
			writeError(w, http.StatusBadGateway, "RCON is unreachable")
		}
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"output": output})
}

func (s *Server) instanceDir(w http.ResponseWriter, id string) (string, bool) {
	i, err := s.manager.Get(id)
	if err != nil {
		mapManagerError(w, err)
		return "", false
	}
	return i.Dir, true
}

func (s *Server) listFiles(w http.ResponseWriter, r *http.Request) {
	dir, ok := s.instanceDir(w, r.PathValue("id"))
	if !ok {
		return
	}
	items, err := configfiles.List(dir)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"files": items})
}

func (s *Server) readFile(w http.ResponseWriter, r *http.Request) {
	dir, ok := s.instanceDir(w, r.PathValue("id"))
	if !ok {
		return
	}
	name := r.URL.Query().Get("path")
	content, err := configfiles.Read(dir, name)
	if err != nil {
		fileError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"path": name, "content": content})
}

func (s *Server) writeFile(w http.ResponseWriter, r *http.Request) {
	dir, ok := s.instanceDir(w, r.PathValue("id"))
	if !ok {
		return
	}
	var input struct {
		Path    string `json:"path"`
		Content string `json:"content"`
	}
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if err := configfiles.Write(dir, input.Path, input.Content); err != nil {
		fileError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func fileError(w http.ResponseWriter, err error) {
	if os.IsNotExist(err) {
		writeError(w, http.StatusNotFound, "file not found")
		return
	}
	if strings.Contains(err.Error(), "exceeds") {
		writeError(w, http.StatusRequestEntityTooLarge, err.Error())
		return
	}
	writeError(w, http.StatusBadRequest, err.Error())
}
