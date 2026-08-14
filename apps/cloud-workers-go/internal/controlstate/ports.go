package controlstate

// controlstate — RM2-01 ControlStatePort + production adapter consuming the
// keri-verifier service (RM2-D2 §6-§8 + RM2-ADR-001 DECISION-02 + RM2-01 card).
//
// The chain is strictly bounded (Decision B/E): keri-verifier (keripy) IS the
// KERI protocol truth; this Go package is the stable consumer boundary. It
//
//   - Resolve(ctx, subjectID) -> ControlState: reads the CURRENT verified
//     control state for a governance subject (from control_states via MySQL,
//     or on miss falls back to the keri-verifier /v1/aids/{aid}/state). A
//     non-ACTIVE / missing state fails closed (FORKED/DISPUTED/REVOKED or an
//     error), never a fabricated ACTIVE (RM2-06C DECISION 9).
//
//   - VerifyEvent(ctx, event) -> VerifiedControlEvent: forwards a KERI control
//     event to keri-verifier POST /v1/events/verify, persists the VERIFIED
//     event + resulting control_state to MySQL (control_events / control_states,
//     migration up80), and detects a same-(aid,seq) conflicting digest as a
//     CONTROL_FORK (control_states -> FORKED).
//
// KERI VALID != BUSINESS ALLOW (RM2-ADR-001). This port only produces the
// VERIFIED control fact; AuthorizeTyped (RM2-02/04) applies it as step 2 hard
// gate. The adapter never re-implements KERI crypto — it forwards to keripy and
// trusts only the verifier's valid=true verdict.

import "context"

// Status mirrors control_state.status (RM2-D2 §9).
type Status string

const (
	StatusActive           Status = "ACTIVE"
	StatusRotating         Status = "ROTATING"
	StatusDisputed         Status = "DISPUTED"
	StatusForked           Status = "FORKED"
	StatusRecoveryRequired Status = "RECOVERY_REQUIRED"
	StatusRevoked          Status = "REVOKED"
	StatusClosed           Status = "CLOSED"
)

// ControlState is the verified continuous-control verdict for a subject
// (RM2-D2 §9 状态: subject_id/aid/seq/latest_event_digest/current_key_digest/
// next_key_commitment/status).
type ControlState struct {
	SubjectID         string
	AID               string
	Sequence          int64
	EventDigest       string
	CurrentKeyDigest  string
	NextKeyCommitment string
	Status            Status
}

// ControlEvent is one KERI control event as received from the Gateway /
// controller (the wire form the keri-verifier consumes).
type ControlEvent struct {
	AID        string                 `json:"aid"`
	Event      map[string]interface{} `json:"event"`
	Signatures []Signature            `json:"signatures,omitempty"`
	Receipts   []Receipt              `json:"receipts,omitempty"`
	// SubjectID is the OPTIONAL governance subject to project the verified
	// event under. When empty the ingress must resolve it (aid<->subject
	// mapping) or fall back to the AID itself — never fabricate a binding.
	SubjectID string `json:"subject_id,omitempty"`
}

// Signature is an indexed Ed25519 signature carried by a control event.
type Signature struct {
	Raw   string `json:"raw"` // hex bytes
	Index int    `json:"index"`
}

// Receipt is an optional witness/controller receipt (RM2-01 witness profile).
type Receipt struct {
	Common  string `json:"common"`
	Digest  string `json:"digest"`
	Raw     string `json:"raw,omitempty"`
	Witness string `json:"witness,omitempty"`
}

// VerifiedControlEvent is the result of a successful verification + persistence.
// It carries the key-set / next-commitment / witness material so control_events
// and control_states are persisted faithfully (never empty placeholders) per
// RM2-D2 §9-§10.
//
// SubjectID is the governance subject the verified event is projected under
// (the control_states primary key). It is resolved by the ingress (existing
// aid<->subject mapping); when no trusted mapping exists it equals the AID so
// the AID state is saved WITHOUT fabricating a vehicle binding.
type VerifiedControlEvent struct {
	AID                string
	Ilk                string
	Sequence           int64
	EventDigest        string
	Status             Status
	Keys               []string
	KeyDigest          string
	NextKeyCommitment  []string
	WitnessStateDigest string
	SubjectID          string
}

// ControlStatePort is the RM2-D2 §6.1 continuous-control authority consumed by
// AuthorizeTyped step 2 (RM2-02/04). It is intentionally role-scoped so an
// auditor can see, from the boundary, that continuous control must be VALID
// before any business authorization.
type ControlStatePort interface {
	// Resolve returns the current VERIFIED control state for a subject.
	// A non-ACTIVE or missing state returns an error or ControlState with a
	// non-Active Status — never a fabricated ACTIVE.
	Resolve(ctx context.Context, subjectID string) (ControlState, error)

	// VerifyEvent verifies a KERI control event via the keri-verifier and
	// persists the verified event + control state. It returns a control-forgery
	// / fork as an error with the CONTROL_FORKED reason and transitions
	// control_states to FORKED.
	VerifyEvent(ctx context.Context, event ControlEvent) (VerifiedControlEvent, error)
}

// VerifiedControlStateSink is the NARROW production interface the KERI
// authority (keri-verifier, internal/keri.APIEngine) uses to project a
// VERIFIED KEL commit into the derived control read state
// (control_events + control_states, migration up80).
//
// PRE-CPDL-KERI-02 authority invariants (frozen):
//
//	kel_* / Go KERI engine          = KERI authority (the only KEL writer)
//	control_events / control_states = derived read state, written ONLY by
//	                                  this sink, ONLY after a valid KEL commit
//	governance_subject_projection   = derived projection (projection worker)
//
// The sink NEVER re-verifies and NEVER applies KEL state — it records the
// verifier's verdict verbatim. It is called exactly once per accepted KERI
// event (validation happens once, in the KERI engine). An HTTP handler must
// never set verified=1 itself: verified state can only originate here, from a
// real KEL commit.
type VerifiedControlStateSink interface {
	// RecordVerified persists one or more verified KEL commits as the derived
	// control read state. Exact replay (same aid/sequence/digest) is an
	// idempotent no-op; a recovery supersede (same aid/sequence, different
	// digest — already accepted by the KEL) advances control_states to the
	// recovered tip. It returns an error when the derived state cannot be
	// persisted (caller must surface it; retry is safe).
	RecordVerified(ctx context.Context, events []VerifiedControlEvent) error
}
