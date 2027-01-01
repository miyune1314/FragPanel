package rcon

import (
	"errors"
	"net"
	"strings"
	"testing"
	"time"
)

func TestPacketRoundTrip(t *testing.T) {
	want := Packet{ID: 123, Type: 2, Payload: "status"}
	got, err := DecodePacket(EncodePacket(want))
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("decoded packet = %#v, want %#v", got, want)
	}
}

func TestAuthAndMultiPacketCommand(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	serverErr := make(chan error, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			serverErr <- err
			return
		}
		defer conn.Close()
		auth, err := readPacket(conn)
		if err == nil && (auth.Type != 3 || auth.Payload != "secret") {
			serverErr <- errUnexpected("bad auth request")
			return
		}
		if err == nil {
			_, err = conn.Write(EncodePacket(Packet{ID: auth.ID, Type: 2}))
		}
		if err == nil {
			command, readErr := readPacket(conn)
			err = readErr
			if err == nil && (command.Type != 2 || command.Payload != "status") {
				err = errUnexpected("bad command")
			}
			if err == nil {
				_, err = conn.Write(EncodePacket(Packet{ID: command.ID, Type: 0, Payload: "players : 2"}))
			}
		}
		if err == nil {
			sentinel, readErr := readPacket(conn)
			err = readErr
			if err == nil && (sentinel.Type != 0 || sentinel.Payload != "") {
				err = errUnexpected("bad response sentinel")
			}
			if err == nil {
				_, err = conn.Write(EncodePacket(Packet{ID: sentinel.ID, Type: 0}))
			}
			if err == nil {
				_, err = conn.Write(EncodePacket(Packet{ID: sentinel.ID, Type: 0, Payload: "\x00\x01"}))
			}
		}
		serverErr <- err
	}()

	client, err := Dial(listener.Addr().String(), "secret", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	output, err := client.Execute("status")
	_ = client.Close()
	if err != nil {
		t.Fatal(err)
	}
	if output != "players : 2" {
		t.Fatalf("output = %q", output)
	}
	if err := <-serverErr; err != nil {
		t.Fatal(err)
	}
}

type errUnexpected string

func (e errUnexpected) Error() string { return string(e) }

func TestParseStatus(t *testing.T) {
	got := ParseStatus("hostname: example\nmap     : de_dust2\nplayers : 3 humans, 2 bots (16 max)\n")
	if got.Map == nil || *got.Map != "de_dust2" || got.Players == nil || *got.Players != 5 || got.MaxPlayers == nil || *got.MaxPlayers != 16 {
		t.Fatalf("unexpected status: %#v", got)
	}
	// Real CS2 hibernating line: "(0 max)" means unknown, not a cap of 0.
	hibernating := ParseStatus("players  : 0 humans, 2 bots (0 max) (hibernating) (unreserved)\n")
	if hibernating.Players == nil || *hibernating.Players != 2 || hibernating.MaxPlayers != nil {
		t.Fatalf("hibernating players/max = %v/%v, want 2/nil", hibernating.Players, hibernating.MaxPlayers)
	}
}

func TestParseStatusExtendedFields(t *testing.T) {
	output := "hostname: Arena North\n" +
		"version : 1.40.5.2/14052 1234 secure (secure mode enabled, disconnected from Steam3)\n" +
		"map     : de_mirage\n" +
		"players : 3 humans, 2 bots (16 max)\n"
	got := ParseStatus(output)
	if got.Hostname == nil || *got.Hostname != "Arena North" {
		t.Fatalf("hostname = %v", got.Hostname)
	}
	if got.Version == nil || *got.Version != "1.40.5.2/14052" {
		t.Fatalf("version = %v", got.Version)
	}
	if got.Humans == nil || *got.Humans != 3 || got.Bots == nil || *got.Bots != 2 {
		t.Fatalf("humans/bots = %v/%v", got.Humans, got.Bots)
	}
	if got.Players == nil || *got.Players != 5 || got.MaxPlayers == nil || *got.MaxPlayers != 16 {
		t.Fatalf("players/max = %v/%v, want total 5/16", got.Players, got.MaxPlayers)
	}
	if got.VACActive == nil || !*got.VACActive {
		t.Fatalf("vacActive = %v, want true", got.VACActive)
	}

	// Bare insecure token on the version line, no parenthesised marker.
	insecure := ParseStatus("version : 1.40.5.2/14052 1234 insecure\nplayers : 0 humans, 0 bots (10 max)\n")
	if insecure.VACActive == nil || *insecure.VACActive {
		t.Fatalf("insecure vacActive = %v, want false", insecure.VACActive)
	}
	if insecure.Humans == nil || *insecure.Humans != 0 || insecure.Bots == nil || *insecure.Bots != 0 {
		t.Fatalf("zero humans/bots = %v/%v", insecure.Humans, insecure.Bots)
	}
}

func TestCommandLengthGuard(t *testing.T) {
	if err := CheckCommandLength(strings.Repeat("a", MaxCommandBytes)); err != nil {
		t.Fatalf("510-byte command rejected: %v", err)
	}
	err := CheckCommandLength(strings.Repeat("a", MaxCommandBytes+1))
	if err == nil || !errors.Is(err, ErrCommandTooLong) {
		t.Fatalf("511-byte command error = %v, want ErrCommandTooLong", err)
	}
	if !strings.Contains(err.Error(), "命令过长") || !strings.Contains(err.Error(), "IP") {
		t.Fatalf("error should explain in Chinese: %v", err)
	}
	// Execute refuses before dialing: an unroutable address still
	// yields the length error, not a dial error.
	if _, err := Execute("127.0.0.1:1", "pw", strings.Repeat("a", MaxCommandBytes+1), time.Second); !errors.Is(err, ErrCommandTooLong) {
		t.Fatalf("Execute error = %v, want ErrCommandTooLong", err)
	}
}

func TestParseStatsFPSAndCvarInt(t *testing.T) {
	fps := ParseStatsFPS("CPU   In    Out   Uptime  Users   FPS    Players\n 7.32  0.00  0.00       0     0   63.98       2\n")
	if fps == nil || *fps != 63.98 {
		t.Fatalf("fps = %v, want 63.98", fps)
	}
	if got := ParseCvarInt("game_type = 0\n", "game_type"); got == nil || *got != 0 {
		t.Fatalf("game_type = %v, want 0", got)
	}
	if got := ParseCvarInt("\"mp_maxrounds\" = \"24\" ( def. \"30\" )\n", "mp_maxrounds"); got == nil || *got != 24 {
		t.Fatalf("mp_maxrounds = %v, want 24", got)
	}
	if got := ParseCvarInt("Unknown command 'x'!\n", "x"); got != nil {
		t.Fatalf("unknown cvar = %v, want nil", got)
	}
}
