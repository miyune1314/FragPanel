package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Audit log: who did what, persisted as JSON lines in
// <dataDir>/audit.log (0600, rotated at auditMaxBytes keeping two
// backups) and mirrored in an in-memory ring for GET /api/audit.
// Entries are built only from whitelisted fields; passwords, session
// tokens and RCON passwords are never recorded (see redactDetail for
// free-text commands). A failed audit write never fails the request
// being audited; it is reported on stderr instead.

const (
	auditRingSize  = 1000
	auditMaxBytes  = 10 << 20
	auditBodyLimit = 64 << 10
)

type auditEntry struct {
	Time   time.Time `json:"time"`
	Actor  string    `json:"actor"`
	Role   string    `json:"role,omitempty"`
	IP     string    `json:"ip,omitempty"`
	Action string    `json:"action"`
	Target string    `json:"target,omitempty"`
	Detail string    `json:"detail,omitempty"`
	Status int       `json:"status"`
	Result string    `json:"result"` // "ok" or "error", derived from Status
}

type auditLog struct {
	mu   sync.Mutex
	dir  string
	file *os.File
	size int64
	ring []auditEntry // oldest first, capped at auditRingSize
}

// openAuditLog loads the tail of an existing audit.log into the ring
// and opens it for appending. Errors are returned but the caller keeps
// the (in-memory only) log: a panel that cannot write its audit file
// should still boot, loudly.
func openAuditLog(dir string) (*auditLog, error) {
	a := &auditLog{dir: dir}
	path := filepath.Join(dir, "audit.log")
	if data, err := os.ReadFile(path); err == nil {
		for _, line := range bytes.Split(data, []byte("\n")) {
			if len(bytes.TrimSpace(line)) == 0 {
				continue
			}
			var entry auditEntry
			if json.Unmarshal(line, &entry) == nil && entry.Action != "" {
				a.ring = append(a.ring, entry)
			}
		}
		if len(a.ring) > auditRingSize {
			a.ring = a.ring[len(a.ring)-auditRingSize:]
		}
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return a, err
	}
	if info, err := file.Stat(); err == nil {
		a.size = info.Size()
	}
	a.file = file
	return a, nil
}

func (a *auditLog) record(entry auditEntry) {
	if a == nil {
		return
	}
	if entry.Time.IsZero() {
		entry.Time = time.Now()
	}
	if entry.Result == "" {
		if entry.Status >= 400 {
			entry.Result = "error"
		} else {
			entry.Result = "ok"
		}
	}
	entry.Detail = truncateRunes(redactDetail(entry.Detail), 256)

	a.mu.Lock()
	defer a.mu.Unlock()
	a.ring = append(a.ring, entry)
	if len(a.ring) > auditRingSize {
		a.ring = a.ring[len(a.ring)-auditRingSize:]
	}
	if a.file == nil {
		return
	}
	line, err := json.Marshal(entry)
	if err != nil {
		return
	}
	line = append(line, '\n')
	if a.size+int64(len(line)) > auditMaxBytes {
		a.rotateLocked()
	}
	if a.file == nil {
		return
	}
	n, err := a.file.Write(line)
	a.size += int64(n)
	if err == nil {
		err = a.file.Sync()
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "fragpanel: audit log write failed: %v\n", err)
	}
}

// rotateLocked renames audit.log -> audit.log.1 -> audit.log.2 and
// starts a fresh file. The in-memory ring is unaffected.
func (a *auditLog) rotateLocked() {
	if a.file != nil {
		a.file.Close()
		a.file = nil
	}
	base := filepath.Join(a.dir, "audit.log")
	_ = os.Remove(base + ".2")
	_ = os.Rename(base+".1", base+".2")
	_ = os.Rename(base, base+".1")
	file, err := os.OpenFile(base, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		fmt.Fprintf(os.Stderr, "fragpanel: audit log rotation failed: %v\n", err)
		return
	}
	a.file = file
	a.size = 0
}

// list returns up to limit entries, newest first.
func (a *auditLog) list(limit int) []auditEntry {
	if a == nil {
		return []auditEntry{}
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if limit > len(a.ring) {
		limit = len(a.ring)
	}
	out := make([]auditEntry, 0, limit)
	for i := len(a.ring) - 1; i >= len(a.ring)-limit; i-- {
		out = append(out, a.ring[i])
	}
	return out
}

func (s *Server) recordAudit(entry auditEntry) {
	if s.audit != nil {
		s.audit.record(entry)
	}
}

// listAudit serves GET /api/audit?limit= (admin only, registered in
// Handler). limit defaults to 100 and is clamped to the ring size.
func (s *Server) listAudit(w http.ResponseWriter, r *http.Request) {
	limit := 100
	if raw := r.URL.Query().Get("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 {
			writeError(w, http.StatusBadRequest, "limit must be a positive integer")
			return
		}
		limit = parsed
	}
	if limit > auditRingSize {
		limit = auditRingSize
	}
	writeJSON(w, http.StatusOK, map[string]any{"entries": s.audit.list(limit)})
}

// clientIP is the peer address without the port. X-Forwarded-For is
// deliberately not trusted: anyone who can reach the panel could spoof
// it to evade the login limiter or forge audit entries. Behind a
// reverse proxy every client shares the proxy's address, which makes
// the limiter stricter (per username) but never weaker.
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

var secretPattern = regexp.MustCompile(`(?i)\b(rcon_password|sv_password|password|passwd|token|secret|api[_-]?key)\b(\s*[:=]?\s*)("[^"]*"|\S+)`)

// redactDetail scrubs secret-looking values from free text (raw RCON
// commands) and flattens control characters so one entry stays one
// line. Structured details are built from whitelisted fields and pass
// through unchanged in practice.
func redactDetail(detail string) string {
	detail = secretPattern.ReplaceAllString(detail, "$1$2***")
	return strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return ' '
		}
		return r
	}, detail)
}

func truncateRunes(s string, max int) string {
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	return string(runes[:max]) + "…"
}

// --- Audit middleware -------------------------------------------------
//
// Most audited actions live in handlers outside this change's scope
// (command.go, referee.go, settings.go), so auditing is a middleware
// over the API mux: it matches method+path against the table below,
// captures the response status, and records actor/action/target plus a
// whitelisted detail extracted from the JSON body. Login and logout
// are recorded explicitly in server.go because the actor is only known
// inside those handlers.

type auditRoute struct {
	method  string
	pattern *regexp.Regexp
	action  string
	// detail extracts a safe detail string from the request body
	// (nil = no detail). targetGroup, when > 0, is the regexp group
	// holding the target (instance ID or username).
	detail      func(body map[string]any) string
	targetGroup int
}

func bodyString(body map[string]any, key string) string {
	if value, ok := body[key].(string); ok {
		return value
	}
	return ""
}

// bodyKeys lists the JSON keys present, never their values: enough to
// see what changed (e.g. "rconPassword") without leaking the value.
func bodyKeys(body map[string]any) string {
	keys := make([]string, 0, len(body))
	for key := range body {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return "fields: " + strings.Join(keys, ",")
}

var auditRoutes = []auditRoute{
	{http.MethodPost, regexp.MustCompile(`^/api/instances/([^/]+)/(start|stop|restart)$`), "", nil, 1}, // action filled from group 2
	{http.MethodPost, regexp.MustCompile(`^/api/instances/([^/]+)/rcon$`), "instance.rcon",
		func(b map[string]any) string { return bodyString(b, "command") }, 1},
	{http.MethodPost, regexp.MustCompile(`^/api/instances/([^/]+)/command$`), "instance.command",
		// Action name only: some actions take a password parameter.
		func(b map[string]any) string { return bodyString(b, "action") }, 1},
	{http.MethodPost, regexp.MustCompile(`^/api/instances/([^/]+)/referee$`), "instance.referee",
		func(b map[string]any) string { return bodyString(b, "action") }, 1},
	{http.MethodPost, regexp.MustCompile(`^/api/instances/([^/]+)/players/(kick|ban|unban)$`), "", // action from group 2
		func(b map[string]any) string {
			detail := bodyString(b, "steamId")
			if name := bodyString(b, "name"); name != "" {
				detail += " (" + name + ")"
			}
			return detail
		}, 1},
	{http.MethodPost, regexp.MustCompile(`^/api/instances$`), "instance.create",
		func(b map[string]any) string { return bodyString(b, "name") }, 0},
	{http.MethodPut, regexp.MustCompile(`^/api/instances/([^/]+)$`), "instance.update", bodyKeys, 1},
	{http.MethodDelete, regexp.MustCompile(`^/api/instances/([^/]+)$`), "instance.delete", nil, 1},
	{http.MethodPost, regexp.MustCompile(`^/api/users$`), "user.create",
		func(b map[string]any) string {
			return bodyString(b, "username") + " role=" + bodyString(b, "role")
		}, 0},
	{http.MethodPut, regexp.MustCompile(`^/api/users/([^/]+)$`), "user.update",
		func(b map[string]any) string {
			var parts []string
			if role := bodyString(b, "role"); role != "" {
				parts = append(parts, "role="+role)
			}
			if _, ok := b["password"]; ok {
				parts = append(parts, "password changed")
			}
			return strings.Join(parts, ", ")
		}, 1},
	{http.MethodDelete, regexp.MustCompile(`^/api/users/([^/]+)$`), "user.delete", nil, 1},
	{http.MethodPut, regexp.MustCompile(`^/api/settings$`), "settings.update", bodyKeys, 0},
	{http.MethodPost, regexp.MustCompile(`^/api/settings/password$`), "settings.password_change", nil, 0},
	{http.MethodPut, regexp.MustCompile(`^/api/settings/webhook$`), "settings.webhook_update", bodyKeys, 0},
	{http.MethodPost, regexp.MustCompile(`^/api/settings/webhook/test$`), "settings.webhook_test", nil, 0},
	{http.MethodPost, regexp.MustCompile(`^/api/steamcmd/install$`), "steamcmd.install", nil, 0},
}

func matchAuditRoute(method, path string) (auditRoute, []string, bool) {
	for _, route := range auditRoutes {
		if route.method != method {
			continue
		}
		if groups := route.pattern.FindStringSubmatch(path); groups != nil {
			return route, groups, true
		}
	}
	return auditRoute{}, nil, false
}

type restoredBody struct {
	io.Reader
	io.Closer
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func (r *statusRecorder) Write(data []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	return r.ResponseWriter.Write(data)
}

// Flush and Unwrap keep SSE log streaming and http.ResponseController
// working through the wrapper.
func (r *statusRecorder) Flush() {
	if flusher, ok := r.ResponseWriter.(http.Flusher); ok {
		if r.status == 0 {
			r.status = http.StatusOK
		}
		flusher.Flush()
	}
}

func (r *statusRecorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }

func (s *Server) auditMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		route, groups, ok := matchAuditRoute(r.Method, r.URL.Path)
		if !ok {
			next.ServeHTTP(w, r)
			return
		}
		action := route.action
		if action == "" {
			// instance.start/stop/restart, instance.player_kick/...
			verb := groups[2]
			if strings.HasPrefix(r.URL.Path, "/api/instances/") && strings.Contains(r.URL.Path, "/players/") {
				action = "instance.player_" + verb
			} else {
				action = "instance." + verb
			}
		}
		target := ""
		if route.targetGroup > 0 && route.targetGroup < len(groups) {
			target = groups[route.targetGroup]
		}

		detail := ""
		if route.detail != nil && r.Body != nil {
			// Read a bounded prefix for the detail, then restore the
			// full body for the handler.
			prefix, _ := io.ReadAll(io.LimitReader(r.Body, auditBodyLimit))
			r.Body = &restoredBody{
				Reader: io.MultiReader(bytes.NewReader(prefix), r.Body),
				Closer: r.Body,
			}
			var body map[string]any
			if json.Unmarshal(prefix, &body) == nil {
				detail = route.detail(body)
			}
		}

		actor, _ := s.requestUser(r)
		recorder := &statusRecorder{ResponseWriter: w}
		next.ServeHTTP(recorder, r)
		status := recorder.status
		if status == 0 {
			status = http.StatusOK
		}
		s.recordAudit(auditEntry{
			Actor: actor.Username, Role: string(actor.Role), IP: clientIP(r),
			Action: action, Target: target, Detail: detail, Status: status,
		})
	})
}
