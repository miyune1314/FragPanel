package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// Schedule is a persisted cron-style task bound to one instance.
type Schedule struct {
	ID         string     `json:"id"`
	InstanceID string     `json:"instanceId"`
	Name       string     `json:"name"`
	Cron       string     `json:"cron"`
	Action     string     `json:"action"`
	Command    string     `json:"command"`
	Enabled    bool       `json:"enabled"`
	LastRunAt  *time.Time `json:"lastRunAt"`
	NextRunAt  *time.Time `json:"nextRunAt"`
	LastResult string     `json:"lastResult"`
}

// WorkshopItem is one Steam Workshop map or collection saved for an instance.
type WorkshopItem struct {
	WorkshopID string    `json:"workshopId"`
	Kind       string    `json:"kind"`
	Name       string    `json:"name"`
	AddedAt    time.Time `json:"addedAt"`
}

// Share is a public status link record. Only the SHA-256 hash of the token
// is stored, never the token itself.
type Share struct {
	TokenHash string    `json:"tokenHash"`
	CreatedAt time.Time `json:"createdAt"`
}

// PluginVersionRecord tracks the last installed version of a marketplace or
// custom plugin, plus an optional GitHub repo used for update checks.
type PluginVersionRecord struct {
	Version    string `json:"version"`
	GitHubRepo string `json:"githubRepo,omitempty"`
}

func (s *Store) loadJSONFile(name string, dest any) error {
	data, err := os.ReadFile(filepath.Join(s.dir, name))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, dest); err != nil {
		return fmt.Errorf("decode %s: %w", name, err)
	}
	return nil
}

func (s *Store) saveJSONFile(name string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	return s.writeAtomic(name, data)
}

func (s *Store) LoadSchedules() ([]Schedule, error) {
	items := []Schedule{}
	if err := s.loadJSONFile("schedules.json", &items); err != nil {
		return nil, err
	}
	if items == nil {
		items = []Schedule{}
	}
	return items, nil
}

func (s *Store) SaveSchedules(items []Schedule) error {
	if items == nil {
		items = []Schedule{}
	}
	return s.saveJSONFile("schedules.json", items)
}

func (s *Store) LoadWorkshop() (map[string][]WorkshopItem, error) {
	items := map[string][]WorkshopItem{}
	if err := s.loadJSONFile("workshop.json", &items); err != nil {
		return nil, err
	}
	if items == nil {
		items = map[string][]WorkshopItem{}
	}
	return items, nil
}

func (s *Store) SaveWorkshop(items map[string][]WorkshopItem) error {
	if items == nil {
		items = map[string][]WorkshopItem{}
	}
	return s.saveJSONFile("workshop.json", items)
}

func (s *Store) LoadShares() (map[string]Share, error) {
	items := map[string]Share{}
	if err := s.loadJSONFile("shares.json", &items); err != nil {
		return nil, err
	}
	if items == nil {
		items = map[string]Share{}
	}
	return items, nil
}

func (s *Store) SaveShares(items map[string]Share) error {
	if items == nil {
		items = map[string]Share{}
	}
	return s.saveJSONFile("shares.json", items)
}

func (s *Store) LoadPluginVersions() (map[string]map[string]PluginVersionRecord, error) {
	items := map[string]map[string]PluginVersionRecord{}
	if err := s.loadJSONFile("plugin-versions.json", &items); err != nil {
		return nil, err
	}
	if items == nil {
		items = map[string]map[string]PluginVersionRecord{}
	}
	return items, nil
}

func (s *Store) SavePluginVersions(items map[string]map[string]PluginVersionRecord) error {
	if items == nil {
		items = map[string]map[string]PluginVersionRecord{}
	}
	return s.saveJSONFile("plugin-versions.json", items)
}
