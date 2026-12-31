package server

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"

	"github.com/zakonet/FragPanel/internal/configfiles"
	"github.com/zakonet/FragPanel/internal/instance"
)

const pluginUploadLimit int64 = 100 << 20

var (
	// Prefix of the file on the AlliedModders drop server that contains the
	// newest package name, e.g. .../mmsource-latest-linux.
	metaModLatestEndpoint = "https://mms.alliedmods.net/mmsdrop/2.0/mmsource-latest-"
	metaModDropBaseURL    = "https://mms.alliedmods.net/mmsdrop"
	cssReleaseAPIURL      = "https://api.github.com/repos/roflmuffin/CounterStrikeSharp/releases/latest"
	validPluginName       = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)
)

type PluginJob struct {
	State   string `json:"state"`
	Target  string `json:"target"`
	Message string `json:"message"`
}

type pluginEntry struct {
	Name    string `json:"name"`
	Enabled bool   `json:"enabled"`
	Size    int64  `json:"size"`
}

type pluginPresence struct {
	Installed bool `json:"installed"`
}

type pluginsResponse struct {
	MetaMod            pluginPresence `json:"metamod"`
	CounterStrikeSharp pluginPresence `json:"counterStrikeSharp"`
	Job                PluginJob      `json:"job"`
	Plugins            []pluginEntry  `json:"plugins"`
}

func pluginRoots(dir string) (csgo, enabled, disabled string) {
	csgo = filepath.Join(dir, "game", "csgo")
	enabled = filepath.Join(csgo, "addons", "counterstrikesharp", "plugins")
	disabled = filepath.Join(enabled, "disabled")
	return
}

func safeInstanceDir(root, relative string, create bool) (string, error) {
	if create {
		if err := os.MkdirAll(root, 0750); err != nil {
			return "", err
		}
	}
	full, err := configfiles.Resolve(root, relative)
	if err != nil {
		return "", err
	}
	if create {
		if err := os.MkdirAll(full, 0750); err != nil {
			return "", err
		}
		full, err = configfiles.Resolve(root, relative)
		if err != nil {
			return "", err
		}
	}
	return full, nil
}

func pluginNameValid(name string) bool {
	return validPluginName.MatchString(name) && name != "." && name != ".." && name != "disabled"
}

func directoryExists(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.IsDir() && info.Mode()&os.ModeSymlink == 0
}

func directorySize(root string) int64 {
	var total int64
	_ = filepath.WalkDir(root, func(current string, entry os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if entry.Type()&os.ModeSymlink != 0 {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if entry.IsDir() {
			return nil
		}
		info, err := entry.Info()
		if err == nil && info.Mode().IsRegular() {
			total += info.Size()
		}
		return nil
	})
	return total
}

func listPluginEntries(enabledRoot, disabledRoot string) []pluginEntry {
	entries := make(map[string]pluginEntry)
	for _, group := range []struct {
		root    string
		enabled bool
	}{{enabledRoot, true}, {disabledRoot, false}} {
		children, err := os.ReadDir(group.root)
		if err != nil {
			continue
		}
		for _, child := range children {
			if child.Name() == "disabled" || !pluginNameValid(child.Name()) || !child.IsDir() {
				continue
			}
			full := filepath.Join(group.root, child.Name())
			if !directoryExists(full) {
				continue
			}
			if previous, exists := entries[child.Name()]; exists && previous.Enabled {
				continue
			}
			entries[child.Name()] = pluginEntry{Name: child.Name(), Enabled: group.enabled, Size: directorySize(full)}
		}
	}
	out := make([]pluginEntry, 0, len(entries))
	for _, entry := range entries {
		out = append(out, entry)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func (s *Server) jobFor(id string) PluginJob {
	s.pluginMu.Lock()
	defer s.pluginMu.Unlock()
	job, ok := s.pluginJobs[id]
	if !ok {
		return PluginJob{State: "idle"}
	}
	return job
}

func (s *Server) pluginsFor(item instance.Instance) pluginsResponse {
	_, enabled, disabled := pluginRoots(item.Dir)
	if safe, err := safeInstanceDir(item.Dir, "game/csgo/addons/counterstrikesharp/plugins", false); err == nil {
		enabled = safe
	} else {
		enabled = filepath.Join(item.Dir, ".fragpanel-unavailable-plugins")
	}
	if safe, err := safeInstanceDir(item.Dir, "game/csgo/addons/counterstrikesharp/plugins/disabled", false); err == nil {
		disabled = safe
	} else {
		disabled = filepath.Join(enabled, ".fragpanel-unavailable-disabled")
	}
	return pluginsResponse{
		MetaMod:            pluginPresence{Installed: directoryExists(filepath.Join(item.Dir, "game", "csgo", "addons", "metamod"))},
		// The api/ directory only exists in a real CounterStrikeSharp
		// install; uploading a plugin alone creates plugins/ first.
		CounterStrikeSharp: pluginPresence{Installed: directoryExists(filepath.Join(item.Dir, "game", "csgo", "addons", "counterstrikesharp", "api"))},
		Job:                s.jobFor(item.ID), Plugins: listPluginEntries(enabled, disabled),
	}
}

func (s *Server) writePlugins(w http.ResponseWriter, status int, item instance.Instance) {
	writeJSON(w, status, s.pluginsFor(item))
}

func (s *Server) getPlugins(w http.ResponseWriter, r *http.Request) {
	item, err := s.manager.Get(r.PathValue("id"))
	if err != nil {
		mapManagerError(w, err)
		return
	}
	s.writePlugins(w, http.StatusOK, item)
}

func (s *Server) startPluginJob(id, target string) bool {
	s.pluginMu.Lock()
	defer s.pluginMu.Unlock()
	job := s.pluginJobs[id]
	if job.State == "downloading" || job.State == "extracting" {
		return false
	}
	s.pluginJobs[id] = PluginJob{State: "downloading", Target: target, Message: "Downloading " + target}
	return true
}

func (s *Server) setPluginJob(id, state, message string) {
	s.pluginMu.Lock()
	job := s.pluginJobs[id]
	job.State, job.Message = state, message
	s.pluginJobs[id] = job
	s.pluginMu.Unlock()
}

func (s *Server) beginPluginInstall(w http.ResponseWriter, r *http.Request, target string, run func(instance.Instance)) {
	item, err := s.manager.Get(r.PathValue("id"))
	if err != nil {
		mapManagerError(w, err)
		return
	}
	if target == "counterstrikesharp" && !directoryExists(filepath.Join(item.Dir, "game", "csgo", "addons", "metamod")) {
		writeError(w, http.StatusConflict, "MetaMod must be installed first")
		return
	}
	if !s.startPluginJob(item.ID, target) {
		writeError(w, http.StatusConflict, "a plugin install job is already running for this instance")
		return
	}
	go run(item)
	s.writePlugins(w, http.StatusAccepted, item)
}

func (s *Server) installMetaMod(w http.ResponseWriter, r *http.Request) {
	s.beginPluginInstall(w, r, "metamod", s.runMetaModInstall)
}

func (s *Server) installCounterStrikeSharp(w http.ResponseWriter, r *http.Request) {
	s.beginPluginInstall(w, r, "counterstrikesharp", s.runCounterStrikeSharpInstall)
}

func platformName() (string, error) {
	switch runtime.GOOS {
	case "linux":
		return "linux", nil
	case "windows":
		return "windows", nil
	default:
		return "", errors.New("plugin installation is supported on Linux and Windows")
	}
}

func metaModLatestURL(osName string) string {
	return metaModLatestEndpoint + osName
}

func (s *Server) runMetaModInstall(item instance.Instance) {
	osName, err := platformName()
	if err != nil {
		s.setPluginJob(item.ID, "error", err.Error())
		return
	}
	latestURL := metaModLatestURL(osName)
	latest, err := getLimited(latestURL, 1<<20, "text/plain, application/octet-stream;q=0.9, */*;q=0.8")
	if err != nil {
		s.setPluginJob(item.ID, "error", err.Error())
		return
	}
	filename := strings.TrimSpace(string(latest))
	suffix := ".tar.gz"
	if osName == "windows" {
		suffix = ".zip"
	}
	if filename == "" || filepath.Base(filename) != filename || strings.ContainsAny(filename, `/\`) || !strings.HasPrefix(filename, "mmsource-2.0") || !strings.HasSuffix(filename, suffix) {
		s.setPluginJob(item.ID, "error", fmt.Sprintf("MetaMod latest endpoint returned an invalid package name: %q", filename))
		return
	}
	s.setPluginJob(item.ID, "downloading", "Downloading "+filename)
	archiveURL := strings.TrimRight(metaModDropBaseURL, "/") + "/2.0/" + url.PathEscape(filename)
	data, err := getLimited(archiveURL, 50<<20, "application/octet-stream")
	if err != nil {
		s.setPluginJob(item.ID, "error", err.Error())
		return
	}
	s.setPluginJob(item.ID, "extracting", "Extracting MetaMod")
	csgo, err := safeInstanceDir(item.Dir, "game/csgo", true)
	if err != nil {
		s.setPluginJob(item.ID, "error", err.Error())
		return
	}
	extract := extractTarGzip
	if osName == "windows" {
		extract = extractZip
	}
	if err := extract(data, csgo, 250<<20); err != nil {
		s.setPluginJob(item.ID, "error", err.Error())
		return
	}
	addons, err := safeInstanceDir(item.Dir, "game/csgo/addons", true)
	if err != nil {
		s.setPluginJob(item.ID, "error", err.Error())
		return
	}
	if err := os.MkdirAll(addons, 0750); err != nil {
		s.setPluginJob(item.ID, "error", err.Error())
		return
	}
	gameinfo := filepath.Join(csgo, "gameinfo.gi")
	info, statErr := os.Lstat(gameinfo)
	if statErr == nil && info.Mode()&os.ModeSymlink != 0 {
		s.setPluginJob(item.ID, "error", "gameinfo.gi is a symbolic link")
		return
	}
	if statErr != nil && !errors.Is(statErr, os.ErrNotExist) {
		s.setPluginJob(item.ID, "error", statErr.Error())
		return
	}
	content, err := os.ReadFile(gameinfo)
	message := "MetaMod installed"
	if errors.Is(err, os.ErrNotExist) {
		message = "MetaMod installed; gameinfo.gi is missing, so the addons directory was created"
	} else if err != nil {
		s.setPluginJob(item.ID, "error", err.Error())
		return
	} else {
		patched, patchErr := patchGameInfo(string(content))
		if patchErr != nil {
			s.setPluginJob(item.ID, "error", patchErr.Error())
			return
		}
		if patched != string(content) {
			if err := writeInstanceFile(item.Dir, "game/csgo/gameinfo.gi", []byte(patched)); err != nil {
				s.setPluginJob(item.ID, "error", err.Error())
				return
			}
		}
	}
	s.setPluginJob(item.ID, "done", message)
}

func patchGameInfo(content string) (string, error) {
	lines := strings.SplitAfter(content, "\n")
	inside, depth, blockStarted := false, 0, false
	searchStart, searchEnd := -1, -1
	preferred, fallback, existing := -1, -1, false
	for i, raw := range lines {
		line := strings.TrimSpace(raw)
		if !inside && strings.Contains(line, "SearchPaths") {
			inside = true
			searchStart = i
		}
		if !inside {
			continue
		}
		if searchStart < 0 {
			searchStart = i
		}
		depth += strings.Count(line, "{") - strings.Count(line, "}")
		if depth > 0 {
			blockStarted = true
		}
		if !blockStarted {
			continue
		}
		if strings.Contains(line, "Game csgo/addons/metamod") {
			existing = true
		}
		if strings.HasPrefix(line, "Game_LowViolence") {
			preferred = i
		}
		if strings.HasPrefix(line, "Game csgo") && !strings.Contains(line, "addons/metamod") {
			fallback = i
		}
		if depth <= 0 {
			searchEnd = i
			break
		}
	}
	if searchStart < 0 || searchEnd < 0 {
		return "", errors.New("gameinfo.gi does not contain a SearchPaths block")
	}
	if existing {
		return content, nil
	}
	insertAfter := preferred
	if insertAfter < searchStart || insertAfter > searchEnd {
		insertAfter = fallback
	}
	if insertAfter < searchStart || insertAfter > searchEnd {
		return "", errors.New("gameinfo.gi SearchPaths has no Game_LowViolence or Game csgo line")
	}
	lineEnding := "\n"
	if strings.Contains(lines[insertAfter], "\r\n") {
		lineEnding = "\r\n"
	}
	insert := "\t\t\tGame\tcsgo/addons/metamod" + lineEnding
	if !strings.HasSuffix(lines[insertAfter], "\n") {
		lines[insertAfter] += lineEnding
	}
	lines = append(lines[:insertAfter+1], append([]string{insert}, lines[insertAfter+1:]...)...)
	return strings.Join(lines, ""), nil
}

func (s *Server) runCounterStrikeSharpInstall(item instance.Instance) {
	osName, err := platformName()
	if err != nil {
		s.setPluginJob(item.ID, "error", err.Error())
		return
	}
	releaseData, err := getLimited(cssReleaseAPIURL, 4<<20, "application/vnd.github+json")
	if err != nil {
		s.setPluginJob(item.ID, "error", err.Error())
		return
	}
	var release struct {
		Assets []struct {
			Name        string `json:"name"`
			DownloadURL string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if err := json.Unmarshal(releaseData, &release); err != nil {
		s.setPluginJob(item.ID, "error", fmt.Sprintf("decode GitHub release: %v", err))
		return
	}
	needle := "counterstrikesharp-with-runtime-" + osName
	assetURL := ""
	for _, asset := range release.Assets {
		if strings.Contains(strings.ToLower(asset.Name), needle) {
			assetURL = asset.DownloadURL
			break
		}
	}
	if assetURL == "" {
		s.setPluginJob(item.ID, "error", "latest CounterStrikeSharp release has no matching "+needle+" asset")
		return
	}
	s.setPluginJob(item.ID, "downloading", "Downloading CounterStrikeSharp runtime")
	data, err := getLimited(assetURL, 300<<20, "application/octet-stream")
	if err != nil {
		s.setPluginJob(item.ID, "error", err.Error())
		return
	}
	s.setPluginJob(item.ID, "extracting", "Extracting CounterStrikeSharp")
	csgo, err := safeInstanceDir(item.Dir, "game/csgo", true)
	if err != nil {
		s.setPluginJob(item.ID, "error", err.Error())
		return
	}
	if err := extractZip(data, csgo, 1<<30); err != nil {
		s.setPluginJob(item.ID, "error", err.Error())
		return
	}
	s.setPluginJob(item.ID, "done", "CounterStrikeSharp installed")
}

func writeInstanceFile(root, relative string, data []byte) error {
	full, err := configfiles.Resolve(root, relative)
	if err != nil {
		return err
	}
	info, err := os.Lstat(full)
	if err == nil && info.Mode()&os.ModeSymlink != 0 {
		return errors.New("symbolic links are not allowed")
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(full), ".fragpanel-gameinfo-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if err := tmp.Chmod(0600); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(name, full)
}

func (s *Server) pluginMove(w http.ResponseWriter, r *http.Request, enable bool) {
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
	_, enabledRoot, disabledRoot := pluginRoots(item.Dir)
	enabledRoot, err = safeInstanceDir(item.Dir, "game/csgo/addons/counterstrikesharp/plugins", true)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	disabledRoot, err = safeInstanceDir(item.Dir, "game/csgo/addons/counterstrikesharp/plugins/disabled", true)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	sourceRoot, targetRoot := disabledRoot, enabledRoot
	if !enable {
		sourceRoot, targetRoot = enabledRoot, disabledRoot
	}
	source := filepath.Join(sourceRoot, name)
	target := filepath.Join(targetRoot, name)
	if !directoryExists(source) {
		writeError(w, http.StatusNotFound, "plugin not found in requested state")
		return
	}
	if _, err := os.Lstat(target); err == nil {
		writeError(w, http.StatusConflict, "plugin already exists in destination")
		return
	} else if !errors.Is(err, os.ErrNotExist) {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := os.MkdirAll(targetRoot, 0750); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := os.Rename(source, target); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.writePlugins(w, http.StatusOK, item)
}

func (s *Server) enablePlugin(w http.ResponseWriter, r *http.Request)  { s.pluginMove(w, r, true) }
func (s *Server) disablePlugin(w http.ResponseWriter, r *http.Request) { s.pluginMove(w, r, false) }

func (s *Server) deletePlugin(w http.ResponseWriter, r *http.Request) {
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
	_, enabledRoot, disabledRoot := pluginRoots(item.Dir)
	enabledRoot, err = safeInstanceDir(item.Dir, "game/csgo/addons/counterstrikesharp/plugins", false)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	disabledRoot, err = safeInstanceDir(item.Dir, "game/csgo/addons/counterstrikesharp/plugins/disabled", false)
	if err != nil {
		disabledRoot = filepath.Join(enabledRoot, ".fragpanel-unavailable-disabled")
	}
	found := false
	for _, target := range []string{filepath.Join(enabledRoot, name), filepath.Join(disabledRoot, name)} {
		info, err := os.Lstat(target)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
			writeError(w, http.StatusBadRequest, "plugin path is not a directory")
			return
		}
		if err := os.RemoveAll(target); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		found = true
	}
	if !found {
		writeError(w, http.StatusNotFound, "plugin not found")
		return
	}
	s.writePlugins(w, http.StatusOK, item)
}

func (s *Server) uploadPlugin(w http.ResponseWriter, r *http.Request) {
	item, err := s.manager.Get(r.PathValue("id"))
	if err != nil {
		mapManagerError(w, err)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, pluginUploadLimit+(1<<20))
	if err := r.ParseMultipartForm(8 << 20); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeError(w, http.StatusRequestEntityTooLarge, "upload exceeds 100 MiB")
		} else {
			writeError(w, http.StatusBadRequest, "invalid multipart upload")
		}
		return
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "multipart field file is required")
		return
	}
	defer file.Close()
	if !strings.EqualFold(filepath.Ext(header.Filename), ".zip") {
		writeError(w, http.StatusBadRequest, "plugin upload must be a .zip file")
		return
	}
	data, err := io.ReadAll(io.LimitReader(file, pluginUploadLimit+1))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if int64(len(data)) > pluginUploadLimit {
		writeError(w, http.StatusRequestEntityTooLarge, "upload exceeds 100 MiB")
		return
	}
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid plugin zip: "+err.Error())
		return
	}
	roots := make(map[string]struct{})
	for _, entry := range reader.File {
		name := strings.TrimSuffix(entry.Name, "/")
		if name == "" || strings.Contains(name, `\`) || strings.HasPrefix(name, "/") {
			writeError(w, http.StatusBadRequest, "zip entry has an unsafe path")
			return
		}
		parts := strings.Split(name, "/")
		if parts[0] == ".." || !pluginNameValid(parts[0]) {
			writeError(w, http.StatusBadRequest, "zip entries must be inside a valid plugin directory")
			return
		}
		if len(parts) == 1 && !entry.FileInfo().IsDir() {
			writeError(w, http.StatusBadRequest, "zip entries must be inside a plugin directory")
			return
		}
		if entry.Mode()&os.ModeSymlink != 0 {
			writeError(w, http.StatusBadRequest, "symbolic links are not allowed in plugin uploads")
			return
		}
		roots[parts[0]] = struct{}{}
	}
	if len(roots) == 0 {
		writeError(w, http.StatusBadRequest, "plugin zip is empty")
		return
	}
	_, enabledRoot, disabledRoot := pluginRoots(item.Dir)
	enabledRoot, err = safeInstanceDir(item.Dir, "game/csgo/addons/counterstrikesharp/plugins", true)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	disabledRoot, err = safeInstanceDir(item.Dir, "game/csgo/addons/counterstrikesharp/plugins/disabled", true)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	for name := range roots {
		for _, root := range []string{enabledRoot, disabledRoot} {
			if _, err := os.Lstat(filepath.Join(root, name)); err == nil {
				writeError(w, http.StatusConflict, "plugin already exists: "+name)
				return
			} else if !errors.Is(err, os.ErrNotExist) {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
		}
	}
	if err := extractZip(data, enabledRoot, 1<<30); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	s.writePlugins(w, http.StatusOK, item)
}
