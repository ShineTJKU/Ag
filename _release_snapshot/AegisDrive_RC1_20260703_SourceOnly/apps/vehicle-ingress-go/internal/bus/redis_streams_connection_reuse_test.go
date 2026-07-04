package bus

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// fakeRedisServer is a minimal in-process Redis server for testing connection
// reuse. It listens on a real TCP port, counts accepted connections (dials),
// and responds to commands with configurable responses.
type fakeRedisServer struct {
	addr      string
	listener  net.Listener
	dialCount int64
	cmdCount  int64
	mu        sync.Mutex
	responses map[string]string
	wg        sync.WaitGroup
	closed    int32
}

func newFakeRedisServer(t *testing.T) *fakeRedisServer {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("fake redis: listen: %v", err)
	}
	s := &fakeRedisServer{
		addr:      l.Addr().String(),
		listener:  l,
		responses: map[string]string{},
	}
	s.responses["AUTH"] = "+OK\r\n"
	s.responses["SELECT"] = "+OK\r\n"
	s.responses["XADD"] = "$2\r\nOK\r\n"
	s.responses["PING"] = "+PONG\r\n"
	s.responses["SET"] = "+OK\r\n"
	s.responses["GET"] = "$-1\r\n"
	s.responses["EVAL"] = ":1\r\n"
	s.responses["DEL"] = ":1\r\n"
	s.wg.Add(1)
	go s.serve()
	return s
}

func (s *fakeRedisServer) serve() {
	defer s.wg.Done()
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			return
		}
		atomic.AddInt64(&s.dialCount, 1)
		go s.handle(conn)
	}
}

func (s *fakeRedisServer) handle(conn net.Conn) {
	defer conn.Close()
	reader := bufio.NewReader(conn)
	for {
		args, err := readRESPArgs(reader)
		if err != nil {
			return
		}
		if len(args) == 0 {
			return
		}
		atomic.AddInt64(&s.cmdCount, 1)
		cmd := strings.ToUpper(args[0])
		resp := s.matchResponse(cmd)
		if _, err := conn.Write([]byte(resp)); err != nil {
			return
		}
	}
}

func (s *fakeRedisServer) matchResponse(cmd string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if r, ok := s.responses[cmd]; ok {
		return r
	}
	return "+OK\r\n"
}

func (s *fakeRedisServer) setResponse(cmd, resp string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.responses[strings.ToUpper(cmd)] = resp
}

func (s *fakeRedisServer) DialCount() int64 { return atomic.LoadInt64(&s.dialCount) }
func (s *fakeRedisServer) CmdCount() int64  { return atomic.LoadInt64(&s.cmdCount) }

func (s *fakeRedisServer) Close() {
	if atomic.CompareAndSwapInt32(&s.closed, 0, 1) {
		s.listener.Close()
		s.wg.Wait()
	}
}

func readRESPArgs(reader *bufio.Reader) ([]string, error) {
	prefix, err := reader.ReadByte()
	if err != nil {
		return nil, err
	}
	if prefix != '*' {
		_, err := reader.ReadString('\n')
		if err != nil {
			return nil, err
		}
		return nil, nil
	}
	line, err := reader.ReadString('\n')
	if err != nil {
		return nil, err
	}
	line = strings.TrimRight(line, "\r\n")
	n, err := strconv.Atoi(line)
	if err != nil || n < 0 {
		return nil, fmt.Errorf("bad array length: %q", line)
	}
	args := make([]string, 0, n)
	for i := 0; i < n; i++ {
		p, err := reader.ReadByte()
		if err != nil {
			return nil, err
		}
		if p != '$' {
			return nil, fmt.Errorf("expected $, got %q", p)
		}
		lenLine, err := reader.ReadString('\n')
		if err != nil {
			return nil, err
		}
		lenStr := strings.TrimRight(lenLine, "\r\n")
		ln, err := strconv.Atoi(lenStr)
		if err != nil || ln < 0 {
			return nil, fmt.Errorf("bad bulk length: %q", lenStr)
		}
		buf := make([]byte, ln+2)
		if _, err := reader.Read(buf); err != nil {
			return nil, err
		}
		args = append(args, string(buf[:ln]))
	}
	return args, nil
}

// ---- Tests ----

// TestPublish1000MessagesReusesConnection verifies that 1000 Publish calls do
// NOT trigger 1000 TCP dials. This is the core P4-2 requirement.
func TestPublish1000MessagesReusesConnection(t *testing.T) {
	srv := newFakeRedisServer(t)
	defer srv.Close()

	bus, err := newRedisStreamsBus("redis://"+srv.addr, nil, 8, 5*time.Minute, 2*time.Second)
	if err != nil {
		t.Fatalf("new bus: %v", err)
	}
	defer bus.Close()

	ctx := context.Background()
	for i := 0; i < 1000; i++ {
		if _, err := bus.Publish(ctx, "test-stream", Message{"n": strconv.Itoa(i)}); err != nil {
			t.Fatalf("publish %d: %v", i, err)
		}
	}

	dials := bus.DialCount()
	if dials > 8 {
		t.Fatalf("expected <= 8 dials for 1000 publishes (connection reuse), got %d", dials)
	}
	if dials == 0 {
		t.Fatal("expected at least 1 dial")
	}
	t.Logf("1000 publishes used %d dials (pool reuse working)", dials)
}

// TestPingReusesConnection verifies Ping works through the pool.
func TestPingReusesConnection(t *testing.T) {
	srv := newFakeRedisServer(t)
	defer srv.Close()

	bus, err := newRedisStreamsBus("redis://"+srv.addr, nil, 4, 5*time.Minute, 2*time.Second)
	if err != nil {
		t.Fatalf("new bus: %v", err)
	}
	defer bus.Close()

	ctx := context.Background()
	for i := 0; i < 100; i++ {
		if err := bus.Ping(ctx); err != nil {
			t.Fatalf("ping %d: %v", i, err)
		}
	}
	if dials := bus.DialCount(); dials > 4 {
		t.Fatalf("100 pings should reuse connections, got %d dials", dials)
	}
}

// TestReconnectAfterError verifies that after a connection error, the next
// command succeeds (pool discards bad conn and re-dials).
func TestReconnectAfterError(t *testing.T) {
	srv := newFakeRedisServer(t)
	defer srv.Close()

	bus, err := newRedisStreamsBus("redis://"+srv.addr, nil, 4, 5*time.Minute, 2*time.Second)
	if err != nil {
		t.Fatalf("new bus: %v", err)
	}
	defer bus.Close()

	ctx := context.Background()
	if _, err := bus.Publish(ctx, "s", Message{"a": "b"}); err != nil {
		t.Fatalf("first publish: %v", err)
	}
	dialsAfterFirst := bus.DialCount()

	// Make the fake server return an invalid RESP that causes readSimpleRESP
	// to error. The connection gets discarded, next call re-dials.
	srv.setResponse("XADD", "ZINVALIDRESP\r\n")

	// This publish should fail (bad response)
	_, err = bus.Publish(ctx, "s", Message{"a": "b"})
	if err == nil {
		t.Log("expected error on bad response, but got nil (bus may have tolerated it)")
	}

	// Restore valid response
	srv.setResponse("XADD", "$2\r\nOK\r\n")

	// Next publish should succeed (reconnect via new dial)
	if _, err := bus.Publish(ctx, "s", Message{"a": "b"}); err != nil {
		t.Fatalf("reconnect publish should succeed, got: %v", err)
	}

	dialsAfterReconnect := bus.DialCount()
	if dialsAfterReconnect <= dialsAfterFirst {
		t.Fatalf("expected re-dial after error, dials before=%d after=%d", dialsAfterFirst, dialsAfterReconnect)
	}
}

// TestCloseThenUseFails verifies that after Close(), commands return an error.
func TestCloseThenUseFails(t *testing.T) {
	srv := newFakeRedisServer(t)
	defer srv.Close()

	bus, err := newRedisStreamsBus("redis://"+srv.addr, nil, 4, 5*time.Minute, 2*time.Second)
	if err != nil {
		t.Fatalf("new bus: %v", err)
	}

	if err := bus.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	ctx := context.Background()
	_, err = bus.Publish(ctx, "s", Message{"a": "b"})
	if err == nil {
		t.Fatal("Publish after Close must return an error")
	}
	if !strings.Contains(err.Error(), "pool is closed") {
		t.Fatalf("expected 'pool is closed' error, got: %v", err)
	}
}

// TestConcurrentPublishReusesConnections verifies connection reuse under
// concurrent access (multiple goroutines sharing one bus).
func TestConcurrentPublishReusesConnections(t *testing.T) {
	srv := newFakeRedisServer(t)
	defer srv.Close()

	bus, err := newRedisStreamsBus("redis://"+srv.addr, nil, 4, 5*time.Minute, 2*time.Second)
	if err != nil {
		t.Fatalf("new bus: %v", err)
	}
	defer bus.Close()

	ctx := context.Background()
	var wg sync.WaitGroup
	for w := 0; w < 10; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for i := 0; i < 100; i++ {
				if _, err := bus.Publish(ctx, "s", Message{
					"w": strconv.Itoa(workerID),
					"i": strconv.Itoa(i),
				}); err != nil {
					t.Errorf("worker %d publish %d: %v", workerID, i, err)
					return
				}
			}
		}(w)
	}
	wg.Wait()

	dials := bus.DialCount()
	totalPublishes := 10 * 100
	// Under burst concurrency (10 goroutines hitting an empty pool
	// simultaneously), the pool may dial a few extra connections during
	// reconnect races. The key assertion is: dials << totalPublishes.
	if dials > 20 {
		t.Fatalf("expected <= 20 dials for %d concurrent publishes, got %d", totalPublishes, dials)
	}
	if int(dials) >= totalPublishes {
		t.Fatalf("no reuse: %d dials for %d publishes", dials, totalPublishes)
	}
	t.Logf("%d concurrent publishes used %d dials (reuse ratio %.1fx)", totalPublishes, dials, float64(totalPublishes)/float64(dials))
}

// TestRedisClientExecReusesConnection verifies the RedisClient (used by
// distributed-state backend) also reuses connections.
func TestRedisClientExecReusesConnection(t *testing.T) {
	srv := newFakeRedisServer(t)
	defer srv.Close()

	client, err := newRedisClientWithDialer("redis://"+srv.addr, nil, 8, 5*time.Minute, 2*time.Second)
	if err != nil {
		t.Fatalf("new client: %v", err)
	}
	defer client.Close()

	ctx := context.Background()
	for i := 0; i < 500; i++ {
		if _, err := client.Exec(ctx, "SET", "key-"+strconv.Itoa(i), "value", "NX", "EX", "60"); err != nil {
			t.Fatalf("exec %d: %v", i, err)
		}
	}

	dials := client.DialCount()
	if dials > 8 {
		t.Fatalf("expected <= 8 dials for 500 Exec calls, got %d", dials)
	}
	t.Logf("500 RedisClient Exec calls used %d dials", dials)
}

// TestRedisClientCloseThenUseFails verifies RedisClient.Close blocks further use.
func TestRedisClientCloseThenUseFails(t *testing.T) {
	srv := newFakeRedisServer(t)
	defer srv.Close()

	client, err := newRedisClientWithDialer("redis://"+srv.addr, nil, 4, 5*time.Minute, 2*time.Second)
	if err != nil {
		t.Fatalf("new client: %v", err)
	}

	if err := client.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	ctx := context.Background()
	_, err = client.Exec(ctx, "GET", "key")
	if err == nil {
		t.Fatal("Exec after Close must return an error")
	}
	if !strings.Contains(err.Error(), "pool is closed") {
		t.Fatalf("expected 'pool is closed' error, got: %v", err)
	}
}
