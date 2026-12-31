package rcon

import (
	"net"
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
			if err == nil && sentinel.Type != 2 {
				err = errUnexpected("bad response sentinel")
			}
			if err == nil {
				_, err = conn.Write(EncodePacket(Packet{ID: sentinel.ID, Type: 0}))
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
}
