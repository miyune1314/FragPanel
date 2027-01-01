package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"testing"
	"time"

	"github.com/zakonet/FragPanel/internal/instance"
)

func metricTestInstance() instance.Instance {
	return instance.Instance{Name: "metrics", Dir: "/tmp/fragpanel-metrics-test"}
}

func TestSampleRingKeepsNewest(t *testing.T) {
	ring := newSampleRing(3)
	for i := 1; i <= 5; i++ {
		ring.push(metricSample{CPUPercent: float64(i)})
	}
	samples := ring.snapshot()
	if len(samples) != 3 {
		t.Fatalf("len = %d, want 3", len(samples))
	}
	for i, want := range []float64{3, 4, 5} {
		if samples[i].CPUPercent != want {
			t.Fatalf("samples[%d] = %v, want %v", i, samples[i].CPUPercent, want)
		}
	}
	partial := newSampleRing(120)
	partial.push(metricSample{CPUPercent: 1})
	if got := partial.snapshot(); len(got) != 1 || got[0].CPUPercent != 1 {
		t.Fatalf("partial snapshot = %+v", got)
	}
}

func TestParseProcPIDStat(t *testing.T) {
	// comm contains spaces and a parenthesis on purpose.
	content := "1234 (cs2 (dedicated) server) S 1 1234 1234 0 -1 4194304 100 0 0 0 500 300 0 0 20 0 8 0 9999 500000000 25000 18446744073709551615"
	ticks, rss, ok := parseProcPIDStat(content)
	if !ok {
		t.Fatal("parse failed")
	}
	if ticks != 800 {
		t.Fatalf("ticks = %d, want 800", ticks)
	}
	if rss != 25000 {
		t.Fatalf("rss = %d, want 25000", rss)
	}
	if _, _, ok := parseProcPIDStat("garbage"); ok {
		t.Fatal("garbage parsed as ok")
	}
}

func TestParseProcStatCPUAndPercent(t *testing.T) {
	content := "cpu  100 0 100 800 50 0 0 0 0 0\ncpu0 50 0 50 400 25 0 0 0 0 0\n"
	total, idle, ok := parseProcStatCPU(content)
	if !ok || total != 1050 || idle != 850 {
		t.Fatalf("total=%d idle=%d ok=%v", total, idle, ok)
	}
	// +100 total, +50 idle => 50% busy.
	if got := cpuPercentBetween(total, idle, total+100, idle+50); got != 50 {
		t.Fatalf("cpuPercent = %v, want 50", got)
	}
	if got := cpuPercentBetween(total, idle, total, idle); got != 0 {
		t.Fatalf("cpuPercent no delta = %v, want 0", got)
	}
}

func TestParseMemInfoAndUptime(t *testing.T) {
	content := "MemTotal:       16384000 kB\nMemFree:         1024000 kB\nMemAvailable:    8192000 kB\n"
	total, available, ok := parseMemInfo(content)
	if !ok || total != 16384000*1024 || available != 8192000*1024 {
		t.Fatalf("total=%d available=%d ok=%v", total, available, ok)
	}
	if uptime, ok := parseProcUptime("12345.67 89012.34\n"); !ok || uptime != 12345.67 {
		t.Fatalf("uptime=%v ok=%v", uptime, ok)
	}
}

func TestProcessCPUPercent(t *testing.T) {
	// 100 ticks = 1 CPU-second over 2s elapsed => 50%.
	if got := processCPUPercent(1000, 1100, 2*time.Second); got != 50 {
		t.Fatalf("got %v, want 50", got)
	}
	if got := processCPUPercent(1100, 1000, time.Second); got != 0 {
		t.Fatalf("counter reset got %v, want 0", got)
	}
}

func TestParseStatsOutput(t *testing.T) {
	output := "CPU    In    Out   Uptime  Users   FPS    Players\n12.34  1.20  3.40  100     5       63.98  5\n"
	tick, players := parseStatsOutput(output)
	if tick == nil || *tick != 63.98 {
		t.Fatalf("tick = %v", tick)
	}
	if players == nil || *players != 5 {
		t.Fatalf("players = %v", players)
	}
	if tick, players := parseStatsOutput("unknown command"); tick != nil || players != nil {
		t.Fatalf("garbage gave tick=%v players=%v", tick, players)
	}
}

func TestParseDFOutput(t *testing.T) {
	output := "Filesystem     1024-blocks    Used Available Capacity Mounted on\n/dev/sda1        102400000 51200000  51200000      50% /\n"
	total, used, ok := parseDFOutput(output)
	if !ok || total != 102400000*1024 || used != 51200000*1024 {
		t.Fatalf("total=%d used=%d ok=%v", total, used, ok)
	}
}

func TestInstanceAndSystemMetricsHandlers(t *testing.T) {
	app, _, err := New(t.TempDir(), "test-password")
	if err != nil {
		t.Fatal(err)
	}
	created, err := app.manager.Create(metricTestInstance())
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/api/instances/"+created.ID+"/metrics", nil)
	req.SetPathValue("id", created.ID)
	rec := httptest.NewRecorder()
	app.instanceMetrics(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("instanceMetrics status = %d body %s", rec.Code, rec.Body)
	}
	var body struct {
		Samples []metricSample `json:"samples"`
		Running bool           `json:"running"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Running || body.Samples == nil || len(body.Samples) != 0 {
		t.Fatalf("stopped instance body = %+v", body)
	}

	missing := httptest.NewRequest(http.MethodGet, "/api/instances/nope/metrics", nil)
	missing.SetPathValue("id", "nope")
	rec = httptest.NewRecorder()
	app.instanceMetrics(rec, missing)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("missing instance status = %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	app.systemMetrics(rec, httptest.NewRequest(http.MethodGet, "/api/system/metrics", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("systemMetrics status = %d body %s", rec.Code, rec.Body)
	}
	var system map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &system); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"cpuPercent", "memoryTotal", "memoryUsed", "uptimeSeconds"} {
		if _, ok := system[key]; !ok {
			t.Fatalf("system metrics missing %q: %v", key, system)
		}
	}
	if runtime.GOOS == "linux" {
		if _, err := os.Stat("/proc/meminfo"); err == nil && system["memoryTotal"].(float64) <= 0 {
			t.Fatalf("memoryTotal should be > 0 on Linux: %v", system)
		}
	}
}

func TestMetricsHistoryRetentionAndDownsample(t *testing.T) {
	app, _, err := New(t.TempDir(), "test-password")
	if err != nil {
		t.Fatal(err)
	}
	if got := app.metricsRetentionDays(); got != 3 {
		t.Fatalf("default retention = %d, want 3", got)
	}
	if normalizeMetricsRetentionDays(7) != 7 || normalizeMetricsRetentionDays(5) != 3 {
		t.Fatal("retention normalization wrong")
	}
	now := time.Now()
	tick := 64.0
	app.appendMetricsHistory("a", metricSample{At: now.Add(-4 * 24 * time.Hour), CPUPercent: 1})
	app.appendMetricsHistory("a", metricSample{At: now.Add(-time.Hour), CPUPercent: 2, TickRate: &tick})
	app.appendMetricsHistory("b", metricSample{At: now, CPUPercent: 3})
	app.pruneMetricsHistory() // default 3 days drops the 4-day-old sample
	got := app.loadMetricsHistory("a", now.Add(-30*24*time.Hour))
	if len(got) != 1 || got[0].CPUPercent != 2 {
		t.Fatalf("history after prune = %+v", got)
	}
	if got := app.loadMetricsHistory("b", now.Add(-time.Hour)); len(got) != 1 {
		t.Fatalf("other instance history = %+v", got)
	}
	many := make([]metricSample, 1000)
	for i := range many {
		many[i] = metricSample{At: now.Add(time.Duration(i) * time.Second), CPUPercent: float64(i)}
	}
	down := downsampleSamples(many, 360)
	if len(down) > 360 || len(down) == 0 {
		t.Fatalf("downsampled to %d points", len(down))
	}
	if _, ok := metricsRangeDuration("3d"); !ok {
		t.Fatal("3d range rejected")
	}
	if _, ok := metricsRangeDuration("bogus"); ok {
		t.Fatal("bogus range accepted")
	}
}
