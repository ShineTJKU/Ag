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

type Message struct {
	ID     string
	Stream string
	Fields map[string]string
}

type MessageBus interface {
	EnsureGroup(ctx context.Context, stream, group string) error
	Consume(ctx context.Context, stream, group, consumer string, count int, block time.Duration) ([]Message, error)
	Ack(ctx context.Context, stream, group, id string) error
	DeadLetter(ctx context.Context, stream string, msg Message, reason string) error
	Close() error
}

// RedisStreamsBus implements MessageBus using the Redis Streams protocol with
// a process-level connection pool (P4-2).
//
// Connections are reused across commands: 1000 Publish calls no longer trigger
// 1000 TCP dials. The pool maintains up to maxIdle (default 8) reusable
// connections. AUTH and SELECT are performed once per connection lifecycle.
// On error, the connection is discarded and the next command re-dials
// automatically (reconnect). Close() releases all pooled connections.
type RedisStreamsBus struct {
	pool     *connPool
	password string
	db       int
}

// NewRedisStreamsBus creates a RedisStreamsBus with a default connection pool.
func NewRedisStreamsBus(rawURL string) (*RedisStreamsBus, error) {
	return newRedisStreamsBus(rawURL, nil, 8, 5*time.Minute)
}

// newRedisStreamsBus is the internal constructor that accepts a custom dial
// function (for tests), pool size, and idle TTL.
func newRedisStreamsBus(rawURL string, dial dialFunc, maxIdle int, idleTTL time.Duration) (*RedisStreamsBus, error) {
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
	return &RedisStreamsBus{
		pool:     newConnPool(parsed.Host, dial, maxIdle, idleTTL),
		password: password,
		db:       db,
	}, nil
}

func (r *RedisStreamsBus) EnsureGroup(ctx context.Context, stream, group string) error {
	_, err := r.command(ctx, "XGROUP", "CREATE", stream, group, "0", "MKSTREAM")
	if err != nil && strings.Contains(err.Error(), "BUSYGROUP") {
		return nil
	}
	return err
}

func (r *RedisStreamsBus) Consume(ctx context.Context, stream, group, consumer string, count int, block time.Duration) ([]Message, error) {
	if count <= 0 {
		count = 16
	}
	blockMs := strconv.FormatInt(block.Milliseconds(), 10)
	value, err := r.command(ctx, "XREADGROUP", "GROUP", group, consumer, "COUNT", strconv.Itoa(count), "BLOCK", blockMs, "STREAMS", stream, ">")
	if err != nil {
		return nil, err
	}
	return parseXReadGroup(value), nil
}

func (r *RedisStreamsBus) Ack(ctx context.Context, stream, group, id string) error {
	_, err := r.command(ctx, "XACK", stream, group, id)
	return err
}

func (r *RedisStreamsBus) DeadLetter(ctx context.Context, stream string, msg Message, reason string) error {
	args := []string{"XADD", stream, "*", "source_stream", msg.Stream, "source_id", msg.ID, "reason", reason}
	for key, value := range msg.Fields {
		args = append(args, key, value)
	}
	_, err := r.command(ctx, args...)
	return err
}

func (r *RedisStreamsBus) Publish(ctx context.Context, stream string, fields map[string]string) (string, error) {
	args := []string{"XADD", stream, "*"}
	for key, value := range fields {
		args = append(args, key, value)
	}
	value, err := r.command(ctx, args...)
	if err != nil {
		return "", err
	}
	return value.text, nil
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

type respValue struct {
	kind  byte
	text  string
	items []respValue
}

// command executes a Redis command on a pooled connection. AUTH and SELECT are
// performed once per connection (tracked by pooledConn flags). On error the
// connection is discarded so the next command re-dials (automatic reconnect).
func (r *RedisStreamsBus) command(ctx context.Context, args ...string) (respValue, error) {
	c, err := r.pool.get(ctx)
	if err != nil {
		return respValue{}, err
	}

	if !c.authenticated && r.password != "" {
		if _, err := writeCommand(c.conn, c.reader, "AUTH", r.password); err != nil {
			r.pool.discard(c)
			return respValue{}, err
		}
		c.authenticated = true
	}
	if !c.dbSelected && r.db > 0 {
		if _, err := writeCommand(c.conn, c.reader, "SELECT", strconv.Itoa(r.db)); err != nil {
			r.pool.discard(c)
			return respValue{}, err
		}
		c.dbSelected = true
	}

	if dl, ok := ctx.Deadline(); ok {
		_ = c.conn.SetDeadline(dl)
	} else {
		_ = c.conn.SetDeadline(time.Now().Add(10 * time.Second))
	}

	result, err := writeCommand(c.conn, c.reader, args...)
	if err != nil {
		r.pool.discard(c)
		return respValue{}, err
	}
	r.pool.put(c)
	return result, nil
}

func writeCommand(conn net.Conn, reader *bufio.Reader, args ...string) (respValue, error) {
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
		return respValue{}, err
	}
	return readRESP(reader)
}

func readRESP(reader *bufio.Reader) (respValue, error) {
	prefix, err := reader.ReadByte()
	if err != nil {
		return respValue{}, err
	}
	line, err := reader.ReadString('\n')
	if err != nil {
		return respValue{}, err
	}
	line = strings.TrimRight(line, "\r\n")
	switch prefix {
	case '+', ':':
		return respValue{kind: prefix, text: line}, nil
	case '-':
		return respValue{}, errors.New(line)
	case '$':
		n, err := strconv.Atoi(line)
		if err != nil || n < 0 {
			return respValue{kind: prefix}, err
		}
		buf := make([]byte, n+2)
		if _, err := reader.Read(buf); err != nil {
			return respValue{}, err
		}
		return respValue{kind: prefix, text: string(buf[:n])}, nil
	case '*':
		n, err := strconv.Atoi(line)
		if err != nil || n < 0 {
			return respValue{kind: prefix}, err
		}
		items := make([]respValue, 0, n)
		for i := 0; i < n; i++ {
			item, err := readRESP(reader)
			if err != nil {
				return respValue{}, err
			}
			items = append(items, item)
		}
		return respValue{kind: prefix, items: items}, nil
	default:
		return respValue{}, fmt.Errorf("unexpected redis response prefix %q", prefix)
	}
}

func parseXReadGroup(value respValue) []Message {
	var out []Message
	for _, streamValue := range value.items {
		if len(streamValue.items) != 2 {
			continue
		}
		stream := streamValue.items[0].text
		for _, entry := range streamValue.items[1].items {
			if len(entry.items) != 2 {
				continue
			}
			msg := Message{ID: entry.items[0].text, Stream: stream, Fields: map[string]string{}}
			fields := entry.items[1].items
			for i := 0; i+1 < len(fields); i += 2 {
				msg.Fields[fields[i].text] = fields[i+1].text
			}
			out = append(out, msg)
		}
	}
	return out
}
