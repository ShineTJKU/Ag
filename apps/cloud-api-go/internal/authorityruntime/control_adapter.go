package authorityruntime

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// SQLControlAdapter is the RM2-04P production ControlStatePort (AuthorizeTyped
// step 2). Per A+ decision 10 and the RM2-04P task card, the continuous-control
// authority for G3 is the CURRENT identity / operation-key control profile in
// gateway_identities. Full KERI continuous-control (keripy) stays gated under
// RM2-01/RM2-02 and upgrades this adapter later.
//
// Fail-closed: ACTIVE -> StatusActive; ROTATING -> StatusRotating (runtime
// FREEZEs CONTROL_STALE); any other / missing row / DB error -> StatusRevoked
// or ErrAuthorityUnavailable. Never fabricates ACTIVE from an absent profile
// (RM2-06C DECISION 9).
type SQLControlAdapter struct {
	DB *sql.DB
}

// Resolve reads the CURRENT control profile (gateway_identities.key_status) of
// the governance actor and maps it to the runtime control verdict. key_state_seq
// is accepted (signature/sequence futures are RM2-01/02 KERI scope); this adapter
// reads the CURRENT profile only.
func (a *SQLControlAdapter) Resolve(ctx context.Context, identityID string, keyStateSeq int64) (ControlState, error) {
	if a == nil || a.DB == nil {
		return ControlState{}, fmt.Errorf("%w: control/%s", ErrAuthorityUnavailable, "nil-DB ControlPort")
	}
	var keyStatus string
	err := a.DB.QueryRowContext(ctx,
		`SELECT key_status FROM gateway_identities WHERE gateway_id = ?`, identityID).Scan(&keyStatus)
	if errors.Is(err, sql.ErrNoRows) {
		return ControlState{}, fmt.Errorf("%w: control/no-profile identity=%s", ErrAuthorityUnavailable, identityID)
	}
	if err != nil {
		return ControlState{}, fmt.Errorf("authorityruntime: read gateway_identities control: %w", err)
	}
	return ControlState{Status: controlStatus(keyStatus), KeyStateSeq: keyStateSeq}, nil
}

// controlStatus maps a gateway_identities.key_status to the runtime Status enum.
// ROTATING is mapped to StatusRotating (so the runtime FREEZEs CONTROL_STALE);
// every other value is fail-closed StatusRevoked.
func controlStatus(s string) Status {
	switch s {
	case "ACTIVE":
		return StatusActive
	case "ROTATING":
		return StatusRotating
	default:
		return StatusRevoked
	}
}
