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

type Settings struct {
	PanelName       string `json:"panelName"`
	SessionTtlHours int    `json:"sessionTtlHours"`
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
