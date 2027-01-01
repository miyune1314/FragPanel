package rcon

import (
	"net"
	"strings"
	"testing"
	"time"
)

// scriptedServer accepts one connection, authenticates it (sending the
// empty SERVERDATA_RESPONSE_VALUE that precedes the auth response on
// Source/CS2 servers), then hands each command+sentinel pair to handle.
// handle returns the packets to write back, in order. It runs until the
// client disconnects.
func scriptedServer(t *testing.T, handle func(cmd, sentinel Packet) []Packet) (addr string, errs chan error) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })
	errs = make(chan error, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			errs <- err
			return
		}
		defer conn.Close()
		auth, err := readPacket(conn)
		if err != nil {
			errs <- err
			return
		}
		// Empty RESPONSE_VALUE first, then AUTH_RESPONSE, like srcds/CS2.
		if _, err := conn.Write(EncodePacket(Packet{ID: auth.ID, Type: 0})); err != nil {
			errs <- err
			return
		}
		if _, err := conn.Write(EncodePacket(Packet{ID: auth.ID, Type: 2})); err != nil {
			errs <- err
			return
		}
		for {
			cmd, err := readPacket(conn)
			if err != nil {
				errs <- nil // client went away; normal end of test
				return
			}
			sentinel, err := readPacket(conn)
			if err != nil {
				errs <- err
				return
			}
			for _, p := range handle(cmd, sentinel) {
				if _, err := conn.Write(EncodePacket(p)); err != nil {
					errs <- err
					return
				}
			}
		}
	}()
	return listener.Addr().String(), errs
}

// TestCS2CoalescedResponse reproduces the real CS2 behaviour behind the
// empty-output bug: the command and the sentinel arrive within one
// server frame, so CS2 tags the command's output with the sentinel's
// ID (the last packet's ID) and finishes with the "\x00\x01" marker
// under the same ID. The old client used an empty EXECCOMMAND as the
// sentinel and discarded any payload arriving under the sentinel ID,
// so every command returned "" and the real output piled up unread.
func TestCS2CoalescedResponse(t *testing.T) {
	addr, errs := scriptedServer(t, func(cmd, sentinel Packet) []Packet {
		if sentinel.Type != 0 || sentinel.Payload != "" {
			t.Errorf("sentinel = type %d payload %q, want empty SERVERDATA_RESPONSE_VALUE", sentinel.Type, sentinel.Payload)
		}
		return []Packet{
			{ID: sentinel.ID, Type: 0, Payload: "hostname: match-1\nmap     : de_dust2\n"},
			{ID: sentinel.ID, Type: 0, Payload: "players : 0 humans, 0 bots (16 max)\n"},
			{ID: sentinel.ID, Type: 0, Payload: "\x00\x01"},
		}
	})
	client, err := Dial(addr, "secret", 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	for i := 0; i < 2; i++ { // second run proves the pooled conn stayed in sync
		output, err := client.Execute("status")
		if err != nil {
			t.Fatalf("execute %d: %v", i, err)
		}
		if !strings.Contains(output, "de_dust2") || !strings.Contains(output, "players") {
			t.Fatalf("execute %d output = %q", i, output)
		}
	}
	_ = client.Close()
	if err := <-errs; err != nil {
		t.Fatal(err)
	}
}

// TestClassicMultiPacketResponse covers older Source servers: output
// under the command ID, then the empty sentinel echoed back, then the
// marker packet.
func TestClassicMultiPacketResponse(t *testing.T) {
	addr, errs := scriptedServer(t, func(cmd, sentinel Packet) []Packet {
		return []Packet{
			{ID: cmd.ID, Type: 0, Payload: strings.Repeat("a", 4000)},
			{ID: cmd.ID, Type: 0, Payload: strings.Repeat("b", 4000)},
			{ID: cmd.ID, Type: 0, Payload: "tail\n"},
			{ID: sentinel.ID, Type: 0, Payload: ""},
			{ID: sentinel.ID, Type: 0, Payload: "\x00\x01"},
		}
	})
	client, err := Dial(addr, "secret", 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	output, err := client.Execute("cvarlist")
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Repeat("a", 4000) + strings.Repeat("b", 4000) + "tail\n"
	if output != want {
		t.Fatalf("output len = %d, want %d", len(output), len(want))
	}
	_ = client.Close()
	if err := <-errs; err != nil {
		t.Fatal(err)
	}
}

// TestEmptyOutputCommand: a command that prints nothing must return
// "" promptly (not after a timeout) in both tagging styles, and the
// connection must stay usable.
func TestEmptyOutputCommand(t *testing.T) {
	calls := 0
	addr, errs := scriptedServer(t, func(cmd, sentinel Packet) []Packet {
		calls++
		if calls == 1 {
			// CS2 coalesced: empty answer under the sentinel ID.
			return []Packet{
				{ID: sentinel.ID, Type: 0, Payload: ""},
				{ID: sentinel.ID, Type: 0, Payload: "\x00\x01"},
			}
		}
		return []Packet{
			{ID: cmd.ID, Type: 0, Payload: "ok\n"},
			{ID: sentinel.ID, Type: 0, Payload: "\x00\x01"},
		}
	})
	client, err := Dial(addr, "secret", 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	start := time.Now()
	output, err := client.Execute("mp_restartgame 1")
	if err != nil {
		t.Fatal(err)
	}
	if output != "" {
		t.Fatalf("output = %q, want empty", output)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("empty-output command took %s, want prompt return", elapsed)
	}
	output, err = client.Execute("echo ok")
	if err != nil || output != "ok\n" {
		t.Fatalf("second execute = %q, %v", output, err)
	}
	_ = client.Close()
	if err := <-errs; err != nil {
		t.Fatal(err)
	}
}

// TestNoMarkerFallsBackToIdleTimeout: a server that never answers the
// sentinel still yields its output after a short quiet gap instead of
// the full command timeout.
func TestNoMarkerFallsBackToIdleTimeout(t *testing.T) {
	addr, errs := scriptedServer(t, func(cmd, sentinel Packet) []Packet {
		return []Packet{{ID: cmd.ID, Type: 0, Payload: "stats line\n"}}
	})
	client, err := Dial(addr, "secret", 3*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	start := time.Now()
	output, err := client.Execute("stats")
	if err != nil {
		t.Fatal(err)
	}
	if output != "stats line\n" {
		t.Fatalf("output = %q", output)
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("took %s, want idle-timeout return well under 3s", elapsed)
	}
	_ = client.Close()
	if err := <-errs; err != nil {
		t.Fatal(err)
	}
}

// TestStalePacketsIgnored: leftovers from an earlier command (unknown
// IDs) must not leak into the next command's output.
func TestStalePacketsIgnored(t *testing.T) {
	addr, errs := scriptedServer(t, func(cmd, sentinel Packet) []Packet {
		return []Packet{
			{ID: cmd.ID - 100, Type: 0, Payload: "stale\n"},
			{ID: sentinel.ID, Type: 0, Payload: "fresh\n"},
			{ID: sentinel.ID, Type: 0, Payload: "\x00\x01"},
		}
	})
	client, err := Dial(addr, "secret", 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	output, err := client.Execute("status")
	if err != nil {
		t.Fatal(err)
	}
	if output != "fresh\n" {
		t.Fatalf("output = %q", output)
	}
	_ = client.Close()
	if err := <-errs; err != nil {
		t.Fatal(err)
	}
}

// TestFragmentedTCPResponse: response packets dribbled in small TCP
// chunks (splitting headers and bodies) must still reassemble.
func TestFragmentedTCPResponse(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		auth, err := readPacket(conn)
		if err != nil {
			return
		}
		_, _ = conn.Write(EncodePacket(Packet{ID: auth.ID, Type: 2}))
		cmd, err := readPacket(conn)
		if err != nil {
			return
		}
		sentinel, err := readPacket(conn)
		if err != nil {
			return
		}
		_ = cmd
		var wire []byte
		wire = append(wire, EncodePacket(Packet{ID: sentinel.ID, Type: 0, Payload: "map     : de_dust2\n"})...)
		wire = append(wire, EncodePacket(Packet{ID: sentinel.ID, Type: 0, Payload: "\x00\x01"})...)
		for len(wire) > 0 {
			n := 3
			if len(wire) < n {
				n = len(wire)
			}
			if _, err := conn.Write(wire[:n]); err != nil {
				return
			}
			wire = wire[n:]
			time.Sleep(2 * time.Millisecond)
		}
		// Hold the connection open until the client closes it.
		_, _ = readPacket(conn)
	}()
	client, err := Dial(listener.Addr().String(), "secret", 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	output, err := client.Execute("status")
	if err != nil {
		t.Fatal(err)
	}
	if output != "map     : de_dust2\n" {
		t.Fatalf("output = %q", output)
	}
}

// TestPartialPacketTimeoutReconnects: if a read times out mid-packet
// the byte stream can no longer be framed, so the connection must be
// dropped and the next command must reconnect instead of parsing the
// leftover bytes as a new packet header.
func TestPartialPacketTimeoutReconnects(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	conns := make(chan struct{}, 4)
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			conns <- struct{}{}
			go func(conn net.Conn) {
				defer conn.Close()
				auth, err := readPacket(conn)
				if err != nil {
					return
				}
				_, _ = conn.Write(EncodePacket(Packet{ID: auth.ID, Type: 2}))
				cmd, err := readPacket(conn)
				if err != nil {
					return
				}
				sentinel, err := readPacket(conn)
				if err != nil {
					return
				}
				if cmd.Payload == "hang" {
					// Half a packet, then silence.
					full := EncodePacket(Packet{ID: sentinel.ID, Type: 0, Payload: "never finished"})
					_, _ = conn.Write(full[:6])
					_, _ = readPacket(conn) // until client drops us
					return
				}
				_, _ = conn.Write(EncodePacket(Packet{ID: sentinel.ID, Type: 0, Payload: "ok\n"}))
				_, _ = conn.Write(EncodePacket(Packet{ID: sentinel.ID, Type: 0, Payload: "\x00\x01"}))
				_, _ = readPacket(conn)
			}(conn)
		}
	}()
	client, err := Dial(listener.Addr().String(), "secret", 400*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	if _, err := client.Execute("hang"); err == nil {
		t.Fatal("hang command unexpectedly succeeded")
	}
	// Backoff after a broken (not dial) failure must not block this:
	// executeLocked reconnects because the connection is marked dead.
	output, err := client.Execute("status")
	if err != nil {
		t.Fatalf("execute after partial packet: %v", err)
	}
	if output != "ok\n" {
		t.Fatalf("output = %q", output)
	}
	if got := len(conns); got != 2 {
		t.Fatalf("server saw %d connections, want 2 (reconnect)", got)
	}
}

// TestCS2PaddedEndMarker: real CS2 pads the marker payload with extra
// zero bytes; it must still end the response and never leak into output.
func TestCS2PaddedEndMarker(t *testing.T) {
	addr, errs := scriptedServer(t, func(cmd, sentinel Packet) []Packet {
		return []Packet{
			{ID: sentinel.ID, Type: 0, Payload: "fragpanel-verify-ok\n"},
			{ID: sentinel.ID, Type: 0, Payload: "\x00\x01\x00\x00"},
		}
	})
	client, err := Dial(addr, "secret", 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	output, err := client.Execute("echo fragpanel-verify-ok")
	if err != nil {
		t.Fatal(err)
	}
	if output != "fragpanel-verify-ok\n" {
		t.Fatalf("output = %q, want clean echo output", output)
	}
	_ = client.Close()
	if err := <-errs; err != nil {
		t.Fatal(err)
	}
}

// TestParseStatusRealCS2 uses a status capture from a real CS2 server:
// no "map :" line (map only in the spawngroup line), 0 humans/2 bots.
func TestParseStatusRealCS2(t *testing.T) {
	output := "hostname : Counter-Strike 2\n" +
		"version  : 1.42.0.2/14202 10955 secure  public\n" +
		"players  : 0 humans, 2 bots (0 max) (hibernating) (unreserved)\n" +
		"---------spawngroups----\n" +
		"loaded spawngroup(  1)  : SV:  [1: de_dust2 | main lump | mapload]\n" +
		"loaded spawngroup(  2)  : SV:  [2: maps/prefabs/de_dust2/de_dust2_skybox | main lump | mapload | point_prefab]\n"
	got := ParseStatus(output)
	if got.Map == nil || *got.Map != "de_dust2" {
		t.Fatalf("map = %v, want de_dust2", got.Map)
	}
	if got.Hostname == nil || *got.Hostname != "Counter-Strike 2" {
		t.Fatalf("hostname = %v", got.Hostname)
	}
	if got.Players == nil || *got.Players != 2 || got.Humans == nil || *got.Humans != 0 || got.Bots == nil || *got.Bots != 2 {
		t.Fatalf("players/humans/bots = %v/%v/%v", got.Players, got.Humans, got.Bots)
	}
	if got.VACActive == nil || !*got.VACActive {
		t.Fatalf("vacActive = %v, want true", got.VACActive)
	}
}
