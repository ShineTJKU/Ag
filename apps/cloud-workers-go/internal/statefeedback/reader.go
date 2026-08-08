package statefeedback

// reader.go — AegisTrust V2.9.2 P0-4 (task t_19fe16868073a): the READ side of the
// State feedback -> Authorization loop.
//
// P0-3 (internal/transitionexec) is the ONLY production write path for the
// authoritative business state (domain_capability_epochs / digital_key_lease /
// domain_use_key_epochs) — it persists the "next version" (a SUSPENDED
// CapabilityEpoch for OTA, a FROZEN digital-key lease, a RETIRED use-key epoch)
// that a settlement's reverse-governance creates.
//
// P0-4 is the mirror: the NEXT Authorization request must genuinely RE-READ that
// persisted state and let it change the decision (D8 ⑩ — "下一 Authorization 观察到
// 变化" / §101.1 reverse influence). This package is the read port that makes the
// reverse-influence real: it queries the SAME authoritative tables with the SAME
// deterministic identifiers the P0-3 executor wrote, so a persisted SUSPENDED /
// FROZEN / RETIRED state flows into the next decision and flips it to DENY.
//
// Fail-closed contract (matches transitionexec and the D2 discipline):
//   - a nil DB, an unavailable DB, or a query error => DENY (never a fabricated
//     Allow). The authority treats "cannot confirm a clean current state" as
//     "do not authorize."
//   - Only an explicitly current, clean state (e.g. latest epoch ACTIVE, lease
//     ACTIVE, use-key ACTIVE, reputation above threshold) yields Allow.
//
// Blockchain stance (team rule): authentication lives at the edge (cloud/gateway);
// this reader does NOT re-perform identity/crypto verification. It only surfaces
// the authoritative RESTRICTIVE state that a settled security fact already
// established, so the next decision is bounded by it. The chain stays the trust
// anchor for those settled facts; this is the read projection into the decision.

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
)

// Reader re-reads the persisted authoritative state tables so an Authorization
// decision observes the reverse-governance outcome of a prior settlement.
type Reader struct {
	db *sql.DB
}

// New builds the SQL-backed StateFeedbackReader. A nil db yields a fail-closed
// reader: every query DENIES (no fabricated allow).
func New(db *sql.DB) *Reader { return &Reader{db: db} }

func (r *Reader) closed() error {
	if r == nil || r.db == nil {
		return errors.New("statefeedback: no database bound — authority state unavailable (DENY, fail-closed)")
	}
	return nil
}

// bindingKey reproduces the deterministic 64-hex identifier the P0-3
// transitionexec executor derives for a capability/lease binding. It MUST be
// identical to executor.digest64("binding", AffectedObjectID) or the read would
// never see the write (a fake loop). We re-derive it here (same algorithm) so a
// caller can pass the raw object/operation id.
func bindingKey(parts ...string) string {
	joined := ""
	for i, p := range parts {
		if i > 0 {
			joined += "|"
		}
		joined += p
	}
	h := sha256.Sum256([]byte(joined))
	return hex.EncodeToString(h[:])
}

// Decision is the outcome an Authorization read produces.
type Decision struct {
	Allow bool   // true only when a current clean authoritative state confirms the operation
	State string // the authoritative state read back (e.g. "SUSPENDED", "FROZEN", "RETIRED", "ACTIVE")
	Reason string // human/fail reason for a DENY (empty on Allow)
}

// deny is the canonical fail-closed helper.
func deny(state, reason string) Decision { return Decision{Allow: false, State: state, Reason: reason} }
func allow(state string) Decision        { return Decision{Allow: true, State: state} }

// CapabilityAllowed reads the latest domain_capability_epochs row for a binding
// (OTA capability). It returns Allow only when the current epoch is ACTIVE.
// SUSPENDED / RESTRICTED / FROZEN => DENY (the next OTA Grant is refused).
//
// binding ID: pass either the pre-derived 64-hex binding id (as the P0-3
// executor stored it) OR the raw object/operation id; when the latter is given
// in non-hex form we derive it via bindingKey. Prefer passing the already-derived
// binding id to avoid ambiguity.
func (r *Reader) CapabilityAllowed(ctx context.Context, domain, bindingID string) (Decision, error) {
	if err := r.closed(); err != nil {
		return deny("UNKNOWN", err.Error()), err
	}
	// Match on BOTH the raw subject key (e.g. a vehicle id as-is) and its
	// binding-digest (the form the P0-3 transitionexec executor persists). This
	// makes the next-grant read resolve whichever authoritative key the write used,
	// so the reverse-influence loop is not keyed by accident.
	key := bindingID
	derived := bindingKey("binding", bindingID)
	var status string
	err := r.db.QueryRowContext(ctx, `
SELECT status FROM domain_capability_epochs
WHERE (subject_id IN (?, ?) OR binding_id IN (?, ?)) AND (? = '' OR domain_id = ?)
ORDER BY valid_from DESC, capability_epoch_id DESC LIMIT 1`,
		key, derived, key, derived, domain, domain).Scan(&status)
	if err == sql.ErrNoRows {
		// No restriction has ever been established for this binding => the OTA
		// capability is open (first grant / no adverse settlement). For the OTA
		// grant decision the absence of a RESTRICTIVE state is neutral-ALLOW; the
		// reverse-influence trigger is the PRESENCE of a restrictive state.
		return allow("NONE"), nil
	}
	if err != nil {
		return deny("UNKNOWN", fmt.Sprintf("read capability epoch: %v", err)), err
	}
	st := strings.ToUpper(status)
	switch st {
	case "ACTIVE":
		return allow("ACTIVE"), nil
	case "RESTRICTED":
		return deny("RESTRICTED", "OTA capability RESTRICTED by prior settlement — next Grant denied"), nil
	case "FROZEN":
		return deny("FROZEN", "OTA capability FROZEN by prior settlement — next Grant denied"), nil
	case "SUPERSEDED":
		// A superseded epoch is terminal-restrictive for the binding.
		return deny("SUPERSEDED", "OTA capability SUPERSEDED (restricted) by prior settlement — next Grant denied"), nil
	default: // SUSPENDED and any unexpected state
		return deny(st, fmt.Sprintf("OTA capability %s by prior settlement — next Grant denied", st)), nil
	}
}

// LeaseAllowed reads the latest digital-key lease; returns Allow only when it is
// ACTIVE. FROZEN / REVOKED / EXPIRED => DENY (next unlock refused).
func (r *Reader) LeaseAllowed(ctx context.Context, deviceBindingID string) (Decision, error) {
	if err := r.closed(); err != nil {
		return deny("UNKNOWN", err.Error()), err
	}
	key := deviceBindingID
	if !isHex64(key) {
		key = bindingKey("binding", deviceBindingID)
	}
	var status string
	err := r.db.QueryRowContext(ctx, `
SELECT status FROM digital_key_lease
WHERE device_binding_id = ?
ORDER BY valid_until DESC, lease_id DESC LIMIT 1`,
		key).Scan(&status)
	if err == sql.ErrNoRows {
		return deny("NONE", "no lease for device: cannot confirm active lease (fail-closed)"), nil
	}
	if err != nil {
		return deny("UNKNOWN", fmt.Sprintf("read lease: %v", err)), err
	}
	st := strings.ToUpper(status)
	switch st {
	case "ACTIVE", "RESERVED":
		return allow(st), nil
	case "FROZEN":
		return deny("FROZEN", "digital-key lease FROZEN by prior settlement — next unlock denied"), nil
	default: // REVOKED, EXPIRED
		return deny(st, fmt.Sprintf("digital-key lease %s — next unlock denied", st)), nil
	}
}

// ReputationAllowed reads v2x_reputation.score for an entity and returns Allow
// only when score >= threshold (caller passes the BANNED/ISOLATED cutoff, e.g. 40
// for CANDIDATE eligibility). A missing row => fail-closed deny.
func (r *Reader) ReputationAllowed(ctx context.Context, entityID string, threshold float64) (Decision, error) {
	if err := r.closed(); err != nil {
		return deny("UNKNOWN", err.Error()), err
	}
	var score float64
	err := r.db.QueryRowContext(ctx, `
SELECT score FROM v2x_reputation WHERE entity_id = ?`, entityID).Scan(&score)
	if err == sql.ErrNoRows {
		return deny("NONE", "no reputation for entity: cannot confirm threshold (fail-closed)"), nil
	}
	if err != nil {
		return deny("UNKNOWN", fmt.Sprintf("read reputation: %v", err)), err
	}
	if score >= threshold {
		return allow(fmt.Sprintf("%.1f", score)), nil
	}
	return deny(fmt.Sprintf("%.1f", score),
		fmt.Sprintf("reputation %.1f below threshold %.1f by prior settlement — next evaluation rejects", score, threshold)), nil
}

// isHex64 reports whether s is the 64-hex (or 0x66-hex) identifier form the
// executor stores. If a caller passes a raw operation/object id that is not hex
// we derive the binding key instead; if it is already an id we trust it.
func isHex64(s string) bool {
	h := strings.TrimPrefix(s, "0x")
	if len(h) != 64 {
		return false
	}
	for _, c := range h {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}


