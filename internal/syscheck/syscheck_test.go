package syscheck

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestMissing32BitLoader(t *testing.T) {
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("only applies to linux/amd64")
	}
	old := LoaderPaths
	defer func() { LoaderPaths = old }()

	LoaderPaths = []string{filepath.Join(t.TempDir(), "nope", "ld-linux.so.2")}
	if !Missing32BitLoader() {
		t.Fatal("expected missing loader to be reported")
	}

	present := filepath.Join(t.TempDir(), "ld-linux.so.2")
	if err := os.WriteFile(present, []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	LoaderPaths = []string{filepath.Join(t.TempDir(), "nope"), present}
	if Missing32BitLoader() {
		t.Fatal("expected present loader to be detected")
	}
}
