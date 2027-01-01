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

func newNodeTestServer(t *testing.T) (*Server, string) {
	t.Helper()
	dir := t.TempDir()
	return &Server{dataDir: dir}, dir
}

func nodeRequest(handler http.HandlerFunc, method, nodeID, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, "/api/nodes", strings.NewReader(body))
	if nodeID != "" {
		request.SetPathValue("nodeId", nodeID)
	}
	recorder := httptest.NewRecorder()
	handler(recorder, request)
	return recorder
}

func createNodeViaAPI(t *testing.T, app *Server, body string) publicNode {
	t.Helper()
	recorder := nodeRequest(app.createNode, http.MethodPost, "", body)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("create node: status %d, body %s", recorder.Code, recorder.Body.String())
	}
	var created publicNode
	if err := json.Unmarshal(recorder.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode created node: %v", err)
	}
	return created
}

func TestValidateNodeURL(t *testing.T) {
	valid := map[string]string{
		"http://192.168.1.10:8080":    "http://192.168.1.10:8080",
		"https://panel.example.com/":  "https://panel.example.com",
		"http://localhost:3000":       "http://localhost:3000",
		"http://10.0.0.5/fragpanel/":  "http://10.0.0.5/fragpanel",
		"HTTP://EXAMPLE.COM:8443":     "http://example.com:8443",
		"http://[::1]:8080":           "http://[::1]:8080",
		"  https://node.internal  ":   "https://node.internal",
		"http://169.254.1.1:8080":     "http://169.254.1.1:8080",
		"http://metadata.example.com": "http://metadata.example.com",
		"http://2852039167":           "http://2852039167", // 169.254.169.255, not metadata
	}
	for raw, want := range valid {
		got, err := validateNodeURL(raw)
		if err != nil {
			t.Errorf("validateNodeURL(%q): unexpected error %v", raw, err)
		} else if got != want {
			t.Errorf("validateNodeURL(%q) = %q, want %q", raw, got, want)
		}
	}

	invalid := []string{
		"",
		"panel.example.com",
		"ftp://panel.example.com",
		"file:///etc/passwd",
		"http://user:pass@panel.example.com",
		"http://user@panel.example.com",
		"http://panel.example.com?token=x",
		"http://panel.example.com/#frag",
		"http://panel.example.com:0",
		"http://panel.example.com:65536",
		"http://panel.example.com:notaport",
		"http://",
		"http://exa mple.com",
		// Cloud metadata, in its many spellings.
		"http://169.254.169.254",
		"http://169.254.169.254:8080/latest/meta-data/",
		"http://169.254.170.2",
		"http://[fd00:ec2::254]",
		"http://[::ffff:169.254.169.254]",
		"http://metadata.google.internal",
		"http://metadata.google.internal.",
		"http://METADATA.GOOGLE.INTERNAL/computeMetadata/v1/",
		"http://metadata.google",
		"http://2852039166",          // 169.254.169.254 as one decimal number
		"http://0xa9fea9fe",          // ... as hex
		"http://0251.0376.0251.0376", // ... as octal parts
		"http://169.254.43518",       // ... inet_aton two-part tail
		"http://169.16689662",        // ... inet_aton one-part tail
	}
	for _, raw := range invalid {
		if got, err := validateNodeURL(raw); err == nil {
			t.Errorf("validateNodeURL(%q) = %q, want error", raw, got)
		}
	}
}

func TestValidateNodeNameAndToken(t *testing.T) {
	if _, err := validateNodeName("  "); err == nil {
		t.Error("empty name accepted")
	}
	if _, err := validateNodeName(strings.Repeat("节", maxNodeNameRunes+1)); err == nil {
		t.Error("overlong name accepted")
	}
	if name, err := validateNodeName("  华东节点  "); err != nil || name != "华东节点" {
		t.Errorf("validateNodeName trim = %q, %v", name, err)
	}
	if _, err := validateNodeToken("has space"); err == nil {
		t.Error("token with space accepted")
	}
	if _, err := validateNodeToken(strings.Repeat("x", maxNodeTokenLen+1)); err == nil {
		t.Error("overlong token accepted")
	}
	if token, err := validateNodeToken(""); err != nil || token != "" {
		t.Errorf("empty token = %q, %v", token, err)
	}
}

func TestNodeCRUDAndTokenNeverEchoed(t *testing.T) {
	app, _ := newNodeTestServer(t)
	const secret = "super-secret-node-token"

	created := createNodeViaAPI(t, app, `{"name":"华东","url":"http://192.168.1.10:8080/","token":"`+secret+`"}`)
	if created.ID == "" || created.Name != "华东" || created.URL != "http://192.168.1.10:8080" || !created.HasToken {
		t.Fatalf("unexpected created node: %+v", created)
	}
	if created.CreatedAt.IsZero() {
		t.Fatal("createdAt not set")
	}

	// List: array shape, token absent everywhere in the raw body.
	recorder := nodeRequest(app.listNodes, http.MethodGet, "", "")
	if recorder.Code != http.StatusOK {
		t.Fatalf("list status %d", recorder.Code)
	}
	if strings.Contains(recorder.Body.String(), secret) || strings.Contains(recorder.Body.String(), `"token"`) {
		t.Fatalf("list leaked token: %s", recorder.Body.String())
	}
	var listed []publicNode
	if err := json.Unmarshal(recorder.Body.Bytes(), &listed); err != nil || len(listed) != 1 || !listed[0].HasToken {
		t.Fatalf("list = %s, err %v", recorder.Body.String(), err)
	}

	// Partial update keeps untouched fields; explicit empty token clears.
	recorder = nodeRequest(app.updateNode, http.MethodPut, created.ID, `{"name":"华南"}`)
	var updated publicNode
	if recorder.Code != http.StatusOK || json.Unmarshal(recorder.Body.Bytes(), &updated) != nil {
		t.Fatalf("update name: %d %s", recorder.Code, recorder.Body.String())
	}
	if updated.Name != "华南" || updated.URL != created.URL || !updated.HasToken {
		t.Fatalf("partial update clobbered fields: %+v", updated)
	}
	recorder = nodeRequest(app.updateNode, http.MethodPut, created.ID, `{"token":""}`)
	if recorder.Code != http.StatusOK || json.Unmarshal(recorder.Body.Bytes(), &updated) != nil || updated.HasToken {
		t.Fatalf("clear token: %d %s", recorder.Code, recorder.Body.String())
	}

	// Validation and not-found paths.
	for _, tc := range []struct {
		handler http.HandlerFunc
		method  string
		id      string
		body    string
		want    int
	}{
		{app.createNode, http.MethodPost, "", `{"name":"","url":"http://a.example"}`, http.StatusBadRequest},
		{app.createNode, http.MethodPost, "", `{"name":"x","url":"http://169.254.169.254"}`, http.StatusBadRequest},
		{app.createNode, http.MethodPost, "", `{"name":"x","url":"gopher://a.example"}`, http.StatusBadRequest},
		{app.createNode, http.MethodPost, "", `not json`, http.StatusBadRequest},
		{app.updateNode, http.MethodPut, created.ID, `{}`, http.StatusBadRequest},
		{app.updateNode, http.MethodPut, created.ID, `{"url":"http://metadata.google.internal"}`, http.StatusBadRequest},
		{app.updateNode, http.MethodPut, "missing", `{"name":"x"}`, http.StatusNotFound},
		{app.deleteNode, http.MethodDelete, "missing", "", http.StatusNotFound},
		{app.nodeHealth, http.MethodGet, "missing", "", http.StatusNotFound},
		{app.nodeInstances, http.MethodGet, "missing", "", http.StatusNotFound},
	} {
		if got := nodeRequest(tc.handler, tc.method, tc.id, tc.body); got.Code != tc.want {
			t.Errorf("%s %s: status %d, want %d (body %s)", tc.method, tc.id, got.Code, tc.want, got.Body.String())
		}
	}

	recorder = nodeRequest(app.deleteNode, http.MethodDelete, created.ID, "")
	if recorder.Code != http.StatusOK {
		t.Fatalf("delete status %d", recorder.Code)
	}
	recorder = nodeRequest(app.listNodes, http.MethodGet, "", "")
	if strings.TrimSpace(recorder.Body.String()) != "[]" {
		t.Fatalf("list after delete = %s, want []", recorder.Body.String())
	}
}

func TestNodePersistenceRoundTrip(t *testing.T) {
	app, dir := newNodeTestServer(t)
	const secret = "persisted-token"
	created := createNodeViaAPI(t, app, `{"name":"node-a","url":"https://a.example.com","token":"`+secret+`"}`)

	info, err := os.Stat(filepath.Join(dir, nodesFileName))
	if err != nil {
		t.Fatalf("stat nodes file: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0600 {
		t.Fatalf("nodes file perm %o, want 600", perm)
	}
	raw, err := os.ReadFile(filepath.Join(dir, nodesFileName))
	if err != nil || !strings.Contains(string(raw), secret) {
		t.Fatalf("token not persisted: %v", err)
	}

	// A fresh Server over the same data dir sees the node, token intact
	// for proxying but still not echoed.
	reloaded := &Server{dataDir: dir}
	recorder := nodeRequest(reloaded.listNodes, http.MethodGet, "", "")
	var listed []publicNode
	if err := json.Unmarshal(recorder.Body.Bytes(), &listed); err != nil || len(listed) != 1 {
		t.Fatalf("reloaded list = %s, err %v", recorder.Body.String(), err)
	}
	if listed[0].ID != created.ID || !listed[0].HasToken || strings.Contains(recorder.Body.String(), secret) {
		t.Fatalf("reloaded node wrong or leaked: %s", recorder.Body.String())
	}
	node, found, err := reloaded.getNode(created.ID)
	if err != nil || !found || node.Token != secret {
		t.Fatalf("getNode after reload: %+v found=%v err=%v", node, found, err)
	}

	// Corrupt file surfaces as 500 instead of silently dropping nodes.
	if err := os.WriteFile(filepath.Join(dir, nodesFileName), []byte("{broken"), 0600); err != nil {
		t.Fatal(err)
	}
	if recorder := nodeRequest(reloaded.listNodes, http.MethodGet, "", ""); recorder.Code != http.StatusInternalServerError {
		t.Fatalf("corrupt file list status %d, want 500", recorder.Code)
	}
}

func TestNodeHealth(t *testing.T) {
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/healthz" {
			http.NotFound(w, r)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "version": "1.2.3"})
	}))
	defer remote.Close()

	app, _ := newNodeTestServer(t)
	created := createNodeViaAPI(t, app, `{"name":"remote","url":"`+remote.URL+`"}`)

	recorder := nodeRequest(app.nodeHealth, http.MethodGet, created.ID, "")
	var health nodeHealthResult
	if recorder.Code != http.StatusOK || json.Unmarshal(recorder.Body.Bytes(), &health) != nil {
		t.Fatalf("health: %d %s", recorder.Code, recorder.Body.String())
	}
	if !health.Healthy || health.Version != "1.2.3" || health.Error != "" || health.LatencyMs < 0 {
		t.Fatalf("unexpected health result: %+v", health)
	}

	// The check is recorded for the list view.
	recorder = nodeRequest(app.listNodes, http.MethodGet, "", "")
	var listed []publicNode
	if err := json.Unmarshal(recorder.Body.Bytes(), &listed); err != nil || len(listed) != 1 {
		t.Fatalf("list after health: %s", recorder.Body.String())
	}
	if listed[0].LastCheckAt == nil || listed[0].Healthy == nil || !*listed[0].Healthy {
		t.Fatalf("health state not recorded: %+v", listed[0])
	}

	// Changing the URL clears the recorded health state.
	recorder = nodeRequest(app.updateNode, http.MethodPut, created.ID, `{"url":"http://127.0.0.1:9"}`)
	var updated publicNode
	if json.Unmarshal(recorder.Body.Bytes(), &updated) != nil || updated.LastCheckAt != nil || updated.Healthy != nil {
		t.Fatalf("url change kept stale health: %s", recorder.Body.String())
	}

	// Unreachable node degrades to healthy=false, still HTTP 200.
	recorder = nodeRequest(app.nodeHealth, http.MethodGet, created.ID, "")
	if recorder.Code != http.StatusOK || json.Unmarshal(recorder.Body.Bytes(), &health) != nil {
		t.Fatalf("unreachable health: %d %s", recorder.Code, recorder.Body.String())
	}
	if health.Healthy || health.Error == "" {
		t.Fatalf("unreachable node reported healthy: %+v", health)
	}
}

func TestNodeHealthRejectsRedirectToMetadata(t *testing.T) {
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "http://169.254.169.254/latest/meta-data/", http.StatusFound)
	}))
	defer remote.Close()

	app, _ := newNodeTestServer(t)
	created := createNodeViaAPI(t, app, `{"name":"evil","url":"`+remote.URL+`"}`)
	recorder := nodeRequest(app.nodeHealth, http.MethodGet, created.ID, "")
	var health nodeHealthResult
	if json.Unmarshal(recorder.Body.Bytes(), &health) != nil || health.Healthy || !strings.Contains(health.Error, "blocked") {
		t.Fatalf("metadata redirect not blocked: %s", recorder.Body.String())
	}
}

func TestNodeInstancesProxy(t *testing.T) {
	const secret = "proxy-token"
	var sawAuth string
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sawAuth = r.Header.Get("Authorization")
		if r.URL.Path != "/api/instances" {
			http.NotFound(w, r)
			return
		}
		if sawAuth != "Bearer "+secret {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"instances": []map[string]any{{"id": "abc", "name": "match-1", "status": "running"}},
		})
	}))
	defer remote.Close()

	app, _ := newNodeTestServer(t)
	created := createNodeViaAPI(t, app, `{"name":"remote","url":"`+remote.URL+`","token":"`+secret+`"}`)

	recorder := nodeRequest(app.nodeInstances, http.MethodGet, created.ID, "")
	if recorder.Code != http.StatusOK {
		t.Fatalf("instances proxy status %d: %s", recorder.Code, recorder.Body.String())
	}
	if sawAuth != "Bearer "+secret {
		t.Fatalf("remote saw Authorization %q", sawAuth)
	}
	var payload struct {
		Instances []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"instances"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil ||
		len(payload.Instances) != 1 || payload.Instances[0].Name != "match-1" {
		t.Fatalf("proxied payload wrong: %s", recorder.Body.String())
	}
	if strings.Contains(recorder.Body.String(), secret) {
		t.Fatal("proxy response leaked token")
	}

	// Wrong token: remote 401 degrades to 502 {error}, not a passthrough 401.
	bad := createNodeViaAPI(t, app, `{"name":"bad","url":"`+remote.URL+`","token":"wrong"}`)
	recorder = nodeRequest(app.nodeInstances, http.MethodGet, bad.ID, "")
	if recorder.Code != http.StatusBadGateway || !strings.Contains(recorder.Body.String(), "401") {
		t.Fatalf("remote 401 handling: %d %s", recorder.Code, recorder.Body.String())
	}

	// No token stored: no Authorization header is sent.
	anon := createNodeViaAPI(t, app, `{"name":"anon","url":"`+remote.URL+`"}`)
	sawAuth = "unset"
	_ = nodeRequest(app.nodeInstances, http.MethodGet, anon.ID, "")
	if sawAuth != "" {
		t.Fatalf("anonymous node sent Authorization %q", sawAuth)
	}
}

func TestNodeInstancesUnreachableDegrades(t *testing.T) {
	app, _ := newNodeTestServer(t)
	created := createNodeViaAPI(t, app, `{"name":"down","url":"http://127.0.0.1:9"}`)
	recorder := nodeRequest(app.nodeInstances, http.MethodGet, created.ID, "")
	var body map[string]string
	if recorder.Code != http.StatusBadGateway || json.Unmarshal(recorder.Body.Bytes(), &body) != nil || body["error"] == "" {
		t.Fatalf("unreachable instances: %d %s", recorder.Code, recorder.Body.String())
	}
}
