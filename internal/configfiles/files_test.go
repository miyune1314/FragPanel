package configfiles

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveRejectsTraversal(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"../outside.cfg", "a/../../outside.cfg", "/etc/passwd", "a\\..\\outside.cfg"} {
		if _, err := Resolve(root, name); err == nil {
			t.Errorf("Resolve(%q) accepted traversal", name)
		}
	}
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(root, "escape")); err != nil {
		t.Fatal(err)
	}
	if _, err := Resolve(root, "escape/secret.cfg"); err == nil {
		t.Fatal("Resolve accepted symlink escape")
	}
}
