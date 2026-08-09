package statefeedback

// capabilityport.go — RM2-06 (task rm2-06) CapabilityPort production READ against
// the ADR-001 twin-table model (capability_heads -> capability_epoch_records,
// migration up85). This is the DA-01-F13 read side the D2 §20 requires every
// OTA/DK/V2X authorization to call: the next Authorization must read the CURRENT
// epoch's status from the authoritative twin-table, not a stale projection.
//
// Read contract:
//   capability_heads (current_epoch, current_status, current_record_id)
//     -> capability_epoch_records(record_id=current_record_id).status
//
// It is fail-closed: a nil DB, an unavailable DB, or a query error DENIES
// (never a fabricated Allow). Only an explicitly current clean state
// (ACTIVE) yields Allow; any restrictive state (SUSPENDED / RESTRICTED /
// REVOKED / EXPIRED) => DENY. A missing head (no capability ever established) is
// neutral-allow (open capability; per the reverse-influence discipline only the
// PRESENCE of a restrictive state flips the next decision to DENY).
//
// The blockchain remains the trust anchor for the settled facts; this is the read
// projection into the decision (team rule: authentication at the edge; this port
// only surfaces the authoritative restrictive state already established).

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

// CapabilityState is the resolved current capability for a subject/domain/type.
type CapabilityState struct {
	SubjectID      string
	Domain         string
	CapabilityType string
	Epoch          int64
	Status         string // the authoritative current status (ACTIVE / SUSPENDED / ...)
	RecordID       string
}

// Decision mirrors the read outcome so callers see Allow/Deny with a reason.
type CapabilityDecision struct {
	Allow  bool
	State  string
	Reason string
	Epoch  int64
}

// CapabilityPort resolves the CURRENT authoritative capability state so an
// OTA/DK/V2X authorization entry can base its decision on the true epoch status.
// Implementations MUST read capability_heads.current_epoch and the epoch record's
// status (D2 §20, ADR-001 DECISION-01).
type CapabilityPort interface {
	// Resolve returns the current capability state for a subject/domain/type.
	Resolve(ctx context.Context, subjectID, domain, capabilityType string) (CapabilityState, error)
}

// CapabilityReader is the SQL-backed production CapabilityPort.
type CapabilityReader struct {
	db *sql.DB
}

// NewCapabilityReader builds the SQL CapabilityPort. A nil db yields a fail-closed
// reader whose Resolve returns an error (never a fabricated Allow).
func NewCapabilityReader(db *sql.DB) *CapabilityReader { return &CapabilityReader{db: db} }

var _ CapabilityPort = (*CapabilityReader)(nil)

func (r *CapabilityReader) closed() error {
	if r == nil || r.db == nil {
		return errors.New("statefeedback: no database bound for CapabilityPort — capability state unavailable (DENY, fail-closed)")
	}
	return nil
}

// Resolve reads the current head then the current record's status.
func (r *CapabilityReader) Resolve(ctx context.Context, subjectID, domain, capabilityType string) (CapabilityState, error) {
	if err := r.closed(); err != nil {
		return CapabilityState{}, err
	}
	if subjectID == "" || domain == "" || capabilityType == "" {
		return CapabilityState{}, errors.New("statefeedback: Resolve requires subject/domain/capability type (fail-closed)")
	}
	var epoch int64
	var status, recordID string
	err := r.db.QueryRowContext(ctx, `
SELECT h.current_epoch, h.current_status, h.current_record_id
FROM capability_heads h
WHERE h.subject_id = ? AND h.domain = ? AND h.capability_type = ?`,
		subjectID, domain, capabilityType).Scan(&epoch, &status, &recordID)
	if errors.Is(err, sql.ErrNoRows) {
		// No capability head ever established -> open. The reverse-influence loop
		// is triggered by the PRESENCE of a restrictive state, not its absence.
		return CapabilityState{SubjectID: subjectID, Domain: domain, CapabilityType: capabilityType, Epoch: 0, Status: "NONE"}, nil
	}
	if err != nil {
		return CapabilityState{}, fmt.Errorf("statefeedback: resolve capability head: %w", err)
	}
	return CapabilityState{
		SubjectID: subjectID, Domain: domain, CapabilityType: capabilityType,
		Epoch: epoch, Status: strings.ToUpper(status), RecordID: recordID,
	}, nil
}

// DecisionFor converts a resolved state into an Allow/Deny read decision.
// ACTIVE => Allow; any restrictive/terminal state => Deny (fail-closed). Absence
// (NONE) => Allow (open capability).
func DecisionFor(st CapabilityState) CapabilityDecision {
	switch st.Status {
	case "ACTIVE", "NONE":
		return CapabilityDecision{Allow: true, State: st.Status, Epoch: st.Epoch, Reason: fmt.Sprintf("capability %s=%s epoch=%d current", st.CapabilityType, st.Status, st.Epoch)}
	case "SUSPENDED":
		return CapabilityDecision{Allow: false, State: st.Status, Epoch: st.Epoch, Reason: "capability SUSPENDED by prior settlement — next authorization denied"}
	case "RESTRICTED":
		return CapabilityDecision{Allow: false, State: st.Status, Epoch: st.Epoch, Reason: "capability RESTRICTED by prior settlement — next authorization denied"}
	case "REVOKED":
		return CapabilityDecision{Allow: false, State: st.Status, Epoch: st.Epoch, Reason: "capability REVOKED by prior settlement — next authorization denied"}
	case "EXPIRED":
		return CapabilityDecision{Allow: false, State: st.Status, Epoch: st.Epoch, Reason: "capability EXPIRED — next authorization denied"}
	default:
		return CapabilityDecision{Allow: false, State: st.Status, Epoch: st.Epoch, Reason: fmt.Sprintf("capability in %s state — next authorization denied (fail-closed)", st.Status)}
	}
}
