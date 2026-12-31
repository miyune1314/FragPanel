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
	"time"
)

const maxPacketSize = 4 << 20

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

type Client struct {
	conn    net.Conn
	timeout time.Duration
	nextID  int32
}

func Dial(address, password string, timeout time.Duration) (*Client, error) {
	if timeout <= 0 {
		timeout = 3 * time.Second
	}
	conn, err := net.DialTimeout("tcp", address, timeout)
	if err != nil {
		return nil, err
	}
	c := &Client{conn: conn, timeout: timeout, nextID: 1}
	if err := c.authenticate(password); err != nil {
		conn.Close()
		return nil, err
	}
	return c, nil
}

func (c *Client) authenticate(password string) error {
	if err := c.write(Packet{ID: c.nextID, Type: 3, Payload: password}); err != nil {
		return err
	}
	id := c.nextID
	c.nextID++
	for {
		p, err := c.readUntil(c.timeout)
		if err != nil {
			return fmt.Errorf("RCON authentication: %w", err)
		}
		if p.ID == -1 {
			return errors.New("RCON authentication failed")
		}
		if p.ID == id && p.Type == 2 {
			return nil
		}
	}
}

func (c *Client) write(p Packet) error {
	if err := c.conn.SetWriteDeadline(time.Now().Add(c.timeout)); err != nil {
		return err
	}
	data := EncodePacket(p)
	for len(data) > 0 {
		n, err := c.conn.Write(data)
		if err != nil {
			return err
		}
		data = data[n:]
	}
	return nil
}

func (c *Client) readUntil(timeout time.Duration) (Packet, error) {
	if err := c.conn.SetReadDeadline(time.Now().Add(timeout)); err != nil {
		return Packet{}, err
	}
	return readPacket(c.conn)
}

func (c *Client) Execute(command string) (string, error) {
	commandID := c.nextID
	c.nextID++
	sentinelID := c.nextID
	c.nextID++
	if err := c.write(Packet{ID: commandID, Type: 2, Payload: command}); err != nil {
		return "", err
	}
	// An empty SERVERDATA_EXECCOMMAND request gives compatible servers a
	// packet boundary that marks the end of a multi-packet command response.
	if err := c.write(Packet{ID: sentinelID, Type: 2, Payload: ""}); err != nil {
		return "", err
	}
	var output bytes.Buffer
	deadline := time.Now().Add(c.timeout)
	for {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			if output.Len() > 0 {
				return output.String(), nil
			}
			return "", errors.New("RCON command timed out")
		}
		p, err := c.readUntil(remaining)
		if err != nil {
			if ne, ok := err.(net.Error); ok && ne.Timeout() && output.Len() > 0 {
				return output.String(), nil
			}
			if errors.Is(err, io.EOF) && output.Len() > 0 {
				return output.String(), nil
			}
			return output.String(), err
		}
		if p.ID == sentinelID {
			return output.String(), nil
		}
		if p.ID == commandID {
			output.WriteString(p.Payload)
		}
	}
}

func (c *Client) Close() error { return c.conn.Close() }

func Execute(address, password, command string, timeout time.Duration) (string, error) {
	c, err := Dial(address, password, timeout)
	if err != nil {
		return "", err
	}
	defer c.Close()
	return c.Execute(command)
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
