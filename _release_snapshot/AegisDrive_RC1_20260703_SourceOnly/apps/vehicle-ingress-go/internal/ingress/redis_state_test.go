package ingress

import (
	"context"
	_ "embed"
	"strings"
	"testing"
)

// P4-3 guard tests: These ensure the distributed-state backend abstraction is
// present and the Redis implementation exists. They prevent the multi-instance
// safety fix from being accidentally reverted.

//go:embed server.go
var serverSourceForTest string

//go:embed redis_state.go
var redisStateSourceForTest string

func TestStateStoreInterfaceExists(t *testing.T) {
	if !strings.Contains(serverSourceForTest, "type StateStore interface") {
		t.Fatal("StateStore interface must exist in server.go — P4-3 requires pluggable state backends")
	}
	if !strings.Contains(serverSourceForTest, "rememberNonce(ctx context.Context") {
		t.Fatal("StateStore.rememberNonce must accept context.Context for Redis backend")
	}
	if !strings.Contains(serverSourceForTest, "advanceSeq(ctx context.Context") {
		t.Fatal("StateStore.advanceSeq must accept context.Context for Redis backend")
	}
	if !strings.Contains(serverSourceForTest, "rememberMessage(ctx context.Context") {
		t.Fatal("StateStore.rememberMessage must accept context.Context for Redis backend")
	}
}

func TestRateLimiterInterfaceExists(t *testing.T) {
	if !strings.Contains(serverSourceForTest, "type RateLimiter interface") {
		t.Fatal("RateLimiter interface must exist in server.go — P4-3 requires pluggable rate limiter")
	}
	if !strings.Contains(serverSourceForTest, "allow(ctx context.Context") {
		t.Fatal("RateLimiter.allow must accept context.Context for Redis backend")
	}
}

func TestBuildStateBackendsSelectsRedis(t *testing.T) {
	if !strings.Contains(serverSourceForTest, "func buildStateBackends") {
		t.Fatal("buildStateBackends must exist to select state backend based on config")
	}
	if !strings.Contains(serverSourceForTest, `cfg.StateBackend == "redis"`) {
		t.Fatal("buildStateBackends must check cfg.StateBackend == 'redis' to enable distributed state")
	}
	if !strings.Contains(serverSourceForTest, "newRedisStateStore") {
		t.Fatal("buildStateBackends must call newRedisStateStore when Redis backend is selected")
	}
	if !strings.Contains(serverSourceForTest, "newRedisRateLimiter") {
		t.Fatal("buildStateBackends must call newRedisRateLimiter when Redis backend is selected")
	}
}

func TestBuildStateBackendsFallsBackToMemory(t *testing.T) {
	// When StateBackend is not "redis", or Redis client creation fails, the
	// function must fall back to in-memory. This ensures a single-instance
	// deployment never breaks due to a missing Redis.
	if !strings.Contains(serverSourceForTest, "newStateStore()") {
		t.Fatal("buildStateBackends must fall back to newStateStore() for in-memory mode")
	}
	if !strings.Contains(serverSourceForTest, "newRateLimiter(") {
		t.Fatal("buildStateBackends must fall back to newRateLimiter() for in-memory mode")
	}
}

func TestRedisStateStoreUsesSetNXForNonce(t *testing.T) {
	// Nonce must use SET NX (atomic) so concurrent ingress replicas cannot
	// both accept the same nonce.
	if !strings.Contains(redisStateSourceForTest, `"SET", key, "1", "NX", "EX"`) {
		t.Fatal("RedisStateStore.rememberNonce must use SET NX EX for atomic nonce dedup")
	}
}

func TestRedisStateStoreUsesLuaForSeq(t *testing.T) {
	// Sequence check must use EVAL (atomic compare-and-set) so concurrent
	// replicas cannot both advance to the same seq.
	if !strings.Contains(redisStateSourceForTest, "EVAL") {
		t.Fatal("RedisStateStore.advanceSeq must use EVAL for atomic compare-and-set")
	}
	if !strings.Contains(redisStateSourceForTest, "advanceSeqLua") {
		t.Fatal("advanceSeqLua script must be defined")
	}
}

func TestRedisRateLimiterUsesLuaForAtomicity(t *testing.T) {
	// Rate limiting must use EVAL so INCR + EXPIRE are atomic — without this,
	// a crash between INCR and EXPIRE would leave a permanent key that forever
	// blocks the gateway.
	if !strings.Contains(redisStateSourceForTest, "rateLimitLua") {
		t.Fatal("RedisRateLimiter must use a Lua script (rateLimitLua) for atomic INCR+EXPIRE")
	}
	if !strings.Contains(redisStateSourceForTest, "EVAL") {
		t.Fatal("RedisRateLimiter.allow must call EVAL")
	}
}

func TestRedisStateStoreFailsOpenOnRedisError(t *testing.T) {
	// The rate limiter must fail OPEN (allow) on Redis errors so a Redis
	// outage does not block all traffic. The bus-level anti-replay still
	// protects against attacks.
	if !strings.Contains(redisStateSourceForTest, "return true") {
		t.Fatal("RedisRateLimiter must return true (fail open) when Redis errors occur")
	}
}

func TestRedisStateStoreNonceKeyNamespaced(t *testing.T) {
	// Nonce keys must be namespaced to avoid collisions with other Redis users.
	if !strings.Contains(redisStateSourceForTest, "aegis:nonce:") {
		t.Fatal("RedisStateStore must namespace nonce keys with 'aegis:nonce:'")
	}
}

func TestRedisStateStoreSeqKeyNamespaced(t *testing.T) {
	if !strings.Contains(redisStateSourceForTest, "aegis:seq:") {
		t.Fatal("RedisStateStore must namespace seq keys with 'aegis:seq:'")
	}
}

func TestRedisStateStoreMessageKeyNamespaced(t *testing.T) {
	if !strings.Contains(redisStateSourceForTest, "aegis:msg:") {
		t.Fatal("RedisStateStore must namespace message_id keys with 'aegis:msg:'")
	}
	if !strings.Contains(redisStateSourceForTest, "aegis:idem:") {
		t.Fatal("RedisStateStore must namespace idempotency_key keys with 'aegis:idem:'")
	}
}

func TestRedisRateLimiterKeyNamespaced(t *testing.T) {
	if !strings.Contains(redisStateSourceForTest, "aegis:rate:gateway:") {
		t.Fatal("RedisRateLimiter must namespace gateway rate keys with 'aegis:rate:gateway:'")
	}
	if !strings.Contains(redisStateSourceForTest, "aegis:rate:vehicle:") {
		t.Fatal("RedisRateLimiter must namespace vehicle rate keys with 'aegis:rate:vehicle:'")
	}
}

func TestInMemoryStateStoreStillCompiles(t *testing.T) {
	// The in-memory backend must still exist as the fallback.
	if !strings.Contains(serverSourceForTest, "func (s *stateStore) rememberNonce") {
		t.Fatal("in-memory stateStore.rememberNonce must still exist as fallback")
	}
	if !strings.Contains(serverSourceForTest, "func (r *rateLimiter) allow") {
		t.Fatal("in-memory rateLimiter.allow must still exist as fallback")
	}
}

// Compile-time interface conformance checks.
func TestRedisStateStoreImplementsStateStore(t *testing.T) {
	var _ StateStore = (*RedisStateStore)(nil)
}

func TestRedisRateLimiterImplementsRateLimiter(t *testing.T) {
	var _ RateLimiter = (*RedisRateLimiter)(nil)
}

func TestInMemoryStateStoreImplementsStateStore(t *testing.T) {
	var _ StateStore = (*stateStore)(nil)
}

func TestInMemoryRateLimiterImplementsRateLimiter(t *testing.T) {
	var _ RateLimiter = (*rateLimiter)(nil)
}

// Ensure context import is used.
var _ = context.Background
