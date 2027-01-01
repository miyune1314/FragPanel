package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zakonet/FragPanel/internal/instance"
)

func TestPresetCatalog(t *testing.T) {
	want := map[string][2]string{
		"competitive": {"game_type 0", "game_mode 1"},
		"casual":      {"game_type 0", "game_mode 0"},
		"deathmatch":  {"game_type 1", "game_mode 2"},
		"aim":         {"game_type 0", "game_mode 1"},
	}
	if len(presetDefinitions) != len(want) {
		t.Fatalf("presets = %d, want %d", len(presetDefinitions), len(want))
	}
	for _, preset := range presetDefinitions {
		if preset.info.Name == "" || preset.info.Description == "" {
			t.Fatalf("preset %#v missing name/description", preset.info)
		}
		content, ok := renderPresetConfig(preset.info.Key)
		if !ok {
			t.Fatalf("renderPresetConfig(%q) not ok", preset.info.Key)
		}
		for _, line := range want[preset.info.Key] {
			if !strings.Contains(content, line+"\n") {
				t.Fatalf("preset %s cfg missing %q:\n%s", preset.info.Key, line, content)
			}
		}
		if !strings.Contains(content, "mp_") || !strings.HasSuffix(content, "\n") {
			t.Fatalf("preset %s cfg looks incomplete:\n%s", preset.info.Key, content)
		}
	}
	if _, ok := renderPresetConfig("wingman"); ok {
		t.Fatal("unknown preset rendered")
	}
	if _, ok := renderPresetConfig("../competitive"); ok {
		t.Fatal("traversal preset rendered")
	}
}

func TestListPresetsHandler(t *testing.T) {
	app, _, err := New(t.TempDir(), "test-password")
	if err != nil {
		t.Fatal(err)
	}
	recorder := httptest.NewRecorder()
	app.listPresets(recorder, httptest.NewRequest(http.MethodGet, "/api/presets", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d", recorder.Code)
	}
	var presets []presetInfo
	if err := json.Unmarshal(recorder.Body.Bytes(), &presets); err != nil {
		t.Fatalf("presets body is not a bare array: %v (%s)", err, recorder.Body.String())
	}
	if len(presets) != 4 || presets[0].Key != "competitive" {
		t.Fatalf("presets = %#v", presets)
	}
}

func TestApplyPresetWritesConfig(t *testing.T) {
	app, _, err := New(t.TempDir(), "test-password")
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(t.TempDir(), "instance")
	item, err := app.manager.Create(instance.Instance{Name: "preset", Dir: dir})
	if err != nil {
		t.Fatal(err)
	}

	request := httptest.NewRequest(http.MethodPost, "/api/instances/"+item.ID+"/preset",
		strings.NewReader(`{"preset":"deathmatch"}`))
	request.SetPathValue("id", item.ID)
	recorder := httptest.NewRecorder()
	app.applyPreset(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("apply status = %d: %s", recorder.Code, recorder.Body.String())
	}
	var body struct {
		Preset  string `json:"preset"`
		Path    string `json:"path"`
		Applied bool   `json:"applied"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Preset != "deathmatch" || body.Path != "game/csgo/cfg/fragpanel-deathmatch.cfg" || body.Applied {
		t.Fatalf("body = %#v", body)
	}
	content, err := os.ReadFile(filepath.Join(dir, "game", "csgo", "cfg", "fragpanel-deathmatch.cfg"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(content), "game_type 1\n") || !strings.Contains(string(content), "mp_respawn_on_death_ct 1") {
		t.Fatalf("cfg content:\n%s", content)
	}

	bad := httptest.NewRequest(http.MethodPost, "/api/instances/"+item.ID+"/preset",
		strings.NewReader(`{"preset":"../../etc/passwd"}`))
	bad.SetPathValue("id", item.ID)
	badRecorder := httptest.NewRecorder()
	app.applyPreset(badRecorder, bad)
	if badRecorder.Code != http.StatusBadRequest {
		t.Fatalf("bad preset status = %d", badRecorder.Code)
	}
}
