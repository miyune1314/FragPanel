package server

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zakonet/FragPanel/internal/instance"
)

func TestApplySetupUnwritableDirectoryErrorIncludesGuidance(t *testing.T) {
	parent := filepath.Join(t.TempDir(), "parent-file")
	if err := os.WriteFile(parent, []byte("file"), 0600); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(parent, "match-1")

	_, err := (&Server{}).applySetup(instance.Instance{Dir: dir}, setupInput{
		Hostname: "Arena", Map: "de_dust2", MaxPlayers: 10,
	})
	if err == nil {
		t.Fatal("applySetup() error = nil, want directory creation failure")
	}
	var pathErr *os.PathError
	if !errors.As(err, &pathErr) {
		t.Fatalf("applySetup() error does not wrap an os.PathError: %v", err)
	}
	message := err.Error()
	for _, expected := range []string{dir, "panel process cannot write there", "/var/lib/fragpanel/<name>", "chown it to the service user", "ReadWritePaths", "systemctl edit fragpanel", "then restart"} {
		if !strings.Contains(message, expected) {
			t.Errorf("applySetup() error missing %q: %s", expected, message)
		}
	}
}
