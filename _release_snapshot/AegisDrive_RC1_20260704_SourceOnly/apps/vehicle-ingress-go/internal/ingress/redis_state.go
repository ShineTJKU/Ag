package ingress

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"aegisdrive/vehicle-ingress-go/internal/bus"
)

// RedisStateStore implements StateStore backed by Redis. It allows multiple
// vehicle-ingress replicas to share nonce / message-id / seq state, which is
// required for correct multi-instance deployment (P4-3).
//
// All operations use SETNX (atomic) or Lua EVAL (atomic) so they are safe
// under concurrent access from multiple ingress replicas.
type RedisStateStore struct {
	client       *bus.RedisClient
	nonceTTL     time.Duration
	messageTTL   time.Duration
	seqTTL       time.Duration
}

func newRedisStateStore(client *bus.RedisClient, timestampSkew time.Duration) *RedisStateStore {
	nonceTTL := timestampSkew * 2
	if nonceTTL < 5*time.Minute {
		nonceTTL = 5 * time.Minute
	}
	return &RedisStateStore{
		client:     client,
		nonceTTL:   nonceTTL,
		messageTTL: 1 * time.Hour,
		seqTTL:     24 * time.Hour,
	}
}

func (s *RedisStateStore) rememberNonce(ctx context.Context, gatewayID, nonce string) bool {
	key := "aegis:nonce:" + gatewayID + ":" + nonce
	reply, err := s.client.Exec(ctx, "SET", key, "1", "NX", "EX", strconv.Itoa(int(s.nonceTTL.Seconds())))
	if err != nil {
		return false
	}
	return reply == "OK"
}

// advanceSeq uses a Lua script to atomically compare-and-set the last seen
// sequence number for a (gateway, boot) pair. Returns true if seq is strictly
// greater than the stored value.
const advanceSeqLua = `
local last = tonumber(redis.call('GET', KEYS[1]) or '0')
local new_seq = tonumber(ARGV[1])
if new_seq > last then
    redis.call('SET', KEYS[1], ARGV[1], 'EX', ARGV[2])
    return 1
end
return 0
`

func (s *RedisStateStore) advanceSeq(ctx context.Context, gatewayID, bootID string, seq int64) bool {
	key := "aegis:seq:" + gatewayID + ":" + bootID
	reply, err := s.client.Exec(ctx, "EVAL", advanceSeqLua, "1", key,
		strconv.FormatInt(seq, 10), strconv.Itoa(int(s.seqTTL.Seconds())))
	if err != nil {
		return false
	}
	return reply == "1"
}

func (s *RedisStateStore) rememberMessage(ctx context.Context, messageID, idempotencyKey string) bool {
	msgKey := "aegis:msg:" + messageID
	msgTTL := strconv.Itoa(int(s.messageTTL.Seconds()))
	reply, err := s.client.Exec(ctx, "SET", msgKey, "1", "NX", "EX", msgTTL)
	if err != nil || reply != "OK" {
		return false
	}
	idemKey := "aegis:idem:" + idempotencyKey
	reply, err = s.client.Exec(ctx, "SET", idemKey, "1", "NX", "EX", msgTTL)
	if err != nil || reply != "OK" {
		// Best-effort cleanup of the message_id key so a later retry with a
		// fresh idempotency_key can still succeed. If this DEL fails the
		// message_id key will simply expire after messageTTL.
		_, _ = s.client.Exec(ctx, "DEL", msgKey)
		return false
	}
	return true
}

// RedisRateLimiter implements RateLimiter backed by Redis. Each gateway and
// vehicle gets a sliding 1-minute counter shared across all ingress replicas.
//
// Uses a Lua script to make INCR + EXPIRE atomic — without this, a crash
// between INCR and EXPIRE would leave a permanent key that forever blocks
// the gateway.
const rateLimitLua = `
local current = redis.call('INCR', KEYS[1])
if current == 1 then
    redis.call('EXPIRE', KEYS[1], ARGV[1])
end
if current > tonumber(ARGV[2]) then
    return 0
end
return 1
`

type RedisRateLimiter struct {
	client *bus.RedisClient
	limit  int
}

func newRedisRateLimiter(client *bus.RedisClient, limit int) *RedisRateLimiter {
	if limit <= 0 {
		limit = 600
	}
	return &RedisRateLimiter{client: client, limit: limit}
}

func (r *RedisRateLimiter) allow(ctx context.Context, gatewayID, vehicleID string) bool {
	ttl := strconv.Itoa(60)
	limitStr := strconv.Itoa(r.limit)
	for _, key := range []string{"aegis:rate:gateway:" + gatewayID, "aegis:rate:vehicle:" + vehicleID} {
		reply, err := r.client.Exec(ctx, "EVAL", rateLimitLua, "1", key, ttl, limitStr)
		if err != nil {
			// On Redis errors, fail open (allow the request) rather than
			// blocking all traffic — a degraded rate limiter is better than
			// a total outage. The bus-level validation still protects
			// against replay / auth attacks.
			return true
		}
		if reply != "1" {
			return false
		}
	}
	return true
}

// formatRateKey is exported for tests to verify key construction.
func formatRateKey(scope, id string) string {
	return fmt.Sprintf("aegis:rate:%s:%s", scope, id)
}
