package server

import (
	"encoding/json"
	"net/http"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/zakonet/FragPanel/internal/instance"
)

func TestChecklistReportContentAndRedaction(t *testing.T) {
	app, _, err := New(t.TempDir(), "test-password")
	if err != nil {
		t.Fatal(err)
	}
	const secretGSLT = "SECRET-GSLT-VALUE-12345"
	const secretRCON = "SECRET-RCON-PASSWORD-67890"
	if _, err := app.manager.Create(instance.Instance{
		Name: "report-instance", Dir: filepath.Join(t.TempDir(), "inst"), Port: 27115,
		GSLT: secretGSLT, RCONPassword: secretRCON,
	}); err != nil {
		t.Fatal(err)
	}
	handler := app.Handler()
	admin := loginCookie(t, handler, "test-password")

	resp := apiRequest(handler, admin, http.MethodGet, "/api/checklist/report", "")
	if resp.Code != http.StatusOK {
		t.Fatalf("report status = %d: %s", resp.Code, resp.Body.String())
	}
	var report struct {
		GeneratedAt string `json:"generatedAt"`
		Version     string `json:"version"`
		OS          string `json:"os"`
		Arch        string `json:"arch"`
		Text        string `json:"text"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if report.GeneratedAt == "" || report.Version != version ||
		report.OS != runtime.GOOS || report.Arch != runtime.GOARCH {
		t.Fatalf("report header fields wrong: %+v", report)
	}
	for _, want := range []string{
		"FragPanel", version, runtime.GOOS + "/" + runtime.GOARCH,
		"os_arch", "libs32", "steamcmd", "disk", "instances",
		"gslt", "rcon", "ports", "firewall",
		"report-instance", "27115",
	} {
		if !strings.Contains(report.Text, want) {
			t.Errorf("report text missing %q:\n%s", want, report.Text)
		}
	}
	for _, secret := range []string{secretGSLT, secretRCON, "test-password"} {
		if strings.Contains(report.Text, secret) || strings.Contains(resp.Body.String(), secret) {
			t.Fatalf("report leaks secret %q", secret)
		}
	}
}

func TestChecklistReportRequiresOperator(t *testing.T) {
	mockGitHub(t, http.StatusOK, `{"tag_name":"v0.1.1","html_url":"https://example.test/r"}`)
	app, _, err := New(t.TempDir(), "test-password")
	if err != nil {
		t.Fatal(err)
	}
	handler := app.Handler()
	admin := loginCookie(t, handler, "test-password")
	for _, user := range []string{
		`{"username":"viewer1","password":"viewer-password","role":"viewer"}`,
		`{"username":"operator1","password":"operator-password","role":"operator"}`,
	} {
		if resp := apiRequest(handler, admin, http.MethodPost, "/api/users", user); resp.Code != http.StatusCreated {
			t.Fatalf("create user %s: %d %s", user, resp.Code, resp.Body.String())
		}
	}
	viewer, _ := loginAs(t, handler, "viewer1", "viewer-password")
	if resp := apiRequest(handler, viewer, http.MethodGet, "/api/checklist/report", ""); resp.Code != http.StatusForbidden {
		t.Fatalf("viewer report status = %d, want 403", resp.Code)
	}
	operator, _ := loginAs(t, handler, "operator1", "operator-password")
	if resp := apiRequest(handler, operator, http.MethodGet, "/api/checklist/report", ""); resp.Code != http.StatusOK {
		t.Fatalf("operator report status = %d, want 200: %s", resp.Code, resp.Body.String())
	}
	// Update check is viewer-accessible.
	if resp := apiRequest(handler, viewer, http.MethodGet, "/api/update/check", ""); resp.Code != http.StatusOK {
		t.Fatalf("viewer update check status = %d, want 200", resp.Code)
	}
}

func TestChecklistFixCommands(t *testing.T) {
	app, _, err := New(t.TempDir(), "test-password")
	if err != nil {
		t.Fatal(err)
	}
	byID := make(map[string]checklistItem)
	for _, item := range app.checklistItems() {
		byID[item.ID] = item
		if item.Status == "ok" && len(item.FixCommands) != 0 {
			t.Errorf("ok item %q must not carry fixCommands: %v", item.ID, item.FixCommands)
		}
	}
	// With no instances these are warn and must carry guidance.
	for _, id := range []string{"instances", "gslt", "rcon", "ports", "firewall"} {
		if byID[id].Status == "ok" {
			t.Fatalf("empty setup %q unexpectedly ok", id)
		}
		if len(byID[id].FixCommands) == 0 {
			t.Errorf("warn item %q has no fixCommands", id)
		}
	}
	joined := strings.Join(byID["firewall"].FixCommands, "\n")
	if !strings.Contains(joined, "ufw allow") || !strings.Contains(joined, "firewall-cmd") ||
		!strings.Contains(joined, "27015") {
		t.Errorf("firewall fixCommands incomplete:\n%s", joined)
	}
	if !strings.Contains(strings.Join(byID["ports"].FixCommands, "\n"), "ss -ltnup") {
		t.Errorf("ports fixCommands missing ss lookup: %v", byID["ports"].FixCommands)
	}
	if !strings.Contains(strings.Join(byID["gslt"].FixCommands, "\n"), "managegameservers") {
		t.Errorf("gslt fixCommands missing application URL: %v", byID["gslt"].FixCommands)
	}
	if byID["libs32"].Status == "fail" {
		libs := strings.Join(byID["libs32"].FixCommands, "\n")
		for _, want := range []string{"apt", "dnf", "pacman"} {
			if !strings.Contains(libs, want) {
				t.Errorf("libs32 fixCommands missing %s:\n%s", want, libs)
			}
		}
	}
	if byID["disk"].Status != "ok" &&
		!strings.Contains(strings.Join(byID["disk"].FixCommands, "\n"), "df -h") {
		t.Errorf("disk fixCommands missing df: %v", byID["disk"].FixCommands)
	}
	// fixCommands must serialize under the exact contract name and be
	// omitted for ok items.
	raw, err := json.Marshal(byID["firewall"])
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"fixCommands"`) {
		t.Errorf("firewall JSON missing fixCommands field: %s", raw)
	}
}
