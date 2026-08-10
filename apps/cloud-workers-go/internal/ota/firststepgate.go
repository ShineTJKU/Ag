// firststepgate.go — RM2-07F FIRST IRREVERSIBLE STEP RECHECK (Gate C).
//
// Card goal (RM2_07_OTA_GOVERNANCE_SPLIT.md 07F; RM2-D2 §54 Gate C):
//   FIRST IRREVERSIBLE STEP RECHECK = PRODUCTION. Immediately before the first
//   irreversible step (writing the inactive slot / changing the boot partition),
//   the OTA worker MUST re-run the RM2 permit-authority check FRESH — it MUST
//   NOT reuse the old Accept AuthorizationDecision or a cached Permit. The
//   check re-reads the authoritative ota_permits / ota_suppliers /
//   capability_heads / key_state_checkpoints tables now, so any post-accept
//   change (Supplier / Capability / Binding / Control / expiry / key-state
//   sequence / capability epoch / binding version) turns the install step DENY.
//
//   Gate C DENY semantics: the inactive slot is NOT written (no partial
//   execution) and the operation is FROZEN (never EXECUTED/COMPLETED). The
//   decision is persisted to ota_install_tasks with an auditable reason_code +
//   timestamp so an auditor can replay the denial from the journal alone.
//
// This is ADDITIVE to the RM2-07E accept recheck (CheckGatewayAcceptProduction).
// The accept gate re-checks the chain once more before KeyGrant; Gate C re-checks
// AGAIN, immediately before the first irreversible write, on the freshly re-read
// full permit row. Composition stays in the adapters (DEG-1): no authority
// decision is re-implemented inline.
package ota

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// RM2FirstStepExpected carries the permit-issued values the worker holds at the
// first irreversible step (captured when the permit was accepted). Gate C
// re-reads the authoritative row FRESH and DENIES if any of these drifted after
// accept — the "don't reuse the old AuthorizationDecision / old permit cache"
// mandate put into a concrete check.
type RM2FirstStepExpected struct {
	// PermitID names the specific permit (ota_permits.permit_id). When empty
	// the freshness comparison for sequence/binding is skipped (fail-closed via
	// presence of the expected values). The permit is still resolved by the
	// RM2AcceptContext.OperationID.
	PermitID string
	// KeyStateSequence is the ota_permits.key_state_sequence the permit was
	// issued with (the KERI control-state sequence bound at Accept time). A
	// re-read that differs => a control-state advance => DENY.
	KeyStateSequence int64
	// BindingVersions is the ota_permits.binding_versions (JSON) the permit was
	// issued with. A re-read that differs => binding drift => DENY.
	BindingVersions string
}

// FirstStepDecision is the fail-closed first-irreversible-step verdict. On DENY,
// SlotWritten is always false: Gate C refuses before the inactive slot / boot
// partition is touched, so a denied install never writes a slot (no partial
// execution).
type FirstStepDecision struct {
	Allow        bool
	Reason       string
	OperationID  string
	PermitID     string
	PermitStatus string
	// SlotWritten reports whether the first irreversible write may happen. It is
	// true only on ALLOW; a freshly re-read chain and unexpired/unchanged permit
	// are required. Denials never write the slot.
	SlotWritten bool
}

// eFirstStepDecision renders the RM2-07F Gate C freshness verdict over the
// freshly re-read RM2 permit state. Fail-closed: an expired permit, an advanced
// key_state_sequence, a capability-epoch advance, or a binding-version drift all
// DENY the install step (the permit row the worker accepted is no longer the
// permit row that currently governs the release).
func eFirstStepDecision(st *RM2PermitState, expected RM2FirstStepExpected, now int64) (bool, string) {
	if st == nil {
		return false, "§20.3-RM2: no RM2 permit state at first irreversible step — install REFUSED (fail-closed)"
	}
	// 1) Permit not expired: ota_permits.expires_at (re-read) must be in the
	//    future. A zero expires_at is an unbounded permit (not pre-expired).
	if st.PermitExpiresAtEpoch != 0 && st.PermitExpiresAtEpoch <= now {
		return false, fmt.Sprintf("§20.3-RM2: OTAPermit %s expired at %d (now %d) — install DENIED",
			st.PermitID, st.PermitExpiresAtEpoch, now)
	}
	// 2) key_state_sequence / binding_versions unchanged: compare the freshly
	//    re-read permit row against the accepted values. A post-accept update to
	//    the permit row (control-state advance / binding drift) DENIES.
	if expected.PermitID != "" && st.PermitID != "" && strings.EqualFold(expected.PermitID, st.PermitID) {
		if st.KeyStateSequence != expected.KeyStateSequence {
			return false, fmt.Sprintf("§20.3-RM2: key_state_sequence changed (current %d != accepted %d) — install DENIED",
				st.KeyStateSequence, expected.KeyStateSequence)
		}
		if expected.BindingVersions != "" && !strings.EqualFold(strings.TrimSpace(st.BindingVersions), strings.TrimSpace(expected.BindingVersions)) {
			return false, "§20.3-RM2: binding_versions drifted after accept — install DENIED (fail-closed)"
		}
	}
	// 3) capability epoch unchanged: the current capability-head epoch (re-read
	//    via statefeedback) must still equal the epoch the permit was bound to at
	//    issuance (ota_permits.capability_epoch). A post-issuance advance DENIES.
	if st.PermitCapabilityEpoch != 0 && st.CapabilityEpoch != 0 && st.PermitCapabilityEpoch != st.CapabilityEpoch {
		return false, fmt.Sprintf("§20.3-RM2: capability epoch advanced (permit bound %d, current head %d) — install DENIED",
			st.PermitCapabilityEpoch, st.CapabilityEpoch)
	}
	return true, "§20.3-RM2: OTAPermit unexpired + key_state_sequence unchanged + capability epoch unchanged + binding versions unchanged"
}

// CheckFirstIrreversibleStepProduction is the RM2-GOVERNANCE first-irreversible-
// step recheck (Gate C, RM2-07F). It re-reads the FULL RM2 permit-authority chain
// FRESH (never the old accept AuthorizationDecision / a cached permit) and
// refuses the install step before any inactive-slot / boot-partition write when
// the chain drifted or expired after accept. On ALLOW the caller may proceed to
// the first irreversible write; on DENY SlotWritten=false (no slot written) and
// the operation is FROZEN, with the decision persisted (reason_code + timestamp)
// for audit.
func (w *Worker) CheckFirstIrreversibleStepProduction(ctx context.Context, req GatewayAcceptRequest, rctx RM2AcceptContext, expected RM2FirstStepExpected) (*FirstStepDecision, error) {
	if rctx.OperationID == "" {
		return &FirstStepDecision{Allow: false, Reason: "§20.3-RM2: first-step recheck requires an operation_id (fail-closed)"}, nil
	}
	if w.acceptAuth == nil {
		return &FirstStepDecision{Allow: false, Reason: "§20.3-RM2: no accept authority bound — first-step recheck REFUSED (fail-closed)"}, nil
	}
	reader, ok := w.acceptAuth.(*sqlAcceptAuthorityReader)
	if !ok || reader.db == nil {
		return nil, fmt.Errorf("ota: first-step authority is not a DB-backed RM2 reader — cannot re-read the chain (fail-closed)")
	}
	// FRESH re-read of the permit-authority chain AND the full permit row. This is
	// the "don't reuse the old AuthorizationDecision / old permit" mandate: every
	// value is a SELECT from the authoritative tables NOW, never an accept-time
	// copy.
	rm2, err := reader.RecheckRM2Permit(ctx, req, rctx)
	if err != nil {
		return nil, fmt.Errorf("ota: RM2 first-step chain recheck failed (fail-closed): %w", err)
	}
	now := req.Now
	if now == 0 {
		now = uint64(time.Now().Unix())
	}
	// Fresh chain verdict (permit ACTIVE + supplier ACTIVE + target BOUND +
	// capability current + KERI checkpoint FINALIZED) — re-run, not reused.
	chainAllow, chainReason := erm2Decision(rm2)
	// Gate C freshness verdict (expiry + key_state_sequence + capability epoch +
	// binding versions unchanged).
	freshAllow, freshReason := eFirstStepDecision(rm2, expected, int64(now))

	allow := chainAllow && freshAllow
	reason := chainReason
	if !freshAllow {
		reason = reason + " | " + freshReason
	}
	dec := &FirstStepDecision{
		Allow: allow, Reason: reason,
		OperationID: rctx.OperationID, PermitID: rm2.PermitID,
		PermitStatus: rm2.PermitStatus,
		SlotWritten:  allow, // the inactive slot is written ONLY after Gate C ALLOWs
	}
	// Audit: persist the Gate C decision (reason_code + timestamp) so the denial
	// is rebuildable from the operation journal alone (§97 / §54 Gate C).
	if err := w.persistFirstStepDecision(ctx, req, dec); err != nil {
		return nil, fmt.Errorf("ota: persist first-step decision failed (fail-closed): %w", err)
	}
	return dec, nil
}

// persistFirstStepDecision writes the Gate C verdict into ota_install_tasks
// (up46) with phase FIRST_STEP_RECHECK, status READY on ALLOW / FROZEN on DENY,
// a bounded auditable reason_code, and precheck_result_json carrying allow +
// slot_written so an auditor can confirm a denial never wrote the slot. On DENY
// the operation is FROZEN (never EXECUTED/COMPLETED) — fail-closed, never a
// partial installation.
func (w *Worker) persistFirstStepDecision(ctx context.Context, req GatewayAcceptRequest, dec *FirstStepDecision) error {
	reader, ok := w.acceptAuth.(*sqlAcceptAuthorityReader)
	if !ok || reader.db == nil {
		return fmt.Errorf("ota: cannot persist first-step decision without a DB-backed authority (fail-closed)")
	}
	taskID := hexID("task", req.GrantID, req.ReleaseID)
	status := "READY"
	phase := "FIRST_STEP_RECHECK_ALLOW"
	reasonCode := "FIRST_STEP_OK"
	reason := dec.Reason
	if !dec.Allow {
		status = "FROZEN"
		phase = "FIRST_STEP_RECHECK_DENIED"
		reasonCode = "FIRST_STEP_DENIED"
		if len(reason) > 250 {
			reason = reason[:250]
		}
	}
	// reason_code is VARCHAR(128): a bounded auditable code; the full reason lives
	// in error_message (never a truncated full-length reason in the code column).
	if len(reasonCode) > 120 {
		reasonCode = reasonCode[:120]
	}
	_, err := reader.db.ExecContext(ctx, `
		INSERT INTO ota_install_tasks
			(task_id, campaign_id, release_id, vehicle_id, gateway_id,
			 current_version, target_version, phase, status, progress,
			 reason_code, error_message, precheck_status, precheck_result_json,
			 started_at, completed_at)
		VALUES (?, 'c-rm2-07f', ?, ?, ?, NULL, NULL, ?, ?, 0, ?, ?, 'FIRST_STEP_RECHECK', JSON_OBJECT('allow', ?, 'slot_written', ?, 'gate', '§20.3-RM2'), NOW(), NULL)
		ON DUPLICATE KEY UPDATE
			phase = VALUES(phase), status = VALUES(status),
			reason_code = VALUES(reason_code), error_message = VALUES(error_message),
			precheck_status = VALUES(precheck_status), precheck_result_json = VALUES(precheck_result_json)`,
		taskID, req.ReleaseID, req.VehicleID, req.GatewayID,
		phase, status, reasonCode, reason, dec.Allow, dec.Allow)
	if err != nil {
		return fmt.Errorf("ota: persist ota_install_tasks first-step decision: %w", err)
	}
	return nil
}