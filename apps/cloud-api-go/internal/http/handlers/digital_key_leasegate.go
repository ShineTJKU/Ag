package handlers

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
)

// digital_key_leasegate.go — AegisTrust V2.9.2 P0-9 (task t_19fe16868073f):
// realise the P0-4 -> P0-9 handoff in the cloud-api module (state feedback ->
// next authorization). The Gateway's digital-key/request handler reads the
// server-authoritative gateway profile snapshot (GetGatewayProfile); DIGITAL_KEY
// grants issued in digital_key_authorizations are emitted to it. P0-9 adds the
// authoritative digital-key lease state as an emission overlay: a FROZEN /
// REVOKED / EXPIRED lease written by a prior settlement (transitionexec.
// ReplaceBinding) must SUPPRESS the grant from the profile, so the next unlock
// request observes no grant and is DENIED (D8 ⑩ — "下一 Authorization 观察到变化").
//
// Blockchain stance: authentication lives at the edge; this is NOT a crypto
// re-verification. It surfaces the authoritative RESTRICTIVE state a settled
// security fact already established, so the next decision is bounded by it.
//
// key derivation MUST match the worker module's deterministic identifier so the
// profile read sees the lease the transition executor wrote (same algorithm as
// statefeedback.bindingKey / transitionexec.digest64("binding", obj)):
//   bindingKey(parts...) = lowercase-hex(sha256(parts joined by '|'))
// Only an EXPLICIT restrictive lease state suppresses; an absent lease or an
// ACTIVE/RESERVED lease emits the grant (authorization remains the grant source).

// dkBindingKey reproduces digest64("binding", id) — must stay identical to the
// worker module's authoritative binding identifier (see statefeedback.bindingKey).
func dkBindingKey(id string) string {
	if id == "" {
		return ""
	}
	h := sha256.Sum256([]byte("binding|" + id))
	return hex.EncodeToString(h[:])
}

// isRestrictiveLease matches the worker LeaseAllowed deny set (FROZEN/REVOKED/
// EXPIRED; anything not ACTIVE/RESERVED is treated as restrictive).
func isRestrictiveLeaseStatus(status string) bool {
	switch status {
	case "ACTIVE", "RESERVED":
		return false
	default:
		return true
	}
}

// dkLeaseSuppressesGrant reports whether a restrictive digital-key lease exists
// for the given device/binding and the DIGITAL_KEY grant for it must be
// suppressed from the gateway profile. It reads the SAME digital_key_lease
// authoritative table (and same device_binding_id key derivation) as the worker
// P0-4 reader. On any DB error it fails closed to "suppress" (never forge a
// grant the authority cannot confirm clean).
func (h *Handlers) dkLeaseSuppressesGrant(ctx context.Context, subjectID, keyID string) bool {
	if h.DB == nil {
		return false
	}
	if subjectID == "" {
		subjectID = keyID
	}
	if subjectID == "" {
		return false
	}
	raw := subjectID
	derived := dkBindingKey(subjectID)
	var status string
	err := h.DB.QueryRowContext(ctx, `
SELECT status FROM digital_key_lease
WHERE device_binding_id IN (?, ?)
ORDER BY valid_until DESC, lease_id DESC LIMIT 1`,
		raw, derived).Scan(&status)
	if err == sql.ErrNoRows {
		return false // no lease established -> authorization is the grant source (NORMAL)
	}
	if err != nil {
		// fail closed: cannot confirm a clean current lease state
		return true
	}
	return isRestrictiveLeaseStatus(status)
}
