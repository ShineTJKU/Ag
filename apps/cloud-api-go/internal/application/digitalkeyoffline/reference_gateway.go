// Package digitalkeyoffline — RM2-08B Go ReferenceOfflineGateway (protocol
// vectors + server-side development).
//
// SCOPE (authority: RM2_P2_SEQUENCING_FULL_CLOSURE §3 08B; RM2_P2_SCOPE_DECISIONS
// H/I; RM2-D2 §60-66; parent RM2-08A production-callers note "08B reads lease
// binding fields + checkpoint re-verify").
//
// Decision I: the FINAL offline verifier lives on the Gateway/C++ side (08C).
// This package is the Go REFERENCE of the offline Digital Key verification
// protocol — a deterministic, pure reference the C++ verifier (08C) must match
// and the full offline E2E (08H) drives. It is explicitly NOT a claim of
// vehicle-side completion; it realises the "Go reference offline gateway for
// protocol vectors + server-side development" deliverable of RM2-08B.
//
// The reference decides an offline Digital Key use request against a bounded
// offline lease with NO Cloud API / Redis / MySQL / Besu RPC during the offline
// decision (D2 §60). All inputs are supplied locally (lease facts, signed
// request, device public key, local clock, locally-persisted consumption
// ledger) so the decision is independently reproducible offline by an auditor
// or by the C++ verifier.
//
// Reference verification semantics (frozen — matches §3 08B + D2 §62-64):
//
//  1. request signature   — the offline use request is authenticated (low-S
//     ECDSA P-256) against the device public key.
//  2. binding             — binding_digest is recomputed from device/vehicle/
//     gateway/checkpoint (RM2-08A deterministic formula)
//     and compared to the lease binding_digest.
//  3. authority checkpoint — the request's checkpoint ref must equal the lease
//     authority_checkpoint_id (checkpoint digest carried
//     locally; re-verified offline, no Cloud lookup).
//  4. validity window      — validity_start <= now <= validity_end.
//  5. allowed action       — the requested action is inside lease.allowed_actions.
//  6. use budget           — remaining_use_count > 0.
//  7. slot / anti-replay    — the request counter must be STRICTLY greater than
//     the highest locally-consumed counter (reject lower or
//     equal => lower-counter rollback / replay, D2 §64)
//     and the (lease, sequence) tuple must not already be
//     consumed (double-consume denied, D2 §64).
//
// The verdict is a frozen reason-code string so the C++ verifier can be
// conformance-tested (reason codes are part of the protocol contract).
package digitalkeyoffline

import (
	"crypto/ecdsa"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"
)

// ReferenceProtocolVersion is the frozen reference protocol schema version.
const ReferenceProtocolVersion = "v1"

// Verdict reason codes (protocol contract — a C++ verifier must produce the
// same reason for the same inputs). Frozen for RM2-08B.
const (
	ReasonOK                 = "ALLOW"
	ReasonUnknownLease       = "LEASE_NOT_FOUND"
	ReasonLeaseStatus        = "LEASE_NOT_ACTIVE"
	ReasonRequestSignature   = "REQ_SIGNATURE_INVALID"
	ReasonKeyResolution      = "DEVICE_KEY_UNRESOLVED"
	ReasonBindingMismatch    = "BINDING_MISMATCH"
	ReasonCheckpointMismatch = "CHECKPOINT_MISMATCH"
	ReasonOutsideValidity    = "OUTSIDE_VALIDITY"
	ReasonActionNotAllowed   = "ACTION_NOT_ALLOWED"
	ReasonBudgetExhausted    = "USE_BUDGET_EXHAUSTED"
	ReasonCounterRollback    = "COUNTER_ROLLBACK_DENIED" // lower or equal counter (D2 §64)
	ReasonSlotReplay         = "SLOT_REPLAY_DENIED"      // same (lease, sequence) already consumed (D2 §64)
)

// Lease is the offline-capable bounded authorization for a device on a vehicle
// via a gateway. It mirrors the relevant offline_dk_leases row fields (RM2-08A
// up90) that a Gateway carries locally so it can verify offline.
type Lease struct {
	LeaseID                string
	DeviceID               string
	VehicleID              string
	GatewayID              string
	BindingDigest          string
	AuthorityCheckpointID  string
	AllowedActions         []string
	ValidityStart          time.Time
	ValidityEnd            time.Time
	RemainingUseCount      int
	MaxUseCount            int
	CapabilityEpochAtIssue int64
	TrustEpochAtIssue      int64
	Status                 string
}

// OfflineUseRequest is the signed offline request bound to a lease and a slot
// (RM2-D2 §63): lease_id / slot (sequence_no) / device / vehicle / gateway /
// action / nonce / counter / authority_checkpoint / payload_digest / signature.
type OfflineUseRequest struct {
	ProtocolVersion       string // ReferenceProtocolVersion
	RequestID             string
	LeaseID               string
	SequenceNo            uint32
	Counter               uint64 // monotonic, strictly increasing per lease
	DeviceID              string
	VehicleID             string
	GatewayID             string
	Action                string
	Nonce                 string
	AuthorityCheckpointID string
	PayloadDigest         string
	RequestedAt           time.Time
	// Signature is the DER-encoded low-S ECDSA P-256 signature the device
	// produces over the canonical request digest — the reference authenticity of
	// the request.
	Signature []byte
}

// ConsumptionLedger is the locally-persisted offline consumption state (highest
// consumed counter + the set of consumed (lease, sequence) tuples). A Gateway
// persists this SOLELY in local durable storage; the reference keeps it in a
// plain struct so the decision is closed-form (08D ships the real persistent
// store + crash-safety, 08G the crash/rollback tests).
type ConsumptionLedger struct {
	// HighestConsumedCounter is the greatest counter value consumed for the lease.
	HighestConsumedCounter uint64
	// ConsumedSequences is the set of already-consumed (lease_id|sequence_no)
	// markers — used to reject double-consume (D2 §64).
	ConsumedSequences map[string]bool
}

// KeyResolver returns the P-256 public key for a requesting device. In the
// reference the key is injected; the C++/production side resolves it from the
// locally-carried device credential (never from the Cloud API during offline
// use).
type KeyResolver func(deviceID string) (*ecdsa.PublicKey, bool)

// Verifier is the stateless ReferenceOfflineGateway. All state (lease facts,
// ledger, clock) is passed in per call so a single verifier serves any lease
// and is trivially deterministic.
type Verifier struct {
	// ResolveDeviceKey authenticates the offline request signer (device).
	ResolveDeviceKey KeyResolver
}

// NewVerifier builds a ReferenceOfflineGateway verifier.
func NewVerifier(resolveDeviceKey KeyResolver) *Verifier {
	return &Verifier{ResolveDeviceKey: resolveDeviceKey}
}

// Verdict is the frozen reference decision.
type Verdict struct {
	Allow      bool   `json:"allow"`
	ReasonCode string `json:"reason_code"`
	LeaseID    string `json:"lease_id"`
	VerifiedAt int64  `json:"verified_at"` // unix seconds, local reference clock
}

// VerifyOfflineUse is the reference offline decision. It takes the lease facts,
// the signed request, the locally-persisted ledger and the local clock and
// returns a deterministic reference Verdict. It NEVER reaches for a Cloud
// dependency (Decision I / D2 §60).
func (v *Verifier) VerifyOfflineUse(lease *Lease, req *OfflineUseRequest, ledger *ConsumptionLedger, now time.Time) Verdict {
	empty := Verdict{Allow: false, ReasonCode: ReasonUnknownLease, VerifiedAt: now.Unix()}
	if lease == nil || req == nil {
		if lease != nil {
			empty.LeaseID = lease.LeaseID
		}
		return empty
	}
	fail := func(code string) Verdict {
		return Verdict{Allow: false, ReasonCode: code, LeaseID: lease.LeaseID, VerifiedAt: now.Unix()}
	}
	allow := func() Verdict {
		return Verdict{Allow: true, ReasonCode: ReasonOK, LeaseID: lease.LeaseID, VerifiedAt: now.Unix()}
	}

	// 0. lease must be ACTIVE.
	if lease.Status != "ACTIVE" {
		return fail(ReasonLeaseStatus)
	}

	// 1. boundary: requester matches the lease binding triple.
	if req.LeaseID != lease.LeaseID ||
		req.DeviceID != lease.DeviceID ||
		req.VehicleID != lease.VehicleID ||
		req.GatewayID != lease.GatewayID {
		return fail(ReasonBindingMismatch)
	}

	// 2. request authenticity — signed by the device (device key must resolve).
	if v.ResolveDeviceKey == nil {
		return fail(ReasonKeyResolution)
	}
	devPub, ok := v.ResolveDeviceKey(req.DeviceID)
	if !ok || devPub == nil {
		return fail(ReasonKeyResolution)
	}
	if !VerifyOfflineRequestSignature(devPub, req, req.Signature) {
		return fail(ReasonRequestSignature)
	}

	// 3. binding digest — recompute and compare (RM2-08A deterministic formula).
	//    The checkout hex is CANONICALLY lowercase: the up90 table stores the
	//    BINARY(32) bytes (case-agnostic), and using HEX() to read it back yields
	//    uppercase. The reference therefore lowercases the checkpoint hex before
	//    hashing so a DB round-trip (HEX -> UPPERCASE) still produces the same
	//    digest that 08A's issue handler would mint from a lowercase checkpoint.
	chkHex := strings.ToLower(strings.TrimPrefix(lease.AuthorityCheckpointID, "0x"))
	recomputed := sha256.Sum256([]byte("AEGIS-OFFLINE-DK-LEASE\n" +
		lease.DeviceID + "\n" + lease.VehicleID + "\n" + lease.GatewayID + "\n" + chkHex))
	if !strings.EqualFold(hex.EncodeToString(recomputed[:]), strings.TrimPrefix(lease.BindingDigest, "0x")) {
		return fail(ReasonBindingMismatch)
	}

	// 4. authority checkpoint — the request must target the leased checkpoint
	//    (re-verified locally; no Cloud lookup).
	if !strings.EqualFold(
		strings.TrimPrefix(req.AuthorityCheckpointID, "0x"),
		strings.TrimPrefix(lease.AuthorityCheckpointID, "0x")) {
		return fail(ReasonCheckpointMismatch)
	}

	// 5. validity window.
	if now.Before(lease.ValidityStart) || now.After(lease.ValidityEnd) {
		return fail(ReasonOutsideValidity)
	}

	// 6. allowed action.
	if !containsAction(lease.AllowedActions, req.Action) {
		return fail(ReasonActionNotAllowed)
	}

	// 7. use budget.
	if lease.RemainingUseCount <= 0 {
		return fail(ReasonBudgetExhausted)
	}

	// 8. slot / anti-replay (D2 §64): counter must strictly exceed the highest
	//    consumed counter (rollback/lower-counter replay denied) and the
	//    (lease, sequence) tuple must not already be consumed (double-consume).
	hi := uint64(0)
	if ledger != nil {
		hi = ledger.HighestConsumedCounter
	}
	if req.Counter <= hi {
		return fail(ReasonCounterRollback)
	}
	if ledger != nil && ledger.ConsumedSequences[seqKey(lease.LeaseID, req.SequenceNo)] {
		return fail(ReasonSlotReplay)
	}

	return allow()
}

// seqKey renders a deterministic (lease, sequence) consumed marker.
func seqKey(leaseID string, seq uint32) string {
	return fmt.Sprintf("%s|%d", leaseID, seq)
}

func containsAction(actions []string, action string) bool {
	for _, a := range actions {
		if a == action {
			return true
		}
	}
	return false
}

// MarkConsumed atomically records a consumed slot in the ledger after an ALLOW
// (the reference counterpart of the C++ local persistence step; 08D ships the
// durable store + crash-safety). It is idempotent per (lease, sequence).
func MarkConsumed(ledger *ConsumptionLedger, leaseID string, seq uint32, counter uint64) {
	if ledger == nil {
		return
	}
	if ledger.ConsumedSequences == nil {
		ledger.ConsumedSequences = map[string]bool{}
	}
	ledger.ConsumedSequences[seqKey(leaseID, seq)] = true
	if counter > ledger.HighestConsumedCounter {
		ledger.HighestConsumedCounter = counter
	}
}
