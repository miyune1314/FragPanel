package server

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// updateCheckResult is the JSON contract for GET /api/update/check.
// The frontend depends on these exact field names.
type updateCheckResult struct {
	Current         string `json:"current"`
	Latest          string `json:"latest"`
	UpdateAvailable bool   `json:"updateAvailable"`
	ReleaseURL      string `json:"releaseUrl"`
	CheckedAt       string `json:"checkedAt"`
	Error           string `json:"error,omitempty"`
	// Code/Hint classify a failed check for the UI; additive fields,
	// older frontends ignore them.
	Code string `json:"code,omitempty"`
	Hint string `json:"hint,omitempty"`
}

// githubLatestReleaseURL is a variable so tests can point it at an
// httptest mock instead of the real GitHub API.
var githubLatestReleaseURL = "https://api.github.com/repos/zakonet/FragPanel/releases/latest"

const (
	updateCacheTTL        = time.Hour
	updateCacheFailureTTL = 5 * time.Minute
	updateCheckTimeout    = 5 * time.Second
	// updateForceMinInterval rate-limits ?force=1 so the bypass cannot
	// be turned into a GitHub API hammer.
	updateForceMinInterval = 30 * time.Second
)

// Package-level cache: the version is fixed for the life of the process,
// so one cached result serves every request. Failures are cached briefly
// too, so a broken network cannot be turned into a GitHub API hammer.
var updateCache struct {
	mu        sync.Mutex
	result    *updateCheckResult
	expires   time.Time
	checkedAt time.Time
}

func (s *Server) updateCheck(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, checkForUpdateForce(forceRequested(r)))
}

// checkForUpdate never fails hard: network or API problems come back in
// the Error field with UpdateAvailable=false, so the panel UI can show a
// quiet notice instead of an error page.
func checkForUpdate() updateCheckResult { return checkForUpdateForce(false) }

// checkForUpdateForce additionally honours ?force=1: it bypasses the TTL
// cache, but never re-checks more often than updateForceMinInterval.
func checkForUpdateForce(force bool) updateCheckResult {
	updateCache.mu.Lock()
	defer updateCache.mu.Unlock()
	if updateCache.result != nil && time.Now().Before(updateCache.expires) {
		if !force || time.Since(updateCache.checkedAt) < updateForceMinInterval {
			return *updateCache.result
		}
	}
	result, ok := fetchLatestRelease()
	ttl := updateCacheTTL
	if !ok {
		ttl = updateCacheFailureTTL
	}
	cached := result
	updateCache.result = &cached
	updateCache.checkedAt = time.Now()
	updateCache.expires = updateCache.checkedAt.Add(ttl)
	return result
}

// fetchLatestRelease queries GitHub and builds the result. The bool
// reports whether the lookup itself succeeded (for cache TTL choice);
// a dev build still counts as a successful lookup.
func fetchLatestRelease() (updateCheckResult, bool) {
	result := updateCheckResult{
		Current:   version,
		CheckedAt: time.Now().UTC().Format(time.RFC3339),
	}
	client := &http.Client{Timeout: updateCheckTimeout}
	req, err := http.NewRequest(http.MethodGet, githubLatestReleaseURL, nil)
	if err != nil {
		result.Error = "无法构造更新检查请求：" + err.Error()
		result.Code, result.Hint = "update_check_failed", "请稍后重试；若持续失败，检查面板的网络与代理设置"
		return result, false
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "FragPanel/"+version)
	resp, err := client.Do(req)
	if err != nil {
		result.Error = "无法连接 GitHub 检查更新，请检查服务器网络或代理设置后重试（原始错误：" + err.Error() + "）"
		result.Code, result.Hint = "network_unreachable", "确认服务器可访问 api.github.com（HTTPS），或配置代理后重试"
		return result, false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		result.Error = fmt.Sprintf("GitHub 更新检查失败（HTTP %d），请稍后重试", resp.StatusCode)
		result.Code, result.Hint = "update_check_failed", "GitHub 接口暂时不可用或触发限流，稍后重新检查即可，不影响面板使用"
		return result, false
	}
	var release struct {
		TagName string `json:"tag_name"`
		HTMLURL string `json:"html_url"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&release); err != nil {
		result.Error = "无法解析 GitHub 发布信息：" + err.Error()
		return result, false
	}
	latest := strings.TrimPrefix(strings.TrimSpace(release.TagName), "v")
	if latest == "" {
		result.Error = "GitHub 发布信息缺少版本号"
		return result, false
	}
	result.Latest = latest
	result.ReleaseURL = release.HTMLURL
	if _, _, ok := parseVersion(version); !ok {
		// Dev (or otherwise unversioned) build: report the latest
		// release for reference but never claim an update is pending.
		result.Error = "当前为开发版（" + version + "），无法与最新发布版比较"
		return result, true
	}
	cmp, ok := compareVersions(latest, version)
	if !ok {
		result.Error = "无法比较版本号：" + version + " 与 " + latest
		return result, true
	}
	result.UpdateAvailable = cmp > 0
	return result, true
}

// parseVersion parses "v1.2.3", "1.2" or "1.2.3-beta1" into numeric
// segments plus a prerelease suffix ("" for a final release).
func parseVersion(v string) (segments []int, prerelease string, ok bool) {
	v = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(v), "v"))
	if v == "" {
		return nil, "", false
	}
	if i := strings.Index(v, "+"); i >= 0 {
		v = v[:i] // build metadata does not affect ordering
	}
	if i := strings.Index(v, "-"); i >= 0 {
		prerelease = v[i+1:]
		v = v[:i]
		if prerelease == "" {
			return nil, "", false
		}
	}
	parts := strings.Split(v, ".")
	segments = make([]int, 0, len(parts))
	for _, part := range parts {
		n, err := strconv.Atoi(part)
		if err != nil || n < 0 {
			return nil, "", false
		}
		segments = append(segments, n)
	}
	return segments, prerelease, true
}

// compareVersions returns -1, 0 or 1 as a is older than, equal to or
// newer than b. ok=false when either side is not a parseable version
// (e.g. "dev"). A prerelease sorts before the same final release.
func compareVersions(a, b string) (int, bool) {
	aSeg, aPre, aOK := parseVersion(a)
	bSeg, bPre, bOK := parseVersion(b)
	if !aOK || !bOK {
		return 0, false
	}
	length := len(aSeg)
	if len(bSeg) > length {
		length = len(bSeg)
	}
	for i := 0; i < length; i++ {
		var av, bv int
		if i < len(aSeg) {
			av = aSeg[i]
		}
		if i < len(bSeg) {
			bv = bSeg[i]
		}
		if av != bv {
			if av < bv {
				return -1, true
			}
			return 1, true
		}
	}
	switch {
	case aPre == bPre:
		return 0, true
	case aPre == "":
		return 1, true // final > prerelease
	case bPre == "":
		return -1, true
	case aPre < bPre:
		return -1, true
	default:
		return 1, true
	}
}
