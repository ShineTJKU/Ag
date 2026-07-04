package bus

import (
	"bufio"
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// RedisClient is a minimal Redis client that reuses a process-level connection
// pool (P4-2). It supports the commands needed by the ingress distributed-
// state backend (SET NX EX, GET, SET, INCR, EXPIRE, EVAL, DEL).
//
// This exists so the ingress layer can share Redis with the message bus
// without taking a third-party dependency. Each Exec reuses a pooled
// connection — no per-command Dial.
type RedisClient struct {
	pool        *connPool
	password    string
	db          int
	dialTimeout time.Duration
}

// NewRedisClient parses a redis:// URL into a RedisClient with a connection pool.
func NewRedisClient(rawURL string, dialTimeout time.Duration) (*RedisClient, error) {
	if rawURL == "" {
		rawURL = "redis://127.0.0.1:6379/0"
	}
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return nil, err
	}
	if parsed.Scheme != "redis" {
		return nil, fmt.Errorf("unsupported redis scheme %q", parsed.Scheme)
	}
	db := 0
	if strings.Trim(parsed.Path, "/") != "" {
		db, _ = strconv.Atoi(strings.Trim(parsed.Path, "/"))
	}
	password, _ := parsed.User.Password()
	if dialTimeout <= 0 {
		dialTimeout = 5 * time.Second
	}
	return &RedisClient{
		pool:        newConnPool(parsed.Host, nil, 8, 5*time.Minute, dialTimeout),
		password:    password,
		db:          db,
		dialTimeout: dialTimeout,
	}, nil
}

// newRedisClientWithDialer is for tests.
func newRedisClientWithDialer(rawURL string, dial dialFunc, maxIdle int, idleTTL time.Duration, dialTimeout time.Duration) (*RedisClient, error) {
	if rawURL == "" {
		rawURL = "redis://127.0.0.1:6379/0"
	}
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return nil, err
	}
	if parsed.Scheme != "redis" {
		return nil, fmt.Errorf("unsupported redis scheme %q", parsed.Scheme)
	}
	db := 0
	if strings.Trim(parsed.Path, "/") != "" {
		db, _ = strconv.Atoi(strings.Trim(parsed.Path, "/"))
	}
	password, _ := parsed.User.Password()
	if dialTimeout <= 0 {
		dialTimeout = 5 * time.Second
	}
	return &RedisClient{
		pool:        newConnPool(parsed.Host, dial, maxIdle, idleTTL, dialTimeout),
		password:    password,
		db:          db,
		dialTimeout: dialTimeout,
	}, nil
}

// Exec runs a single Redis command on a pooled connection and returns the
// simple-string / integer / bulk-string reply. Array replies are not supported
// (the ingress state backend does not need them).
func (c *RedisClient) Exec(ctx context.Context, args ...string) (string, error) {
	conn, err := c.pool.get(ctx)
	if err != nil {
		return "", err
	}

	if !conn.authenticated && c.password != "" {
		if _, err := writeCommand(conn.conn, conn.reader, "AUTH", c.password); err != nil {
			c.pool.discard(conn)
			return "", err
		}
		conn.authenticated = true
	}
	if !conn.dbSelected && c.db > 0 {
		if _, err := writeCommand(conn.conn, conn.reader, "SELECT", strconv.Itoa(c.db)); err != nil {
			c.pool.discard(conn)
			return "", err
		}
		conn.dbSelected = true
	}

	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.conn.SetDeadline(deadline)
	} else {
		_ = conn.conn.SetDeadline(time.Now().Add(5 * time.Second))
	}

	result, err := writeCommand(conn.conn, conn.reader, args...)
	if err != nil {
		c.pool.discard(conn)
		return "", err
	}
	c.pool.put(conn)
	return result, nil
}

// DialCount returns the total number of TCP dials performed by the underlying
// pool. Exposed for tests to verify connection reuse.
func (c *RedisClient) DialCount() int64 {
	if c.pool == nil {
		return 0
	}
	return c.pool.DialCount()
}

// Close releases all pooled connections.
func (c *RedisClient) Close() error {
	if c.pool == nil {
		return nil
	}
	return c.pool.close()
}

// reader is retained for compatibility with any external callers that might
// reference it (none currently, but kept to avoid breakage).
var _ = bufio.NewReader
