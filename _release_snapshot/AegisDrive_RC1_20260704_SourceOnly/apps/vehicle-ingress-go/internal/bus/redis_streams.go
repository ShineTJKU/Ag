package bus

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// RedisStreamsBus implements the ingress-side MessageBus using the Redis
// Streams protocol with a process-level connection pool (P4-2).
//
// Connections are reused across commands: 1000 Publish calls no longer trigger
// 1000 TCP dials. The pool maintains up to maxIdle (default 8) reusable
// connections. AUTH and SELECT are performed once per connection lifecycle.
// On error, the connection is discarded and the next command re-dials
// automatically (reconnect). Close() releases all pooled connections.
type RedisStreamsBus struct {
	pool        *connPool
	password    string
	db          int
	dialTimeout time.Duration
}

// NewRedisStreamsBus creates a RedisStreamsBus with a default connection pool.
func NewRedisStreamsBus(rawURL string, dialTimeout time.Duration) (*RedisStreamsBus, error) {
	return newRedisStreamsBus(rawURL, nil, 8, 5*time.Minute, dialTimeout)
}

// newRedisStreamsBus is the internal constructor that accepts a custom dial
// function (for tests), pool size, and idle TTL.
func newRedisStreamsBus(rawURL string, dial dialFunc, maxIdle int, idleTTL time.Duration, dialTimeout time.Duration) (*RedisStreamsBus, error) {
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
	return &RedisStreamsBus{
		pool:        newConnPool(parsed.Host, dial, maxIdle, idleTTL, dialTimeout),
		password:    password,
		db:          db,
		dialTimeout: dialTimeout,
	}, nil
}

func (r *RedisStreamsBus) Publish(ctx context.Context, stream string, message Message) (string, error) {
	args := []string{"XADD", stream, "*"}
	for k, v := range message {
		args = append(args, k, v)
	}
	reply, err := r.command(ctx, args...)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(reply), nil
}

func (r *RedisStreamsBus) Ping(ctx context.Context) error {
	_, err := r.command(ctx, "PING")
	return err
}

// Close releases all pooled connections. Subsequent commands return
// errPoolClosed.
func (r *RedisStreamsBus) Close() error {
	if r.pool == nil {
		return nil
	}
	return r.pool.close()
}

// DialCount returns the total number of TCP dials performed by the underlying
// pool. Exposed for tests to verify connection reuse.
func (r *RedisStreamsBus) DialCount() int64 {
	if r.pool == nil {
		return 0
	}
	return r.pool.DialCount()
}

// command executes a Redis command on a pooled connection. AUTH and SELECT are
// performed once per connection (tracked by pooledConn flags). On error the
// connection is discarded so the next command re-dials (automatic reconnect).
func (r *RedisStreamsBus) command(ctx context.Context, args ...string) (string, error) {
	c, err := r.pool.get(ctx)
	if err != nil {
		return "", err
	}

	if !c.authenticated && r.password != "" {
		if _, err := writeCommand(c.conn, c.reader, "AUTH", r.password); err != nil {
			r.pool.discard(c)
			return "", err
		}
		c.authenticated = true
	}
	if !c.dbSelected && r.db > 0 {
		if _, err := writeCommand(c.conn, c.reader, "SELECT", strconv.Itoa(r.db)); err != nil {
			r.pool.discard(c)
			return "", err
		}
		c.dbSelected = true
	}

	if deadline, ok := ctx.Deadline(); ok {
		_ = c.conn.SetDeadline(deadline)
	} else {
		_ = c.conn.SetDeadline(time.Now().Add(5 * time.Second))
	}

	result, err := writeCommand(c.conn, c.reader, args...)
	if err != nil {
		r.pool.discard(c)
		return "", err
	}
	r.pool.put(c)
	return result, nil
}

func writeCommand(conn net.Conn, reader *bufio.Reader, args ...string) (string, error) {
	var b strings.Builder
	b.WriteString("*")
	b.WriteString(strconv.Itoa(len(args)))
	b.WriteString("\r\n")
	for _, arg := range args {
		b.WriteString("$")
		b.WriteString(strconv.Itoa(len(arg)))
		b.WriteString("\r\n")
		b.WriteString(arg)
		b.WriteString("\r\n")
	}
	if _, err := conn.Write([]byte(b.String())); err != nil {
		return "", err
	}
	return readSimpleRESP(reader)
}

func readSimpleRESP(reader *bufio.Reader) (string, error) {
	prefix, err := reader.ReadByte()
	if err != nil {
		return "", err
	}
	line, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}
	line = strings.TrimRight(line, "\r\n")
	switch prefix {
	case '+', ':':
		return line, nil
	case '-':
		return "", errors.New(line)
	case '$':
		n, err := strconv.Atoi(line)
		if err != nil || n < 0 {
			return "", err
		}
		buf := make([]byte, n+2)
		if _, err := reader.Read(buf); err != nil {
			return "", err
		}
		return string(buf[:n]), nil
	default:
		return "", fmt.Errorf("unexpected redis response prefix %q", prefix)
	}
}
