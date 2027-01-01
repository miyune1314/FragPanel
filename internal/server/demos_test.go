package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zakonet/FragPanel/internal/instance"
)

func TestValidDemoFileName(t *testing.T) {
	for _, good := range []string{"match.dem", "demo-20270101-120000.dem", "a.b-c_d.dem"} {
		if !validDemoFileName(good) {
			t.Fatalf("validDemoFileName(%q) = false", good)
		}
	}
	for _, bad := range []string{
		"", ".dem", "match.txt", "../match.dem", "sub/match.dem", `sub\match.dem`,
		"..dem", "a..dem", ".hidden.dem", "match.dem ", "match .dem", "/etc/passwd.dem",
	} {
		if validDemoFileName(bad) {
			t.Fatalf("validDemoFileName(%q) = true", bad)
		}
	}
}

func TestNormalizeDemoRecordName(t *testing.T) {
	if name, err := normalizeDemoRecordName("finals"); err != nil || name != "finals" {
		t.Fatalf("name = %q, %v", name, err)
	}
	if name, err := normalizeDemoRecordName("finals.dem"); err != nil || name != "finals" {
		t.Fatalf("name = %q, %v", name, err)
	}
	for _, bad := range []string{"", "a;quit", `a"b`, "../evil", "a/b", "a b", strings.Repeat("a", 65)} {
		if _, err := normalizeDemoRecordName(bad); err == nil {
			t.Fatalf("normalizeDemoRecordName(%q) succeeded", bad)
		}
	}
	if got := autoDemoName(time.Date(2027, 1, 1, 12, 30, 45, 0, time.UTC)); got != "demo-20270101-123045" {
		t.Fatalf("autoDemoName = %q", got)
	}
}

func demoTestServer(t *testing.T) (*Server, instance.Instance, string) {
	t.Helper()
	app, _, err := New(t.TempDir(), "test-password")
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(t.TempDir(), "instance")
	csgo := filepath.Join(dir, "game", "csgo")
	if err := os.MkdirAll(csgo, 0750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(csgo, "match1.dem"), []byte("demo-one"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "root.dem"), []byte("demo-root"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(csgo, "notes.txt"), []byte("nope"), 0644); err != nil {
		t.Fatal(err)
	}
	item, err := app.manager.Create(instance.Instance{Name: "demos", Dir: dir})
	if err != nil {
		t.Fatal(err)
	}
	return app, item, dir
}

func demoRequest(id, name, body string) *http.Request {
	request := httptest.NewRequest(http.MethodPost, "/api/instances/"+id+"/demos", strings.NewReader(body))
	request.SetPathValue("id", id)
	if name != "" {
		request.SetPathValue("name", name)
	}
	return request
}

func TestListDownloadDeleteDemo(t *testing.T) {
	app, item, dir := demoTestServer(t)

	list := httptest.NewRecorder()
	app.listDemos(list, demoRequest(item.ID, "", ""))
	if list.Code != http.StatusOK {
		t.Fatalf("list status = %d: %s", list.Code, list.Body.String())
	}
	var listBody struct {
		Demos      []demoEntry `json:"demos"`
		AutoRecord bool        `json:"autoRecord"`
	}
	if err := json.Unmarshal(list.Body.Bytes(), &listBody); err != nil {
		t.Fatal(err)
	}
	if len(listBody.Demos) != 2 || listBody.AutoRecord {
		t.Fatalf("list body = %#v", listBody)
	}
	sizes := map[string]int64{}
	for _, demo := range listBody.Demos {
		sizes[demo.Name] = demo.Size
	}
	if sizes["match1.dem"] != 8 || sizes["root.dem"] != 9 {
		t.Fatalf("demo sizes = %#v", sizes)
	}

	download := httptest.NewRecorder()
	app.downloadDemo(download, demoRequest(item.ID, "match1.dem", ""))
	if download.Code != http.StatusOK || download.Body.String() != "demo-one" {
		t.Fatalf("download = %d %q", download.Code, download.Body.String())
	}
	if disposition := download.Header().Get("Content-Disposition"); !strings.Contains(disposition, `filename="match1.dem"`) {
		t.Fatalf("Content-Disposition = %q", disposition)
	}

	for _, bad := range []string{"../root.dem", "..%2froot.dem", "notes.txt", "missing.dem"} {
		recorder := httptest.NewRecorder()
		app.downloadDemo(recorder, demoRequest(item.ID, bad, ""))
		if recorder.Code == http.StatusOK {
			t.Fatalf("download %q succeeded", bad)
		}
	}

	// A symlink pointing outside the instance must not be served or listed.
	outside := filepath.Join(t.TempDir(), "outside.dem")
	if err := os.WriteFile(outside, []byte("secret"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, "game", "csgo", "linked.dem")); err == nil {
		recorder := httptest.NewRecorder()
		app.downloadDemo(recorder, demoRequest(item.ID, "linked.dem", ""))
		if recorder.Code == http.StatusOK {
			t.Fatal("symlinked demo was served")
		}
		for _, demo := range scanDemos(item) {
			if demo.Name == "linked.dem" {
				t.Fatal("symlinked demo was listed")
			}
		}
	}

	deleted := httptest.NewRecorder()
	app.deleteDemo(deleted, demoRequest(item.ID, "root.dem", ""))
	if deleted.Code != http.StatusOK {
		t.Fatalf("delete status = %d: %s", deleted.Code, deleted.Body.String())
	}
	if _, err := os.Stat(filepath.Join(dir, "root.dem")); !os.IsNotExist(err) {
		t.Fatalf("root.dem still exists: %v", err)
	}
	again := httptest.NewRecorder()
	app.deleteDemo(again, demoRequest(item.ID, "root.dem", ""))
	if again.Code != http.StatusNotFound {
		t.Fatalf("second delete status = %d", again.Code)
	}
}

func TestDemoAutoRecordToggle(t *testing.T) {
	app, item, _ := demoTestServer(t)
	recorder := httptest.NewRecorder()
	app.setDemoAutoRecord(recorder, demoRequest(item.ID, "", `{"enabled":true}`))
	if recorder.Code != http.StatusOK {
		t.Fatalf("auto status = %d: %s", recorder.Code, recorder.Body.String())
	}
	if !app.demoAutoRecord(item.ID) {
		t.Fatal("autoRecord flag was not persisted")
	}
	list := httptest.NewRecorder()
	app.listDemos(list, demoRequest(item.ID, "", ""))
	if !strings.Contains(list.Body.String(), `"autoRecord":true`) {
		t.Fatalf("list body missing autoRecord: %s", list.Body.String())
	}
}

func TestStartStopDemoValidation(t *testing.T) {
	app, item, _ := demoTestServer(t)
	bad := httptest.NewRecorder()
	app.startDemo(bad, demoRequest(item.ID, "", `{"name":"x;quit"}`))
	if bad.Code != http.StatusBadRequest {
		t.Fatalf("injected start status = %d", bad.Code)
	}
	stopped := httptest.NewRecorder()
	app.startDemo(stopped, demoRequest(item.ID, "", `{}`))
	if stopped.Code != http.StatusConflict {
		t.Fatalf("start while stopped status = %d", stopped.Code)
	}
	stop := httptest.NewRecorder()
	app.stopDemo(stop, demoRequest(item.ID, "", ""))
	if stop.Code != http.StatusConflict {
		t.Fatalf("stop while stopped status = %d", stop.Code)
	}
}
