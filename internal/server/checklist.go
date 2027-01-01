package server

import (
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/zakonet/FragPanel/internal/instance"
	"github.com/zakonet/FragPanel/internal/syscheck"
)

// --- Friendly (human-readable) errors -------------------------------------
//
// Raw Go/OS errors ("listen tcp :27015: bind: address already in use") mean
// little to panel users. classifyError maps the failures users actually hit
// to a stable machine-readable code plus a Chinese, actionable message and
// repair hint. The JSON shape keeps the existing "error" field (now the
// Chinese message with the hint appended, since the frontend displays it
// verbatim) and adds "code", "hint" and "detail" (the raw error) fields;
// older frontends simply ignore the extra fields.

type friendlyError struct {
	Code    string
	Message string
	Hint    string
}

// classifyError categorises err. context names the operation that failed
// ("rcon", "steamcmd", or "") so generic network errors can be phrased for
// the right subsystem.
func classifyError(err error, context string) friendlyError {
	if err == nil {
		return friendlyError{Code: "error", Message: "未知错误"}
	}
	raw := err.Error()
	lower := strings.ToLower(raw)
	contains := func(parts ...string) bool {
		for _, part := range parts {
			if strings.Contains(lower, part) {
				return true
			}
		}
		return false
	}
	switch {
	case contains("address already in use", "only one usage of each socket address"):
		return friendlyError{
			Code:    "port_in_use",
			Message: "端口已被占用，无法启动",
			Hint:    "先停掉占用该端口的程序（可用 sudo ss -ltnup 查看占用者），或在实例配置中换一个游戏端口；面板端口冲突时修改环境变量 FRAGPANEL_PORT 后重启面板",
		}
	case contains("no space left on device", "free on disk", "磁盘空间不足"):
		return friendlyError{
			Code:    "disk_full",
			Message: "磁盘空间不足",
			Hint:    "清理无用文件或为数据目录所在文件系统扩容；CS2 服务器文件建议预留至少 80 GB，可用 df -h 查看剩余空间",
		}
	case contains("ld-linux.so.2", "32 位运行库", "32位运行库", "exec format error"):
		return friendlyError{
			Code:    "missing_32bit_libs",
			Message: "缺少 SteamCMD 所需的 32 位运行库",
			Hint:    "Debian/Ubuntu 执行 sudo apt update && sudo apt install -y lib32gcc-s1 lib32stdc++6；Fedora/RHEL 执行 sudo dnf install -y glibc.i686 libstdc++.i686，安装后重试",
		}
	case errors.Is(err, fs.ErrPermission) || contains("permission denied", "operation not permitted", "read-only file system", "cannot write there"):
		return friendlyError{
			Code:    "permission_denied",
			Message: "权限不足，面板无法写入目标目录",
			Hint:    "把实例目录放在面板数据目录下（如 /var/lib/fragpanel/<名称>），或将目录 chown 给面板服务用户并添加 systemd ReadWritePaths（systemctl edit fragpanel）后重启面板",
		}
	case contains("connection refused", "actively refused"):
		if context == "rcon" || contains("rcon") {
			return friendlyError{
				Code:    "rcon_unreachable",
				Message: "RCON 连接被拒绝，服务器可能尚未完全启动",
				Hint:    "确认实例正在运行且已加载地图，检查实例配置中的 RCON 密码与游戏端口是否正确，稍等片刻再重试",
			}
		}
		return friendlyError{
			Code:    "connection_refused",
			Message: "连接被拒绝，目标服务可能未启动",
			Hint:    "确认目标服务正在运行、端口填写正确，并检查防火墙或云安全组是否放行",
		}
	case contains("i/o timeout", "deadline exceeded", "timed out", "no such host", "network is unreachable", "connection reset"):
		return friendlyError{
			Code:    "network_unreachable",
			Message: "网络连接失败或超时",
			Hint:    "检查服务器的网络与 DNS 设置；若使用代理或防火墙，确认已放行 Steam / GitHub 的 HTTPS 访问后重试",
		}
	case errors.Is(err, exec.ErrNotFound) || contains("executable file not found", "no cs2 executable", "executable is a directory"):
		return friendlyError{
			Code:    "executable_not_found",
			Message: "找不到可执行文件，服务器文件可能尚未安装完整",
			Hint:    "先在实例页面执行「安装/更新文件」下载 CS2 服务端，或检查实例配置中的可执行文件路径是否正确",
		}
	case contains("name and dir are required"):
		return friendlyError{Code: "invalid_request", Message: "实例名称和目录不能为空", Hint: "填写名称与安装目录后重试"}
	case contains("port must be between"):
		return friendlyError{Code: "invalid_request", Message: "端口号无效", Hint: "端口需在 1 到 65535 之间，CS2 游戏端口常用 27015"}
	case context == "steamcmd":
		return friendlyError{
			Code:    "steamcmd_failed",
			Message: "SteamCMD 操作失败",
			Hint:    "检查网络连接与磁盘剩余空间，确认已安装 32 位运行库后，在 SteamCMD 页面重新安装或重试更新",
		}
	case context == "rcon":
		return friendlyError{
			Code:    "rcon_failed",
			Message: "RCON 命令执行失败",
			Hint:    "确认实例正在运行、RCON 密码正确，查看实例日志排查后重试",
		}
	default:
		return friendlyError{Code: "error", Message: raw}
	}
}

// friendlyMessage renders a classified error as one display string for
// places that only carry a message (e.g. SteamCMD install status).
func friendlyMessage(err error, context string) string {
	friendly := classifyError(err, context)
	if friendly.Hint == "" || friendly.Message == err.Error() {
		return friendly.Message
	}
	return friendly.Message + "。建议：" + friendly.Hint + "。（原始错误：" + err.Error() + "）"
}

// writeFriendlyError writes {"error", "code", "hint", "detail"} JSON. The
// "error" field stays a single human-readable string for frontend
// compatibility; code/hint/detail are additive.
func writeFriendlyError(w http.ResponseWriter, status int, err error, context string) {
	friendly := classifyError(err, context)
	message := friendly.Message
	if friendly.Hint != "" && friendly.Message != err.Error() {
		message += "。建议：" + friendly.Hint
	}
	body := map[string]string{"error": message, "code": friendly.Code}
	if friendly.Hint != "" {
		body["hint"] = friendly.Hint
	}
	if err.Error() != message {
		body["detail"] = err.Error()
	}
	writeJSON(w, status, body)
}

// writeCodedError is writeFriendlyError for errors constructed on the spot
// with a known code and hint.
func writeCodedError(w http.ResponseWriter, status int, code, message, hint string) {
	body := map[string]string{"error": message, "code": code}
	if hint != "" {
		body["error"] = message + "。建议：" + hint
		body["hint"] = hint
	}
	writeJSON(w, status, body)
}

// forceRequested reports whether the client asked to bypass a short-TTL
// cache via ?force=1 (also true/yes). Existing callers send nothing and
// keep the cached behaviour.
func forceRequested(r *http.Request) bool {
	switch strings.ToLower(strings.TrimSpace(r.URL.Query().Get("force"))) {
	case "1", "true", "yes":
		return true
	}
	return false
}

// --- Checklist result cache ------------------------------------------------
//
// Building the checklist stats files, probes UDP ports and walks instance
// config; the page polls it on open/refresh only, so a short TTL coalesces
// multi-tab and double-click bursts. ?force=1 bypasses, and mutations in
// setup/steamcmd invalidate explicitly. The Server struct lives in
// server.go, so cache state is a package registry keyed by *Server (same
// pattern as metrics.go).

const checklistCacheTTL = 10 * time.Second

type checklistCacheEntry struct {
	mu      sync.Mutex
	items   []checklistItem
	expires time.Time
}

var checklistCaches sync.Map // *Server -> *checklistCacheEntry

func (s *Server) checklistCache() *checklistCacheEntry {
	entry, _ := checklistCaches.LoadOrStore(s, &checklistCacheEntry{})
	return entry.(*checklistCacheEntry)
}

// invalidateChecklistCache drops the cached checklist after a mutation that
// changes its inputs (instance setup, SteamCMD install).
func (s *Server) invalidateChecklistCache() {
	entry := s.checklistCache()
	entry.mu.Lock()
	entry.items = nil
	entry.expires = time.Time{}
	entry.mu.Unlock()
}

func (s *Server) checklistItemsCached(force bool) []checklistItem {
	entry := s.checklistCache()
	entry.mu.Lock()
	defer entry.mu.Unlock()
	if !force && entry.items != nil && time.Now().Before(entry.expires) {
		return append([]checklistItem{}, entry.items...)
	}
	items := s.checklistItems()
	entry.items = items
	entry.expires = time.Now().Add(checklistCacheTTL)
	return append([]checklistItem{}, items...)
}

type checklistItem struct {
	ID     string `json:"id"`
	Label  string `json:"label"`
	Status string `json:"status"`
	Detail string `json:"detail"`
	Hint   string `json:"hint"`
	// FixCommands holds copy-pasteable repair commands for warn/fail
	// items. Lines starting with "#" are explanations, not commands.
	// Omitted entirely for ok items.
	FixCommands []string `json:"fixCommands,omitempty"`
}

func diskChecklistStatus(freeBytes uint64, known bool) (string, string) {
	if !known {
		return "warn", "无法检测该平台上的数据目录剩余空间。"
	}
	freeGB := float64(freeBytes) / (1024 * 1024 * 1024)
	detail := fmt.Sprintf("剩余空间 %.1f GB。", freeGB)
	if freeGB < 20 {
		return "fail", detail + "磁盘空间不足，安装或运行 CS2 服务器可能失败。"
	}
	if freeGB < 80 {
		return "warn", detail + "建议预留至少 80 GB 用于 CS2 服务器文件和更新。"
	}
	return "ok", detail
}

func (s *Server) checklist(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"items": s.checklistItemsCached(forceRequested(r))})
}

// libICUSearchDirs are the usual library directories checked for a
// libicu shared object. A variable so tests can point it elsewhere.
var libICUSearchDirs = []string{
	"/usr/lib/x86_64-linux-gnu",
	"/lib/x86_64-linux-gnu",
	"/usr/lib64",
	"/usr/lib",
	"/usr/local/lib",
}

// findLibICU returns the first libicu*.so* found, or "".
func findLibICU() string {
	for _, dir := range libICUSearchDirs {
		matches, err := filepath.Glob(filepath.Join(dir, "libicu*.so*"))
		if err == nil && len(matches) > 0 {
			sort.Strings(matches)
			return matches[0]
		}
	}
	return ""
}

// checklistItems builds the 10 deployment checklist entries. Shared by
// the checklist endpoint and the self-check report so both always agree.
func (s *Server) checklistItems() []checklistItem {
	items := s.manager.List()
	result := make([]checklistItem, 0, 10)
	archDetail := runtime.GOOS + "/" + runtime.GOARCH
	archStatus := "warn"
	if (runtime.GOOS == "linux" || runtime.GOOS == "windows") && runtime.GOARCH == "amd64" {
		archStatus = "ok"
	}
	archItem := checklistItem{
		ID: "os_arch", Label: "操作系统与架构", Status: archStatus,
		Detail: archDetail, Hint: statusHint(archStatus, "CS2 专用服务器需要 x86_64（amd64）环境。"),
	}
	if archStatus != "ok" {
		archItem.FixCommands = []string{"# CS2 专用服务器需要 linux/amd64 或 windows/amd64 环境，当前架构无法运行，请更换主机"}
	}
	result = append(result, archItem)

	libsStatus, libsDetail, libsHint := "warn", "32 位运行库检测仅适用于 Linux/amd64。", "此平台不适用 Linux/amd64 的 SteamCMD 32 位加载器检测。"
	if runtime.GOOS == "linux" && runtime.GOARCH == "amd64" {
		if syscheck.Missing32BitLoader() {
			libsStatus, libsDetail, libsHint = "fail", "缺少 SteamCMD 所需的 32 位动态加载器。", syscheck.Hint32BitLibs
		} else {
			libsStatus, libsDetail, libsHint = "ok", "已检测到 SteamCMD 所需的 32 位动态加载器。", ""
		}
	}
	libsItem := checklistItem{ID: "libs32", Label: "32 位运行库", Status: libsStatus, Detail: libsDetail, Hint: libsHint}
	if libsStatus == "fail" {
		libsItem.FixCommands = []string{
			"sudo apt update && sudo apt install -y lib32gcc-s1 lib32stdc++6",
			"sudo dnf install -y glibc.i686 libstdc++.i686",
			"# Arch: 先在 /etc/pacman.conf 启用 multilib，再执行 sudo pacman -Sy lib32-gcc-libs",
		}
	}
	result = append(result, libsItem)

	// CounterStrikeSharp runs on .NET, which needs libicu for
	// globalization; without it the plugin host fails to load even
	// though MetaMod and the game server start fine.
	icuStatus, icuDetail, icuHint := "warn", "libicu 检测仅适用于 Linux。", "CounterStrikeSharp（.NET）需要 libicu；此平台请按发行版方式确认已安装。"
	if runtime.GOOS == "linux" {
		if path := findLibICU(); path != "" {
			icuStatus, icuDetail, icuHint = "ok", "已检测到 libicu："+path+"（CounterStrikeSharp 依赖）。", ""
		} else {
			icuStatus = "warn"
			icuDetail = "未检测到 libicu，CounterStrikeSharp（.NET 插件框架）将无法加载。"
			icuHint = "Debian/Ubuntu 执行 sudo apt update && sudo apt install -y libicu-dev；Fedora/RHEL 执行 sudo dnf install -y libicu；Arch 执行 sudo pacman -Sy icu。只用 MetaMod 或不用插件时可忽略。"
		}
	}
	icuItem := checklistItem{ID: "libicu", Label: "libicu（CounterStrikeSharp 依赖）", Status: icuStatus, Detail: icuDetail, Hint: icuHint}
	if icuStatus != "ok" && runtime.GOOS == "linux" {
		icuItem.FixCommands = []string{
			"sudo apt update && sudo apt install -y libicu-dev",
			"sudo dnf install -y libicu",
			"sudo pacman -Sy --noconfirm icu",
		}
	}
	result = append(result, icuItem)

	steam := s.steamStatus()
	steamPath := steam.Path
	if !steam.Installed {
		// A system package or an instance-level custom path also counts.
		if path, err := exec.LookPath("steamcmd"); err == nil {
			steamPath = path
		} else {
			for _, item := range items {
				if item.SteamCMDPath == "" || item.SteamCMDPath == "steamcmd" {
					continue
				}
				if info, err := os.Stat(item.SteamCMDPath); err == nil && info.Mode().IsRegular() {
					steamPath = item.SteamCMDPath
					break
				}
			}
		}
	}
	steamStatus, steamDetail, steamHint := "warn", "尚未安装 SteamCMD。", "前往面板的 SteamCMD 页面一键安装。"
	if steamPath != "" {
		steamStatus, steamDetail, steamHint = "ok", "已安装："+steamPath, ""
	}
	steamItem := checklistItem{ID: "steamcmd", Label: "SteamCMD", Status: steamStatus, Detail: steamDetail, Hint: steamHint}
	if steamStatus != "ok" {
		steamItem.FixCommands = []string{
			"# 推荐：在面板的 SteamCMD 页面一键安装",
			"# 或手动安装 SteamCMD 后，在实例配置中填写其路径（Debian/Ubuntu 需先启用 non-free 源再 apt install steamcmd）",
		}
	}
	result = append(result, steamItem)

	free, known := syscheck.FreeBytes(s.dataDir)
	diskStatus, diskDetail := diskChecklistStatus(free, known)
	diskDetail = "数据目录 " + s.dataDir + "：" + diskDetail
	diskHint := ""
	if !known {
		diskHint = "请在系统层面确认数据目录所在文件系统的剩余空间。"
	} else if diskStatus != "ok" {
		diskHint = "请清理磁盘或为数据目录扩容。"
	}
	diskItem := checklistItem{ID: "disk", Label: "磁盘空间", Status: diskStatus, Detail: diskDetail, Hint: diskHint}
	if diskStatus != "ok" {
		diskItem.FixCommands = []string{
			"df -h",
			"du -sh " + s.dataDir + "/* 2>/dev/null | sort -h | tail",
			"# 清理无用文件或为数据目录所在文件系统扩容，CS2 服务器建议预留至少 80 GB",
		}
	}
	result = append(result, diskItem)

	instanceStatus, instanceDetail, instanceHint := "warn", "尚未创建服务器实例。", "使用快速创建向导建立第一个实例。"
	if len(items) > 0 {
		instanceStatus, instanceDetail, instanceHint = "ok", fmt.Sprintf("已配置 %d 个实例。", len(items)), ""
	}
	instanceItem := checklistItem{ID: "instances", Label: "服务器实例", Status: instanceStatus, Detail: instanceDetail, Hint: instanceHint}
	if instanceStatus != "ok" {
		instanceItem.FixCommands = []string{"# 使用面板的快速创建向导建立第一个实例"}
	}
	result = append(result, instanceItem)

	gsltSet, rconSet := false, false
	for _, item := range items {
		gsltSet = gsltSet || strings.TrimSpace(item.GSLT) != ""
		rconSet = rconSet || item.RCONPassword != ""
	}
	gsltStatus, gsltDetail, gsltHint := "warn", "没有实例配置 GSLT。", "前往 https://steamcommunity.com/dev/managegameservers 申请 App ID 730 的 GSLT 并填入实例配置，否则服务器不会出现在浏览器列表。"
	if gsltSet {
		gsltStatus, gsltDetail, gsltHint = "ok", "至少一个实例已配置 GSLT。", ""
	}
	gsltItem := checklistItem{ID: "gslt", Label: "游戏服务器登录令牌", Status: gsltStatus, Detail: gsltDetail, Hint: gsltHint}
	if gsltStatus != "ok" {
		gsltItem.FixCommands = []string{"# 前往 https://steamcommunity.com/dev/managegameservers 申请 App ID 730 的 GSLT 后填入实例配置"}
	}
	result = append(result, gsltItem)

	rconStatus, rconDetail, rconHint := "warn", "没有实例配置 RCON 密码。", "在实例配置或快速创建向导中设置 RCON 密码，否则面板无法发送命令。"
	if rconSet {
		rconStatus, rconDetail, rconHint = "ok", "至少一个实例已配置 RCON 密码。", ""
	}
	rconItem := checklistItem{ID: "rcon", Label: "RCON 密码", Status: rconStatus, Detail: rconDetail, Hint: rconHint}
	if rconStatus != "ok" {
		rconItem.FixCommands = []string{"# 在实例配置或快速创建向导中设置 RCON 密码"}
	}
	result = append(result, rconItem)

	seenPorts := make(map[int]bool, len(items))
	ports := make([]int, 0, len(items))
	for _, item := range items {
		if !seenPorts[item.Port] {
			seenPorts[item.Port] = true
			ports = append(ports, item.Port)
		}
	}
	sort.Ints(ports)

	portStatus, portDetail := checkInstancePorts(items)
	portHint := "请确保每个实例使用独立的游戏端口；运行中的实例应由 CS2 服务端监听对应端口。"
	if portStatus == "ok" {
		portHint = ""
	}
	portsItem := checklistItem{ID: "ports", Label: "游戏端口", Status: portStatus, Detail: portDetail, Hint: portHint}
	if portStatus != "ok" {
		checkPorts := ports
		if len(checkPorts) == 0 {
			checkPorts = []int{27015}
		}
		for _, port := range checkPorts {
			portsItem.FixCommands = append(portsItem.FixCommands,
				"sudo ss -ltnup | grep :"+strconv.Itoa(port))
		}
		portsItem.FixCommands = append(portsItem.FixCommands,
			"# 端口被占用时：停掉占用程序，或在实例配置中换一个游戏端口",
			"# 面板端口冲突时：修改环境变量 FRAGPANEL_PORT 后重启面板服务")
	}
	result = append(result, portsItem)
	portText := "27015"
	if len(ports) > 0 {
		values := make([]string, 0, len(ports))
		for _, port := range ports {
			values = append(values, strconv.Itoa(port))
		}
		portText = strings.Join(values, ", ")
	}
	firewallHint := "请手动确认已开放 " + panelPort() + "/tcp（面板）以及实例游戏端口 " + portText + " 的 UDP 和 TCP。面板无法自动检测云厂商安全组或本机防火墙。"
	firewallItem := checklistItem{ID: "firewall", Label: "防火墙与安全组", Status: "warn", Detail: "防火墙和云安全组状态无法从面板可靠检测。", Hint: firewallHint}
	firewallPorts := ports
	if len(firewallPorts) == 0 {
		firewallPorts = []int{27015}
	}
	ufw := []string{"sudo ufw allow " + panelPort() + "/tcp"}
	firewalld := "sudo firewall-cmd --permanent --add-port=" + panelPort() + "/tcp"
	for _, port := range firewallPorts {
		ufw = append(ufw,
			"sudo ufw allow "+strconv.Itoa(port)+"/udp",
			"sudo ufw allow "+strconv.Itoa(port)+"/tcp")
		firewalld += " --add-port=" + strconv.Itoa(port) + "/udp --add-port=" + strconv.Itoa(port) + "/tcp"
	}
	firewalld += " && sudo firewall-cmd --reload"
	firewallItem.FixCommands = append(ufw,
		"# firewalld（Fedora/RHEL）改用：",
		firewalld,
		"# 云服务器还需在云厂商控制台的安全组中放行同样的端口")
	result = append(result, firewallItem)

	return result
}

// panelPort extracts the panel listen port from FRAGPANEL_ADDR so the
// firewall hint matches a custom FRAGPANEL_PORT install.
func panelPort() string {
	addr := os.Getenv("FRAGPANEL_ADDR")
	if index := strings.LastIndex(addr, ":"); index >= 0 {
		if port, err := strconv.Atoi(addr[index+1:]); err == nil && port >= 1 && port <= 65535 {
			return strconv.Itoa(port)
		}
	}
	return "8080"
}

func statusHint(status, hint string) string {
	if status == "ok" {
		return ""
	}
	return hint
}

func checkInstancePorts(items []instance.Instance) (string, string) {
	if len(items) == 0 {
		return "warn", "没有实例可供检测。"
	}
	counts := make(map[int]int, len(items))
	for _, item := range items {
		counts[item.Port]++
	}
	duplicates := make([]int, 0)
	for port, count := range counts {
		if count > 1 {
			duplicates = append(duplicates, port)
		}
	}
	sort.Ints(duplicates)
	duplicateSet := make(map[int]bool, len(duplicates))
	for _, port := range duplicates {
		duplicateSet[port] = true
	}
	parts := make([]string, 0, len(items))
	status := "ok"
	for _, item := range items {
		var bindErr error
		if item.Port >= 1 && item.Port <= 65535 {
			conn, err := net.ListenPacket("udp", ":"+strconv.Itoa(item.Port))
			bindErr = err
			if err == nil {
				_ = conn.Close()
			}
		}
		var state string
		switch {
		case duplicateSet[item.Port]:
			state, status = "端口重复", "fail"
		case item.Port < 1 || item.Port > 65535:
			state, status = "端口号无效", "fail"
		default:
			if bindErr == nil {
				if item.Active() {
					state = "运行中但端口可绑定（服务端可能未监听）"
					if status != "fail" {
						status = "warn"
					}
				} else {
					state = "可绑定"
				}
			} else if item.Active() {
				state = "运行中且端口已占用（预期）"
			} else {
				state, status = "被其它程序占用", "fail"
			}
		}
		parts = append(parts, fmt.Sprintf("%s（%d/udp）：%s", item.Name, item.Port, state))
	}
	return status, strings.Join(parts, "；")
}
