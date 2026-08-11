package v2x

// verifier.go — RM2-09 V2X pseudonym message verification (决策 J/K;
// tasks/active/RM2-09-V2X-PSEUDONYM.md; 开发授权=YES).
//
// The Verifier authenticates a message presented with a pseudonym against the
// authoritative v2x_allocations lifecycle, producing a granular deny reason for
// each failure class:
//
//	unbound pseudonym        -> DENY_UNKNOWN_PSEUDONYM
//	revoked allocation       -> DENY_ALLOCATION_REVOKED
//	epoch out of validity    -> DENY_EXPIRED_EPOCH
//	counter <= floor (replay/rollback) -> DENY_COUNTER_REPLAY
//	counter > ceiling        -> DENY_COUNTER_OUT_OF_RANGE
//	quota exhausted          -> DENY_QUOTA_EXHAUSTED
//	bad signature            -> DENY_SIGNATURE
//
// On success Verify(...) consumes one quota unit and advances the counter
// high-water mark (our commitment point), then returns ALLOW.
//
// Authenticity model (honest): V2X messages here are sender→authority
// authenticity (integrity + source binding), implemented with a real
// HMAC-SHA256 over the canonical signing input using a per-allocation key that
// the authority shares with the issuing vehicle gateway (crypto/hmac). This is
// symmetric-keyed authenticity — NOT asymmetric non-repudiation; asymmetric
// ES256/JWS (Profile B / EAT) is a separate track and out of scope for the
// pseudonym allocation lifecycle. The authority key is injected via
// WithAuthorityKey; without it the default signature check FAILS CLOSED.
//
// Verification is AUTHENTICATION, not policy: downstream TrustPolicy.Evaluate
// decides the eventual consensus/ALLOW (RM2-06E semantics), so Verify never
// fabricates a support decision.
//
// LEGACY_PROFILE: a message carrying sender_id == vehicle_id (no pseudonym)
// bypasses the pseudonym checks and is routed to the classic V2X path,
// preserving the pre-RM2-09 behaviour.

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Message profiles.
const (
	ProfilePseudonym = "PSEUDONYM"
	ProfileLegacy    = "LEGACY"
)

// Verification outcomes (stable reason codes for evidence / audit).
const (
	VerifyAllowed           = "ALLOW"
	VerifyDeny              = "DENY"
	ReasonUnknownPseudonym  = "DENY_UNKNOWN_PSEUDONYM"
	ReasonAllocationRevoked = "DENY_ALLOCATION_REVOKED"
	ReasonExpiredEpoch      = "DENY_EXPIRED_EPOCH"
	ReasonCounterReplay     = "DENY_COUNTER_REPLAY"
	ReasonCounterOutOfRange = "DENY_COUNTER_OUT_OF_RANGE"
	ReasonQuotaExhausted    = "DENY_QUOTA_EXHAUSTED"
	ReasonBadSignature      = "DENY_SIGNATURE"
)

// CanonicalSigningInput builds the exact bytes a message signature must cover.
// It is deterministic per message and mixes the pseudonym identity, epoch,
// counter, timestamp and payload digest so each field is bound into the
// authenticity commitment (no field can be swapped without a new signature).
func CanonicalSigningInput(pseudonym, epoch string, counter int64, ts string, payloadDigest string) []byte {
	h := sha256.New()
	h.Write([]byte("aegisdrive-v2x-pseudonym-v1\x00"))
	h.Write([]byte(pseudonym))
	h.Write([]byte{0})
	h.Write([]byte(epoch))
	h.Write([]byte{0})
	h.Write([]byte(fmt.Sprintf("%d", counter)))
	h.Write([]byte{0})
	h.Write([]byte(ts))
	h.Write([]byte{0})
	h.Write([]byte(payloadDigest))
	return h.Sum(nil)
}

// Message is a V2X pseudonym-bearing message presented for verification.
type Message struct {
	Profile       string // ProfilePseudonym or ProfileLegacy
	PseudonymID   string // pseudonym profile: the pseudonym; legacy: vehicle id
	EpochID       string
	Counter       int64
	Timestamp     string // RFC3339 UTC string (bound into the signing input)
	PayloadDigest string // hex SHA-256 of the message payload
	Signature     string // hex HMAC-SHA256 over the canonical signing input
}

// VerifyResult is the outcome of Verify.
type VerifyResult struct {
	Decision   string // VerifyAllowed or VerifyDeny
	ReasonCode string // "" when allowed
	Allocation *Allocation
}

// Verifier authenticates V2X pseudonym messages against the authoritative
// allocation store. It is stateless apart from the store reference.
type Verifier struct {
	alloc     *AllocationManager
	now       func() string // RFC3339 UTC "now" (injectable clock)
	authority []byte        // shared symmetric authority key
	keyFor    func(pseudonymID string) []byte
}

// NewVerifier returns a Verifier bound to the allocation store.
func NewVerifier(mgr *AllocationManager) *Verifier {
	return &Verifier{alloc: mgr, now: nowUTCString}
}

// WithClock injects a deterministic "now" (RFC3339 UTC) for expiry tests.
func (v *Verifier) WithClock(f func() string) *Verifier { v.now = f; return v }

// WithAuthorityKey sets the shared symmetric key used for message authenticity.
// Without a key the verifier FAILS CLOSED (every signature check rejects).
func (v *Verifier) WithAuthorityKey(key []byte) *Verifier { v.authority = key; return v }

// WithKeyResolver overrides key selection per pseudonym (e.g. a per-vehicle
// gateway key store) instead of the single authority key.
func (v *Verifier) WithKeyResolver(f func(pseudonymID string) []byte) *Verifier {
	v.keyFor = f
	return v
}

// IsLegacy reports whether the message is on the LEGACY_PROFILE. Such messages
// bypass pseudonym verification and flow to the existing V2X worker path.
func IsLegacy(msg *Message) bool {
	return msg.Profile == ProfileLegacy || msg.PseudonymID == "" || msg.EpochID == ""
}

// Verify authenticates the message and, on success, consumes a quota unit and
// advances the counter high-water mark atomically. The auth check runs BEFORE
// the counter/quota consume so a rejected message never spends quota.
func (v *Verifier) Verify(ctx context.Context, msg *Message) (VerifyResult, error) {
	if IsLegacy(msg) {
		// LEGACY_PROFILE: sender_id == vehicle_id, no pseudonym. Bypass the
		// pseudonym lifecycle; the worker's classic evaluateTrust path handles it.
		return VerifyResult{Decision: VerifyAllowed, ReasonCode: ""}, nil
	}

	mgr := v.alloc
	st, err := mgr.GetByPseudonym(ctx, msg.PseudonymID)
	if err != nil {
		return VerifyResult{}, fmt.Errorf("verify: load allocation: %w", err)
	}
	if st == nil {
		return VerifyResult{Decision: VerifyDeny, ReasonCode: ReasonUnknownPseudonym}, nil
	}

	if st.Status == AllocRevoked {
		return VerifyResult{Decision: VerifyDeny, ReasonCode: ReasonAllocationRevoked}, nil
	}

	// Epoch validity (time window).
	if !validityCovers(st.ValidFrom, st.ValidUntil, v.now()) {
		return VerifyResult{Decision: VerifyDeny, ReasonCode: ReasonExpiredEpoch}, nil
	}

	// Counter monotonicity: strict high-water mark.
	if msg.Counter <= st.CounterFloor {
		return VerifyResult{Decision: VerifyDeny, ReasonCode: ReasonCounterReplay}, nil
	}
	if msg.Counter > st.CounterCeiling {
		return VerifyResult{Decision: VerifyDeny, ReasonCode: ReasonCounterOutOfRange}, nil
	}

	// Quota.
	if st.QuotaRemaining <= 0 {
		return VerifyResult{Decision: VerifyDeny, ReasonCode: ReasonQuotaExhausted}, nil
	}

	// Signature / payload authenticity (fail-closed when no key is configured).
	ok := v.authentic(msg)
	if !ok {
		return VerifyResult{Decision: VerifyDeny, ReasonCode: ReasonBadSignature}, nil
	}

	// Authenticated: consume one quota and advance the floor, atomically.
	if err := v.consume(ctx, msg.PseudonymID, msg.Counter); err != nil {
		return VerifyResult{}, fmt.Errorf("verify: consume: %w", err)
	}
	return VerifyResult{Decision: VerifyAllowed, ReasonCode: "", Allocation: st}, nil
}

// authentic returns true iff a configured key authenticates the message's
// HMAC over the canonical signing input. Fail-closed: no key -> false.
func (v *Verifier) authentic(msg *Message) bool {
	var k []byte
	if v.keyFor != nil {
		k = v.keyFor(msg.PseudonymID)
	} else {
		k = v.authority
	}
	if len(k) == 0 {
		return false // fail closed: no key configured
	}
	in := CanonicalSigningInput(msg.PseudonymID, msg.EpochID, msg.Counter,
		msg.Timestamp, msg.PayloadDigest)
	mac := hmac.New(sha256.New, k)
	mac.Write(in)
	return constantTimeHexEq(msg.Signature, hex.EncodeToString(mac.Sum(nil)))
}

// consume decrements quota and advances the counter high-water mark atomically,
// and marks the allocation EXHAUSTED exactly when quota reaches 0 (fail-closed).
//
// It runs inside a transaction in TWO steps so the counter/floor guard can never
// double-consume and the unsigned quota column can never underflow:
//   - step 1: advance counter_floor and decrement quota (GREATEST guards the
//     unsigned column: quota_remaining never goes below 0);
//   - step 2: flip status to EXHAUSTED iff quota_remaining == 0 (order-safe: a
//     quota that still has ≥1 remaining never matches). No single-statement
//     assignment in MySQL can read the OLD quota, so a two-step update is the
//     correct way to derive the exhausted flag from the new value.
func (v *Verifier) consume(ctx context.Context, pseudonymID string, counter int64) error {
	tx, err := v.alloc.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `
UPDATE v2x_allocations
SET counter_floor = ?,
    quota_remaining = GREATEST(quota_remaining, 1) - 1
WHERE pseudonym_id = ? AND ? > counter_floor`,
		counter, pseudonymID, counter); err != nil {
		return fmt.Errorf("decrement: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
UPDATE v2x_allocations SET status = 'EXHAUSTED'
WHERE pseudonym_id = ? AND quota_remaining = 0`, pseudonymID); err != nil {
		return fmt.Errorf("exhaust: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}

// nowUTCString returns the current UTC time as RFC3339 with second precision,
// matching the granularity the canonical signing input binds.
func nowUTCString() string {
	return time.Now().UTC().Truncate(time.Second).Format(time.RFC3339)
}

// validityCovers reports whether the allocation validity window [from, until]
// covers the given RFC3339 "now". A now that fails to parse fails closed
// (returns false).
func validityCovers(from, until time.Time, now string) bool {
	t, err := time.Parse(time.RFC3339, now)
	if err != nil {
		return false
	}
	t = t.UTC()
	return !t.Before(from) && !t.After(until)
}

// constantTimeHexEq compares two hex strings over decoded bytes in constant time.
func constantTimeHexEq(a, b string) bool {
	da, errA := hex.DecodeString(strings.ToLower(strings.TrimSpace(a)))
	db, errB := hex.DecodeString(strings.ToLower(strings.TrimSpace(b)))
	if errA != nil || errB != nil || len(da) != len(db) {
		return false
	}
	return subtle.ConstantTimeCompare(da, db) == 1
}

// SignatureFor computes the expected hex HMAC for a message under a key. It is
// the authority-side companion to Message.Signature used by the e2e harness to
// emit authentically signed messages.
func SignatureFor(key []byte, m *Message) string {
	in := CanonicalSigningInput(m.PseudonymID, m.EpochID, m.Counter,
		m.Timestamp, m.PayloadDigest)
	mac := hmac.New(sha256.New, key)
	mac.Write(in)
	return hex.EncodeToString(mac.Sum(nil))
}

// ErrBadSignature is exported for callers that want to distinguish a forged
// message from an unknown pseudonym.
var ErrBadSignature = errors.New("v2x: bad message signature")
