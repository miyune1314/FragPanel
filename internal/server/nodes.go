package server

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Remote node registry: an admin can register other FragPanel instances
// (name + base URL + optional bearer token) so this panel can show their
// health and instance lists read-only. Records persist to nodes.json in
// the data directory. The file contains tokens, so it is written with
// 0600 permissions, and tokens are never echoed back by any handler:
// API responses only carry hasToken.
//
// Routes are registered by the coordinator:
//
//	GET    /api/nodes                    listNodes
//	POST   /api/nodes                    createNode
//	PUT    /api/nodes/{nodeId}           updateNode
//	DELETE /api/nodes/{nodeId}           deleteNode
//	GET    /api/nodes/{nodeId}/health    nodeHealth
//	GET    /api/nodes/{nodeId}/instances nodeInstances

const (
	nodesFileName    = "nodes.json"
	maxNodeNameRunes = 64
	maxNodeURLLength = 2048
	maxNodeTokenLen  = 512
	// Cap proxied instance lists; a panel's list is a few KiB.
	maxNodeResponseBytes = 2 << 20
)

// Timeouts are variables so tests can shrink them.
var (
	nodeHealthTimeout    = 5 * time.Second
	nodeInstancesTimeout = 10 * time.Second
)

// nodeRecord is the persisted form. Token must never leave the server.
type nodeRecord struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	URL         string     `json:"url"`
	Token       string     `json:"token,omitempty"`
	CreatedAt   time.Time  `json:"createdAt"`
	LastCheckAt *time.Time `json:"lastCheckAt,omitempty"`
	Healthy     *bool      `json:"healthy,omitempty"`
}

// publicNode is the API form: same fields minus the token itself.
type publicNode struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	URL         string     `json:"url"`
	HasToken    bool       `json:"hasToken"`
	CreatedAt   time.Time  `json:"createdAt"`
	LastCheckAt *time.Time `json:"lastCheckAt,omitempty"`
	Healthy     *bool      `json:"healthy,omitempty"`
}

func (n nodeRecord) public() publicNode {
	return publicNode{
		ID: n.ID, Name: n.Name, URL: n.URL, HasToken: n.Token != "",
		CreatedAt: n.CreatedAt, LastCheckAt: n.LastCheckAt, Healthy: n.Healthy,
	}
}

// --- validation -----------------------------------------------------------

func validateNodeName(raw string) (string, error) {
	name := strings.TrimSpace(raw)
	if name == "" {
		return "", errors.New("name is required")
	}
	if utf8.RuneCountInString(name) > maxNodeNameRunes {
		return "", fmt.Errorf("name must be at most %d characters", maxNodeNameRunes)
	}
	for _, r := range name {
		if unicode.IsControl(r) {
			return "", errors.New("name must not contain control characters")
		}
	}
	return name, nil
}

func validateNodeToken(raw string) (string, error) {
	token := strings.TrimSpace(raw)
	if len(token) > maxNodeTokenLen {
		return "", fmt.Errorf("token must be at most %d characters", maxNodeTokenLen)
	}
	for _, r := range token {
		if unicode.IsSpace(r) || unicode.IsControl(r) {
			return "", errors.New("token must not contain whitespace")
		}
	}
	return token, nil
}

// Cloud metadata endpoints are blocked even though private/LAN node
// addresses are allowed: nodes are registered by an admin on purpose,
// but nothing legitimate runs a panel on a metadata address, and a
// registered URL must not become an SSRF path into cloud credentials.
var blockedNodeHosts = map[string]bool{
	"metadata.google.internal": true,
	"metadata.google":          true,
}

var blockedNodeIPs = []net.IP{
	net.ParseIP("169.254.169.254"), // AWS/Azure/GCP IMDS
	net.ParseIP("169.254.170.2"),   // ECS task metadata
	net.ParseIP("fd00:ec2::254"),   // AWS IMDS over IPv6
}

func isBlockedNodeHost(hostname string) bool {
	host := strings.TrimSuffix(strings.ToLower(hostname), ".")
	if blockedNodeHosts[host] {
		return true
	}
	ip := net.ParseIP(host)
	if ip == nil {
		// inet_aton forms (2852039166, 0xa9fea9fe, 169.254.43518) are
		// interpreted as IPs by getaddrinfo even though net.ParseIP
		// rejects them, so check those spellings too.
		var ok bool
		ip, ok = parseLooseIPv4(host)
		if !ok {
			return false
		}
	}
	for _, blocked := range blockedNodeIPs {
		if ip.Equal(blocked) {
			return true
		}
	}
	return false
}

// parseLooseIPv4 parses inet_aton-style IPv4 spellings: 1-4 dot-separated
// parts, each decimal, octal (leading 0) or hex (0x prefix), where the
// last part fills the remaining bytes.
func parseLooseIPv4(host string) (net.IP, bool) {
	parts := strings.Split(host, ".")
	if len(parts) > 4 {
		return nil, false
	}
	values := make([]uint64, len(parts))
	for i, part := range parts {
		if part == "" {
			return nil, false
		}
		var value uint64
		var err error
		switch {
		case strings.HasPrefix(part, "0x") || strings.HasPrefix(part, "0X"):
			value, err = strconv.ParseUint(part[2:], 16, 64)
		case len(part) > 1 && part[0] == '0':
			value, err = strconv.ParseUint(part, 8, 64)
		default:
			value, err = strconv.ParseUint(part, 10, 64)
		}
		if err != nil {
			return nil, false
		}
		values[i] = value
	}
	for _, value := range values[:len(values)-1] {
		if value > 255 {
			return nil, false
		}
	}
	last := values[len(values)-1]
	if last >= uint64(1)<<(8*(5-len(values))) {
		return nil, false
	}
	addr := last
	for i, value := range values[:len(values)-1] {
		addr |= value << (8 * (3 - i))
	}
	return net.IPv4(byte(addr>>24), byte(addr>>16), byte(addr>>8), byte(addr)), true
}

// validateNodeURL checks a node base URL and returns its normalized form
// (lowercase scheme/host, no trailing slash). A path prefix is allowed
// for panels behind a reverse proxy; embedded credentials, query and
// fragment are not.
func validateNodeURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", errors.New("url is required")
	}
	if len(raw) > maxNodeURLLength {
		return "", fmt.Errorf("url must be at most %d characters", maxNodeURLLength)
	}
	if strings.ContainsAny(raw, " \t\r\n") {
		return "", errors.New("url must not contain whitespace")
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return "", errors.New("url is not a valid URL")
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		return "", errors.New("url must use http or https")
	}
	if parsed.User != nil {
		return "", errors.New("url must not contain embedded credentials")
	}
	if parsed.Host == "" || parsed.Hostname() == "" {
		return "", errors.New("url must contain a host")
	}
	if parsed.ForceQuery || parsed.RawQuery != "" || parsed.Fragment != "" {
		return "", errors.New("url must not contain a query or fragment")
	}
	if port := parsed.Port(); port != "" {
		number, err := strconv.Atoi(port)
		if err != nil || number < 1 || number > 65535 {
			return "", errors.New("url port must be between 1 and 65535")
		}
	}
	if isBlockedNodeHost(parsed.Hostname()) {
		return "", errors.New("url points to a blocked cloud metadata address")
	}
	normalized := &url.URL{
		Scheme: scheme,
		Host:   strings.ToLower(parsed.Host),
		Path:   strings.TrimSuffix(parsed.Path, "/"),
	}
	return normalized.String(), nil
}

// --- persistence ----------------------------------------------------------

// Node records share the feature-JSON discipline: every load-modify-save
// cycle runs under s.featuresMu. loadNodes/saveNodes assume the caller
// already holds it.

func (s *Server) nodeDataDir() string {
	if s.dataDir != "" {
		return s.dataDir
	}
	if s.store != nil {
		return s.store.DataDir()
	}
	return ""
}

func (s *Server) loadNodes() ([]nodeRecord, error) {
	data, err := os.ReadFile(filepath.Join(s.nodeDataDir(), nodesFileName))
	if errors.Is(err, fs.ErrNotExist) {
		return []nodeRecord{}, nil
	}
	if err != nil {
		return nil, err
	}
	nodes := []nodeRecord{}
	if err := json.Unmarshal(data, &nodes); err != nil {
		return nil, fmt.Errorf("decode %s: %w", nodesFileName, err)
	}
	if nodes == nil {
		nodes = []nodeRecord{}
	}
	return nodes, nil
}

// saveNodes writes nodes.json atomically with 0600 permissions, mirroring
// store.writeAtomic, because the file holds node tokens.
func (s *Server) saveNodes(nodes []nodeRecord) error {
	if nodes == nil {
		nodes = []nodeRecord{}
	}
	data, err := json.MarshalIndent(nodes, "", "  ")
	if err != nil {
		return err
	}
	dir := s.nodeDataDir()
	if dir == "" {
		return errors.New("data directory is not configured")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".fragpanel-*")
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
	return os.Rename(tmpName, filepath.Join(dir, nodesFileName))
}

func findNode(nodes []nodeRecord, id string) int {
	for i, node := range nodes {
		if node.ID == id {
			return i
		}
	}
	return -1
}

func newNodeID(nodes []nodeRecord) (string, error) {
	for attempt := 0; attempt < 8; attempt++ {
		var raw [8]byte
		if _, err := rand.Read(raw[:]); err != nil {
			return "", err
		}
		id := hex.EncodeToString(raw[:])
		if findNode(nodes, id) < 0 {
			return id, nil
		}
	}
	return "", errors.New("could not allocate a node id")
}

// getNode loads one node by id for the read/proxy handlers.
func (s *Server) getNode(id string) (nodeRecord, bool, error) {
	s.featuresMu.Lock()
	defer s.featuresMu.Unlock()
	nodes, err := s.loadNodes()
	if err != nil {
		return nodeRecord{}, false, err
	}
	if index := findNode(nodes, id); index >= 0 {
		return nodes[index], true, nil
	}
	return nodeRecord{}, false, nil
}

// --- CRUD handlers --------------------------------------------------------

func (s *Server) listNodes(w http.ResponseWriter, _ *http.Request) {
	s.featuresMu.Lock()
	nodes, err := s.loadNodes()
	s.featuresMu.Unlock()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	result := make([]publicNode, 0, len(nodes))
	for _, node := range nodes {
		result = append(result, node.public())
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) createNode(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name  string `json:"name"`
		URL   string `json:"url"`
		Token string `json:"token"`
	}
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	name, err := validateNodeName(input.Name)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	nodeURL, err := validateNodeURL(input.URL)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	token, err := validateNodeToken(input.Token)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	s.featuresMu.Lock()
	nodes, err := s.loadNodes()
	var created nodeRecord
	if err == nil {
		var id string
		id, err = newNodeID(nodes)
		if err == nil {
			created = nodeRecord{
				ID: id, Name: name, URL: nodeURL, Token: token,
				CreatedAt: time.Now().UTC(),
			}
			err = s.saveNodes(append(nodes, created))
		}
	}
	s.featuresMu.Unlock()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, created.public())
}

func (s *Server) updateNode(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("nodeId")
	var input struct {
		Name  *string `json:"name"`
		URL   *string `json:"url"`
		Token *string `json:"token"`
	}
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if input.Name == nil && input.URL == nil && input.Token == nil {
		writeError(w, http.StatusBadRequest, "name, url, or token is required")
		return
	}
	var name, nodeURL, token string
	var err error
	if input.Name != nil {
		if name, err = validateNodeName(*input.Name); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
	}
	if input.URL != nil {
		if nodeURL, err = validateNodeURL(*input.URL); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
	}
	if input.Token != nil {
		// An explicit empty token clears the stored one.
		if token, err = validateNodeToken(*input.Token); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
	}

	s.featuresMu.Lock()
	nodes, err := s.loadNodes()
	var updated nodeRecord
	found := false
	if err == nil {
		if index := findNode(nodes, id); index >= 0 {
			found = true
			updated = nodes[index]
			if input.Name != nil {
				updated.Name = name
			}
			if input.URL != nil && nodeURL != updated.URL {
				updated.URL = nodeURL
				// Health state described the old endpoint.
				updated.LastCheckAt = nil
				updated.Healthy = nil
			}
			if input.Token != nil {
				updated.Token = token
			}
			nodes[index] = updated
			err = s.saveNodes(nodes)
		}
	}
	s.featuresMu.Unlock()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if !found {
		writeError(w, http.StatusNotFound, "node not found")
		return
	}
	writeJSON(w, http.StatusOK, updated.public())
}

func (s *Server) deleteNode(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("nodeId")
	s.featuresMu.Lock()
	nodes, err := s.loadNodes()
	found := false
	if err == nil {
		if index := findNode(nodes, id); index >= 0 {
			found = true
			err = s.saveNodes(append(nodes[:index], nodes[index+1:]...))
		}
	}
	s.featuresMu.Unlock()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if !found {
		writeError(w, http.StatusNotFound, "node not found")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// --- remote calls ---------------------------------------------------------

// nodeHTTPClient builds the outbound client for node requests. Proxy
// environment variables are ignored so a LAN node (and its token) is
// never routed through an HTTP_PROXY, and every redirect hop is
// re-validated so a node cannot redirect this panel at a metadata
// address or a non-http(s) URL.
func nodeHTTPClient(timeout time.Duration) *http.Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	return &http.Client{
		Timeout:   timeout,
		Transport: transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return errors.New("too many redirects")
			}
			if _, err := validateNodeURL(req.URL.String()); err != nil {
				return fmt.Errorf("blocked redirect: %w", err)
			}
			return nil
		},
	}
}

// remoteNodeURL joins a node's base URL with an API path, re-validating
// the stored URL first so a hand-edited nodes.json cannot smuggle in a
// blocked address.
func remoteNodeURL(node nodeRecord, path string) (string, error) {
	base, err := validateNodeURL(node.URL)
	if err != nil {
		return "", err
	}
	return base + path, nil
}

type nodeHealthResult struct {
	Healthy   bool   `json:"healthy"`
	Version   string `json:"version,omitempty"`
	LatencyMs int64  `json:"latencyMs"`
	Error     string `json:"error,omitempty"`
}

func (s *Server) nodeHealth(w http.ResponseWriter, r *http.Request) {
	node, found, err := s.getNode(r.PathValue("nodeId"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if !found {
		writeError(w, http.StatusNotFound, "node not found")
		return
	}
	result := checkNodeHealth(r.Context(), node)
	s.recordNodeHealth(node.ID, result.Healthy)
	writeJSON(w, http.StatusOK, result)
}

// checkNodeHealth probes GET {url}/healthz. It never fails hard: any
// problem comes back as healthy=false with an error message.
func checkNodeHealth(ctx context.Context, node nodeRecord) nodeHealthResult {
	start := time.Now()
	result := nodeHealthResult{}
	fail := func(message string) nodeHealthResult {
		result.Healthy = false
		result.Error = message
		result.LatencyMs = time.Since(start).Milliseconds()
		return result
	}
	target, err := remoteNodeURL(node, "/healthz")
	if err != nil {
		return fail(err.Error())
	}
	ctx, cancel := context.WithTimeout(ctx, nodeHealthTimeout)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return fail("could not build health request")
	}
	request.Header.Set("Accept", "application/json")
	response, err := nodeHTTPClient(nodeHealthTimeout).Do(request)
	if err != nil {
		if response != nil && response.Body != nil {
			response.Body.Close()
		}
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return fail("health check timed out")
		}
		return fail("health check failed: " + err.Error())
	}
	defer response.Body.Close()
	body, err := io.ReadAll(io.LimitReader(response.Body, maxNodeResponseBytes))
	if err != nil {
		return fail("could not read health response")
	}
	if response.StatusCode != http.StatusOK {
		return fail(fmt.Sprintf("remote node returned HTTP %d", response.StatusCode))
	}
	var payload struct {
		Status  string `json:"status"`
		Version string `json:"version"`
	}
	if err := json.Unmarshal(body, &payload); err != nil || payload.Status != "ok" {
		return fail("unexpected health response")
	}
	result.Healthy = true
	result.Version = payload.Version
	result.LatencyMs = time.Since(start).Milliseconds()
	return result
}

// recordNodeHealth persists lastCheckAt/healthy for the list view. It is
// best-effort: the health answer itself does not depend on the write.
func (s *Server) recordNodeHealth(id string, healthy bool) {
	now := time.Now().UTC()
	s.featuresMu.Lock()
	defer s.featuresMu.Unlock()
	nodes, err := s.loadNodes()
	if err != nil {
		return
	}
	index := findNode(nodes, id)
	if index < 0 {
		return
	}
	nodes[index].LastCheckAt = &now
	nodes[index].Healthy = &healthy
	_ = s.saveNodes(nodes)
}

// nodeInstances proxies GET {url}/api/instances read-only, forwarding
// the node's token as a Bearer credential when one is stored. The
// remote JSON is passed through untouched; any failure degrades to
// 502 {error} instead of leaking the remote status (a remote 401 must
// not look like this panel's own session expiring).
func (s *Server) nodeInstances(w http.ResponseWriter, r *http.Request) {
	node, found, err := s.getNode(r.PathValue("nodeId"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if !found {
		writeError(w, http.StatusNotFound, "node not found")
		return
	}
	target, err := remoteNodeURL(node, "/api/instances")
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), nodeInstancesTimeout)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		writeError(w, http.StatusBadGateway, "could not build instances request")
		return
	}
	request.Header.Set("Accept", "application/json")
	if node.Token != "" {
		request.Header.Set("Authorization", "Bearer "+node.Token)
	}
	response, err := nodeHTTPClient(nodeInstancesTimeout).Do(request)
	if err != nil {
		if response != nil && response.Body != nil {
			response.Body.Close()
		}
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			writeError(w, http.StatusBadGateway, "remote node request timed out")
			return
		}
		writeError(w, http.StatusBadGateway, "remote node request failed: "+err.Error())
		return
	}
	defer response.Body.Close()
	body, err := io.ReadAll(io.LimitReader(response.Body, maxNodeResponseBytes+1))
	if err != nil {
		writeError(w, http.StatusBadGateway, "could not read remote node response")
		return
	}
	if len(body) > maxNodeResponseBytes {
		writeError(w, http.StatusBadGateway, "remote node response is too large")
		return
	}
	if response.StatusCode != http.StatusOK {
		message := fmt.Sprintf("remote node returned HTTP %d", response.StatusCode)
		var remoteError struct {
			Error string `json:"error"`
		}
		if json.Unmarshal(body, &remoteError) == nil && remoteError.Error != "" {
			message += ": " + remoteError.Error
		}
		writeError(w, http.StatusBadGateway, message)
		return
	}
	if !json.Valid(body) {
		writeError(w, http.StatusBadGateway, "remote node returned invalid JSON")
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
}
