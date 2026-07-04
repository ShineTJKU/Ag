package bus

import (
	"bufio"
	"context"
	"errors"
	"net"
	"sync"
	"sync/atomic"
	"time"
)

// errPoolClosed is returned when get is called after close.
var errPoolClosed = errors.New("bus: connection pool is closed")

// pooledConn wraps a long-lived Redis connection with its buffered reader.
// The authenticated/dbSelected flags ensure AUTH and SELECT are performed only
// once per connection lifecycle, not on every reuse — this is the key
// difference from the old per-command Dial pattern.
type pooledConn struct {
	conn          net.Conn
	reader        *bufio.Reader
	authenticated bool
	dbSelected    bool
	lastUsed      time.Time
}

// dialFunc is the signature of the function used to create new connections.
// It matches net.Dialer.DialContext so tests can inject a fake.
type dialFunc func(ctx context.Context, network, addr string) (net.Conn, error)

// connPool is a process-level connection pool for Redis. It maintains up to
// maxIdle reusable connections; get returns a free connection or dials a new
// one (respecting context timeout). Connections that error during use should
// be discarded via discard() rather than returned, so the next get re-dials.
//
// This replaces the per-command DialContext pattern that caused port exhaustion
// under load (P4-2). Now 1000 Publish calls reuse at most maxIdle connections.
type connPool struct {
	addr    string
	dial    dialFunc
	maxIdle int
	idleTTL time.Duration

	mu     sync.Mutex
	free   []*pooledConn
	closed bool

	dialCount int64 // atomic; exposed via DialCount() for tests
}

// newConnPool creates a pool that dials addr using the given dial function.
// If dial is nil, a default net.Dialer with the given timeout is used.
func newConnPool(addr string, dial dialFunc, maxIdle int, idleTTL time.Duration, dialTimeout time.Duration) *connPool {
	if maxIdle <= 0 {
		maxIdle = 8
	}
	if idleTTL <= 0 {
		idleTTL = 5 * time.Minute
	}
	if dial == nil {
		if dialTimeout <= 0 {
			dialTimeout = 5 * time.Second
		}
		d := &net.Dialer{Timeout: dialTimeout}
		dial = d.DialContext
	}
	return &connPool{addr: addr, dial: dial, maxIdle: maxIdle, idleTTL: idleTTL}
}

// DialCount returns the total number of TCP dials performed by this pool.
// Tests use this to verify connection reuse (e.g. 1000 publishes => <= maxIdle dials).
func (p *connPool) DialCount() int64 {
	return atomic.LoadInt64(&p.dialCount)
}

// get returns a pooled connection (dialing a new one if needed).
// Returns errPoolClosed if the pool has been closed.
func (p *connPool) get(ctx context.Context) (*pooledConn, error) {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return nil, errPoolClosed
	}
	now := time.Now()
	for len(p.free) > 0 {
		c := p.free[len(p.free)-1]
		p.free = p.free[:len(p.free)-1]
		if now.Sub(c.lastUsed) > p.idleTTL {
			c.conn.Close()
			continue
		}
		p.mu.Unlock()
		return c, nil
	}
	p.mu.Unlock()

	atomic.AddInt64(&p.dialCount, 1)
	conn, err := p.dial(ctx, "tcp", p.addr)
	if err != nil {
		return nil, err
	}
	return &pooledConn{
		conn:     conn,
		reader:   bufio.NewReader(conn),
		lastUsed: now,
	}, nil
}

// put returns a connection to the pool for reuse. If the pool is closed or
// full, the connection is closed. The connection deadline is cleared so a
// later reuse is not affected by a stale deadline.
func (p *connPool) put(c *pooledConn) {
	_ = c.conn.SetDeadline(time.Time{})
	c.lastUsed = time.Now()
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		c.conn.Close()
		return
	}
	if len(p.free) >= p.maxIdle {
		c.conn.Close()
		return
	}
	p.free = append(p.free, c)
}

// discard closes a connection instead of returning it. Use this when a command
// returned an error — the connection may be in a bad state and must not be
// reused. The next get will dial a fresh connection (automatic reconnect).
func (p *connPool) discard(c *pooledConn) {
	c.conn.Close()
}

// close closes all pooled connections and marks the pool as closed.
// Subsequent get calls return errPoolClosed.
func (p *connPool) close() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.closed = true
	for _, c := range p.free {
		c.conn.Close()
	}
	p.free = nil
	return nil
}
