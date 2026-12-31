package store

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/zakonet/FragPanel/internal/instance"
)

func TestInstancePersistence(t *testing.T) {
	dir := t.TempDir()
	s, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}
	want := []instance.Instance{{ID: "abc123", Name: "one", Dir: "/tmp/one", Port: 27015, RCONPassword: "secret", Args: []string{"-dedicated"}, Status: "stopped"}}
	if err := s.SaveInstances(want); err != nil {
		t.Fatal(err)
	}
	got, err := s.LoadInstances()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].ID != want[0].ID || got[0].RCONPassword != "secret" {
		t.Fatalf("loaded instances = %#v", got)
	}
	info, err := os.Stat(filepath.Join(dir, "instances.json"))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatalf("instances file mode = %o", info.Mode().Perm())
	}
}
