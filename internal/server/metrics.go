package server

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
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
	"github.com/zakonet/FragPanel/internal/rcon"
)

// Performance metrics for instances and the host.
//
// Samples are taken on demand when the metrics endpoint is polled and kept
// in a small in-memory ring buffer per instance (last metricsRingCapacity
// points). A background sampler also records every running instance every
// metricsSampleInterval into metrics-history.jsonl in the data directory,
// pruned to the configured retention (default 3 days, selectable
// 1/3/7/30), so history charts survive panel restarts. Process CPU/memory come from /proc on Linux; on other platforms
// (or when /proc is unreadable) they degrade to zero. Tick rate and player
// count are best-effort via a short-timeout RCON "stats" call and are
// omitted when unavailable.
//
// The Server struct lives in server.go, so per-server metric state is kept
// in a package-level registry keyed by the Server pointer.

const (
	metricsRingCapacity = 120
	// userHZ is the Linux USER_HZ tick rate used by /proc/<pid>/stat
	// utime/stime. It is 100 on effectively all Linux architectures.
	metricsUserHZ = 100.0
	// metricsRCONTimeout bounds the best-effort stats call so a hung
	// server cannot stall the metrics endpoint.
	metricsRCONTimeout = 800 * time.Millisecond
	// metricsRCONCacheTTL reuses the last tick/player reading for rapid
	// polls instead of issuing an RCON call per request.
	metricsRCONCacheTTL = 4 * time.Second
	// systemMetricsCacheTTL coalesces rapid/multi-tab polls of the host
	// metrics (the UI polls every 5s); ?force=1 bypasses.
	systemMetricsCacheTTL = 2 * time.Second
	// diskUsageCacheTTL avoids forking df(1) on every poll; disk usage
	// changes slowly.
	diskUsageCacheTTL = 30 * time.Second
	// instanceSampleMinInterval dedupes instance sampling when several
	// tabs poll at once, so the ring buffer keeps a sane cadence and
	// RCON is not hit per tab. ?force=1 bypasses.
	instanceSampleMinInterval = time.Second
	// metricsSampleInterval is the background history sampling cadence.
	metricsSampleInterval = 30 * time.Second
	// metricsHistoryMaxPoints caps points returned for history ranges;
	// longer ranges are bucket-averaged down to this many.
	metricsHistoryMaxPoints = 360
	metricsHistoryFile      = "metrics-history.jsonl"
)

type metricSample struct {
	At          time.Time `json:"at"`
	CPUPercent  float64   `json:"cpuPercent"`
	MemoryBytes uint64    `json:"memoryBytes"`
	TickRate    *float64  `json:"tickRate,omitempty"`
	Players     *int      `json:"players,omitempty"`
}

// sampleRing is a fixed-capacity ring buffer of metric samples, oldest
// first when snapshotted.
type sampleRing struct {
	buf  []metricSample
	next int
	full bool
}

func newSampleRing(capacity int) *sampleRing {
	if capacity < 1 {
		capacity = 1
	}
	return &sampleRing{buf: make([]metricSample, capacity)}
}

func (r *sampleRing) push(sample metricSample) {
	r.buf[r.next] = sample
	r.next = (r.next + 1) % len(r.buf)
	if r.next == 0 {
		r.full = true
	}
}

func (r *sampleRing) snapshot() []metricSample {
	if !r.full {
		return append([]metricSample{}, r.buf[:r.next]...)
	}
	out := make([]metricSample, 0, len(r.buf))
	out = append(out, r.buf[r.next:]...)
	out = append(out, r.buf[:r.next]...)
	return out
}

type procReading struct {
	pid   int
	ticks uint64
	at    time.Time
}

type sysCPUReading struct {
	total uint64
	idle  uint64
	at    time.Time
}

type rconStatsCache struct {
	tickRate *float64
	players  *int
	at       time.Time
}

type metricsState struct {
	mu          sync.Mutex
	histMu      sync.Mutex
	rings       map[string]*sampleRing
	lastProc    map[string]procReading
	lastRCON    map[string]rconStatsCache
	lastSys     *sysCPUReading
	lastSample  map[string]time.Time
	sysCache    map[string]any
	sysCacheAt  time.Time
	diskTotal   uint64
	diskUsed    uint64
	diskOK      bool
	diskCacheAt time.Time
}

// metricsStates maps *Server -> *metricsState.
var metricsStates sync.Map

func (s *Server) metrics() *metricsState {
	state, _ := metricsStates.LoadOrStore(s, &metricsState{
		rings:      make(map[string]*sampleRing),
		lastProc:   make(map[string]procReading),
		lastRCON:   make(map[string]rconStatsCache),
		lastSample: make(map[string]time.Time),
	})
	return state.(*metricsState)
}

// procRoot is a variable so tests can point it at fixtures.
var procRoot = "/proc"

func readProcFile(name string) (string, bool) {
	if runtime.GOOS != "linux" {
		return "", false
	}
	data, err := os.ReadFile(filepath.Join(procRoot, name))
	if err != nil {
		return "", false
	}
	return string(data), true
}

// parseProcPIDStat extracts utime+stime (clock ticks) and RSS (pages) from
// the contents of /proc/<pid>/stat. The comm field in parentheses may
// contain spaces and parentheses, so fields are counted from the last ')'.
func parseProcPIDStat(content string) (ticks uint64, rssPages int64, ok bool) {
	closeParen := strings.LastIndex(content, ")")
	if closeParen < 0 {
		return 0, 0, false
	}
	// Fields after comm start at field 3 (state). utime is field 14,
	// stime field 15, rss field 24.
	fields := strings.Fields(content[closeParen+1:])
	if len(fields) < 22 {
		return 0, 0, false
	}
	utime, err1 := strconv.ParseUint(fields[11], 10, 64)
	stime, err2 := strconv.ParseUint(fields[12], 10, 64)
	rss, err3 := strconv.ParseInt(fields[21], 10, 64)
	if err1 != nil || err2 != nil || err3 != nil {
		return 0, 0, false
	}
	return utime + stime, rss, true
}

// parseProcStatCPU extracts total and idle jiffies from the aggregate "cpu"
// line of /proc/stat.
func parseProcStatCPU(content string) (total, idle uint64, ok bool) {
	for _, line := range strings.Split(content, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 5 || fields[0] != "cpu" {
			continue
		}
		for i, field := range fields[1:] {
			value, err := strconv.ParseUint(field, 10, 64)
			if err != nil {
				return 0, 0, false
			}
			total += value
			// idle is the 4th value, iowait the 5th; both count as idle.
			if i == 3 || i == 4 {
				idle += value
			}
		}
		return total, idle, total > 0
	}
	return 0, 0, false
}

// parseMemInfo extracts MemTotal and MemAvailable (bytes) from
// /proc/meminfo. MemAvailable falls back to MemFree on old kernels.
func parseMemInfo(content string) (total, available uint64, ok bool) {
	var free uint64
	for _, line := range strings.Split(content, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		value, err := strconv.ParseUint(fields[1], 10, 64)
		if err != nil {
			continue
		}
		// Values are in kB unless a different unit is stated.
		if len(fields) >= 3 && strings.EqualFold(fields[2], "kB") {
			value *= 1024
		}
		switch fields[0] {
		case "MemTotal:":
			total = value
		case "MemAvailable:":
			available = value
		case "MemFree:":
			free = value
		}
	}
	if available == 0 {
		available = free
	}
	return total, available, total > 0
}

// parseProcUptime extracts the first field of /proc/uptime (seconds).
func parseProcUptime(content string) (float64, bool) {
	fields := strings.Fields(content)
	if len(fields) == 0 {
		return 0, false
	}
	value, err := strconv.ParseFloat(fields[0], 64)
	return value, err == nil && value >= 0
}

// cpuPercentBetween computes busy percentage between two /proc/stat
// readings.
func cpuPercentBetween(prevTotal, prevIdle, total, idle uint64) float64 {
	if total <= prevTotal {
		return 0
	}
	deltaTotal := float64(total - prevTotal)
	deltaIdle := float64(0)
	if idle > prevIdle {
		deltaIdle = float64(idle - prevIdle)
	}
	percent := (deltaTotal - deltaIdle) / deltaTotal * 100
	if percent < 0 {
		return 0
	}
	if percent > 100 {
		return 100
	}
	return percent
}

// processCPUPercent converts a tick delta over an elapsed interval into a
// percentage of one core (multi-threaded processes may exceed 100).
func processCPUPercent(prevTicks, ticks uint64, elapsed time.Duration) float64 {
	if ticks <= prevTicks || elapsed <= 0 {
		return 0
	}
	cpuSeconds := float64(ticks-prevTicks) / metricsUserHZ
	percent := cpuSeconds / elapsed.Seconds() * 100
	if max := float64(runtime.NumCPU()) * 100; percent > max {
		percent = max
	}
	return percent
}

// parseStatsOutput extracts FPS (used as tick rate) and player count from
// the Source-engine RCON "stats" table:
//
//	CPU    In    Out   Uptime  Users   FPS    Players
//	12.34  1.2   3.4   100     5       64.00  5
func parseStatsOutput(output string) (tickRate *float64, players *int) {
	lines := strings.Split(output, "\n")
	for i, line := range lines {
		header := strings.Fields(line)
		fpsCol, playersCol := -1, -1
		for col, name := range header {
			switch strings.ToLower(name) {
			case "fps":
				fpsCol = col
			case "players":
				playersCol = col
			}
		}
		if fpsCol < 0 && playersCol < 0 {
			continue
		}
		for _, next := range lines[i+1:] {
			values := strings.Fields(next)
			if len(values) == 0 {
				continue
			}
			if fpsCol >= 0 && fpsCol < len(values) {
				if fps, err := strconv.ParseFloat(values[fpsCol], 64); err == nil && fps >= 0 {
					tickRate = &fps
				}
			}
			if playersCol >= 0 && playersCol < len(values) {
				if count, err := strconv.Atoi(values[playersCol]); err == nil && count >= 0 {
					players = &count
				}
			}
			return tickRate, players
		}
		return nil, nil
	}
	return nil, nil
}

// parseDFOutput extracts total and used bytes from `df -k -P <path>` output.
func parseDFOutput(output string) (total, used uint64, ok bool) {
	lines := strings.Split(strings.TrimSpace(output), "\n")
	if len(lines) < 2 {
		return 0, 0, false
	}
	fields := strings.Fields(lines[len(lines)-1])
	if len(fields) < 3 {
		return 0, 0, false
	}
	totalKB, err1 := strconv.ParseUint(fields[1], 10, 64)
	usedKB, err2 := strconv.ParseUint(fields[2], 10, 64)
	if err1 != nil || err2 != nil || totalKB == 0 {
		return 0, 0, false
	}
	return totalKB * 1024, usedKB * 1024, true
}

// diskUsage reports total/used bytes for the filesystem holding path via
// df(1); unavailable on Windows or when df fails.
func diskUsage(path string) (total, used uint64, ok bool) {
	if runtime.GOOS == "windows" {
		return 0, 0, false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "df", "-k", "-P", path).Output()
	if err != nil {
		return 0, 0, false
	}
	return parseDFOutput(string(out))
}

// diskUsageCached is diskUsage with a short TTL cache in metricsState.
func (s *Server) diskUsageCached(force bool) (uint64, uint64, bool) {
	state := s.metrics()
	state.mu.Lock()
	if !force && !state.diskCacheAt.IsZero() && time.Since(state.diskCacheAt) < diskUsageCacheTTL {
		total, used, ok := state.diskTotal, state.diskUsed, state.diskOK
		state.mu.Unlock()
		return total, used, ok
	}
	state.mu.Unlock()
	total, used, ok := diskUsage(s.dataDir)
	state.mu.Lock()
	state.diskTotal, state.diskUsed, state.diskOK, state.diskCacheAt = total, used, ok, time.Now()
	state.mu.Unlock()
	return total, used, ok
}

// sampleInstance takes one metric sample for a running instance and
// pushes it into the in-memory ring.
func (s *Server) sampleInstance(item instance.Instance) metricSample {
	id := item.ID
	state := s.metrics()
	now := time.Now()
	sample := metricSample{At: now}
	if content, ok := readProcFile(fmt.Sprintf("%d/stat", item.PID)); ok {
		if ticks, rssPages, parsed := parseProcPIDStat(content); parsed {
			if rssPages > 0 {
				sample.MemoryBytes = uint64(rssPages) * uint64(os.Getpagesize())
			}
			state.mu.Lock()
			if prev, seen := state.lastProc[id]; seen && prev.pid == item.PID {
				sample.CPUPercent = processCPUPercent(prev.ticks, ticks, now.Sub(prev.at))
			}
			state.lastProc[id] = procReading{pid: item.PID, ticks: ticks, at: now}
			state.mu.Unlock()
		}
	}
	sample.TickRate, sample.Players = s.instanceTickAndPlayers(id, item.Port, item.RCONPassword, now)
	if sample.Players == nil {
		sample.Players = item.Players
	}
	state.mu.Lock()
	ring := state.rings[id]
	if ring == nil {
		ring = newSampleRing(metricsRingCapacity)
		state.rings[id] = ring
	}
	ring.push(sample)
	state.lastSample[id] = now
	state.mu.Unlock()
	return sample
}

// metricsRangeDuration maps the ?range= query value to a look-back
// duration. "live" (or empty) serves the in-memory ring as before.
func metricsRangeDuration(value string) (time.Duration, bool) {
	switch value {
	case "", "live":
		return 0, true
	case "1h":
		return time.Hour, true
	case "6h":
		return 6 * time.Hour, true
	case "24h":
		return 24 * time.Hour, true
	case "3d":
		return 3 * 24 * time.Hour, true
	case "7d":
		return 7 * 24 * time.Hour, true
	case "30d":
		return 30 * 24 * time.Hour, true
	default:
		return 0, false
	}
}

// instanceMetrics handles GET /api/instances/{id}/metrics[?range=live|1h|6h|24h|3d|7d|30d].
func (s *Server) instanceMetrics(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	item, err := s.manager.Get(id)
	if err != nil {
		mapManagerError(w, err)
		return
	}
	rangeValue := r.URL.Query().Get("range")
	lookBack, ok := metricsRangeDuration(rangeValue)
	if !ok {
		writeError(w, http.StatusBadRequest, "range must be one of live, 1h, 6h, 24h, 3d, 7d, 30d")
		return
	}
	running := item.Status == "running" && item.PID > 0
	state := s.metrics()
	shouldSample := running
	if shouldSample && !forceRequested(r) {
		state.mu.Lock()
		if time.Since(state.lastSample[id]) < instanceSampleMinInterval {
			shouldSample = false // serve the ring as-is; skip a duplicate sample
		}
		state.mu.Unlock()
	}
	if shouldSample {
		s.sampleInstance(item)
	}
	state.mu.Lock()
	samples := []metricSample{}
	if ring := state.rings[id]; ring != nil {
		samples = ring.snapshot()
	}
	state.mu.Unlock()
	if lookBack > 0 {
		since := time.Now().Add(-lookBack)
		merged := s.loadMetricsHistory(id, since)
		seen := make(map[int64]bool, len(merged))
		for _, sample := range merged {
			seen[sample.At.UnixNano()] = true
		}
		for _, sample := range samples {
			if sample.At.After(since) && !seen[sample.At.UnixNano()] {
				merged = append(merged, sample)
			}
		}
		sort.Slice(merged, func(i, j int) bool { return merged[i].At.Before(merged[j].At) })
		samples = downsampleSamples(merged, metricsHistoryMaxPoints)
		if samples == nil {
			samples = []metricSample{}
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"samples": samples, "running": running,
		"retentionDays": s.metricsRetentionDays(),
		"range":         rangeValue,
	})
}

// instanceTickAndPlayers returns best-effort tick rate / player count via
// RCON stats, cached briefly. Any failure yields nils.
func (s *Server) instanceTickAndPlayers(id string, port int, password string, now time.Time) (*float64, *int) {
	if password == "" || port <= 0 {
		return nil, nil
	}
	state := s.metrics()
	state.mu.Lock()
	if cached, ok := state.lastRCON[id]; ok && now.Sub(cached.at) < metricsRCONCacheTTL {
		state.mu.Unlock()
		return cached.tickRate, cached.players
	}
	state.mu.Unlock()
	output, err := rcon.Execute(fmt.Sprintf("127.0.0.1:%d", port), password, "stats", metricsRCONTimeout)
	var tickRate *float64
	var players *int
	if err == nil {
		tickRate, players = parseStatsOutput(output)
	}
	state.mu.Lock()
	state.lastRCON[id] = rconStatsCache{tickRate: tickRate, players: players, at: now}
	state.mu.Unlock()
	return tickRate, players
}

// systemMetrics handles GET /api/system/metrics.
func (s *Server) systemMetrics(w http.ResponseWriter, r *http.Request) {
	force := forceRequested(r)
	state := s.metrics()
	if !force {
		state.mu.Lock()
		if state.sysCache != nil && time.Since(state.sysCacheAt) < systemMetricsCacheTTL {
			cached := state.sysCache
			state.mu.Unlock()
			writeJSON(w, http.StatusOK, cached)
			return
		}
		state.mu.Unlock()
	}
	response := map[string]any{
		"cpuPercent":    0.0,
		"memoryTotal":   uint64(0),
		"memoryUsed":    uint64(0),
		"uptimeSeconds": int64(time.Since(s.started).Seconds()),
	}
	if content, ok := readProcFile("uptime"); ok {
		if uptime, parsed := parseProcUptime(content); parsed {
			response["uptimeSeconds"] = int64(uptime)
		}
	}
	if content, ok := readProcFile("meminfo"); ok {
		if total, available, parsed := parseMemInfo(content); parsed {
			response["memoryTotal"] = total
			if total > available {
				response["memoryUsed"] = total - available
			}
		}
	}
	if content, ok := readProcFile("stat"); ok {
		if total, idle, parsed := parseProcStatCPU(content); parsed {
			now := time.Now()
			state.mu.Lock()
			prev := state.lastSys
			if prev == nil || now.Sub(prev.at) > 30*time.Second {
				// No usable baseline: take a second reading shortly
				// after so the first poll still reports a real value.
				state.mu.Unlock()
				time.Sleep(100 * time.Millisecond)
				if content2, ok2 := readProcFile("stat"); ok2 {
					if total2, idle2, parsed2 := parseProcStatCPU(content2); parsed2 {
						response["cpuPercent"] = cpuPercentBetween(total, idle, total2, idle2)
						total, idle, now = total2, idle2, time.Now()
					}
				}
				state.mu.Lock()
			} else {
				response["cpuPercent"] = cpuPercentBetween(prev.total, prev.idle, total, idle)
			}
			state.lastSys = &sysCPUReading{total: total, idle: idle, at: now}
			state.mu.Unlock()
		}
	}
	if total, used, ok := s.diskUsageCached(force); ok {
		response["diskTotal"] = total
		response["diskUsed"] = used
	}
	state.mu.Lock()
	state.sysCache = response
	state.sysCacheAt = time.Now()
	state.mu.Unlock()
	writeJSON(w, http.StatusOK, response)
}

// --- Persistent metric history -------------------------------------------

func validMetricsRetentionDays(days int) bool {
	switch days {
	case 1, 3, 7, 30:
		return true
	default:
		return false
	}
}

// normalizeMetricsRetentionDays maps unset/invalid values to the
// default retention of 3 days.
func normalizeMetricsRetentionDays(days int) int {
	if validMetricsRetentionDays(days) {
		return days
	}
	return 3
}

func (s *Server) metricsRetentionDays() int {
	return normalizeMetricsRetentionDays(s.currentSettings().MetricsRetentionDays)
}

type metricHistoryRecord struct {
	InstanceID string `json:"instanceId"`
	metricSample
}

func (s *Server) metricsHistoryPath() string {
	return filepath.Join(s.dataDir, metricsHistoryFile)
}

// appendMetricsHistory records one sample on disk (JSON lines).
func (s *Server) appendMetricsHistory(instanceID string, sample metricSample) {
	data, err := json.Marshal(metricHistoryRecord{InstanceID: instanceID, metricSample: sample})
	if err != nil {
		return
	}
	state := s.metrics()
	state.histMu.Lock()
	defer state.histMu.Unlock()
	file, err := os.OpenFile(s.metricsHistoryPath(), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return
	}
	defer file.Close()
	_, _ = file.Write(append(data, '\n'))
}

// loadMetricsHistory returns persisted samples for one instance since
// the given time, oldest first. Corrupt lines are skipped.
func (s *Server) loadMetricsHistory(instanceID string, since time.Time) []metricSample {
	state := s.metrics()
	state.histMu.Lock()
	defer state.histMu.Unlock()
	file, err := os.Open(s.metricsHistoryPath())
	if err != nil {
		return nil
	}
	defer file.Close()
	var out []metricSample
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		var record metricHistoryRecord
		if err := json.Unmarshal(scanner.Bytes(), &record); err != nil {
			continue
		}
		if record.InstanceID != instanceID || record.At.Before(since) {
			continue
		}
		out = append(out, record.metricSample)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].At.Before(out[j].At) })
	return out
}

// pruneMetricsHistory rewrites the history file keeping only samples
// inside the configured retention window.
func (s *Server) pruneMetricsHistory() {
	cutoff := time.Now().Add(-time.Duration(s.metricsRetentionDays()) * 24 * time.Hour)
	state := s.metrics()
	state.histMu.Lock()
	defer state.histMu.Unlock()
	file, err := os.Open(s.metricsHistoryPath())
	if err != nil {
		return
	}
	var kept [][]byte
	dropped := false
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := append([]byte{}, scanner.Bytes()...)
		var record metricHistoryRecord
		if err := json.Unmarshal(line, &record); err != nil || record.At.Before(cutoff) {
			dropped = true
			continue
		}
		kept = append(kept, line)
	}
	file.Close()
	if !dropped {
		return
	}
	tmp := s.metricsHistoryPath() + ".tmp"
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
	if err != nil {
		return
	}
	writer := bufio.NewWriter(out)
	for _, line := range kept {
		_, _ = writer.Write(append(line, '\n'))
	}
	if writer.Flush() != nil || out.Close() != nil {
		_ = os.Remove(tmp)
		return
	}
	_ = os.Rename(tmp, s.metricsHistoryPath())
}

// downsampleSamples bucket-averages samples down to at most maxPoints
// points so long ranges stay chartable. Tick/players average only the
// samples that have them.
func downsampleSamples(samples []metricSample, maxPoints int) []metricSample {
	if maxPoints < 1 || len(samples) <= maxPoints {
		return samples
	}
	bucketSize := (len(samples) + maxPoints - 1) / maxPoints
	out := make([]metricSample, 0, maxPoints)
	for start := 0; start < len(samples); start += bucketSize {
		end := start + bucketSize
		if end > len(samples) {
			end = len(samples)
		}
		bucket := samples[start:end]
		avg := metricSample{At: bucket[len(bucket)/2].At}
		var tickSum float64
		var tickCount, playersSum, playersCount int
		for _, sample := range bucket {
			avg.CPUPercent += sample.CPUPercent
			avg.MemoryBytes += sample.MemoryBytes / uint64(len(bucket))
			if sample.TickRate != nil {
				tickSum += *sample.TickRate
				tickCount++
			}
			if sample.Players != nil {
				playersSum += *sample.Players
				playersCount++
			}
		}
		avg.CPUPercent /= float64(len(bucket))
		if tickCount > 0 {
			tick := tickSum / float64(tickCount)
			avg.TickRate = &tick
		}
		if playersCount > 0 {
			players := playersSum / playersCount
			avg.Players = &players
		}
		out = append(out, avg)
	}
	return out
}

// startMetricsSampler records every running instance to the history
// file on a fixed cadence and prunes expired samples hourly.
func (s *Server) startMetricsSampler() {
	go func() {
		s.pruneMetricsHistory()
		ticker := time.NewTicker(metricsSampleInterval)
		defer ticker.Stop()
		ticks := 0
		for range ticker.C {
			ticks++
			for _, item := range s.manager.List() {
				if item.Status != "running" || item.PID <= 0 {
					continue
				}
				s.appendMetricsHistory(item.ID, s.sampleInstance(item))
			}
			if ticks%120 == 0 { // hourly at a 30s cadence
				s.pruneMetricsHistory()
			}
		}
	}()
}
