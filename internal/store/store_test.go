package store

import (
	"errors"
	"fmt"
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

func TestUsersPersistenceAndValidation(t *testing.T) {
	dir := t.TempDir()
	s, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.LoadUsers(); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("missing users error = %v", err)
	}
	want := []User{
		{Username: "admin", Hash: "$2a$10$hash", Role: RoleAdmin},
		{Username: "operator", Hash: "$2a$10$hash", Role: RoleOperator},
		{Username: "viewer", Hash: "$2a$10$hash", Role: RoleViewer},
	}
	if err := s.SaveUsers(want); err != nil {
		t.Fatal(err)
	}
	got, err := s.LoadUsers()
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("loaded users = %#v, want %#v", got, want)
	}
	info, err := os.Stat(filepath.Join(dir, "users.json"))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatalf("users file mode = %o", info.Mode().Perm())
	}

	invalid := [][]User{
		{{Username: "", Hash: "hash", Role: RoleAdmin}},
		{{Username: "same", Hash: "hash", Role: RoleAdmin}, {Username: "same", Hash: "hash", Role: RoleViewer}},
		{{Username: "bad-role", Hash: "hash", Role: "owner"}},
		{{Username: "no-hash", Role: RoleViewer}},
	}
	for _, users := range invalid {
		if err := s.SaveUsers(users); err != nil {
			t.Fatal(err)
		}
		if _, err := s.LoadUsers(); err == nil {
			t.Fatalf("LoadUsers accepted invalid users: %#v", users)
		}
	}
}

func TestRoleOrdering(t *testing.T) {
	if !RoleAdmin.AtLeast(RoleOperator) || !RoleOperator.AtLeast(RoleViewer) || RoleViewer.AtLeast(RoleOperator) || Role("bad").AtLeast(RoleViewer) {
		t.Fatal("role ordering is incorrect")
	}
	if !RoleAdmin.Valid() || !RoleOperator.Valid() || !RoleViewer.Valid() || Role("bad").Valid() {
		t.Fatal("role validation is incorrect")
	}
}
