package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"

	"github.com/zakonet/FragPanel/internal/store"
)

func loginAs(t *testing.T, handler http.Handler, username, password string) (*http.Cookie, *httptest.ResponseRecorder) {
	t.Helper()
	body, err := json.Marshal(map[string]string{"username": username, "password": password})
	if err != nil {
		t.Fatal(err)
	}
	response := apiRequest(handler, nil, http.MethodPost, "/api/login", string(body))
	if response.Code != http.StatusOK {
		return nil, response
	}
	cookies := response.Result().Cookies()
	if len(cookies) == 0 {
		t.Fatal("login response did not set a cookie")
	}
	return cookies[0], response
}

func adminCookie(t *testing.T, handler http.Handler) *http.Cookie {
	t.Helper()
	cookie, response := loginAs(t, handler, "admin", "test-password")
	if response.Code != http.StatusOK {
		t.Fatalf("admin login: %d %s", response.Code, response.Body.String())
	}
	return cookie
}

func TestLegacyAdminMigrationAndLoginCompatibility(t *testing.T) {
	dir := t.TempDir()
	legacy, err := store.New(dir)
	if err != nil {
		t.Fatal(err)
	}
	legacyHash, err := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatal(err)
	}
	if err := legacy.SavePasswordHash(legacyHash); err != nil {
		t.Fatal(err)
	}
	app, _, err := New(dir, "ignored")
	if err != nil {
		t.Fatal(err)
	}
	handler := app.Handler()
	login := apiRequest(handler, nil, http.MethodPost, "/api/login", `{"password":"password"}`)
	if login.Code != http.StatusOK {
		t.Fatalf("password-only legacy login: %d %s", login.Code, login.Body.String())
	}
	cookie := login.Result().Cookies()[0]
	me := apiRequest(handler, cookie, http.MethodGet, "/api/me", "")
	if me.Code != http.StatusOK || !strings.Contains(me.Body.String(), `"username":"admin"`) || !strings.Contains(me.Body.String(), `"role":"admin"`) {
		t.Fatalf("migrated /api/me: %d %s", me.Code, me.Body.String())
	}
	if _, err := os.Stat(filepath.Join(dir, "users.json")); err != nil {
		t.Fatalf("users.json missing: %v", err)
	}
}

func TestFreshLoginAndCredentialErrors(t *testing.T) {
	app, _, err := New(t.TempDir(), "test-password")
	if err != nil {
		t.Fatal(err)
	}
	handler := app.Handler()
	cookie, response := loginAs(t, handler, "admin", "test-password")
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"role":"admin"`) || cookie == nil {
		t.Fatalf("admin login: %d %s", response.Code, response.Body.String())
	}
	for _, body := range []string{`{"username":"missing","password":"test-password"}`, `{"username":"admin","password":"wrong-password"}`} {
		result := apiRequest(handler, nil, http.MethodPost, "/api/login", body)
		if result.Code != http.StatusUnauthorized || !strings.Contains(result.Body.String(), "invalid username or password") {
			t.Fatalf("invalid credentials response: %d %s", result.Code, result.Body.String())
		}
	}
}

func TestAdminUserCRUD(t *testing.T) {
	app, _, err := New(t.TempDir(), "test-password")
	if err != nil {
		t.Fatal(err)
	}
	handler := app.Handler()
	admin := adminCookie(t, handler)
	createdOperator := apiRequest(handler, admin, http.MethodPost, "/api/users", `{"username":"operator1","password":"operator-password","role":"operator"}`)
	if createdOperator.Code != http.StatusCreated || strings.Contains(createdOperator.Body.String(), "hash") {
		t.Fatalf("create operator: %d %s", createdOperator.Code, createdOperator.Body.String())
	}
	createdViewer := apiRequest(handler, admin, http.MethodPost, "/api/users", `{"username":"viewer1","password":"viewer-password","role":"viewer"}`)
	if createdViewer.Code != http.StatusCreated {
		t.Fatalf("create viewer: %d %s", createdViewer.Code, createdViewer.Body.String())
	}
	if duplicate := apiRequest(handler, admin, http.MethodPost, "/api/users", `{"username":"operator1","password":"another-password","role":"viewer"}`); duplicate.Code != http.StatusConflict {
		t.Fatalf("duplicate user status = %d: %s", duplicate.Code, duplicate.Body.String())
	}
	if invalid := apiRequest(handler, admin, http.MethodPost, "/api/users", `{"username":"bad","password":"password-123","role":"root"}`); invalid.Code != http.StatusBadRequest {
		t.Fatalf("invalid role status = %d", invalid.Code)
	}
	listed := apiRequest(handler, admin, http.MethodGet, "/api/users", "")
	if listed.Code != http.StatusOK || strings.Contains(listed.Body.String(), "hash") || strings.Index(listed.Body.String(), "operator1") > strings.Index(listed.Body.String(), "viewer1") {
		t.Fatalf("user listing: %d %s", listed.Code, listed.Body.String())
	}
	operator, response := loginAs(t, handler, "operator1", "operator-password")
	if response.Code != http.StatusOK {
		t.Fatalf("operator initial login: %d %s", response.Code, response.Body.String())
	}
	if updated := apiRequest(handler, admin, http.MethodPut, "/api/users/operator1", `{"role":"viewer"}`); updated.Code != http.StatusOK || !strings.Contains(updated.Body.String(), `"role":"viewer"`) {
		t.Fatalf("role update: %d %s", updated.Code, updated.Body.String())
	}
	if reset := apiRequest(handler, admin, http.MethodPut, "/api/users/operator1", `{"password":"replacement-password"}`); reset.Code != http.StatusOK {
		t.Fatalf("password reset: %d %s", reset.Code, reset.Body.String())
	}
	if old := apiRequest(handler, nil, http.MethodPost, "/api/login", `{"username":"operator1","password":"operator-password"}`); old.Code != http.StatusUnauthorized {
		t.Fatalf("old password login status = %d", old.Code)
	}
	if current := apiRequest(handler, operator, http.MethodGet, "/api/me", ""); current.Code != http.StatusUnauthorized {
		t.Fatalf("reset did not invalidate non-caller user session: %d", current.Code)
	}
	if fresh := apiRequest(handler, nil, http.MethodPost, "/api/login", `{"username":"operator1","password":"replacement-password"}`); fresh.Code != http.StatusOK {
		t.Fatalf("new password login: %d %s", fresh.Code, fresh.Body.String())
	}
	viewer, response := loginAs(t, handler, "viewer1", "viewer-password")
	if response.Code != http.StatusOK {
		t.Fatalf("viewer login: %d %s", response.Code, response.Body.String())
	}
	if deleted := apiRequest(handler, admin, http.MethodDelete, "/api/users/viewer1", ""); deleted.Code != http.StatusOK {
		t.Fatalf("delete user: %d %s", deleted.Code, deleted.Body.String())
	}
	if me := apiRequest(handler, viewer, http.MethodGet, "/api/me", ""); me.Code != http.StatusUnauthorized {
		t.Fatalf("deleted user session status = %d", me.Code)
	}
	if deletedSelf := apiRequest(handler, admin, http.MethodDelete, "/api/users/admin", ""); deletedSelf.Code != http.StatusConflict {
		t.Fatalf("delete self status = %d", deletedSelf.Code)
	}
	if demotedLast := apiRequest(handler, admin, http.MethodPut, "/api/users/admin", `{"role":"viewer"}`); demotedLast.Code != http.StatusConflict {
		t.Fatalf("demote last admin status = %d", demotedLast.Code)
	}
}

func TestRoleEnforcement(t *testing.T) {
	app, _, err := New(t.TempDir(), "test-password")
	if err != nil {
		t.Fatal(err)
	}
	handler := app.Handler()
	admin := adminCookie(t, handler)
	if result := apiRequest(handler, admin, http.MethodPost, "/api/users", `{"username":"viewer","password":"viewer-pass","role":"viewer"}`); result.Code != http.StatusCreated {
		t.Fatal(result.Body.String())
	}
	if result := apiRequest(handler, admin, http.MethodPost, "/api/users", `{"username":"operator","password":"operator-pass","role":"operator"}`); result.Code != http.StatusCreated {
		t.Fatal(result.Body.String())
	}
	viewer, _ := loginAs(t, handler, "viewer", "viewer-pass")
	for _, route := range []struct{ method, path, body string }{
		{http.MethodGet, "/api/instances", ""},
	} {
		if result := apiRequest(handler, viewer, route.method, route.path, route.body); result.Code != http.StatusOK {
			t.Fatalf("viewer %s %s: %d %s", route.method, route.path, result.Code, result.Body.String())
		}
	}
	for _, route := range []struct{ method, path, body string }{
		{http.MethodPost, "/api/instances/missing/start", ""},
		{http.MethodPost, "/api/instances/missing/rcon", `{"command":"status"}`},
		{http.MethodPut, "/api/instances/missing/files/content", `{"path":"server.cfg","content":"x"}`},
		{http.MethodGet, "/api/users", ""},
		{http.MethodGet, "/api/settings", ""},
	} {
		if result := apiRequest(handler, viewer, route.method, route.path, route.body); result.Code != http.StatusForbidden {
			t.Fatalf("viewer %s %s: %d %s", route.method, route.path, result.Code, result.Body.String())
		}
	}
	operator, response := loginAs(t, handler, "operator", "operator-pass")
	if response.Code != http.StatusOK {
		t.Fatal(response.Body.String())
	}
	if result := apiRequest(handler, operator, http.MethodPost, "/api/instances/missing/start", ""); result.Code != http.StatusNotFound {
		t.Fatalf("operator start missing instance: %d %s", result.Code, result.Body.String())
	}
	for _, route := range []struct{ method, path string }{
		{http.MethodPost, "/api/instances"},
		{http.MethodGet, "/api/users"},
	} {
		if result := apiRequest(handler, operator, route.method, route.path, `{}`); result.Code != http.StatusForbidden {
			t.Fatalf("operator %s %s: %d %s", route.method, route.path, result.Code, result.Body.String())
		}
	}
	if result := apiRequest(handler, nil, http.MethodGet, "/api/instances", ""); result.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated status = %d", result.Code)
	}
}

func TestRoleChangesApplyToExistingSessions(t *testing.T) {
	app, _, err := New(t.TempDir(), "test-password")
	if err != nil {
		t.Fatal(err)
	}
	handler := app.Handler()
	admin := adminCookie(t, handler)
	if result := apiRequest(handler, admin, http.MethodPost, "/api/users", `{"username":"changing","password":"changing-pass","role":"viewer"}`); result.Code != http.StatusCreated {
		t.Fatal(result.Body.String())
	}
	changing, _ := loginAs(t, handler, "changing", "changing-pass")
	if denied := apiRequest(handler, changing, http.MethodPost, "/api/instances/missing/start", ""); denied.Code != http.StatusForbidden {
		t.Fatalf("viewer action status = %d", denied.Code)
	}
	if promote := apiRequest(handler, admin, http.MethodPut, "/api/users/changing", `{"role":"operator"}`); promote.Code != http.StatusOK {
		t.Fatalf("promote: %d %s", promote.Code, promote.Body.String())
	}
	if allowed := apiRequest(handler, changing, http.MethodPost, "/api/instances/missing/start", ""); allowed.Code != http.StatusNotFound {
		t.Fatalf("promoted existing session status = %d %s", allowed.Code, allowed.Body.String())
	}
	if demote := apiRequest(handler, admin, http.MethodPut, "/api/users/changing", `{"role":"viewer"}`); demote.Code != http.StatusOK {
		t.Fatalf("demote: %d %s", demote.Code, demote.Body.String())
	}
	if denied := apiRequest(handler, changing, http.MethodPost, "/api/instances/missing/start", ""); denied.Code != http.StatusForbidden {
		t.Fatalf("demoted existing session status = %d", denied.Code)
	}
}

func TestOperatorOwnPasswordChangeSessionScope(t *testing.T) {
	app, _, err := New(t.TempDir(), "test-password")
	if err != nil {
		t.Fatal(err)
	}
	handler := app.Handler()
	admin := adminCookie(t, handler)
	if result := apiRequest(handler, admin, http.MethodPost, "/api/users", `{"username":"operator","password":"operator-pass","role":"operator"}`); result.Code != http.StatusCreated {
		t.Fatal(result.Body.String())
	}
	operator, _ := loginAs(t, handler, "operator", "operator-pass")
	operatorOther, _ := loginAs(t, handler, "operator", "operator-pass")
	changed := apiRequest(handler, operator, http.MethodPost, "/api/settings/password", `{"current":"operator-pass","new":"operator-new-pass"}`)
	if changed.Code != http.StatusOK {
		t.Fatalf("operator password change: %d %s", changed.Code, changed.Body.String())
	}
	if me := apiRequest(handler, operatorOther, http.MethodGet, "/api/me", ""); me.Code != http.StatusUnauthorized {
		t.Fatalf("other operator session status = %d", me.Code)
	}
	if me := apiRequest(handler, operator, http.MethodGet, "/api/me", ""); me.Code != http.StatusOK {
		t.Fatalf("current operator session status = %d", me.Code)
	}
	if me := apiRequest(handler, admin, http.MethodGet, "/api/me", ""); me.Code != http.StatusOK {
		t.Fatalf("admin session was invalidated: %d", me.Code)
	}
	if old := apiRequest(handler, nil, http.MethodPost, "/api/login", `{"username":"operator","password":"operator-pass"}`); old.Code != http.StatusUnauthorized {
		t.Fatalf("old operator password status = %d", old.Code)
	}
	if fresh := apiRequest(handler, nil, http.MethodPost, "/api/login", `{"username":"operator","password":"operator-new-pass"}`); fresh.Code != http.StatusOK {
		t.Fatalf("new operator password status = %d %s", fresh.Code, fresh.Body.String())
	}
	if freshAdmin := apiRequest(handler, nil, http.MethodPost, "/api/login", `{"username":"admin","password":"test-password"}`); freshAdmin.Code != http.StatusOK {
		t.Fatalf("admin password changed unexpectedly: %d", freshAdmin.Code)
	}
}
