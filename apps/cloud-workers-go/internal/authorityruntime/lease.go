package authorityruntime

import (
	"context"
	"fmt"

	"aegisdrive/cloud-workers-go/internal/statefeedback"
)

// lease.go — LeasePort adapter (AegisTrust V2.9.2 P0-4, task t_19fe16868073a):
// the READ side of the digital-key State feedback -> Authorization loop.
//
// ports.go declares LeasePort.ValidateLease as "reserved for the digital-key
// wiring". P0-4 realizes it: an SQL-backed adapter that re-reads the PERSISTED
// authoritative digital-key lease state (internal/statefeedback.Reader +
// digital_key_lease table) so a FROZEN lease written by a prior settlement
// (transitionexec.ReplaceBinding) makes the NEXT unlock DENY.
//
// Fail-closed (D2): a nil reader/db, a read error, or an absent / non-clean
// lease => ValidateLease reports false (the unlock is refused) — access is
// never fabricated from an unavailable authority. Only an explicitly ACTIVE
// lease yields true.
//
// Blockchain stance: this reader does NOT perform identity/crypto verification
// (that lives at the edge). It surfaces the authoritative RESTRICTIVE state a
// settled security fact already established, so the next unlock is bounded by it.

// LeaseAdapter is the SQL-backed LeasePort that reads digital_key_lease state
// via the statefeedback.Reader (the P0-4 authoritative-state read port).
type LeaseAdapter struct {
	reader *statefeedback.Reader
}

// NewLeaseAdapter builds a LeasePort backed by the supplied StateFeedback
// reader. A nil reader yields a fail-closed adapter (every ValidateLease
// returns false).
func NewLeaseAdapter(r *statefeedback.Reader) *LeaseAdapter {
	return &LeaseAdapter{reader: r}
}

var _ LeasePort = (*LeaseAdapter)(nil)

// ValidateLease implements LeasePort.ValidateLease: the next digital-key unlock
// checks the persisted lease state. A FROZEN / missing / unavailable lease =>
// false (unlock refused, fail-closed). Only an ACTIVE lease returns true.
func (a *LeaseAdapter) ValidateLease(subjectID string) (bool, error) {
	if a == nil || a.reader == nil {
		return false, nil
	}
	dec, err := a.reader.LeaseAllowed(context.Background(), subjectID)
	if err != nil {
		return false, fmt.Errorf("authorityruntime: lease state read: %w (fail-closed)", err)
	}
	return dec.Allow, nil
}
