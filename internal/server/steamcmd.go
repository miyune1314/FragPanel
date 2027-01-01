package server

import (
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/zakonet/FragPanel/internal/syscheck"
)

const steamCMDDownloadLimit int64 = 100 << 20

var (
	steamCMDLinuxURL   = "https://steamcdn-a.akamaihd.net/client/installer/steamcmd_linux.tar.gz"
	steamCMDWindowsURL = "https://steamcdn-a.akamaihd.net/client/installer/steamcmd.zip"
	downloaderClient   = &http.Client{Timeout: 30 * time.Minute, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 10 {
			return errors.New("too many redirects")
		}
		if req.URL.Scheme != "https" && !isLocalTestURL(req.URL.String()) {
			return errors.New("download redirect requires HTTPS")
		}
		return nil
	}}
)

type steamCMDManager struct {
	mu      sync.Mutex
	path    string
	state   string
	message string
}

type SteamCMDStatus struct {
	Installed bool   `json:"installed"`
	Path      string `json:"path"`
	State     string `json:"state"`
	Message   string `json:"message"`
	// Missing32BitLibs is true on Linux/amd64 hosts without the 32-bit
	// dynamic loader SteamCMD needs; Hint says how to install it.
	Missing32BitLibs bool   `json:"missing32BitLibs"`
	Hint             string `json:"hint,omitempty"`
}

func isLocalTestURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "http" {
		return false
	}
	host := u.Hostname()
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func checkedURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return errors.New("invalid download URL")
	}
	if u.Scheme != "https" && !isLocalTestURL(raw) {
		return errors.New("downloads require HTTPS")
	}
	return nil
}

func getLimited(raw string, limit int64, accept string) ([]byte, error) {
	if err := checkedURL(raw); err != nil {
		return nil, err
	}
	req, err := http.NewRequest(http.MethodGet, raw, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "FragPanel/0.1.0 (+https://github.com/zakonet/FragPanel)")
	if accept != "" {
		req.Header.Set("Accept", accept)
	}
	resp, err := downloaderClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("GET %s: %w", raw, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		message, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		message = []byte(strings.TrimSpace(string(message)))
		if len(message) > 1024 {
			message = message[:1024]
		}
		if len(message) != 0 {
			return nil, fmt.Errorf("GET %s: HTTP %d: %s", raw, resp.StatusCode, message)
		}
		return nil, fmt.Errorf("GET %s: HTTP %d", raw, resp.StatusCode)
	}
	if resp.ContentLength > limit {
		return nil, fmt.Errorf("download exceeds %d bytes", limit)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, fmt.Errorf("read download: %w", err)
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("download exceeds %d bytes", limit)
	}
	return data, nil
}

func (s *Server) steamStatus() SteamCMDStatus {
	s.steam.mu.Lock()
	defer s.steam.mu.Unlock()
	path := s.steam.path
	installed := false
	if path != "" {
		info, err := os.Stat(path)
		installed = err == nil && info.Mode().IsRegular()
	}
	if !installed {
		path = ""
	}
	state := s.steam.state
	if state == "" {
		state = "idle"
	}
	status := SteamCMDStatus{Installed: installed, Path: path, State: state, Message: s.steam.message}
	if syscheck.Missing32BitLoader() {
		status.Missing32BitLibs = true
		status.Hint = syscheck.Hint32BitLibs
	}
	return status
}

func (s *Server) getSteamCMD(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.steamStatus())
}

func (s *Server) installSteamCMD(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Dir string `json:"dir"`
	}
	if err := decodeJSON(r, &input); err != nil {
		writeCodedError(w, http.StatusBadRequest, "invalid_request", "请求内容不是有效的 JSON", "刷新页面后重试；若持续出现，请查看面板日志")
		return
	}
	s.steam.mu.Lock()
	if s.steam.state == "downloading" || s.steam.state == "extracting" {
		s.steam.mu.Unlock()
		writeCodedError(w, http.StatusConflict, "steamcmd_install_running", "SteamCMD 正在安装中", "等待当前安装完成后再重试，可在本页查看安装进度")
		return
	}
	dir := strings.TrimSpace(input.Dir)
	if dir == "" {
		dir = filepath.Join(s.dataDir, "steamcmd")
	}
	absDir, err := filepath.Abs(dir)
	if err != nil {
		s.steam.mu.Unlock()
		writeFriendlyError(w, http.StatusBadRequest, err, "steamcmd")
		return
	}
	s.steam.state, s.steam.message = "downloading", "正在下载官方 SteamCMD 安装包…"
	if s.steam.path == "" {
		s.steam.path = ""
	}
	s.steam.mu.Unlock()
	go s.runSteamCMDInstall(absDir)
	writeJSON(w, http.StatusAccepted, s.steamStatus())
}

func (s *Server) setSteamState(state, message string) {
	s.steam.mu.Lock()
	s.steam.state, s.steam.message = state, message
	s.steam.mu.Unlock()
}

func (s *Server) runSteamCMDInstall(dir string) {
	packageURL := steamCMDLinuxURL
	archiveKind := "tar.gz"
	if runtime.GOOS == "windows" {
		packageURL, archiveKind = steamCMDWindowsURL, "zip"
	} else if runtime.GOOS != "linux" {
		s.setSteamState("error", "当前系统不支持一键安装 SteamCMD。建议：在 Linux 或 Windows 主机上运行面板，或手动安装 SteamCMD 后在实例配置中填写其路径")
		return
	}
	data, err := getLimited(packageURL, steamCMDDownloadLimit, "application/octet-stream")
	if err != nil {
		s.setSteamState("error", friendlyMessage(err, "steamcmd"))
		return
	}
	s.setSteamState("extracting", "正在解压 SteamCMD…")
	if err := os.MkdirAll(dir, 0750); err != nil {
		s.setSteamState("error", friendlyMessage(err, "steamcmd"))
		return
	}
	var binary string
	if archiveKind == "zip" {
		if err := extractZip(data, dir, 250<<20); err != nil {
			s.setSteamState("error", friendlyMessage(err, "steamcmd"))
			return
		}
		binary = filepath.Join(dir, "steamcmd.exe")
	} else {
		if err := extractTarGzip(data, dir, 250<<20); err != nil {
			s.setSteamState("error", friendlyMessage(err, "steamcmd"))
			return
		}
		binary = filepath.Join(dir, "steamcmd.sh")
	}
	info, err := os.Stat(binary)
	if err != nil || !info.Mode().IsRegular() {
		if err == nil {
			err = errors.New("SteamCMD 可执行文件不是普通文件")
		}
		s.setSteamState("error", "SteamCMD 解压后缺少可执行文件，安装包可能已损坏。建议：检查磁盘空间后重新安装。（原始错误："+err.Error()+"）")
		return
	}
	if err := os.Chmod(binary, 0755); err != nil {
		s.setSteamState("error", friendlyMessage(err, "steamcmd"))
		return
	}
	if runtime.GOOS == "linux" {
		inner := filepath.Join(dir, "linux32", "steamcmd")
		if info, statErr := os.Stat(inner); statErr == nil && info.Mode().IsRegular() {
			if err := os.Chmod(inner, 0755); err != nil {
				s.setSteamState("error", friendlyMessage(err, "steamcmd"))
				return
			}
		}
	}
	if err := s.store.SaveManagedSteamCMD(binary); err != nil {
		s.setSteamState("error", friendlyMessage(err, "steamcmd"))
		return
	}
	s.steam.mu.Lock()
	message := "SteamCMD 安装完成"
	if syscheck.Missing32BitLoader() {
		message = "SteamCMD 已安装，但还不能运行：" + syscheck.Hint32BitLibs
	}
	s.steam.path, s.steam.state, s.steam.message = binary, "done", message
	s.steam.mu.Unlock()
	s.manager.SetManagedSteamCMD(binary)
	s.invalidateChecklistCache()
}
