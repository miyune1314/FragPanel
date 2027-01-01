package server

import (
	"net/http"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/zakonet/FragPanel/internal/store"
)

func (s *Server) currentSettings() store.Settings {
	s.settingsMu.RLock()
	defer s.settingsMu.RUnlock()
	return s.settings
}

func (s *Server) settingsResponse() map[string]any {
	value := s.currentSettings()
	return map[string]any{
		"panelName": value.PanelName, "sessionTtlHours": value.SessionTtlHours,
		"metricsRetentionDays": normalizeMetricsRetentionDays(value.MetricsRetentionDays),
		"version":              version, "dataDir": s.dataDir,
	}
}

func (s *Server) getSettings(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.settingsResponse())
}

func (s *Server) putSettings(w http.ResponseWriter, r *http.Request) {
	var input store.Settings
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	input.PanelName = strings.TrimSpace(input.PanelName)
	if input.PanelName == "" || len(input.PanelName) > 128 {
		writeError(w, http.StatusBadRequest, "panelName must be between 1 and 128 characters")
		return
	}
	if input.SessionTtlHours < 1 || input.SessionTtlHours > 8760 {
		writeError(w, http.StatusBadRequest, "sessionTtlHours must be between 1 and 8760")
		return
	}
	if input.MetricsRetentionDays == 0 {
		// Older clients omit the field; keep the current value.
		input.MetricsRetentionDays = normalizeMetricsRetentionDays(s.currentSettings().MetricsRetentionDays)
	}
	if !validMetricsRetentionDays(input.MetricsRetentionDays) {
		writeError(w, http.StatusBadRequest, "metricsRetentionDays must be one of 1, 3, 7, 30")
		return
	}
	// Fields not editable through this endpoint must survive the save.
	input.SessionIdleTimeoutHours = s.currentSettings().SessionIdleTimeoutHours
	if err := s.store.SaveSettings(input); err != nil {
		writeError(w, http.StatusInternalServerError, "could not save settings")
		return
	}
	s.settingsMu.Lock()
	s.settings = input
	s.settingsMu.Unlock()
	s.sessionM.Lock()
	s.sessionTTL = time.Duration(input.SessionTtlHours) * time.Hour
	s.sessionM.Unlock()
	go s.pruneMetricsHistory()
	writeJSON(w, http.StatusOK, s.settingsResponse())
}

func (s *Server) changePassword(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Current string `json:"current"`
		New     string `json:"new"`
	}
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if len(input.New) < 6 {
		writeError(w, http.StatusBadRequest, "new password must be at least 6 characters")
		return
	}
	if len(input.New) > 72 {
		writeError(w, http.StatusBadRequest, "new password must be at most 72 bytes")
		return
	}
	newHash, err := bcrypt.GenerateFromPassword([]byte(input.New), bcrypt.DefaultCost)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not hash password")
		return
	}
	user, ok := s.requestUser(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(user.Hash), []byte(input.Current)) != nil {
		writeError(w, http.StatusUnauthorized, "invalid current password")
		return
	}
	s.usersMu.Lock()
	current, exists := s.users[user.Username]
	if !exists || current.Hash != user.Hash {
		s.usersMu.Unlock()
		writeError(w, http.StatusUnauthorized, "invalid current password")
		return
	}
	updated := current
	updated.Hash = string(newHash)
	next := cloneUsers(s.users)
	next[user.Username] = updated
	if err := s.store.SaveUsers(userValues(next)); err != nil {
		s.usersMu.Unlock()
		writeError(w, http.StatusInternalServerError, "could not save password")
		return
	}
	s.users = next
	s.usersMu.Unlock()
	cookie, _ := r.Cookie("fragpanel_session")
	s.sessionM.Lock()
	for token := range s.sessions {
		if entry := s.sessions[token]; entry.username == user.Username && (cookie == nil || token != cookie.Value) {
			delete(s.sessions, token)
		}
	}
	s.sessionM.Unlock()
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
