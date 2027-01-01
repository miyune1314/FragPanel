package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/zakonet/FragPanel/internal/store"
)

// githubReleaseAPIBase is a var so tests can point it at a local server.
var githubReleaseAPIBase = "https://api.github.com/repos"

var validGitHubRepo = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`)

type marketplaceItem struct {
	Key              string `json:"key"`
	Name             string `json:"name"`
	Description      string `json:"description"`
	Installed        bool   `json:"installed"`
	InstalledVersion string `json:"installedVersion"`
	LatestVersion    string `json:"latestVersion"`
	UpdateAvailable  bool   `json:"updateAvailable"`
	Homepage         string `json:"homepage"`
	Error            string `json:"error,omitempty"`
}

func parseMetaModVersion(filename, osName string) (string, error) {
	name := strings.TrimSpace(filename)
	name = strings.TrimPrefix(name, "mmsource-")
	for _, suffix := range []string{"-" + osName + ".tar.gz", "-" + osName + ".zip", ".tar.gz", ".zip"} {
		if strings.HasSuffix(name, suffix) {
			name = strings.TrimSuffix(name, suffix)
			break
		}
	}
	if name == "" || strings.ContainsAny(name, `/\ `) {
		return "", fmt.Errorf("could not parse MetaMod version from %q", filename)
	}
	return name, nil
}

func latestMetaModVersion() (string, error) {
	osName, err := platformName()
	if err != nil {
		return "", err
	}
	data, err := getLimited(metaModLatestURL(osName), 1<<20, "text/plain, */*;q=0.8")
	if err != nil {
		return "", err
	}
	return parseMetaModVersion(string(data), osName)
}

func latestGitHubTag(url string) (string, error) {
	data, err := getLimited(url, 4<<20, "application/vnd.github+json")
	if err != nil {
		return "", err
	}
	var release struct {
		TagName string `json:"tag_name"`
	}
	if err := json.Unmarshal(data, &release); err != nil {
		return "", fmt.Errorf("decode GitHub release: %w", err)
	}
	if strings.TrimSpace(release.TagName) == "" {
		return "", fmt.Errorf("GitHub release has no tag_name")
	}
	return release.TagName, nil
}

func latestCSSVersion() (string, error) {
	return latestGitHubTag(cssReleaseAPIURL)
}

func latestCustomPluginVersion(repo string) (string, error) {
	return latestGitHubTag(strings.TrimRight(githubReleaseAPIBase, "/") + "/" + repo + "/releases/latest")
}

func (s *Server) pluginVersionRecords(instanceID string) (map[string]store.PluginVersionRecord, error) {
	s.featuresMu.Lock()
	defer s.featuresMu.Unlock()
	all, err := s.store.LoadPluginVersions()
	if err != nil {
		return nil, err
	}
	records := all[instanceID]
	if records == nil {
		records = map[string]store.PluginVersionRecord{}
	}
	return records, nil
}

func (s *Server) recordPluginVersion(instanceID, key, version, githubRepo string) error {
	s.featuresMu.Lock()
	defer s.featuresMu.Unlock()
	all, err := s.store.LoadPluginVersions()
	if err != nil {
		return err
	}
	if all[instanceID] == nil {
		all[instanceID] = map[string]store.PluginVersionRecord{}
	}
	record := all[instanceID][key]
	record.Version = version
	if githubRepo != "" {
		record.GitHubRepo = githubRepo
	}
	all[instanceID][key] = record
	return s.store.SavePluginVersions(all)
}

func finishMarketplaceItem(item *marketplaceItem) {
	item.UpdateAvailable = item.Installed && item.InstalledVersion != "" &&
		item.LatestVersion != "" && item.InstalledVersion != item.LatestVersion
}

func (s *Server) getMarketplace(w http.ResponseWriter, r *http.Request) {
	item, err := s.manager.Get(r.PathValue("id"))
	if err != nil {
		mapManagerError(w, err)
		return
	}
	plugins := s.pluginsFor(item)
	records, err := s.pluginVersionRecords(item.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	metamod := marketplaceItem{
		Key: "metamod", Name: "MetaMod",
		Description:      "Plugin loader required by CounterStrikeSharp",
		Installed:        plugins.MetaMod.Installed,
		InstalledVersion: records["metamod"].Version,
		Homepage:         "https://www.metamodsource.net/",
	}
	if latest, err := latestMetaModVersion(); err != nil {
		metamod.Error = err.Error()
	} else {
		metamod.LatestVersion = latest
	}
	finishMarketplaceItem(&metamod)

	css := marketplaceItem{
		Key: "counterstrikesharp", Name: "CounterStrikeSharp",
		Description:      "C# plugin framework for CS2 servers",
		Installed:        plugins.CounterStrikeSharp.Installed,
		InstalledVersion: records["counterstrikesharp"].Version,
		Homepage:         "https://github.com/roflmuffin/CounterStrikeSharp",
	}
	if latest, err := latestCSSVersion(); err != nil {
		css.Error = err.Error()
	} else {
		css.LatestVersion = latest
	}
	finishMarketplaceItem(&css)

	items := []marketplaceItem{metamod, css}
	for _, plugin := range plugins.Plugins {
		key := "plugin:" + plugin.Name
		record, ok := records[key]
		if !ok || record.GitHubRepo == "" {
			continue
		}
		entry := marketplaceItem{
			Key: key, Name: plugin.Name, Description: "Custom plugin",
			Installed: true, InstalledVersion: record.Version,
			Homepage: "https://github.com/" + record.GitHubRepo,
		}
		if latest, err := latestCustomPluginVersion(record.GitHubRepo); err != nil {
			entry.Error = err.Error()
		} else {
			entry.LatestVersion = latest
		}
		finishMarketplaceItem(&entry)
		items = append(items, entry)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) installMarketplace(w http.ResponseWriter, r *http.Request) {
	item, err := s.manager.Get(r.PathValue("id"))
	if err != nil {
		mapManagerError(w, err)
		return
	}
	key := r.PathValue("key")
	var latest string
	switch key {
	case "metamod":
		latest, _ = latestMetaModVersion()
	case "counterstrikesharp":
		latest, _ = latestCSSVersion()
	default:
		writeError(w, http.StatusBadRequest, "unknown marketplace key")
		return
	}
	// Record the version we are about to install (empty when the upstream
	// lookup failed) before handing off to the existing install flow.
	_ = s.recordPluginVersion(item.ID, key, latest, "")
	if key == "metamod" {
		s.installMetaMod(w, r)
	} else {
		s.installCounterStrikeSharp(w, r)
	}
}

func (s *Server) putPluginUpdateSource(w http.ResponseWriter, r *http.Request) {
	item, err := s.manager.Get(r.PathValue("id"))
	if err != nil {
		mapManagerError(w, err)
		return
	}
	name := r.PathValue("name")
	if !pluginNameValid(name) {
		writeError(w, http.StatusBadRequest, "invalid plugin name")
		return
	}
	var input struct {
		GitHubRepo string `json:"githubRepo"`
		Version    string `json:"version"`
	}
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	input.GitHubRepo = strings.TrimSpace(input.GitHubRepo)
	input.Version = strings.TrimSpace(input.Version)
	if !validGitHubRepo.MatchString(input.GitHubRepo) {
		writeError(w, http.StatusBadRequest, "githubRepo must look like owner/repo")
		return
	}
	if input.Version == "" {
		writeError(w, http.StatusBadRequest, "version is required")
		return
	}
	found := false
	for _, plugin := range s.pluginsFor(item).Plugins {
		if plugin.Name == name {
			found = true
			break
		}
	}
	if !found {
		writeError(w, http.StatusNotFound, "plugin not installed")
		return
	}
	if err := s.recordPluginVersion(item.ID, "plugin:"+name, input.Version, input.GitHubRepo); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
