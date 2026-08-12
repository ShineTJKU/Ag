package v2x

// root_governance.go — RM2-12B Phase-2 ③ RootStateTransition adapter
// (2026-08-12 用户裁决 A: Physical-source governance feedback).
//
// Frozen feedback loop (design §2.3 附加决议):
//
//	V2X adverse settlement
//	  → authority-side root resolution
//	  → PhysicalObservationRoot state transition ACTIVE→MONITORED→SUSPENDED
//	  → Evidence + reason + idempotency
//	  → next observation resolves the same root
//	  → SOURCE_STATE_VALID / SOURCE_COLLAPSED
//	  → SUSPENDED root → DO_NOT_COUNT
//
// This is the PHYSICAL-SOURCE GOVERNANCE leg. The behavioral leg
// (V2X → LOWER_TRUST → v2x_reputation) remains governed by RM2-06E and is
// deliberately untouched here. Architectural boundary (frozen):
// Trust/Reputation State ≠ Physical Root State ≠ Domain Capability Epoch.
// RM2-12B claims NO capability_v2x_epoch advancement.
//
// Invariants:
//   - AUTHORITY-ONLY: no client ingress exposes RootGovernance (not callable
//     from the message plane); the only call site is the settlement feedback
//     worker (authority path).
//   - Idempotent: re-delivering the same settlement cannot re-advance the
//     state machine (deterministic evidence id + settlement-id dedup).
//   - Forward-only: ACTIVE → MONITORED → SUSPENDED; SUSPENDED is terminal
//     (recovery is an explicit governance action, not automatic).
//   - Unknown root → explicit UNRESOLVED no-op (never self-creates a root;
//     Q-A eager materialization means absence is a governance gap, not a
//     signal to fabricate a root).
//
// Eager materialization (Q-A): RegisterRoot is called by the AUTHORITY at
// allocation issuance / vehicle–gateway binding establishment. The runtime
// RootResolver is read-only.

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"
)

// RootEvidenceDomainSep is the domain-separation prefix for root transition
// evidence ids (encoding freeze, design §3.5).
const RootEvidenceDomainSep = "aegisdrive-v2x-root-evidence-v1\x00"

// RootTransitionResult is the outcome of one adverse-settlement governance
// application.
type RootTransitionResult struct {
	RootID     string `json:"root_id"`
	From       string `json:"from"`
	To         string `json:"to"`
	Applied    bool   `json:"applied"`     // a state transition was persisted
	NoOp       bool   `json:"no_op"`       // duplicate/terminal -> no transition
	Reason     string `json:"reason"`      // why (e.g. UNRESOLVED / ALREADY_SUSPENDED / DUPLICATE)
	EvidenceID string `json:"evidence_id"` // evidence_events id when applied
}

// RootGovernance is the authority-side physical-root governance API.
type RootGovernance struct {
	db  *sql.DB
	now func() time.Time
}

// NewRootGovernance returns the governance adapter bound to the authoritative
// store. It MUST be constructed only inside the authority worker (never on a
// client path).
func NewRootGovernance(db *sql.DB) *RootGovernance {
	return &RootGovernance{db: db, now: time.Now}
}

// RegisterRoot eagerly materialises the PhysicalObservationRoot for a vehicle
// registration anchor (Q-A). Idempotent: re-registration is a no-op and never
// overwrites an existing status. Returns the derived root id.
func (g *RootGovernance) RegisterRoot(ctx context.Context, vehicleAnchor string) (string, error) {
	if vehicleAnchor == "" {
		return "", fmt.Errorf("root-governance: empty vehicle anchor")
	}
	id := rootIDFromAnchor(vehicleAnchor)
	if _, err := g.db.ExecContext(ctx, `
INSERT IGNORE INTO v2x_physical_roots (root_id, vehicle_anchor_ref, root_status)
VALUES (?, ?, 'ACTIVE')`, id, vehicleAnchor); err != nil {
		return "", fmt.Errorf("root-governance: register root: %w", err)
	}
	return id, nil
}

// RegisterGatewayBinding records the gateway→root membership with the binding
// evidence type (up95 v2x_root_bindings). Idempotent per (root, gateway, epoch).
func (g *RootGovernance) RegisterGatewayBinding(ctx context.Context, rootID, gatewayID, evidenceType string, epoch int64) error {
	if evidenceType == "" {
		evidenceType = "ENROLLMENT"
	}
	bindingID := rootBindingID(rootID, gatewayID, epoch)
	if _, err := g.db.ExecContext(ctx, `
INSERT IGNORE INTO v2x_root_bindings (binding_id, root_id, gateway_id, binding_epoch, binding_evidence_type)
VALUES (?, ?, ?, ?, ?)`, bindingID, rootID, gatewayID, epoch, evidenceType); err != nil {
		return fmt.Errorf("root-governance: register binding: %w", err)
	}
	return nil
}

// ApplyAdverseSettlement implements the frozen root-governance feedback loop
// for one V2X adverse settlement. subjectID is the offending V2X source entity
// (pseudonym or sender) surfaced by the settlement worker (SubjectID).
func (g *RootGovernance) ApplyAdverseSettlement(ctx context.Context, subjectID, settlementID, reason string) (RootTransitionResult, error) {
	res := RootTransitionResult{}
	if subjectID == "" || settlementID == "" {
		res.Reason = "MISSING_INPUT"
		return res, nil
	}
	// Authority-side root resolution (read-only; never creates a root).
	ref, err := NewRootResolver(g.db).ResolveByPseudonym(ctx, subjectID)
	if err != nil {
		return res, fmt.Errorf("root-governance: resolve pseudonym: %w", err)
	}
	if !ref.Resolved {
		ref, err = NewRootResolver(g.db).ResolveBySender(ctx, subjectID)
		if err != nil {
			return res, fmt.Errorf("root-governance: resolve sender: %w", err)
		}
	}
	if !ref.Resolved {
		res.RootID = ""
		res.Reason = "UNRESOLVED"
		return res, nil // governance gap: no root to govern; trust leg still applies (06E)
	}
	res.RootID = ref.RootID

	// Duplicate settlement dedup: the evidence id is keyed to
	// (settlement, root) ONLY — the same settlement id maps to ONE evidence id
	// regardless of the transition target, so a re-delivered settlement is a
	// no-op even after the state machine has advanced past its target.
	to := nextRootStatus(ref.Status)
	if to == "" {
		res.From, res.To = ref.Status, ref.Status
		res.NoOp = true
		res.Reason = "ALREADY_SUSPENDED"
		return res, nil
	}
	evID := rootEvidenceID(settlementID, ref.RootID)
	var dup int
	if err := g.db.QueryRowContext(ctx, `
SELECT COUNT(*) FROM evidence_events
WHERE evidence_id = ? AND event_type = 'v2x_root_state_transition'`, evID).Scan(&dup); err != nil {
		return res, fmt.Errorf("root-governance: dup check: %w", err)
	}
	if dup > 0 {
		res.From, res.To = ref.Status, to
		res.NoOp = true
		res.Reason = "DUPLICATE"
		res.EvidenceID = evID
		return res, nil
	}

	// Forward-only CAS transition.
	from := ref.Status
	if err := g.transition(ctx, ref.RootID, to, settlementID, reason, evID); err != nil {
		return res, err
	}
	res.From, res.To = from, to
	res.Applied = true
	res.EvidenceID = evID
	res.Reason = reason
	return res, nil
}

// transition persists the root status change and its evidence in ONE
// transaction: the state update is conditional on the current status matching
// `from` (CAS), so two concurrent adverse settlements cannot both advance.
func (g *RootGovernance) transition(ctx context.Context, rootID, to, settlementID, reason, evID string) error {
	payload, _ := json.Marshal(map[string]interface{}{
		"root_id":       rootID,
		"to":            to,
		"reason":        reason,
		"settlement_id": settlementID,
		"applied_at":    g.now().UTC().Format(time.RFC3339),
	})
	tx, err := g.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	// CAS: only advance when the row is currently ACTIVE (→MONITORED) or
	// MONITORED (→SUSPENDED). A concurrent update leaves 0 rows affected and
	// the transaction rolls back (no duplicate evidence).
	from := RootActive
	if to == RootSuspended {
		from = RootMonitored
	}
	res, err := tx.ExecContext(ctx, `
UPDATE v2x_physical_roots SET root_status = ?
WHERE root_id = ? AND root_status = ?`, to, rootID, from)
	if err != nil {
		return fmt.Errorf("root-governance: cas update: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("root-governance: CAS failed (root %s not in %s)", rootID, from)
	}
	if _, err := tx.ExecContext(ctx, `
INSERT INTO evidence_events
  (evidence_id, event_id, event_type, entity_type, entity_id,
   vehicle_id, gateway_id, previous_hash, current_hash,
   data, timestamp, seq, subject_id, risk_level, actor,
   anchor_status, batch_id, batching_at, created_at)
VALUES (?, NULL, 'v2x_root_state_transition', 'physical_root', ?, NULL, NULL, NULL, ?, ?, NOW(), 0, ?, 'HIGH', ?, 'UPLOADED', NULL, NULL, NOW())`,
		evID, rootID, evID, string(payload), rootID, rootID); err != nil {
		return fmt.Errorf("root-governance: evidence insert: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	return nil
}

// nextRootStatus returns the forward transition target for a status, or "" if
// terminal (SUSPENDED).
func nextRootStatus(current string) string {
	switch current {
	case RootActive:
		return RootMonitored
	case RootMonitored:
		return RootSuspended
	default:
		return ""
	}
}

// rootBindingID derives a deterministic binding id for (root, gateway, epoch).
func rootBindingID(rootID, gatewayID string, epoch int64) string {
	h := sha256.New()
	h.Write([]byte(RootDomainSep))
	h.Write([]byte(rootID))
	h.Write([]byte{0})
	h.Write([]byte(gatewayID))
	h.Write([]byte{0})
	h.Write([]byte(fmt.Sprintf("%d", epoch)))
	return hex.EncodeToString(h.Sum(nil))
}

// rootEvidenceID derives the deterministic evidence id for a transition,
// binding settlement + root so a re-delivered settlement maps to the same id
// (duplicate detection) REGARDLESS of the transition target state.
func rootEvidenceID(settlementID, rootID string) string {
	h := sha256.New()
	h.Write([]byte(RootEvidenceDomainSep))
	h.Write([]byte(settlementID))
	h.Write([]byte{0})
	h.Write([]byte(rootID))
	return hex.EncodeToString(h.Sum(nil))
}
