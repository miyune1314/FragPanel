package rcon

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

const maxPacketSize = 4 << 20

// Source RCON packet types. Note that 2 means EXECCOMMAND from the
// client and AUTH_RESPONSE from the server; direction disambiguates.
const (
	typeResponseValue = 0 // SERVERDATA_RESPONSE_VALUE
	typeExecCommand   = 2 // SERVERDATA_EXECCOMMAND (client -> server)
	typeAuthResponse  = 2 // SERVERDATA_AUTH_RESPONSE (server -> client)
	typeAuth          = 3 // SERVERDATA_AUTH
)

// endMarker is the payload of the packet a Source server sends in
// reply to an empty SERVERDATA_RESPONSE_VALUE packet (wire body
// 0x00 0x01 0x00 0x00, less the two terminator bytes DecodePacket
// strips). It is the only reliable end-of-response signal: a command
// response may span several packets with no length or last-fragment
// flag.
const endMarker = "\x00\x01"

// isEndMarker reports whether a packet payload is the end-of-response
// marker. Real CS2 servers pad it with extra zero bytes (observed
// payloads "\x00\x01\x00" and "\x00\x01\x00\x00" appended to output),
// so any payload made only of \x00/\x01 bytes containing a \x01 counts.
func isEndMarker(payload string) bool {
	if payload == "" {
		return false
	}
	seen := false
	for i := 0; i < len(payload); i++ {
		switch payload[i] {
		case 0:
		case 1:
			seen = true
		default:
			return false
		}
	}
	return seen
}

// cleanOutput strips marker/control bytes a server may glue onto the
// end of the real output (see isEndMarker).
func cleanOutput(s string) string {
	return strings.TrimRight(s, "\x00\x01")
}

const (
	// responseIdleTimeout bounds the quiet gap after response output
	// has started when the server never answers the sentinel packet.
	// CS2/srcds answer it immediately, so this only fires for
	// non-conforming servers; without it such a command would block
	// for the full timeout despite its output having arrived.
	responseIdleTimeout = 250 * time.Millisecond
	// sentinelDrainTimeout bounds the wait for the end marker after
	// the server echoes the empty sentinel packet: the marker follows
	// immediately on conforming servers, so a short drain keeps a
	// marker-less server from costing the full idle timeout.
	sentinelDrainTimeout = 100 * time.Millisecond
)

// ErrAuthFailed is returned when the server rejects the RCON password.
// The message is unchanged from earlier versions; callers may now also
// match it with errors.Is.
var ErrAuthFailed = errors.New("RCON authentication failed")

// MaxCommandBytes caps one RCON command. CS2 silently does not
// execute commands longer than about 510 bytes, and oversized
// packets can get the sender's IP banned by the server, so longer
// commands are refused locally instead of being sent.
const MaxCommandBytes = 510

// ErrCommandTooLong is returned (wrapped) when a command exceeds
// MaxCommandBytes. The message is user-facing Chinese.
var ErrCommandTooLong = errors.New("RCON 命令过长")

// CheckCommandLength reports whether command may be sent.
func CheckCommandLength(command string) error {
	if len(command) > MaxCommandBytes {
		return fmt.Errorf("%w（%d 字节，上限 %d 字节）：CS2 不会执行超长命令，过大的数据包还可能导致 IP 被封禁，请缩短命令后重试", ErrCommandTooLong, len(command), MaxCommandBytes)
	}
	return nil
}

// Reconnect backoff: after a failed dial, further dial attempts for the
// same client fail fast until the backoff window passes. The window
// doubles per consecutive failure, from dialBackoffBase to dialBackoffMax,
// so a down server is not hammered by status polling and a recovered
// server is picked up within dialBackoffMax.
const (
	dialBackoffBase = 250 * time.Millisecond
	dialBackoffMax  = 10 * time.Second
	// idleConnTimeout closes a pooled connection that sat unused this
	// long instead of trusting it: servers and NATs silently drop idle
	// TCP connections, and discovering that mid-command costs a full
	// read timeout.
	idleConnTimeout = 5 * time.Minute
)

type Packet struct {
	ID      int32
	Type    int32
	Payload string
}

func EncodePacket(p Packet) []byte {
	body := make([]byte, 8+len(p.Payload)+2)
	binary.LittleEndian.PutUint32(body[0:4], uint32(p.ID))
	binary.LittleEndian.PutUint32(body[4:8], uint32(p.Type))
	copy(body[8:], p.Payload)
	packet := make([]byte, 4+len(body))
	binary.LittleEndian.PutUint32(packet[:4], uint32(len(body)))
	copy(packet[4:], body)
	return packet
}

func DecodePacket(data []byte) (Packet, error) {
	if len(data) < 14 {
		return Packet{}, errors.New("RCON packet is too short")
	}
	n := int(binary.LittleEndian.Uint32(data[:4]))
	if n < 10 || n > maxPacketSize || n != len(data)-4 {
		return Packet{}, errors.New("invalid RCON packet length")
	}
	body := data[4:]
	if body[len(body)-1] != 0 || body[len(body)-2] != 0 {
		return Packet{}, errors.New("RCON packet is missing terminators")
	}
	return Packet{
		ID:      int32(binary.LittleEndian.Uint32(body[:4])),
		Type:    int32(binary.LittleEndian.Uint32(body[4:8])),
		Payload: string(body[8 : len(body)-2]),
	}, nil
}

func readPacket(conn net.Conn) (Packet, error) {
	packet, _, err := readPacketCounted(conn)
	return packet, err
}

// readPacketCounted additionally reports how many bytes were consumed
// before an error, so callers can tell a clean timeout between
// packets (connection still in sync) from one mid-packet (the stream
// can no longer be framed and the connection must be dropped).
func readPacketCounted(conn net.Conn) (Packet, int, error) {
	var header [4]byte
	read, err := io.ReadFull(conn, header[:])
	if err != nil {
		return Packet{}, read, err
	}
	n := int(binary.LittleEndian.Uint32(header[:]))
	if n < 10 || n > maxPacketSize {
		return Packet{}, read, fmt.Errorf("invalid RCON packet length %d", n)
	}
	data := make([]byte, 4+n)
	copy(data[:4], header[:])
	bodyRead, err := io.ReadFull(conn, data[4:])
	read += bodyRead
	if err != nil {
		return Packet{}, read, err
	}
	packet, err := DecodePacket(data)
	return packet, read, err
}

// Client is a single RCON connection. It is safe for concurrent use:
// Execute calls are serialized, because the Source RCON protocol is
// strictly request/response on one connection. A Client remembers its
// address and password so a dropped connection is re-dialed (with
// backoff) on the next Execute instead of failing forever.
type Client struct {
	mu       sync.Mutex
	conn     net.Conn
	address  string
	password string
	timeout  time.Duration
	nextID   int32
	closed   bool
	broken   bool
	lastUsed time.Time
	// Dial failure backoff state.
	dialFailures int
	nextDial     time.Time
	lastDialErr  error
}

func Dial(address, password string, timeout time.Duration) (*Client, error) {
	if timeout <= 0 {
		timeout = 3 * time.Second
	}
	c := &Client{address: address, password: password, timeout: timeout, nextID: 1}
	if err := c.connectLocked(); err != nil {
		return nil, err
	}
	return c, nil
}

// connectLocked dials and authenticates. The caller holds c.mu (or the
// client is not yet shared). On failure it records the backoff window.
func (c *Client) connectLocked() error {
	conn, err := net.DialTimeout("tcp", c.address, c.timeout)
	if err != nil {
		c.noteDialFailureLocked(err)
		return err
	}
	c.conn = conn
	c.nextID = 1
	if err := c.authenticate(c.password); err != nil {
		conn.Close()
		c.conn = nil
		c.noteDialFailureLocked(err)
		return err
	}
	c.broken = false
	c.dialFailures = 0
	c.nextDial = time.Time{}
	c.lastDialErr = nil
	c.lastUsed = time.Now()
	return nil
}

func (c *Client) noteDialFailureLocked(err error) {
	backoff := dialBackoffBase << min(c.dialFailures, 6)
	if backoff > dialBackoffMax {
		backoff = dialBackoffMax
	}
	c.dialFailures++
	c.nextDial = time.Now().Add(backoff)
	c.lastDialErr = err
}

// ensureConnectedLocked makes c.conn usable or returns an error. Inside
// the backoff window it fails fast with the last dial error instead of
// blocking for another dial timeout.
func (c *Client) ensureConnectedLocked() error {
	if c.closed {
		return errors.New("RCON client is closed")
	}
	if c.conn != nil && !c.broken {
		if time.Since(c.lastUsed) <= idleConnTimeout {
			return nil
		}
		// Too idle to trust; replace it before it fails mid-command.
		c.conn.Close()
		c.conn = nil
	}
	if c.conn != nil {
		c.conn.Close()
		c.conn = nil
	}
	if wait := time.Until(c.nextDial); wait > 0 && c.lastDialErr != nil {
		return fmt.Errorf("RCON unavailable, retrying in %s: %w", wait.Round(10*time.Millisecond), c.lastDialErr)
	}
	return c.connectLocked()
}

func (c *Client) authenticate(password string) error {
	id := c.nextID
	c.nextID++
	if _, err := c.write(Packet{ID: id, Type: typeAuth, Payload: password}); err != nil {
		return err
	}
	// Source/CS2 servers send an empty SERVERDATA_RESPONSE_VALUE
	// before the SERVERDATA_AUTH_RESPONSE; skip anything that is not
	// the auth response, bounded by one overall deadline so a server
	// streaming junk cannot keep this loop alive forever.
	deadline := time.Now().Add(c.timeout)
	for {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return errors.New("RCON authentication: timed out")
		}
		p, _, err := c.readUntil(remaining)
		if err != nil {
			return fmt.Errorf("RCON authentication: %w", err)
		}
		if p.Type != typeAuthResponse {
			continue
		}
		if p.ID == -1 {
			return ErrAuthFailed
		}
		if p.ID == id {
			return nil
		}
	}
}

// write sends one packet and reports how many bytes reached the socket,
// so callers can tell "nothing was sent" (safe to retry on a fresh
// connection) from "maybe sent" (retrying could run the command twice).
func (c *Client) write(p Packet) (int, error) {
	if err := c.conn.SetWriteDeadline(time.Now().Add(c.timeout)); err != nil {
		return 0, err
	}
	data := EncodePacket(p)
	written := 0
	for len(data) > 0 {
		n, err := c.conn.Write(data)
		written += n
		if err != nil {
			return written, err
		}
		data = data[n:]
	}
	return written, nil
}

func (c *Client) readUntil(timeout time.Duration) (Packet, int, error) {
	if err := c.conn.SetReadDeadline(time.Now().Add(timeout)); err != nil {
		return Packet{}, 0, err
	}
	return readPacketCounted(c.conn)
}

func (c *Client) Execute(command string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.executeLocked(command, c.timeout)
}

// executeLocked runs one command, reconnecting first if the connection
// is known or suspected dead. If the command packet could not be
// written at all (stale pooled connection), it reconnects and retries
// exactly once: nothing reached the server, so the command cannot run
// twice. Once any bytes were sent, failures are reported as-is and the
// next call reconnects.
func (c *Client) executeLocked(command string, timeout time.Duration) (string, error) {
	if err := CheckCommandLength(command); err != nil {
		return "", err
	}
	if timeout <= 0 {
		timeout = 3 * time.Second
	}
	c.timeout = timeout
	if err := c.ensureConnectedLocked(); err != nil {
		return "", err
	}
	output, sent, dead, err := c.execOnceLocked(command)
	if err != nil && !sent {
		// The connection died before the command was sent (typical
		// after a server restart). Reconnect and retry once,
		// bypassing the backoff window: this failure says nothing
		// about whether the server is reachable now.
		c.broken = true
		c.nextDial = time.Time{}
		if cerr := c.ensureConnectedLocked(); cerr == nil {
			output, _, dead, err = c.execOnceLocked(command)
		}
	}
	if dead {
		c.broken = true
	}
	c.lastUsed = time.Now()
	return output, err
}

// execOnceLocked sends the command on the current connection. sent
// reports whether any command bytes reached the socket; dead reports
// whether the connection must not be reused.
//
// End-of-response detection follows the Source RCON mirror trick: an
// empty SERVERDATA_RESPONSE_VALUE packet is sent right after the
// command, and the server answers it (empty echo, then an endMarker
// packet) only after the command's output, which may span several
// packets. Two tagging styles must both be accepted:
//
//   - Classic srcds: output packets carry the command ID, then the
//     sentinel is echoed and the marker follows under the sentinel ID.
//   - CS2: packets arriving within one server frame are all answered
//     under the ID of the last of them, so the command's output itself
//     arrives under the sentinel ID, followed by the marker under the
//     same ID. Discarding payload under the sentinel ID (or using an
//     empty EXECCOMMAND as the sentinel, whose empty answer then
//     precedes the output) returns "" for every command and leaves
//     the real output unread in the socket, desyncing the pooled
//     connection for every later command.
//
// A server that never answers the sentinel is handled by a short idle
// timeout once output has started. Packets with other IDs are
// leftovers from earlier commands and are ignored.
func (c *Client) execOnceLocked(command string) (output string, sent bool, dead bool, err error) {
	if c.nextID > 1_000_000_000 {
		c.nextID = 1
	}
	commandID := c.nextID
	c.nextID++
	sentinelID := c.nextID
	c.nextID++
	written, werr := c.write(Packet{ID: commandID, Type: typeExecCommand, Payload: command})
	if werr != nil {
		return "", written > 0, true, werr
	}
	if _, werr := c.write(Packet{ID: sentinelID, Type: typeResponseValue, Payload: ""}); werr != nil {
		return "", true, true, werr
	}
	var buf bytes.Buffer
	deadline := time.Now().Add(c.timeout)
	// gotResponse: at least one packet for this command arrived, so a
	// quiet gap (or the overall deadline) ends the response instead
	// of failing it. This also covers legitimately empty output.
	gotResponse := false
	// sentinelEchoed: the empty sentinel came back; only the marker
	// can still follow, so the wait shrinks to a short drain.
	sentinelEchoed := false
	lastPacket := time.Now()
	for {
		wait := time.Until(deadline)
		if gotResponse {
			quiet := responseIdleTimeout
			if sentinelEchoed {
				quiet = sentinelDrainTimeout
			}
			if idle := time.Until(lastPacket.Add(quiet)); idle < wait {
				wait = idle
			}
		}
		if wait <= 0 {
			if gotResponse {
				// Late packets carry this command's IDs and are
				// ignored by the next Execute, so the connection
				// stays usable.
				return cleanOutput(buf.String()), true, false, nil
			}
			// Nothing arrived at all: a late response would desync
			// the next command, so drop the connection.
			return "", true, true, errors.New("RCON command timed out")
		}
		p, consumed, rerr := c.readUntil(wait)
		if rerr != nil {
			var ne net.Error
			if errors.As(rerr, &ne) && ne.Timeout() && consumed == 0 && gotResponse {
				// Clean timeout between packets after output
				// started: the response is complete as far as
				// this server will send it.
				return cleanOutput(buf.String()), true, false, nil
			}
			if buf.Len() > 0 && (errors.Is(rerr, io.EOF) || errors.Is(rerr, io.ErrUnexpectedEOF)) {
				return cleanOutput(buf.String()), true, true, nil
			}
			// Any other failure (including a timeout mid-packet,
			// consumed > 0) leaves the stream unframeable.
			return cleanOutput(buf.String()), true, true, rerr
		}
		if p.ID != commandID && p.ID != sentinelID {
			continue
		}
		gotResponse = true
		lastPacket = time.Now()
		switch {
		case p.ID == sentinelID && isEndMarker(p.Payload):
			return cleanOutput(buf.String()), true, false, nil
		case p.ID == sentinelID && p.Payload == "":
			sentinelEchoed = true
		default:
			// Output under either ID (see tagging styles above).
			sentinelEchoed = false
			buf.WriteString(p.Payload)
		}
	}
}

func (c *Client) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.closed = true
	if c.conn == nil {
		return nil
	}
	err := c.conn.Close()
	c.conn = nil
	return err
}

// Execute runs one command through the shared connection pool: calls to
// the same address with the same password reuse one authenticated
// connection instead of dialing per command. The signature and error
// behaviour are unchanged from the dial-per-command version.
func Execute(address, password, command string, timeout time.Duration) (string, error) {
	if err := CheckCommandLength(command); err != nil {
		return "", err
	}
	return defaultPool.execute(address, password, command, timeout)
}

type Status struct {
	// Players is humans+bots (the historic total), MaxPlayers the
	// server cap; Humans/Bots split the total when reported.
	Players    *int
	Humans     *int
	Bots       *int
	MaxPlayers *int
	Map        *string
	// Hostname is the server name from the "hostname:" line.
	Hostname *string
	// Version is the first token of the "version:" line, e.g.
	// "1.40.5.2/14052"; the secure/insecure marker after it feeds
	// VACActive.
	Version *string
	// VACActive reports whether VAC secure mode is active, parsed from
	// the "secure mode enabled/disabled" marker (or the version
	// line's secure/insecure token) in the status output.
	// Nil when the output carries no marker.
	VACActive *bool
	// Hibernating is true when the players line carries the
	// "(hibernating)" marker (no humans connected, match paused).
	Hibernating bool
}

// ParseStatus extracts the display fields from RCON "status" output.
// It understands both the classic Source layout and CS2's, e.g.:
//
//	hostname: My Server
//	version : 1.40.5.2/14052 1234 secure (secure mode enabled, ...)
//	map     : de_dust2
//	players : 3 humans, 2 bots (16 max)
//
// Unknown or missing lines leave the corresponding fields nil.
// spawngroupMapPattern matches CS2's status spawngroup line, the only
// place a real CS2 server names the current map (there is no "map :"
// line): `loaded spawngroup(  1)  : SV:  [1: de_dust2 | main lump | mapload]`
var spawngroupMapPattern = regexp.MustCompile(`loaded spawngroup\(\s*1\)\s*:\s*SV:\s*\[\d+:\s*([^\s|\]]+)`)

func ParseStatus(output string) Status {
	var result Status
	if match := spawngroupMapPattern.FindStringSubmatch(output); match != nil {
		m := strings.TrimPrefix(match[1], "maps/")
		result.Map = &m
	}
	lower := strings.ToLower(output)
	switch {
	case strings.Contains(lower, "secure mode disabled") || strings.Contains(lower, "insecure ("):
		active := false
		result.VACActive = &active
	case strings.Contains(lower, "secure mode enabled") || strings.Contains(lower, "secure ("):
		active := true
		result.VACActive = &active
	}
	for _, line := range strings.Split(output, "\n") {
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}
		key, value := strings.ToLower(strings.TrimSpace(parts[0])), strings.TrimSpace(parts[1])
		switch key {
		case "hostname":
			if value != "" {
				hostname := value
				result.Hostname = &hostname
			}
		case "version":
			fields := strings.Fields(value)
			if len(fields) > 0 {
				version := fields[0]
				result.Version = &version
			}
			if result.VACActive == nil {
				for _, field := range fields {
					switch strings.ToLower(strings.Trim(field, "(),;")) {
					case "insecure":
						active := false
						result.VACActive = &active
					case "secure":
						active := true
						result.VACActive = &active
					}
				}
			}
		case "map":
			fields := strings.Fields(value)
			if len(fields) > 0 {
				m := strings.Trim(fields[0], ",;")
				result.Map = &m
			}
		case "players":
			nums := extractInts(value)
			if len(nums) > 0 {
				players := nums[0]
				lowerValue := strings.ToLower(value)
				if strings.Contains(lowerValue, "human") {
					humans := nums[0]
					result.Humans = &humans
				}
				if len(nums) >= 3 && strings.Contains(lowerValue, "bot") {
					bots := nums[1]
					result.Bots = &bots
					players += bots
					if result.Humans == nil {
						humans := nums[0]
						result.Humans = &humans
					}
				}
				result.Players = &players
				if strings.Contains(lowerValue, "hibernating") {
					result.Hibernating = true
				}
				if strings.Contains(value, "(") && len(nums) >= 2 {
					// CS2 reports "(0 max)" while hibernating or
					// unreserved; that is "unknown", not a real cap,
					// and rendering it gives a bogus "2 / 0".
					if max := nums[len(nums)-1]; max > 0 {
						result.MaxPlayers = &max
					}
				}
			}
		}
	}
	return result
}

func extractInts(s string) []int {
	var values []int
	for i := 0; i < len(s); {
		if s[i] < '0' || s[i] > '9' {
			i++
			continue
		}
		j := i + 1
		for j < len(s) && s[j] >= '0' && s[j] <= '9' {
			j++
		}
		v, err := strconv.Atoi(s[i:j])
		if err == nil {
			values = append(values, v)
		}
		i = j
	}
	return values
}

// ParseStatsFPS extracts the FPS column from RCON "stats" output:
//
//	CPU   In    Out   Uptime  Users   FPS    Players
//	 7.32  0.00  0.00       0     0   63.98       2
func ParseStatsFPS(output string) *float64 {
	lines := strings.Split(output, "\n")
	for i, line := range lines {
		if !strings.Contains(line, "FPS") || i+1 >= len(lines) {
			continue
		}
		fields := strings.Fields(lines[i+1])
		if len(fields) < 6 {
			return nil
		}
		fps, err := strconv.ParseFloat(fields[5], 64)
		if err != nil {
			return nil
		}
		return &fps
	}
	return nil
}

// ParseCvarInt extracts an integer cvar value from a query response.
// CS2 answers unquoted: `game_type = 0`; classic Source quoted:
// `"mp_maxrounds" = "24" ( def. "30" )`.
func ParseCvarInt(output, name string) *int {
	for _, line := range strings.Split(output, "\n") {
		trimmed := strings.TrimSpace(line)
		trimmed = strings.TrimPrefix(trimmed, "\"")
		if !strings.HasPrefix(trimmed, name) {
			continue
		}
		rest := strings.TrimSpace(strings.TrimPrefix(trimmed[len(name):], "\""))
		if !strings.HasPrefix(rest, "=") {
			continue
		}
		fields := strings.Fields(strings.Trim(strings.TrimSpace(rest[1:]), "\""))
		if len(fields) == 0 {
			continue
		}
		if v, err := strconv.Atoi(strings.Trim(fields[0], "\"(),;")); err == nil {
			return &v
		}
	}
	return nil
}
