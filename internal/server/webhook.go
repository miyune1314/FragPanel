package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Webhook notifications for instance lifecycle events.
//
// Settings persist as JSON in the data directory (webhook.json, mode 0600
// because the URL usually embeds a secret token). The URL is echoed back to
// admins by the settings endpoint so the form can be edited; it is never
// included in error responses or logs.
//
// SSRF posture: only http/https URLs are accepted, cloud metadata endpoints
// are refused, and redirects are re-validated. Private/LAN targets stay
// allowed on purpose: the common qq/generic setup is a bot bridge on
// localhost or the LAN, and only an admin can configure the URL.

const (
	webhookSettingsFile = "webhook.json"
	webhookTimeout      = 5 * time.Second
	webhookMaxRedirects = 3
)

var webhookEventNames = []string{"start", "stop", "crash", "restart"}

var webhookTypeNames = []string{"generic", "discord", "qq", "wechat"}

type webhookSettings struct {
	Enabled bool     `json:"enabled"`
	URL     string   `json:"url"`
	Type    string   `json:"type"`
	Events  []string `json:"events"`
}

func defaultWebhookSettings() webhookSettings {
	return webhookSettings{
		Enabled: false,
		Type:    "generic",
		Events:  append([]string{}, webhookEventNames...),
	}
}

// webhookMu serializes load-modify-save cycles of webhook.json (and, via
// writeDataJSONAtomic callers in restart.go, their own files use their own
// mutexes).
var webhookMu sync.Mutex

// writeDataJSONAtomic writes value as indented JSON to dir/name via a temp
// file + rename, mode 0600, mirroring store.writeAtomic.
func writeDataJSONAtomic(dir, name string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".fragpanel-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if err := tmp.Chmod(0600); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, filepath.Join(dir, name))
}

// readDataJSON loads dir/name into dest; a missing file leaves dest
// untouched and returns nil.
func readDataJSON(dir, name string, dest any) error {
	data, err := os.ReadFile(filepath.Join(dir, name))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, dest); err != nil {
		return fmt.Errorf("decode %s: %w", name, err)
	}
	return nil
}

func (s *Server) loadWebhookSettings() (webhookSettings, error) {
	settings := defaultWebhookSettings()
	if err := readDataJSON(s.dataDir, webhookSettingsFile, &settings); err != nil {
		return webhookSettings{}, err
	}
	return normalizeWebhookSettings(settings), nil
}

func (s *Server) saveWebhookSettings(settings webhookSettings) error {
	return writeDataJSONAtomic(s.dataDir, webhookSettingsFile, settings)
}

// normalizeWebhookSettings fills defaults and de-duplicates events in
// canonical order. It does not validate; see validateWebhookSettings.
func normalizeWebhookSettings(settings webhookSettings) webhookSettings {
	settings.URL = strings.TrimSpace(settings.URL)
	settings.Type = strings.ToLower(strings.TrimSpace(settings.Type))
	if settings.Type == "" {
		settings.Type = "generic"
	}
	seen := make(map[string]bool, len(settings.Events))
	for _, event := range settings.Events {
		seen[strings.ToLower(strings.TrimSpace(event))] = true
	}
	events := []string{}
	for _, name := range webhookEventNames {
		if seen[name] {
			events = append(events, name)
		}
	}
	// Keep unknown events so validation can reject them explicitly.
	for _, event := range settings.Events {
		event = strings.ToLower(strings.TrimSpace(event))
		known := false
		for _, name := range webhookEventNames {
			if event == name {
				known = true
			}
		}
		if !known && event != "" {
			events = append(events, event)
		}
	}
	settings.Events = events
	return settings
}

// isBlockedWebhookHost refuses cloud instance-metadata endpoints, the one
// SSRF target with no legitimate webhook use.
func isBlockedWebhookHost(host string) bool {
	host = strings.ToLower(strings.TrimSpace(host))
	if host == "metadata.google.internal" || host == "metadata" {
		return true
	}
	if ip := net.ParseIP(host); ip != nil {
		return ip.Equal(net.ParseIP("169.254.169.254")) ||
			ip.Equal(net.ParseIP("fd00:ec2::254")) ||
			ip.Equal(net.ParseIP("100.100.100.200"))
	}
	return false
}

// validateWebhookURL checks scheme/host rules for a webhook target.
func validateWebhookURL(raw string) error {
	parsed, err := url.Parse(raw)
	if err != nil {
		return errors.New("url is not a valid URL")
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return errors.New("url must use http or https")
	}
	if parsed.Host == "" {
		return errors.New("url must include a host")
	}
	if parsed.User != nil {
		return errors.New("url must not embed credentials")
	}
	if isBlockedWebhookHost(parsed.Hostname()) {
		return errors.New("url host is not allowed")
	}
	return nil
}

func validateWebhookSettings(settings webhookSettings) error {
	knownType := false
	for _, name := range webhookTypeNames {
		if settings.Type == name {
			knownType = true
		}
	}
	if !knownType {
		return fmt.Errorf("type must be one of %s", strings.Join(webhookTypeNames, ", "))
	}
	for _, event := range settings.Events {
		known := false
		for _, name := range webhookEventNames {
			if event == name {
				known = true
			}
		}
		if !known {
			return fmt.Errorf("unknown event %q (allowed: %s)", event, strings.Join(webhookEventNames, ", "))
		}
	}
	if settings.URL != "" {
		if err := validateWebhookURL(settings.URL); err != nil {
			return err
		}
	}
	if settings.Enabled {
		if settings.URL == "" {
			return errors.New("url is required when webhook is enabled")
		}
		if len(settings.Events) == 0 {
			return errors.New("at least one event is required when webhook is enabled")
		}
	}
	return nil
}

func (settings webhookSettings) subscribes(event string) bool {
	for _, name := range settings.Events {
		if name == event {
			return true
		}
	}
	return false
}

// buildWebhookPayload assembles the JSON body for the configured receiver
// type. Pure; tested directly.
func buildWebhookPayload(settings webhookSettings, event, instanceID, message string, at time.Time) []byte {
	text := message
	if text == "" {
		text = fmt.Sprintf("instance %s: %s", instanceID, event)
	}
	var payload any
	switch settings.Type {
	case "discord":
		content := "[FragPanel] " + text
		if runes := []rune(content); len(runes) > 1900 {
			content = string(runes[:1900])
		}
		payload = map[string]any{"content": content}
	case "wechat":
		payload = map[string]any{
			"msgtype": "text",
			"text":    map[string]any{"content": "[FragPanel] " + text},
		}
	default: // generic and qq bot bridges take a plain JSON object
		payload = map[string]any{
			"event":      event,
			"instanceId": instanceID,
			"message":    text,
			"text":       text,
			"time":       at.Format(time.RFC3339),
		}
	}
	data, _ := json.Marshal(payload)
	return data
}

// webhookHTTPClient is a variable so tests can substitute a client; the
// redirect policy re-validates every hop against the SSRF rules.
var webhookHTTPClient = &http.Client{
	Timeout: webhookTimeout,
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= webhookMaxRedirects {
			return errors.New("too many redirects")
		}
		return validateWebhookURL(req.URL.String())
	},
}

// sendWebhook delivers one payload synchronously. Errors never contain the
// target URL (it may embed a secret token).
func sendWebhook(ctx context.Context, settings webhookSettings, payload []byte) error {
	if err := validateWebhookURL(settings.URL); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, webhookTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, settings.URL, bytes.NewReader(payload))
	if err != nil {
		return errors.New("could not build webhook request")
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "FragPanel-Webhook")
	resp, err := webhookHTTPClient.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || os.IsTimeout(err) {
			return errors.New("webhook request timed out")
		}
		return errors.New("webhook request failed")
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("webhook receiver returned HTTP %d", resp.StatusCode)
	}
	return nil
}

// notifyEvent asynchronously delivers a lifecycle event if the webhook is
// enabled and subscribed. Safe to call from any handler/goroutine; it never
// blocks the caller and drops failures silently.
func (s *Server) notifyEvent(event, instanceID, message string) {
	webhookMu.Lock()
	settings, err := s.loadWebhookSettings()
	webhookMu.Unlock()
	if err != nil || !settings.Enabled || !settings.subscribes(event) {
		return
	}
	if item, err := s.manager.Get(instanceID); err == nil && item.Name != "" && message != "" {
		message = fmt.Sprintf("%s (%s)", message, item.Name)
	}
	payload := buildWebhookPayload(settings, event, instanceID, message, time.Now())
	go func() {
		_ = sendWebhook(context.Background(), settings, payload)
	}()
}

// getWebhookSettings handles GET /api/settings/webhook (admin).
func (s *Server) getWebhookSettings(w http.ResponseWriter, r *http.Request) {
	webhookMu.Lock()
	settings, err := s.loadWebhookSettings()
	webhookMu.Unlock()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load webhook settings")
		return
	}
	writeJSON(w, http.StatusOK, settings)
}

// putWebhookSettings handles PUT /api/settings/webhook (admin).
func (s *Server) putWebhookSettings(w http.ResponseWriter, r *http.Request) {
	var input webhookSettings
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	input = normalizeWebhookSettings(input)
	if err := validateWebhookSettings(input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	webhookMu.Lock()
	err := s.saveWebhookSettings(input)
	webhookMu.Unlock()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not save webhook settings")
		return
	}
	writeJSON(w, http.StatusOK, input)
}

// testWebhook handles POST /api/settings/webhook/test (admin). It sends a
// test message to the saved URL even when notifications are disabled, so an
// admin can verify the receiver before enabling events.
func (s *Server) testWebhook(w http.ResponseWriter, r *http.Request) {
	webhookMu.Lock()
	settings, err := s.loadWebhookSettings()
	webhookMu.Unlock()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load webhook settings")
		return
	}
	if settings.URL == "" {
		writeError(w, http.StatusBadRequest, "webhook url is not configured")
		return
	}
	payload := buildWebhookPayload(settings, "test", "", "FragPanel webhook test message", time.Now())
	if err := sendWebhook(r.Context(), settings, payload); err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
