package rcon

import (
	"errors"
	"net"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// fakeRCON is a minimal Source RCON server: it authenticates one
// password and answers every command with "ok:<command>".
type fakeRCON struct {
	listener net.Listener
	password string
	conns    atomic.Int32
	delay    time.Duration
	received chan string
	mu       sync.Mutex
	open     map[net.Conn]struct{}
}

func startFakeRCON(t *testing.T, password string) *fakeRCON {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	f := &fakeRCON{listener: listener, password: password, received: make(chan string, 64), open: make(map[net.Conn]struct{})}
	go f.acceptLoop()
	t.Cleanup(f.shutdown)
	return f
}

func (f *fakeRCON) addr() string { return f.listener.Addr().String() }

func (f *fakeRCON) acceptLoop() {
	for {
		conn, err := f.listener.Accept()
		if err != nil {
			return
		}
		f.conns.Add(1)
		f.mu.Lock()
		f.open[conn] = struct{}{}
		f.mu.Unlock()
		go f.serve(conn)
	}
}

func (f *fakeRCON) serve(conn net.Conn) {
	defer func() {
		f.mu.Lock()
		delete(f.open, conn)
		f.mu.Unlock()
		conn.Close()
	}()
	for {
		packet, err := readPacket(conn)
		if err != nil {
			return
		}
		switch {
		case packet.Type == 3: // auth
			if packet.Payload != f.password {
				_, _ = conn.Write(EncodePacket(Packet{ID: -1, Type: 2}))
				continue
			}
			_, _ = conn.Write(EncodePacket(Packet{ID: packet.ID, Type: 2}))
		case packet.Type == 0 && packet.Payload == "": // sentinel: empty echo, then end marker
			_, _ = conn.Write(EncodePacket(Packet{ID: packet.ID, Type: 0}))
			_, _ = conn.Write(EncodePacket(Packet{ID: packet.ID, Type: 0, Payload: "\x00\x01"}))
		case packet.Type == 2:
			select {
			case f.received <- packet.Payload:
			default:
			}
			if f.delay > 0 {
				time.Sleep(f.delay)
			}
			_, _ = conn.Write(EncodePacket(Packet{ID: packet.ID, Type: 0, Payload: "ok:" + packet.Payload}))
		}
	}
}

// dropConnections simulates a server restart killing existing sockets
// while the listener stays up.
func (f *fakeRCON) dropConnections() {
	f.mu.Lock()
	defer f.mu.Unlock()
	for conn := range f.open {
		conn.Close()
	}
}

func (f *fakeRCON) shutdown() {
	f.listener.Close()
	f.dropConnections()
}

func TestPoolReusesOneConnection(t *testing.T) {
	server := startFakeRCON(t, "secret")
	for i := 0; i < 3; i++ {
		output, err := Execute(server.addr(), "secret", "status", 2*time.Second)
		if err != nil {
			t.Fatalf("execute %d: %v", i, err)
		}
		if output != "ok:status" {
			t.Fatalf("execute %d output = %q", i, output)
		}
	}
	if got := server.conns.Load(); got != 1 {
		t.Fatalf("server saw %d connections, want 1 reused", got)
	}
}

func TestPoolConcurrentExecute(t *testing.T) {
	server := startFakeRCON(t, "secret")
	var wg sync.WaitGroup
	errs := make(chan error, 20)
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			output, err := Execute(server.addr(), "secret", "status", 5*time.Second)
			if err == nil && output != "ok:status" {
				err = errors.New("unexpected output " + output)
			}
			errs <- err
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	if got := server.conns.Load(); got != 1 {
		t.Fatalf("server saw %d connections, want 1", got)
	}
}

func TestPoolReconnectsAfterDrop(t *testing.T) {
	server := startFakeRCON(t, "secret")
	if _, err := Execute(server.addr(), "secret", "status", 2*time.Second); err != nil {
		t.Fatal(err)
	}
	server.dropConnections()
	// The first call after the drop may fail (bytes already sent) or
	// recover transparently (nothing sent); by the next call the pool
	// must have reconnected.
	var lastErr error
	for i := 0; i < 3; i++ {
		var output string
		output, lastErr = Execute(server.addr(), "secret", "status", 2*time.Second)
		if lastErr == nil {
			if output != "ok:status" {
				t.Fatalf("output = %q", output)
			}
			break
		}
		time.Sleep(300 * time.Millisecond)
	}
	if lastErr != nil {
		t.Fatalf("did not reconnect after drop: %v", lastErr)
	}
	if got := server.conns.Load(); got < 2 {
		t.Fatalf("server saw %d connections, want a reconnect", got)
	}
}

func TestPoolAuthFailureBacksOff(t *testing.T) {
	server := startFakeRCON(t, "right-password")
	_, err := Execute(server.addr(), "wrong-password", "status", 2*time.Second)
	if !errors.Is(err, ErrAuthFailed) {
		t.Fatalf("first error = %v, want ErrAuthFailed", err)
	}
	// Inside the backoff window the pool fails fast instead of
	// dialing (and re-authenticating) again.
	_, err = Execute(server.addr(), "wrong-password", "status", 2*time.Second)
	if err == nil || !strings.Contains(err.Error(), "retrying in") {
		t.Fatalf("second error = %v, want fail-fast backoff", err)
	}
	if got := server.conns.Load(); got != 1 {
		t.Fatalf("server saw %d connections, want 1 (no redial during backoff)", got)
	}
}

func TestPoolBusyConnectionTimesOut(t *testing.T) {
	server := startFakeRCON(t, "secret")
	server.delay = 400 * time.Millisecond
	done := make(chan error, 1)
	go func() {
		_, err := Execute(server.addr(), "secret", "slow", 3*time.Second)
		done <- err
	}()
	<-server.received // first command is in flight
	_, err := Execute(server.addr(), "secret", "status", 50*time.Millisecond)
	if err == nil || !strings.Contains(err.Error(), "busy") {
		t.Fatalf("queued execute error = %v, want busy timeout", err)
	}
	if err := <-done; err != nil {
		t.Fatalf("first execute: %v", err)
	}
}

func TestClientReconnectsAfterDrop(t *testing.T) {
	server := startFakeRCON(t, "secret")
	client, err := Dial(server.addr(), "secret", 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	if _, err := client.Execute("status"); err != nil {
		t.Fatal(err)
	}
	server.dropConnections()
	var lastErr error
	for i := 0; i < 3; i++ {
		_, lastErr = client.Execute("status")
		if lastErr == nil {
			break
		}
		time.Sleep(300 * time.Millisecond)
	}
	if lastErr != nil {
		t.Fatalf("client did not reconnect: %v", lastErr)
	}
	if _, err := client.Execute("status"); err != nil {
		t.Fatalf("execute after reconnect: %v", err)
	}
}
