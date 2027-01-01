package rcon

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"sync"
	"time"
)

// pool reuses one authenticated Client per (address, password) pair.
// Status polling, metrics and user commands for the same instance share
// the connection and are serialized on it (the protocol allows one
// in-flight command per connection); different instances run in
// parallel. Entries idle longer than idleConnTimeout are evicted
// lazily on later calls, and the pool is capped so stale entries from
// deleted instances or changed passwords cannot accumulate forever.
type pool struct {
	mu      sync.Mutex
	entries map[string]*poolEntry
	max     int
}

type poolEntry struct {
	client *Client
	// sem (capacity 1) serializes commands on this connection with a
	// bounded wait, unlike a plain mutex.
	sem      chan struct{}
	lastUsed time.Time
}

const maxPoolEntries = 64

var defaultPool = &pool{entries: make(map[string]*poolEntry), max: maxPoolEntries}

func poolKey(address, password string) string {
	// Hash the password so it never sits in a map key that could end
	// up in a log line or heap dump label. The Client still holds it
	// for reconnects; that is unavoidable and stays in memory only.
	sum := sha256.Sum256([]byte(password))
	return address + "\x00" + hex.EncodeToString(sum[:])
}

func (p *pool) execute(address, password, command string, timeout time.Duration) (string, error) {
	if timeout <= 0 {
		timeout = 3 * time.Second
	}
	entry := p.acquire(address, password, timeout)

	// Wait for the connection, but not forever: a queued status poll
	// should fail with a clear error instead of stacking up behind a
	// slow command.
	timer := time.NewTimer(timeout)
	select {
	case entry.sem <- struct{}{}:
		timer.Stop()
	case <-timer.C:
		return "", errors.New("RCON connection is busy with another command")
	}
	defer func() { <-entry.sem }()

	entry.client.mu.Lock()
	defer entry.client.mu.Unlock()
	return entry.client.executeLocked(command, timeout)
}

// acquire returns the pooled entry for the pair, creating it (without
// dialing yet; the first Execute connects) and evicting idle or excess
// entries. Evicted clients are closed outside the pool lock.
func (p *pool) acquire(address, password string, timeout time.Duration) *poolEntry {
	key := poolKey(address, password)
	now := time.Now()

	p.mu.Lock()
	var evicted []*Client
	for k, e := range p.entries {
		if k != key && now.Sub(e.lastUsed) > idleConnTimeout {
			evicted = append(evicted, e.client)
			delete(p.entries, k)
		}
	}
	entry, ok := p.entries[key]
	if !ok {
		entry = &poolEntry{
			client: &Client{address: address, password: password, timeout: timeout, nextID: 1, broken: true},
			sem:    make(chan struct{}, 1),
		}
		p.entries[key] = entry
	}
	entry.lastUsed = now
	for len(p.entries) > p.max {
		oldestKey, oldest := "", time.Time{}
		for k, e := range p.entries {
			if k != key && (oldestKey == "" || e.lastUsed.Before(oldest)) {
				oldestKey, oldest = k, e.lastUsed
			}
		}
		if oldestKey == "" {
			break
		}
		evicted = append(evicted, p.entries[oldestKey].client)
		delete(p.entries, oldestKey)
	}
	p.mu.Unlock()

	for _, c := range evicted {
		_ = c.Close()
	}
	return entry
}

// CloseAll closes every pooled connection. It is meant for shutdown
// paths and tests; the pool stays usable afterwards.
func CloseAll() {
	defaultPool.mu.Lock()
	entries := defaultPool.entries
	defaultPool.entries = make(map[string]*poolEntry)
	defaultPool.mu.Unlock()
	for _, e := range entries {
		_ = e.client.Close()
	}
}
