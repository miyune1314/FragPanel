package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func loginRequest(t *testing.T, handler http.Handler, username, password string) *httptest.ResponseRecorder {
	t.Helper()
	body := `{"username":"` + username + `","password":"` + password + `"}`
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(body)))
	return response
}

func loginUserCookie(t *testing.T, handler http.Handler, username, password string) *http.Cookie {
	t.Helper()
	response := loginRequest(t, handler, username, password)
	if response.Code != http.StatusOK {
		t.Fatalf("login %s status = %d: %s", username, response.Code, response.Body.String())
	}
	for _, cookie := range response.Result().Cookies() {
		if cookie.Name == "fragpanel_session" {
			return cookie
		}
	}
	t.Fatal("login response has no session cookie")
	return nil
}

func errorCode(t *testing.T, response *httptest.ResponseRecorder) string {
	t.Helper()
	var body struct {
		Error string `json:"error"`
		Code  string `json:"code"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode error body %q: %v", response.Body.String(), err)
	}
	if body.Error == "" {
		t.Fatalf("error body has no message: %s", response.Body.String())
	}
	return body.Code
}

func TestLoginRateLimitLocksAndRecovers(t *testing.T) {
	app, _, err := New(t.TempDir(), "test-password")
	if err != nil {
		t.Fatal(err)
	}
	handler := app.Handler()

	for i := 0; i < loginMaxFailures; i++ {
		response := loginRequest(t, handler, "admin", "wrong")
		if response.Code != http.StatusUnauthorized {
			t.Fatalf("failure %d status = %d, want 401", i, response.Code)
		}
		if code := errorCode(t, response); code != "invalid_credentials" {
			t.Fatalf("failure %d code = %q", i, code)
		}
	}

	// Locked now: even the correct password gets a human-readable 429.
	locked := loginRequest(t, handler, "admin", "test-password")
	if locked.Code != http.StatusTooManyRequests {
		t.Fatalf("locked login status = %d: %s", locked.Code, locked.Body.String())
	}
	if code := errorCode(t, locked); code != "login_rate_limited" {
		t.Fatalf("locked code = %q", code)
	}
	if locked.Header().Get("Retry-After") == "" {
		t.Fatal("locked response has no Retry-After header")
	}
	var lockedBody struct {
		RetryAfterSeconds int `json:"retryAfterSeconds"`
	}
	if err := json.Unmarshal(locked.Body.Bytes(), &lockedBody); err != nil || lockedBody.RetryAfterSeconds <= 0 {
		t.Fatalf("locked body = %s", locked.Body.String())
	}

	// A different username from the same IP is not locked.
	other := loginRequest(t, handler, "someone-else", "wrong")
	if other.Code != http.StatusUnauthorized {
		t.Fatalf("other username status = %d, want 401 (not locked)", other.Code)
	}

	// After the lockout expires the correct password works again and
	// clears the failure history.
	app.loginLimiter.mu.Lock()
	for _, attempt := range app.loginLimiter.attempts {
		attempt.lockedUntil = time.Now().Add(-time.Second)
	}
	app.loginLimiter.mu.Unlock()
	loginUserCookie(t, handler, "admin", "test-password")
	for i := 0; i < loginMaxFailures-1; i++ {
		if response := loginRequest(t, handler, "admin", "wrong"); response.Code != http.StatusUnauthorized {
			t.Fatalf("post-success failure %d status = %d, want 401", i, response.Code)
		}
	}
}

func TestSessionAbsoluteAndIdleExpiry(t *testing.T) {
	app, _, err := New(t.TempDir(), "test-password")
	if err != nil {
		t.Fatal(err)
	}
	handler := app.Handler()

	// No cookie: plain unauthorized.
	anon := httptest.NewRecorder()
	handler.ServeHTTP(anon, httptest.NewRequest(http.MethodGet, "/api/me", nil))
	if anon.Code != http.StatusUnauthorized || errorCode(t, anon) != "unauthorized" {
		t.Fatalf("anon me = %d %s", anon.Code, anon.Body.String())
	}

	// Idle expiry: last activity 25h ago, absolute expiry still ahead.
	cookie := loginUserCookie(t, handler, "admin", "test-password")
	app.sessionM.Lock()
	entry := app.sessions[cookie.Value]
	entry.lastSeen = time.Now().Add(-25 * time.Hour)
	app.sessions[cookie.Value] = entry
	app.sessionM.Unlock()
	idleRequest := httptest.NewRequest(http.MethodGet, "/api/me", nil)
	idleRequest.AddCookie(cookie)
	idle := httptest.NewRecorder()
	handler.ServeHTTP(idle, idleRequest)
	if idle.Code != http.StatusUnauthorized || errorCode(t, idle) != "session_idle_timeout" {
		t.Fatalf("idle me = %d %s", idle.Code, idle.Body.String())
	}

	// Absolute expiry: recently active but past the absolute deadline.
	cookie = loginUserCookie(t, handler, "admin", "test-password")
	app.sessionM.Lock()
	entry = app.sessions[cookie.Value]
	entry.expires = time.Now().Add(-time.Minute)
	entry.lastSeen = time.Now()
	app.sessions[cookie.Value] = entry
	app.sessionM.Unlock()
	expiredRequest := httptest.NewRequest(http.MethodGet, "/api/instances", nil)
	expiredRequest.AddCookie(cookie)
	expired := httptest.NewRecorder()
	handler.ServeHTTP(expired, expiredRequest)
	if expired.Code != http.StatusUnauthorized || errorCode(t, expired) != "session_expired" {
		t.Fatalf("expired instances = %d %s", expired.Code, expired.Body.String())
	}
}

func TestSessionActivityRefreshesIdleDeadline(t *testing.T) {
	app, _, err := New(t.TempDir(), "test-password")
	if err != nil {
		t.Fatal(err)
	}
	handler := app.Handler()
	cookie := loginUserCookie(t, handler, "admin", "test-password")

	app.sessionM.Lock()
	entry := app.sessions[cookie.Value]
	entry.lastSeen = time.Now().Add(-23 * time.Hour) // inside the 24h idle window
	app.sessions[cookie.Value] = entry
	app.sessionM.Unlock()

	request := httptest.NewRequest(http.MethodGet, "/api/me", nil)
	request.AddCookie(cookie)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("me status = %d: %s", response.Code, response.Body.String())
	}
	app.sessionM.Lock()
	refreshed := app.sessions[cookie.Value].lastSeen
	app.sessionM.Unlock()
	if time.Since(refreshed) > time.Minute {
		t.Fatalf("lastSeen not refreshed: %v", refreshed)
	}
}
