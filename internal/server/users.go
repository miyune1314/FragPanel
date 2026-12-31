package server

import (
	"net/http"
	"regexp"
	"sort"

	"golang.org/x/crypto/bcrypt"

	"github.com/zakonet/FragPanel/internal/store"
)

var validUsername = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,32}$`)

type publicUser struct {
	Username string     `json:"username"`
	Role     store.Role `json:"role"`
}

func cloneUsers(users map[string]store.User) map[string]store.User {
	next := make(map[string]store.User, len(users))
	for username, user := range users {
		next[username] = user
	}
	return next
}

func userValues(users map[string]store.User) []store.User {
	values := make([]store.User, 0, len(users))
	for _, user := range users {
		values = append(values, user)
	}
	sort.Slice(values, func(i, j int) bool { return values[i].Username < values[j].Username })
	return values
}

func (s *Server) listUsers(w http.ResponseWriter, _ *http.Request) {
	s.usersMu.RLock()
	users := userValues(s.users)
	s.usersMu.RUnlock()
	result := make([]publicUser, 0, len(users))
	for _, user := range users {
		result = append(result, publicUser{Username: user.Username, Role: user.Role})
	}
	writeJSON(w, http.StatusOK, map[string]any{"users": result})
}

func validNewUser(username, password string, role store.Role) bool {
	return validUsername.MatchString(username) && len(password) >= 6 && len(password) <= 72 && role.Valid()
}

func (s *Server) createUser(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Username string     `json:"username"`
		Password string     `json:"password"`
		Role     store.Role `json:"role"`
	}
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if !validNewUser(input.Username, input.Password, input.Role) {
		writeError(w, http.StatusBadRequest, "invalid username, password, or role")
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not hash password")
		return
	}
	user := store.User{Username: input.Username, Hash: string(hash), Role: input.Role}
	s.usersMu.Lock()
	if _, exists := s.users[input.Username]; exists {
		s.usersMu.Unlock()
		writeError(w, http.StatusConflict, "username already exists")
		return
	}
	next := cloneUsers(s.users)
	next[input.Username] = user
	if err := s.store.SaveUsers(userValues(next)); err != nil {
		s.usersMu.Unlock()
		writeError(w, http.StatusInternalServerError, "could not save user")
		return
	}
	s.users = next
	s.usersMu.Unlock()
	writeJSON(w, http.StatusCreated, publicUser{Username: user.Username, Role: user.Role})
}

func (s *Server) updateUser(w http.ResponseWriter, r *http.Request) {
	username := r.PathValue("username")
	var input struct {
		Role     *store.Role `json:"role"`
		Password *string     `json:"password"`
	}
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if input.Role == nil && input.Password == nil {
		writeError(w, http.StatusBadRequest, "role or password is required")
		return
	}
	if input.Role != nil && !input.Role.Valid() {
		writeError(w, http.StatusBadRequest, "invalid role")
		return
	}
	if input.Password != nil && (len(*input.Password) < 6 || len(*input.Password) > 72) {
		writeError(w, http.StatusBadRequest, "password must be between 6 and 72 bytes")
		return
	}
	var newHash []byte
	if input.Password != nil {
		var err error
		newHash, err = bcrypt.GenerateFromPassword([]byte(*input.Password), bcrypt.DefaultCost)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "could not hash password")
			return
		}
	}

	s.usersMu.Lock()
	user, exists := s.users[username]
	if !exists {
		s.usersMu.Unlock()
		writeError(w, http.StatusNotFound, "user not found")
		return
	}
	if input.Role != nil && user.Role == store.RoleAdmin && *input.Role != store.RoleAdmin && countAdmins(s.users) == 1 {
		s.usersMu.Unlock()
		writeError(w, http.StatusConflict, "cannot demote the last admin")
		return
	}
	if input.Role != nil {
		user.Role = *input.Role
	}
	if newHash != nil {
		user.Hash = string(newHash)
	}
	next := cloneUsers(s.users)
	next[username] = user
	if err := s.store.SaveUsers(userValues(next)); err != nil {
		s.usersMu.Unlock()
		writeError(w, http.StatusInternalServerError, "could not save user")
		return
	}
	s.users = next
	s.usersMu.Unlock()

	if newHash != nil {
		caller, _ := s.requestUser(r)
		cookie, _ := r.Cookie("fragpanel_session")
		s.sessionM.Lock()
		for token, entry := range s.sessions {
			if entry.username == username && (caller.Username != username || cookie == nil || token != cookie.Value) {
				delete(s.sessions, token)
			}
		}
		s.sessionM.Unlock()
	}
	writeJSON(w, http.StatusOK, publicUser{Username: user.Username, Role: user.Role})
}

func countAdmins(users map[string]store.User) int {
	count := 0
	for _, user := range users {
		if user.Role == store.RoleAdmin {
			count++
		}
	}
	return count
}

func (s *Server) deleteUser(w http.ResponseWriter, r *http.Request) {
	username := r.PathValue("username")
	caller, ok := s.requestUser(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	if caller.Username == username {
		writeError(w, http.StatusConflict, "cannot delete yourself")
		return
	}
	s.usersMu.Lock()
	user, exists := s.users[username]
	if !exists {
		s.usersMu.Unlock()
		writeError(w, http.StatusNotFound, "user not found")
		return
	}
	if user.Role == store.RoleAdmin && countAdmins(s.users) == 1 {
		s.usersMu.Unlock()
		writeError(w, http.StatusConflict, "cannot delete the last admin")
		return
	}
	next := cloneUsers(s.users)
	delete(next, username)
	if err := s.store.SaveUsers(userValues(next)); err != nil {
		s.usersMu.Unlock()
		writeError(w, http.StatusInternalServerError, "could not delete user")
		return
	}
	s.users = next
	s.usersMu.Unlock()
	s.sessionM.Lock()
	for token, entry := range s.sessions {
		if entry.username == username {
			delete(s.sessions, token)
		}
	}
	s.sessionM.Unlock()
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
