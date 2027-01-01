package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestCompareVersions(t *testing.T) {
	cases := []struct {
		a, b string
		want int
		ok   bool
	}{
		{"0.1.1", "0.1.0", 1, true},
		{"0.1.0", "0.1.1", -1, true},
		{"v0.1.1", "0.1.1", 0, true},
		{"1.2", "1.2.0", 0, true},
		{"1.10.0", "1.9.9", 1, true},
		{"2.0.0", "1.99.99", 1, true},
		{"1.0.0-beta1", "1.0.0", -1, true},
		{"1.0.0", "1.0.0-beta1", 1, true},
		{"1.0.0-beta1", "1.0.0-beta2", -1, true},
		{"1.0.0+build5", "1.0.0", 0, true},
		{"dev", "0.1.1", 0, false},
		{"0.1.1", "dev", 0, false},
		{"", "0.1.1", 0, false},
		{"abc", "0.1.1", 0, false},
	}
	for _, tc := range cases {
		got, ok := compareVersions(tc.a, tc.b)
		if ok != tc.ok || (ok && got != tc.want) {
			t.Errorf("compareVersions(%q, %q) = (%d, %v), want (%d, %v)", tc.a, tc.b, got, ok, tc.want, tc.ok)
		}
	}
}

// mockGitHub serves a releases/latest payload and counts hits.
func mockGitHub(t *testing.T, status int, body string) *atomic.Int32 {
	t.Helper()
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.Header.Get("User-Agent") == "" {
			t.Error("update check sent no User-Agent")
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	oldURL, oldVersion := githubLatestReleaseURL, version
	githubLatestReleaseURL = srv.URL
	resetUpdateCache()
	t.Cleanup(func() {
		srv.Close()
		githubLatestReleaseURL, version = oldURL, oldVersion
		resetUpdateCache()
	})
	return &hits
}

func resetUpdateCache() {
	updateCache.mu.Lock()
	defer updateCache.mu.Unlock()
	updateCache.result = nil
	updateCache.checkedAt = time.Time{}
}

func getUpdateCheck(t *testing.T, handler http.Handler, cookie *http.Cookie) updateCheckResult {
	t.Helper()
	resp := apiRequest(handler, cookie, http.MethodGet, "/api/update/check", "")
	if resp.Code != http.StatusOK {
		t.Fatalf("update check status = %d: %s", resp.Code, resp.Body.String())
	}
	var result updateCheckResult
	if err := json.Unmarshal(resp.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	return result
}

func TestUpdateCheckAvailableAndCached(t *testing.T) {
	hits := mockGitHub(t, http.StatusOK, `{"tag_name":"v0.2.0","html_url":"https://example.test/releases/v0.2.0"}`)
	version = "0.1.1"
	app, _, err := New(t.TempDir(), "test-password")
	if err != nil {
		t.Fatal(err)
	}
	handler := app.Handler()
	cookie := loginCookie(t, handler, "test-password")

	result := getUpdateCheck(t, handler, cookie)
	if result.Current != "0.1.1" || result.Latest != "0.2.0" || !result.UpdateAvailable ||
		result.ReleaseURL != "https://example.test/releases/v0.2.0" || result.CheckedAt == "" || result.Error != "" {
		t.Fatalf("unexpected update check result: %+v", result)
	}
	// Second call must come from cache, not GitHub.
	again := getUpdateCheck(t, handler, cookie)
	if again != result {
		t.Fatalf("cached result differs: %+v vs %+v", again, result)
	}
	if hits.Load() != 1 {
		t.Fatalf("mock GitHub hit %d times, want 1 (cache)", hits.Load())
	}
}

func TestUpdateCheckUpToDate(t *testing.T) {
	mockGitHub(t, http.StatusOK, `{"tag_name":"v0.1.1","html_url":"https://example.test/r"}`)
	version = "0.1.1"
	app, _, err := New(t.TempDir(), "test-password")
	if err != nil {
		t.Fatal(err)
	}
	handler := app.Handler()
	result := getUpdateCheck(t, handler, loginCookie(t, handler, "test-password"))
	if result.UpdateAvailable || result.Error != "" || result.Latest != "0.1.1" {
		t.Fatalf("unexpected up-to-date result: %+v", result)
	}
}

func TestUpdateCheckFailureDegrades(t *testing.T) {
	hits := mockGitHub(t, http.StatusInternalServerError, `{"message":"boom"}`)
	version = "0.1.1"
	app, _, err := New(t.TempDir(), "test-password")
	if err != nil {
		t.Fatal(err)
	}
	handler := app.Handler()
	cookie := loginCookie(t, handler, "test-password")
	result := getUpdateCheck(t, handler, cookie)
	if result.UpdateAvailable || result.Error == "" || result.Current != "0.1.1" || result.CheckedAt == "" {
		t.Fatalf("failure should degrade to error field, got %+v", result)
	}
	// Failures are cached too (short TTL) to avoid hammering GitHub.
	_ = getUpdateCheck(t, handler, cookie)
	if hits.Load() != 1 {
		t.Fatalf("mock GitHub hit %d times on failure, want 1 (failure cache)", hits.Load())
	}
}

func TestUpdateCheckUnreachableDegrades(t *testing.T) {
	mockGitHub(t, http.StatusOK, `{}`)
	githubLatestReleaseURL = "http://127.0.0.1:1/releases/latest"
	version = "0.1.1"
	result := checkForUpdate()
	if result.UpdateAvailable || !strings.Contains(result.Error, "GitHub") {
		t.Fatalf("unreachable GitHub should degrade, got %+v", result)
	}
}

func TestUpdateCheckDevVersion(t *testing.T) {
	mockGitHub(t, http.StatusOK, `{"tag_name":"v9.9.9","html_url":"https://example.test/r"}`)
	version = "dev"
	result := checkForUpdate()
	if result.UpdateAvailable {
		t.Fatalf("dev build must not claim an update: %+v", result)
	}
	if result.Latest != "9.9.9" || result.Error == "" {
		t.Fatalf("dev build should report latest plus explanation: %+v", result)
	}
}

func TestUpdateCheckForceRateLimited(t *testing.T) {
	hits := mockGitHub(t, http.StatusOK, `{"tag_name":"v0.2.0","html_url":"https://example.test/r"}`)
	version = "0.1.1"
	_ = checkForUpdate()
	// Immediate force is rate-limited: still served from cache.
	_ = checkForUpdateForce(true)
	if hits.Load() != 1 {
		t.Fatalf("force within min interval hit GitHub %d times, want 1", hits.Load())
	}
	// After the min interval, force bypasses the hour-long TTL.
	updateCache.mu.Lock()
	updateCache.checkedAt = updateCache.checkedAt.Add(-updateForceMinInterval - 1)
	updateCache.mu.Unlock()
	_ = checkForUpdateForce(true)
	if hits.Load() != 2 {
		t.Fatalf("force after min interval hit GitHub %d times, want 2", hits.Load())
	}
	// Plain calls still use the refreshed cache.
	_ = checkForUpdate()
	if hits.Load() != 2 {
		t.Fatalf("plain check hit GitHub %d times, want 2 (cached)", hits.Load())
	}
}

func TestUpdateCheckFailureHasCodeAndHint(t *testing.T) {
	mockGitHub(t, http.StatusInternalServerError, `{"message":"boom"}`)
	version = "0.1.1"
	result := checkForUpdate()
	if result.Code != "update_check_failed" || result.Hint == "" {
		t.Fatalf("failure result missing code/hint: %+v", result)
	}
}
