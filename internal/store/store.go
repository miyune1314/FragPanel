package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/zakonet/FragPanel/internal/instance"
)

type Store struct {
	dir string
}

type Role string

const (
	RoleAdmin    Role = "admin"
	RoleOperator Role = "operator"
	RoleViewer   Role = "viewer"
)

func (r Role) Valid() bool {
	switch r {
	case RoleAdmin, RoleOperator, RoleViewer:
		return true
	default:
		return false
	}
}

func (r Role) AtLeast(required Role) bool {
	return roleRank(r) >= roleRank(required) && r.Valid() && required.Valid()
}

func roleRank(r Role) int {
	switch r {
	case RoleAdmin:
		return 3
	case RoleOperator:
		return 2
	case RoleViewer:
		return 1
	default:
		return 0
	}
}

type User struct {
	Username string `json:"username"`
	Hash     string `json:"hash"`
	Role     Role   `json:"role"`
}

type Settings struct {
	PanelName       string `json:"panelName"`
	SessionTtlHours int    `json:"sessionTtlHours"`
	// SessionIdleTimeoutHours caps how long a session may sit unused
	// before it expires, regardless of the absolute SessionTtlHours.
	// Zero (including settings files written before this field
	// existed) means the server default.
	SessionIdleTimeoutHours int `json:"sessionIdleTimeoutHours,omitempty"`
	// MetricsRetentionDays is how long instance metric samples are
	// kept on disk (1, 3, 7 or 30). Zero means the default of 3.
	MetricsRetentionDays int `json:"metricsRetentionDays,omitempty"`
}

func New(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, fmt.Errorf("create data directory: %w", err)
	}
	return &Store{dir: dir}, nil
}

func (s *Store) DataDir() string { return s.dir }

func (s *Store) LoadSettings() (Settings, error) {
	data, err := os.ReadFile(filepath.Join(s.dir, "settings.json"))
	if err != nil {
		return Settings{}, err
	}
	var value Settings
	if err := json.Unmarshal(data, &value); err != nil {
		return Settings{}, fmt.Errorf("decode settings: %w", err)
	}
	return value, nil
}

func (s *Store) SaveSettings(value Settings) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	return s.writeAtomic("settings.json", data)
}

func (s *Store) LoadManagedSteamCMD() (string, error) {
	data, err := os.ReadFile(filepath.Join(s.dir, "steamcmd.json"))
	if err != nil {
		return "", err
	}
	var value struct {
		Path string `json:"path"`
	}
	if err := json.Unmarshal(data, &value); err != nil {
		return "", fmt.Errorf("decode managed SteamCMD path: %w", err)
	}
	return value.Path, nil
}

func (s *Store) SaveManagedSteamCMD(path string) error {
	data, err := json.Marshal(struct {
		Path string `json:"path"`
	}{Path: path})
	if err != nil {
		return err
	}
	return s.writeAtomic("steamcmd.json", data)
}

func (s *Store) LoadInstances() ([]instance.Instance, error) {
	path := filepath.Join(s.dir, "instances.json")
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return []instance.Instance{}, nil
	}
	if err != nil {
		return nil, err
	}
	var items []instance.Instance
	if err := json.Unmarshal(data, &items); err != nil {
		return nil, fmt.Errorf("decode instances: %w", err)
	}
	if items == nil {
		items = []instance.Instance{}
	}
	return items, nil
}

func (s *Store) SaveInstances(items []instance.Instance) error {
	data, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		return err
	}
	return s.writeAtomic("instances.json", data)
}

func (s *Store) LoadPasswordHash() ([]byte, error) {
	data, err := os.ReadFile(filepath.Join(s.dir, "admin.json"))
	if err != nil {
		return nil, err
	}
	var record struct {
		Hash string `json:"hash"`
	}
	if err := json.Unmarshal(data, &record); err != nil {
		return nil, fmt.Errorf("decode admin password: %w", err)
	}
	if record.Hash == "" {
		return nil, fmt.Errorf("admin password hash is empty")
	}
	return []byte(record.Hash), nil
}

func (s *Store) SavePasswordHash(hash []byte) error {
	data, err := json.Marshal(struct {
		Hash string `json:"hash"`
	}{Hash: string(hash)})
	if err != nil {
		return err
	}
	return s.writeAtomic("admin.json", data)
}

func (s *Store) RemovePasswordHash() error {
	err := os.Remove(filepath.Join(s.dir, "admin.json"))
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

func (s *Store) LoadUsers() ([]User, error) {
	data, err := os.ReadFile(filepath.Join(s.dir, "users.json"))
	if err != nil {
		return nil, err
	}
	var users []User
	if err := json.Unmarshal(data, &users); err != nil {
		return nil, fmt.Errorf("decode users: %w", err)
	}
	seen := make(map[string]struct{}, len(users))
	for i, user := range users {
		if user.Username == "" {
			return nil, fmt.Errorf("user %d has an empty username", i)
		}
		if _, ok := seen[user.Username]; ok {
			return nil, fmt.Errorf("duplicate username %q", user.Username)
		}
		seen[user.Username] = struct{}{}
		if !user.Role.Valid() {
			return nil, fmt.Errorf("user %q has invalid role %q", user.Username, user.Role)
		}
		if user.Hash == "" {
			return nil, fmt.Errorf("user %q has an empty password hash", user.Username)
		}
	}
	return users, nil
}

func (s *Store) SaveUsers(users []User) error {
	data, err := json.MarshalIndent(users, "", "  ")
	if err != nil {
		return err
	}
	return s.writeAtomic("users.json", data)
}

func (s *Store) writeAtomic(name string, data []byte) error {
	tmp, err := os.CreateTemp(s.dir, ".fragpanel-*")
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
	if err := os.Rename(tmpName, filepath.Join(s.dir, name)); err != nil {
		return err
	}
	return nil
}
