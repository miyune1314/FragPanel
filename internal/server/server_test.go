package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAuthLoginAndMiddleware(t *testing.T) {
	app, _, err := New(t.TempDir(), "test-password")
	if err != nil {
		t.Fatal(err)
	}
	handler := app.Handler()

	unauth := httptest.NewRecorder()
	handler.ServeHTTP(unauth, httptest.NewRequest(http.MethodGet, "/api/instances", nil))
	if unauth.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated request status = %d", unauth.Code)
	}

	bad := httptest.NewRecorder()
	handler.ServeHTTP(bad, httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(`{"password":"wrong"}`)))
	if bad.Code != http.StatusUnauthorized {
		t.Fatalf("bad login status = %d", bad.Code)
	}

	login := httptest.NewRecorder()
	handler.ServeHTTP(login, httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(`{"password":"test-password"}`)))
	if login.Code != http.StatusOK {
		t.Fatalf("login status = %d", login.Code)
	}
	cookie := login.Result().Cookies()[0]
	if cookie.Name != "fragpanel_session" || !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode {
		t.Fatalf("unexpected cookie: %#v", cookie)
	}

	meRequest := httptest.NewRequest(http.MethodGet, "/api/me", nil)
	meRequest.AddCookie(cookie)
	me := httptest.NewRecorder()
	handler.ServeHTTP(me, meRequest)
	if me.Code != http.StatusOK || !bytes.Contains(me.Body.Bytes(), []byte(`"authenticated":true`)) {
		t.Fatalf("me response: %d %s", me.Code, me.Body.String())
	}

	createRequest := httptest.NewRequest(http.MethodPost, "/api/instances", strings.NewReader(`{"name":"one","dir":"/tmp/one","rconPassword":"secret"}`))
	createRequest.AddCookie(cookie)
	created := httptest.NewRecorder()
	handler.ServeHTTP(created, createRequest)
	if created.Code != http.StatusCreated {
		t.Fatalf("create status = %d: %s", created.Code, created.Body.String())
	}
	var response map[string]any
	if err := json.Unmarshal(created.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if response["rconPassword"] != "" || response["hasRconPassword"] != true {
		t.Fatalf("password response was not masked: %#v", response)
	}
}

func TestHealthzIsPublicAndReportsVersion(t *testing.T) {
	app, _, err := New(t.TempDir(), "test-password")
	if err != nil {
		t.Fatal(err)
	}
	handler := app.Handler()

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("health status = %d, want %d", response.Code, http.StatusOK)
	}
	if got := response.Header().Get("Content-Type"); !strings.HasPrefix(got, "application/json") {
		t.Fatalf("health Content-Type = %q, want application/json", got)
	}
	var body struct {
		Status  string `json:"status"`
		Version string `json:"version"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode health response: %v", err)
	}
	if body.Status != "ok" || body.Version != version {
		t.Fatalf("health response = %#v, want status ok and version %q", body, version)
	}

	protected := httptest.NewRecorder()
	handler.ServeHTTP(protected, httptest.NewRequest(http.MethodGet, "/api/instances", nil))
	if protected.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated API status = %d, want %d", protected.Code, http.StatusUnauthorized)
	}

	for _, method := range []string{http.MethodPost, http.MethodHead} {
		methodNotAllowed := httptest.NewRecorder()
		handler.ServeHTTP(methodNotAllowed, httptest.NewRequest(method, "/healthz", nil))
		if methodNotAllowed.Code != http.StatusMethodNotAllowed {
			t.Fatalf("%s /healthz status = %d, want %d", method, methodNotAllowed.Code, http.StatusMethodNotAllowed)
		}
		if got := methodNotAllowed.Header().Get("Allow"); got != http.MethodGet {
			t.Fatalf("%s /healthz Allow header = %q, want %q", method, got, http.MethodGet)
		}
	}

	for _, path := range []string{"/", "/spa-route"} {
		spa := httptest.NewRecorder()
		handler.ServeHTTP(spa, httptest.NewRequest(http.MethodGet, path, nil))
		if spa.Code != http.StatusOK || !strings.HasPrefix(spa.Header().Get("Content-Type"), "text/html") {
			t.Fatalf("GET %s SPA response = status %d, Content-Type %q", path, spa.Code, spa.Header().Get("Content-Type"))
		}
	}
}
