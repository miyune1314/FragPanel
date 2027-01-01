package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func auditDoRequest(t *testing.T, handler http.Handler, cookie *http.Cookie, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	var reader *strings.Reader
	if body != "" {
		reader = strings.NewReader(body)
	} else {
		reader = strings.NewReader("")
	}
	request := httptest.NewRequest(method, path, reader)
	if cookie != nil {
		request.AddCookie(cookie)
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}

func auditEntries(t *testing.T, handler http.Handler, cookie *http.Cookie, path string) []auditEntry {
	t.Helper()
	response := auditDoRequest(t, handler, cookie, http.MethodGet, path, "")
	if response.Code != http.StatusOK {
		t.Fatalf("GET %s status = %d: %s", path, response.Code, response.Body.String())
	}
	var body struct {
		Entries []auditEntry `json:"entries"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	return body.Entries
}

func findAudit(entries []auditEntry, action string) *auditEntry {
	for i := range entries {
		if entries[i].Action == action {
			return &entries[i]
		}
	}
	return nil
}

func TestAuditRecordsActionsWithoutSecrets(t *testing.T) {
	dir := t.TempDir()
	app, _, err := New(dir, "test-password")
	if err != nil {
		t.Fatal(err)
	}
	handler := app.Handler()

	// Failed then successful login.
	loginRequest(t, handler, "admin", "wrong")
	cookie := loginUserCookie(t, handler, "admin", "test-password")

	// User management: the new user's password must not be recorded.
	created := auditDoRequest(t, handler, cookie, http.MethodPost, "/api/users",
		`{"username":"viewer1","password":"viewer-secret-1","role":"viewer"}`)
	if created.Code != http.StatusCreated {
		t.Fatalf("create user status = %d: %s", created.Code, created.Body.String())
	}

	// Settings change and password change.
	updated := auditDoRequest(t, handler, cookie, http.MethodPut, "/api/settings",
		`{"panelName":"Renamed","sessionTtlHours":168}`)
	if updated.Code != http.StatusOK {
		t.Fatalf("put settings status = %d: %s", updated.Code, updated.Body.String())
	}
	changed := auditDoRequest(t, handler, cookie, http.MethodPost, "/api/settings/password",
		`{"current":"test-password","new":"new-admin-secret"}`)
	if changed.Code != http.StatusOK {
		t.Fatalf("change password status = %d: %s", changed.Code, changed.Body.String())
	}

	// Instance create + start attempt + raw RCON command carrying a
	// secret (instance is not running, so these fail, but the attempt
	// is still audited with the secret redacted).
	instanceDir := filepath.Join(dir, "cs2")
	if err := os.MkdirAll(instanceDir, 0o755); err != nil {
		t.Fatal(err)
	}
	inst := auditDoRequest(t, handler, cookie, http.MethodPost, "/api/instances",
		`{"name":"one","dir":"`+instanceDir+`","rconPassword":"rcon-secret-9"}`)
	if inst.Code != http.StatusCreated {
		t.Fatalf("create instance status = %d: %s", inst.Code, inst.Body.String())
	}
	var instBody struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(inst.Body.Bytes(), &instBody); err != nil || instBody.ID == "" {
		t.Fatalf("instance body = %s", inst.Body.String())
	}
	auditDoRequest(t, handler, cookie, http.MethodPost, "/api/instances/"+instBody.ID+"/start", "")
	auditDoRequest(t, handler, cookie, http.MethodPost, "/api/instances/"+instBody.ID+"/rcon",
		`{"command":"rcon_password rcon-secret-9"}`)
	auditDoRequest(t, handler, cookie, http.MethodPost, "/api/instances/"+instBody.ID+"/referee",
		`{"action":"pause","params":{}}`)

	entries := auditEntries(t, handler, cookie, "/api/audit?limit=100")
	for _, action := range []string{
		"login.failure", "login.success", "user.create", "settings.update",
		"settings.password_change", "instance.create", "instance.start",
		"instance.rcon", "instance.referee",
	} {
		entry := findAudit(entries, action)
		if entry == nil {
			t.Fatalf("no audit entry for %s in %+v", action, entries)
		}
		if entry.Actor != "admin" {
			t.Fatalf("%s actor = %q", action, entry.Actor)
		}
	}
	if entry := findAudit(entries, "user.create"); !strings.Contains(entry.Detail, "viewer1") || !strings.Contains(entry.Detail, "role=viewer") {
		t.Fatalf("user.create detail = %q", entry.Detail)
	}
	if entry := findAudit(entries, "instance.rcon"); strings.Contains(entry.Detail, "rcon-secret-9") || !strings.Contains(entry.Detail, "***") {
		t.Fatalf("instance.rcon detail not redacted: %q", entry.Detail)
	}
	if entry := findAudit(entries, "instance.start"); entry.Target != instBody.ID {
		t.Fatalf("instance.start target = %q", entry.Target)
	}
	// Newest first.
	if len(entries) < 2 || entries[0].Time.Before(entries[len(entries)-1].Time) {
		t.Fatalf("entries not newest-first: %+v", entries)
	}
	// limit is honoured and validated.
	if got := auditEntries(t, handler, cookie, "/api/audit?limit=2"); len(got) != 2 {
		t.Fatalf("limit=2 returned %d entries", len(got))
	}
	if bad := auditDoRequest(t, handler, cookie, http.MethodGet, "/api/audit?limit=abc", ""); bad.Code != http.StatusBadRequest {
		t.Fatalf("limit=abc status = %d", bad.Code)
	}

	// The persisted file contains no secret of any kind.
	data, err := os.ReadFile(filepath.Join(dir, "audit.log"))
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{"test-password", "viewer-secret-1", "new-admin-secret", "rcon-secret-9", cookie.Value} {
		if strings.Contains(string(data), secret) {
			t.Fatalf("audit.log leaks %q", secret)
		}
	}
	if info, err := os.Stat(filepath.Join(dir, "audit.log")); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("audit.log mode = %v, err = %v", info.Mode(), err)
	}

	// Non-admins cannot read the audit log.
	viewerCookie := loginUserCookie(t, handler, "viewer1", "viewer-secret-1")
	if denied := auditDoRequest(t, handler, viewerCookie, http.MethodGet, "/api/audit", ""); denied.Code != http.StatusForbidden {
		t.Fatalf("viewer audit status = %d, want 403", denied.Code)
	}

	// Entries survive a restart (loaded from audit.log).
	restarted, _, err := New(dir, "ignored")
	if err != nil {
		t.Fatal(err)
	}
	restartedHandler := restarted.Handler()
	adminCookie := loginUserCookie(t, restartedHandler, "admin", "new-admin-secret")
	entries = auditEntries(t, restartedHandler, adminCookie, "/api/audit?limit=100")
	if findAudit(entries, "user.create") == nil || findAudit(entries, "instance.rcon") == nil {
		t.Fatalf("audit entries lost across restart: %+v", entries)
	}
}

func TestRedactDetail(t *testing.T) {
	cases := map[string]string{
		"rcon_password hunter2":       "rcon_password ***",
		"sv_password=matchpass":       "sv_password=***",
		"say hello token abc123":      "say hello token ***",
		"status":                      "status",
		"changelevel de_dust2":        "changelevel de_dust2",
		"password: \"quoted secret\"": "password: ***",
		"line1\nline2\ttab":           "line1 line2 tab",
	}
	for input, want := range cases {
		if got := redactDetail(input); got != want {
			t.Errorf("redactDetail(%q) = %q, want %q", input, got, want)
		}
	}
}
