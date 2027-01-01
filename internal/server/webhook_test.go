package server

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestBuildWebhookPayloadTypes(t *testing.T) {
	at := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		typ   string
		check func(map[string]any) bool
	}{
		{"generic", func(m map[string]any) bool {
			return m["event"] == "crash" && m["instanceId"] == "abc" && m["message"] == "boom" && m["time"] == "2027-01-01T12:00:00Z"
		}},
		{"qq", func(m map[string]any) bool {
			return m["event"] == "crash" && m["text"] == "boom"
		}},
		{"discord", func(m map[string]any) bool {
			content, _ := m["content"].(string)
			return strings.Contains(content, "boom") && len(m) == 1
		}},
		{"wechat", func(m map[string]any) bool {
			text, _ := m["text"].(map[string]any)
			return m["msgtype"] == "text" && strings.Contains(text["content"].(string), "boom")
		}},
	}
	for _, tc := range cases {
		payload := buildWebhookPayload(webhookSettings{Type: tc.typ}, "crash", "abc", "boom", at)
		var decoded map[string]any
		if err := json.Unmarshal(payload, &decoded); err != nil {
			t.Fatalf("%s: invalid JSON %s", tc.typ, payload)
		}
		if !tc.check(decoded) {
			t.Fatalf("%s payload = %s", tc.typ, payload)
		}
	}
}

func TestValidateWebhookSettings(t *testing.T) {
	valid := normalizeWebhookSettings(webhookSettings{
		Enabled: true, URL: "https://example.com/hook?token=x", Type: "discord",
		Events: []string{"crash", "crash", "start"},
	})
	if err := validateWebhookSettings(valid); err != nil {
		t.Fatalf("valid settings rejected: %v", err)
	}
	if len(valid.Events) != 2 || valid.Events[0] != "start" || valid.Events[1] != "crash" {
		t.Fatalf("events not normalized: %v", valid.Events)
	}
	invalid := []webhookSettings{
		{Enabled: true, Type: "generic", Events: []string{"crash"}},                                                 // missing URL
		{Enabled: true, URL: "ftp://example.com/hook", Type: "generic", Events: []string{"crash"}},                  // scheme
		{Enabled: true, URL: "http://169.254.169.254/latest/meta-data", Type: "generic", Events: []string{"crash"}}, // metadata
		{Enabled: true, URL: "https://user:pass@example.com/hook", Type: "generic", Events: []string{"crash"}},      // credentials
		{Enabled: false, URL: "https://example.com/hook", Type: "telegram", Events: []string{"crash"}},              // type
		{Enabled: false, URL: "https://example.com/hook", Type: "generic", Events: []string{"explode"}},             // event
		{Enabled: true, URL: "https://example.com/hook", Type: "generic", Events: nil},                              // no events
	}
	for i, settings := range invalid {
		if err := validateWebhookSettings(normalizeWebhookSettings(settings)); err == nil {
			t.Fatalf("invalid case %d accepted: %+v", i, settings)
		}
	}
	// LAN/localhost bot bridges stay allowed.
	local := normalizeWebhookSettings(webhookSettings{
		Enabled: true, URL: "http://127.0.0.1:5700/send", Type: "qq", Events: []string{"crash"},
	})
	if err := validateWebhookSettings(local); err != nil {
		t.Fatalf("localhost qq bridge rejected: %v", err)
	}
}

func TestWebhookSettingsHandlersAndTestDelivery(t *testing.T) {
	received := make(chan []byte, 4)
	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		received <- body
		w.WriteHeader(http.StatusNoContent)
	}))
	defer receiver.Close()

	dataDir := t.TempDir()
	app, _, err := New(dataDir, "test-password")
	if err != nil {
		t.Fatal(err)
	}

	// Default GET.
	rec := httptest.NewRecorder()
	app.getWebhookSettings(rec, httptest.NewRequest(http.MethodGet, "/api/settings/webhook", nil))
	var settings webhookSettings
	if err := json.Unmarshal(rec.Body.Bytes(), &settings); err != nil {
		t.Fatal(err)
	}
	if settings.Enabled || settings.Type != "generic" || len(settings.Events) != 4 {
		t.Fatalf("defaults = %+v", settings)
	}

	// PUT valid settings; file persisted with 0600.
	putBody := `{"enabled":true,"url":"` + receiver.URL + `","type":"generic","events":["crash","restart"]}`
	rec = httptest.NewRecorder()
	app.putWebhookSettings(rec, httptest.NewRequest(http.MethodPut, "/api/settings/webhook", strings.NewReader(putBody)))
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT status = %d body %s", rec.Code, rec.Body)
	}
	info, err := os.Stat(filepath.Join(dataDir, webhookSettingsFile))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatalf("webhook.json mode = %o, want 600", info.Mode().Perm())
	}

	// PUT invalid is rejected and does not clobber.
	rec = httptest.NewRecorder()
	app.putWebhookSettings(rec, httptest.NewRequest(http.MethodPut, "/api/settings/webhook",
		strings.NewReader(`{"enabled":true,"url":"gopher://x","type":"generic","events":["crash"]}`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid PUT status = %d", rec.Code)
	}

	// Test delivery hits the receiver.
	rec = httptest.NewRecorder()
	app.testWebhook(rec, httptest.NewRequest(http.MethodPost, "/api/settings/webhook/test", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("test status = %d body %s", rec.Code, rec.Body)
	}
	select {
	case body := <-received:
		if !strings.Contains(string(body), `"event":"test"`) {
			t.Fatalf("test payload = %s", body)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("test webhook not delivered")
	}

	// notifyEvent delivers subscribed events asynchronously, drops others.
	app.notifyEvent("crash", "inst1", "it crashed")
	select {
	case body := <-received:
		if !strings.Contains(string(body), `"event":"crash"`) {
			t.Fatalf("crash payload = %s", body)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("crash webhook not delivered")
	}
	app.notifyEvent("start", "inst1", "not subscribed")
	select {
	case body := <-received:
		t.Fatalf("unsubscribed event delivered: %s", body)
	case <-time.After(200 * time.Millisecond):
	}
}

func TestTestWebhookWithoutURL(t *testing.T) {
	app, _, err := New(t.TempDir(), "test-password")
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	app.testWebhook(rec, httptest.NewRequest(http.MethodPost, "/api/settings/webhook/test", nil))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d body %s", rec.Code, rec.Body)
	}
}
