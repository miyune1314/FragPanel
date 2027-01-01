package rcon

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"
)

const maxPacketSize = 4 << 20

// ErrAuthFailed is returned when the server rejects the RCON password.
// The message is unchanged from earlier versions; callers may now also
// match it with errors.Is.
var ErrAuthFailed = errors.New("RCON authentication failed")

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
	var header [4]byte
	if _, err := io.ReadFull(conn, header[:]); err != nil {
		return Packet{}, err
	}
	n := int(binary.LittleEndian.Uint32(header[:]))
	if n < 10 || n > maxPacketSize {
		return Packet{}, fmt.Errorf("invalid RCON packet length %d", n)
	}
	data := make([]byte, 4+n)
	copy(data[:4], header[:])
	if _, err := io.ReadFull(conn, data[4:]); err != nil {
		return Packet{}, err
	}
	return DecodePacket(data)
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
	if _, err := c.write(Packet{ID: id, Type: 3, Payload: password}); err != nil {
		return err
	}
	for {
		p, err := c.readUntil(c.timeout)
		if err != nil {
			return fmt.Errorf("RCON authentication: %w", err)
		}
		if p.ID == -1 {
			return ErrAuthFailed
		}
		if p.ID == id && p.Type == 2 {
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

func (c *Client) readUntil(timeout time.Duration) (Packet, error) {
	if err := c.conn.SetReadDeadline(time.Now().Add(timeout)); err != nil {
		return Packet{}, err
	}
	return readPacket(c.conn)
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
func (c *Client) execOnceLocked(command string) (output string, sent bool, dead bool, err error) {
	if c.nextID > 1_000_000_000 {
		c.nextID = 1
	}
	commandID := c.nextID
	c.nextID++
	sentinelID := c.nextID
	c.nextID++
	written, werr := c.write(Packet{ID: commandID, Type: 2, Payload: command})
	if werr != nil {
		return "", written > 0, true, werr
	}
	// An empty SERVERDATA_EXECCOMMAND request gives compatible servers a
	// packet boundary that marks the end of a multi-packet command response.
	if _, werr := c.write(Packet{ID: sentinelID, Type: 2, Payload: ""}); werr != nil {
		return "", true, true, werr
	}
	var buf bytes.Buffer
	deadline := time.Now().Add(c.timeout)
	for {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			if buf.Len() > 0 {
				// Late packets carry this command's ID and are
				// ignored by the next Execute, so the connection
				// stays usable.
				return buf.String(), true, false, nil
			}
			return "", true, true, errors.New("RCON command timed out")
		}
		p, rerr := c.readUntil(remaining)
		if rerr != nil {
			if ne, ok := rerr.(net.Error); ok && ne.Timeout() && buf.Len() > 0 {
				return buf.String(), true, false, nil
			}
			if errors.Is(rerr, io.EOF) && buf.Len() > 0 {
				return buf.String(), true, true, nil
			}
			return buf.String(), true, true, rerr
		}
		if p.ID == sentinelID {
			return buf.String(), true, false, nil
		}
		if p.ID == commandID {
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
	return defaultPool.execute(address, password, command, timeout)
}

type Status struct {
	Players    *int
	MaxPlayers *int
	Map        *string
}

func ParseStatus(output string) Status {
	var result Status
	for _, line := range strings.Split(output, "\n") {
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}
		key, value := strings.ToLower(strings.TrimSpace(parts[0])), strings.TrimSpace(parts[1])
		switch key {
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
				if len(nums) >= 3 && strings.Contains(strings.ToLower(value), "bot") {
					players += nums[1]
				}
				result.Players = &players
				if strings.Contains(value, "(") && len(nums) >= 2 {
					max := nums[len(nums)-1]
					result.MaxPlayers = &max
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
