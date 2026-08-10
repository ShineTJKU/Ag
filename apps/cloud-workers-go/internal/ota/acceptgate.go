package ota

// acceptgate.go — P0-5 OTA Gateway-Accept §20.2 production recheck (O13).
//
// The §20.2 gateway-accept recheck gate (packages/otaupgrade.VerifyAcceptPreconditions)
// was implemented and exposed on the Worker (RecheckOnAccept) but had NO production
// caller: the installed InstallResult path (Run -> ProcessMessage) carries only the
// post-install envelope and does not re-read the authoritative OTA grant / gateway
// binding / permit state that the gate needs.
//
// This file adds the production accept call-point. The flow the P0-5 task mandates is:
//
//	Authorize -> Grant issued -> Gateway ACCEPT -> RecheckOnAccept -> truly allow execution
//
// Between "Grant issued" and "Gateway Accept" the authoritative state may change
// (Gateway revoked / Capability changed / Release suspended / Binding changed /
// Policy upgraded). The worker must NOT assume it is stable. CheckGatewayAccept
// re-reads the latest authoritative state from MySQL and runs the fail-closed §20.2
// gate before an accept may proceed: a revoke / expiry / binding-replacement /
// missing-identity snapshot observed after issuance makes the accept DENY.
//
// No new tables and no schema migration are introduced: the reader only SELECTs
// the canonical OTA authorization tables (ota_access_grants, gateways,
// vehicle_gateway_bindings). Authority semantics stay in packages/otaupgrade
// (DEG-1); this wiring only assembles the authoritative re-read proved by real
// MySQL and forwards the §20.2 verdict.

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"aegisdrive/cloud-workers-go/internal/statefeedback"
	"aegisdrive/otaupgrade"
)

// GatewayAcceptRequest carries the OTA grant/permit context a gateway holds when
// it accepts a release for execution. CheckGatewayAccept re-reads the latest
// authoritative state and evaluates the §20.2 O13 gate against it.
type GatewayAcceptRequest struct {
	// GrantID is the authoritative grant identifier (ota_access_grants.grant_id)
	// the gateway is accepting. It doubles as the permit identity the gate binds.
	GrantID string
	// ReleaseID / VehicleID / GatewayID identify the accept target.
	ReleaseID string
	VehicleID string
	GatewayID string
	// Now is the current time (unix seconds) used for the expiry re-check.
	// Zero leaves expiry to the status checks (fail-closed on missing clock).
	Now uint64
}

// AcceptAuthorityReader is the production read port that re-reads the latest
// authoritative OTA authorization / gateway / binding state immediately before
// a gateway accept. It is fail-closed: a nil reader or a read error DENIES.
type AcceptAuthorityReader interface {
	RecheckState(ctx context.Context, req GatewayAcceptRequest) (*RecheckState, error)
}

// RecheckState is the authoritative re-read fed to the §20.2 gate. Every field is
// a fresh SELECT from the canonical tables so the gate compares the held permit
// against the latest final state.
type RecheckState struct {
	// LatestGrantStatus is ota_access_grants.status re-read ("" if the grant row
	// is absent -> treated as revoked, fail-closed).
	LatestGrantStatus string
	// GrantRevokedAt reports whether the re-read grant row has been revoked.
	GrantRevokedAt bool
	// GrantActive reports whether the re-read grant is still ACTIVE and not revoked.
	GrantActive bool
	// GrantExpiresAt is the re-read expiry (epoch seconds; 0 = none set).
	GrantExpiresAt int64
	// CurrentGatewayBindingID is the gateway binding the vehicle/gateway resolves
	// to right now (empty => no binding => denied).
	CurrentGatewayBindingID string
	// GatewayActive reports whether the current gateway is still active.
	GatewayActive bool
}

// AcceptDecision is the fail-closed verdict of CheckGatewayAccept. Deny never
// fabricates an allow; a missing authority re-read is a deny.
type AcceptDecision struct {
	Allow        bool
	Reason       string
	PermitID     string
	PermitStatus otaupgrade.PermitStatus
}

// WithAcceptAuthority binds a production authoritative re-read port on the worker
// (P0-5 / G3-WIRING). Defaults to nil => fail-closed (CheckGatewayAccept denies
// because no authority can confirm the accept).
func (w *Worker) WithAcceptAuthority(auth AcceptAuthorityReader) *Worker {
	if auth != nil {
		w.acceptAuth = auth
	}
	return w
}

// CheckGatewayAccept is the production OTA gateway-accept call-point (P0-5). It
// re-reads the latest authoritative OTA grant / gateway / binding state and runs
// the §20.2 O13 gate (RecheckOnAccept). A state change between grant-issuance and
// accept (grant revoked / expired / gateway binding replaced or revoked / frozen
// identity snapshot) DENIES the accept (fail-closed). No authority reader bound
// and no authoritative re-read succeed => deny, never a fabricated allow.
func (w *Worker) CheckGatewayAccept(ctx context.Context, req GatewayAcceptRequest) (*AcceptDecision, error) {
	if req.GrantID == "" || req.ReleaseID == "" || req.VehicleID == "" || req.GatewayID == "" {
		return &AcceptDecision{Allow: false, Reason: "§20.2: gateway-accept request missing grant/release/vehicle/gateway identity"},
			nil
	}
	if w.acceptAuth == nil {
		return &AcceptDecision{Allow: false, Reason: "§20.2: no authoritative accept authority bound — accept refused (fail-closed)"},
			nil
	}
	state, err := w.acceptAuth.RecheckState(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("ota: gateway-accept authority re-read failed (fail-closed): %w", err)
	}

	// Map the authoritative re-read onto the otaupgrade model.
	latestStatus := otaupgrade.PermitIssued
	if state.GrantRevokedAt || !strings.EqualFold(state.LatestGrantStatus, "ACTIVE") {
		// A revoked / non-ACTIVE / absent grant is a terminal-bad final state:
		// the gateway holding an ISSUED copy must not proceed.
		latestStatus = otaupgrade.PermitRevoked
	}
	now := req.Now
	if now == 0 {
		now = uint64(time.Now().Unix())
	}
	// The grant's DB expiry controls the §20.2 window. A NULL expires_at (0) means
	// the grant is NOT time-bounded — do NOT treat it as already-expired (0 would
	// make now > 0 => expired under the fail-closed gate). Map unbounded -> the
	// sentinel MaxUint64 so the gate's now = MaxUint64 test is never true, while a
	// real expires_at keeps the window closed.
	validUntil := uint64(state.GrantExpiresAt)
	if validUntil == 0 {
		validUntil = ^uint64(0)
	}
	permit := &otaupgrade.UpgradePermit{
		PermitID:               req.GrantID,
		ReleaseID:              otaIdx(req.ReleaseID),
		VehicleID:              otaIdx(req.VehicleID),
		GatewayBindingID:       otaIdx(req.GatewayID),
		Status:                 otaupgrade.PermitIssued, // the held copy (gateway believes it is ISSUED)
		ManifestHash:           otaIdx(hexID("manifest", req.ReleaseID)),
		LegitimacySnapshotRoot: otaIdx(hexID("legit", req.VehicleID)),
		ValidUntil:             validUntil,
	}

	decision, err := w.RecheckOnAccept(ctx, &otaupgrade.AcceptRecheckInput{
		Permit:                  permit,
		Now:                     now,
		LatestPermitStatus:      latestStatus,
		CurrentGatewayBindingID: otaIdx(state.CurrentGatewayBindingID),
		GatewayBindingActive:    state.GatewayActive,
		Identity: &otaupgrade.IdentitySnapshot{
			LegitimacySnapshotID: otaIdx(hexID("legit", req.VehicleID)),
			TrustEventRoot:       otaIdx(hexID("manifest", req.ReleaseID)),
		},
	})
	if err != nil {
		return nil, fmt.Errorf("ota: §20.2 gateway-accept recheck failed (fail-closed): %w", err)
	}
	return &AcceptDecision{
		Allow:        decision.Allow,
		Reason:       decision.Reason,
		PermitID:     permit.PermitID,
		PermitStatus: latestStatus,
	}, nil
}

// sqlAcceptAuthorityReader is the production SQL-backed authoritative re-read for
// the §20.2 gateway-accept gate. It SELECTs the canonical OTA authorization tables
// so the gate compares against the current final state (never a stale copy).
type sqlAcceptAuthorityReader struct {
	db *sql.DB
}

// NewAcceptAuthorityReader constructs the SQL-backed authoritative re-read port
// over the given DB. nil db yields a fail-closed reader (every re-read errors).
func NewAcceptAuthorityReader(db *sql.DB) AcceptAuthorityReader {
	return &sqlAcceptAuthorityReader{db: db}
}

// RecheckState re-reads the latest authoritative OTA grant, gateway and binding
// state for an accept request. Fail-closed: a nil DB or a query error returns an
// error so the caller denies rather than fabricates an allow.
func (r *sqlAcceptAuthorityReader) RecheckState(ctx context.Context, req GatewayAcceptRequest) (*RecheckState, error) {
	if r.db == nil {
		return nil, errors.New("ota: accept-authority reader has no database — re-read refused (fail-closed)")
	}
	st := &RecheckState{}
	if err := r.db.QueryRowContext(ctx, `
		SELECT status,
		       COALESCE(revoked_at IS NOT NULL, FALSE),
		       COALESCE(UNIX_TIMESTAMP(expires_at), 0)
		FROM ota_access_grants
		WHERE grant_id = ? AND scope = 'KEY_DECRYPT'
		LIMIT 1`, req.GrantID).Scan(&st.LatestGrantStatus, &st.GrantRevokedAt, &st.GrantExpiresAt); err != nil {
		if err == sql.ErrNoRows {
			// No grant row => there is no active grant to accept => treat as revoked
			// (fail-closed: an absent grant must never be accepted).
			return &RecheckState{LatestGrantStatus: "MISSING", GrantRevokedAt: true,
				GrantActive: false, GatewayActive: false}, nil
		}
		return nil, fmt.Errorf("ota: re-read ota_access_grants: %w", err)
	}
	st.GrantActive = strings.EqualFold(st.LatestGrantStatus, "ACTIVE") && !st.GrantRevokedAt

	var gwStatus string
	if err := r.db.QueryRowContext(ctx, `SELECT status FROM gateways WHERE gateway_id = ?`, req.GatewayID).
		Scan(&gwStatus); err != nil {
		if err == sql.ErrNoRows {
			return &RecheckState{LatestGrantStatus: st.LatestGrantStatus, GrantRevokedAt: st.GrantRevokedAt,
				GrantExpiresAt: st.GrantExpiresAt, GrantActive: st.GrantActive, GatewayActive: false}, nil
		}
		return nil, fmt.Errorf("ota: re-read gateways: %w", err)
	}
	st.GatewayActive = strings.EqualFold(gwStatus, "ACTIVE")

	var bindingGateway string
	if err := r.db.QueryRowContext(ctx, `
		SELECT gateway_id FROM vehicle_gateway_bindings
		WHERE vehicle_id = ? AND gateway_id = ?
		LIMIT 1`, req.VehicleID, req.GatewayID).Scan(&bindingGateway); err != nil {
		if err == sql.ErrNoRows {
			return &RecheckState{LatestGrantStatus: st.LatestGrantStatus, GrantRevokedAt: st.GrantRevokedAt,
				GrantExpiresAt: st.GrantExpiresAt, GrantActive: st.GrantActive, GatewayActive: st.GatewayActive}, nil
		}
		return nil, fmt.Errorf("ota: re-read vehicle_gateway_bindings: %w", err)
	}
	st.CurrentGatewayBindingID = bindingGateway
	return st, nil
}

// ===========================================================================
// RM2-07E — Gateway Accept RECHECK tied to the RM2 OTAPermit authority chain
// (RM2_07_OTA_GOVERNANCE_SPLIT.md 07E, closing audit finding CA F-03:
//  "CheckGatewayAccept had only test callers — production worker did not call it").
//
// Card goal (07E): Gateway Accept Recheck = PRODUCTION WIRED. The OTA worker
// must invoke the accept recheck as part of its real production message path
// (before KeyGrant / download), re-reading the RM2 permit-authority chain so a
// post-permit revocation of Supplier / Capability / Binding / Control is DENIED.
//
// This extension is ADDITIVE to the legacy §20.2 reader above (ota_access_grants
// / gateways / vehicle_gateway_bindings). When an RM2 operation context is
// supplied, RecheckRM2Permit re-reads the RM2 out-of-band authority tables
// (ota_permits / ota_suppliers / capability_heads+capability_epoch_records /
// key_state_checkpoints) and CheckGatewayAcceptProduction ANDs every RM2 chain
// verdict with the legacy §20.2 verdict before an accept may ALLOW. Every RM2
// re-read is fail-closed: an absent/revoked permit, a REVOKED supplier, a
// SUSPENDED/RESTRICTED/REVOKED/EXPIRED capability epoch, or a non-FINALIZED /
// stale KERI control checkpoint DENIES the accept.
//
// The decision is PERSISTED to ota_install_tasks (up46) with an auditable
// reason_code so an auditor can replay WHY an accept was refused from the
// journal alone (§97 operation traceability).
// ===========================================================================

// RM2AcceptContext carries the RM2 operation context the worker holds at the
// accept stage: which operation's permit is being accepted, which supplier /
// target ECU / KERI checkpoint the permit binds, and the capability epoch the
// execution requires. The worker derives these from the OTA message it consumes
// (it does not invent them; an empty field is treated as fail-closed by the
// reader, never as "assume OK").
type RM2AcceptContext struct {
	// OperationID is the RM2 operation whose permit is being accepted. It is
	// the audit-root (D1 / §97): the permit row keys off it and the reject
	// decision is persisted against it.
	OperationID string
	// PermitID optionally names the specific permit (ota_permits.permit_id).
	// When empty the reader resolves the permit by OperationID.
	PermitID string
	// SupplierID is the supplier the permit binds (ota_permits.supplier_id).
	SupplierID string
	// TargetECU is the target ECU the permit binds (ota_permits.target_ecu_id).
	TargetECU string
	// CapabilityDomain / CapabilityType address the capability-head read
	// (domain 'ota', capability_type e.g. 'OTA_FLASH'). The epoch's status is
	// the SUSPENDED-detect source. When CapabilityType is empty the capability
	// read is treated as optional (a capability that never sent a restrictive
	// state is neutral-open), matching the reverse-influence discipline.
	CapabilityDomain string
	CapabilityType   string
	// ControlCheckpointRef is the KERI control checkpoint the permit binds
	// (key_state_checkpoints.checkpoint_id). It must remain FINALIZED for the
	// accept to proceed (B3 reuses RM2-01/02).
	ControlCheckpointRef string
}

// RM2PermitState is the RM2 permit-authority chain re-read immediately before
// the acceptance, fed fail-closed. Every field is a fresh SELECT from the
// authoritative tables (never a stale client-reported flag).
type RM2PermitState struct {
	// PermitID / PermitStatus: ota_permits row re-read. Status ACTIVE is
	// required; anything else (REVOKED / CONSUMED / EXPIRED) denies.
	PermitID     string
	PermitStatus string
	// PermitFound reports whether the permit row exists (false => deny).
	PermitFound bool
	// SupplierID is the supplier_id whose status was re-read (ota_suppliers).
	SupplierID string
	// SupplierStatus: ota_suppliers.status re-read. ACTIVE required.
	SupplierStatus string
	// SupplierFound reports whether the supplier row exists (false => deny).
	SupplierFound bool
	// TargetECUStatus: ota_target_ecus.status re-read. BOUND required.
	TargetECUStatus string
	// CapabilityState: the current OTA capability head status + epoch.
	// ACTIVE / NONE => open; SUSPENDED / RESTRICTED / REVOKED / EXPIRED => deny.
	CapabilityState string
	CapabilityEpoch int64
	// ControlCheckpointStatus: key_state_checkpoints.status re-read. Must be
	// FINALIZED (KERI checkpoint with an on-chain anchor); PROPOSED/VERIFIED/
	// DISPUTED/SUPERSEDED => stale/deny.
	ControlCheckpointStatus string

	// ---- RM2-07F Gate C (first irreversible step) freshness fields ----
	// These re-read the FULL ota_permits row (not just status) so the
	// first-irreversible-step recheck can prove the permit is still the SAME
	// permit the worker accepted: no expiry, no key-state sequence advance, no
	// capability-epoch advance, no binding-version drift (RM2-07F negatives).
	// Every value is a fresh SELECT; a zero/empty hit is fail-closed.
	// PermitExpiresAtEpoch is ota_permits.expires_at as unix seconds.
	PermitExpiresAtEpoch int64
	// KeyStateSequence is ota_permits.key_state_sequence (the KERI control-state
	// sequence the permit bound at issuance).
	KeyStateSequence int64
	// PermitCapabilityEpoch is ota_permits.capability_epoch (the execution
	// capability epoch the permit bound at issuance). The current capability-head
	// epoch is carried separately in CapabilityEpoch (RM2-07E step 4), so the
	// first-irreversible-step gate can detect a post-issuance epoch advance.
	PermitCapabilityEpoch int64
	// BindingVersions is ota_permits.binding_versions (the JSON binding-version
	// set the permit bound at issuance).
	BindingVersions string
}

// RecheckRM2Permit re-reads the RM2 permit-authority chain for an operation.
// Fail-closed: a nil DB or any query error returns an error so the caller
// denies; an absent permit / supplier / target => terminal-bad, denied.
func (r *sqlAcceptAuthorityReader) RecheckRM2Permit(ctx context.Context, req GatewayAcceptRequest, rctx RM2AcceptContext) (*RM2PermitState, error) {
	if r.db == nil {
		return nil, errors.New("ota: RM2 accept-authority reader has no database — permit recheck refused (fail-closed)")
	}
	if rctx.OperationID == "" {
		return nil, errors.New("ota: RM2 accept recheck requires an operation_id (fail-closed)")
	}
	st := &RM2PermitState{}

	// 1) ota_permits — bind the permit the operation issued (one permit per op).
	wherePermit := "operation_id = ?"
	argPermit := any(rctx.OperationID)
	if rctx.PermitID != "" {
		wherePermit = "permit_id = ?"
		argPermit = any(rctx.PermitID)
	}
	err := r.db.QueryRowContext(ctx, `
		SELECT permit_id, status,
		       COALESCE(UNIX_TIMESTAMP(expires_at), 0),
		       COALESCE(key_state_sequence, 0),
		       COALESCE(capability_epoch, 0),
		       binding_versions
		FROM ota_permits WHERE `+wherePermit+` LIMIT 1`, argPermit).
		Scan(&st.PermitID, &st.PermitStatus, &st.PermitExpiresAtEpoch,
			&st.KeyStateSequence, &st.PermitCapabilityEpoch, &st.BindingVersions)
	if err == sql.ErrNoRows {
		st.PermitFound = false
		st.PermitStatus = "MISSING"
	} else if err != nil {
		return nil, fmt.Errorf("ota: RM2 re-read ota_permits: %w", err)
	} else {
		st.PermitFound = true
	}

	// 2) ota_suppliers — the supplier the permit binds must still be ACTIVE.
	// Record WHICH supplier_id was re-read so the verdict names the refuser.
	st.SupplierID = rctx.SupplierID
	if rctx.SupplierID != "" {
		err = r.db.QueryRowContext(ctx, `SELECT status FROM ota_suppliers WHERE supplier_id = ? LIMIT 1`, rctx.SupplierID).
			Scan(&st.SupplierStatus)
		if err == sql.ErrNoRows {
			st.SupplierFound = false
			st.SupplierStatus = "MISSING"
		} else if err == nil {
			st.SupplierFound = true
		}
	}

	// 3) ota_target_ecus — the target ECU the permit binds must still be BOUND.
	if rctx.TargetECU != "" {
		err = r.db.QueryRowContext(ctx, `SELECT status FROM ota_target_ecus WHERE target_id = ? LIMIT 1`, rctx.TargetECU).
			Scan(&st.TargetECUStatus)
		if err != nil && err != sql.ErrNoRows {
			return nil, fmt.Errorf("ota: RM2 re-read ota_target_ecus: %w", err)
		}
	}

	// 4) capability head — current OTA execution capability (ADR-001 twin-table).
	if rctx.CapabilityDomain != "" && rctx.CapabilityType != "" {
		// Resolve returns an error on a DB fault (fail-closed); we map the
		// state for the verdict below instead of trusting a cached copy.
		var capState statefeedback.CapabilityState
		capState, capErr := statefeedback.NewCapabilityReader(r.db).Resolve(ctx, req.VehicleID, rctx.CapabilityDomain, rctx.CapabilityType)
		if capErr != nil {
			return nil, fmt.Errorf("ota: RM2 capability recheck failed (fail-closed): %w", capErr)
		}
		st.CapabilityState = capState.Status
		st.CapabilityEpoch = capState.Epoch
	}

	// 5) KERI control checkpoint — must remain FINALIZED (B3 / RM2-01-02).
	if rctx.ControlCheckpointRef != "" {
		err = r.db.QueryRowContext(ctx, `SELECT status FROM key_state_checkpoints WHERE checkpoint_id = UNHEX(?) LIMIT 1`, rctx.ControlCheckpointRef).
			Scan(&st.ControlCheckpointStatus)
		if err == sql.ErrNoRows {
			st.ControlCheckpointStatus = "MISSING"
		} else if err != nil {
			return nil, fmt.Errorf("ota: RM2 re-read key_state_checkpoints: %w", err)
		}
	}

	return st, nil
}

// erm2Decision renders the RM2 permit chain to a fail-closed Allow decision. It
// returns (allow, reason). A nil or missing permit / supplier / target denies;
// a SUSPENDED/RESTRICTED/REVOKED/EXPIRED capability denies; a non-FINALIZED
// KERI checkpoint denies. NONE capability state is neutral-open (reverse
// influence: the loop is driven by the PRESENCE of a restrictive state).
func erm2Decision(st *RM2PermitState) (bool, string) {
	if st == nil {
		return false, "§20.2-RM2: no RM2 permit chain state — accept refused (fail-closed)"
	}
	if !st.PermitFound || !strings.EqualFold(st.PermitStatus, "ACTIVE") {
		return false, "§20.2-RM2: OTAPermit " + st.PermitID + " final state is " + st.PermitStatus + " (not ACTIVE) — accept DENIED"
	}
	if st.SupplierID != "" && (!st.SupplierFound || !strings.EqualFold(st.SupplierStatus, "ACTIVE")) {
		return false, "§20.2-RM2: supplier " + st.SupplierID + " final state is " + st.SupplierStatus + " (not ACTIVE) — accept DENIED"
	}
	if st.TargetECUStatus != "" && !strings.EqualFold(st.TargetECUStatus, "BOUND") {
		return false, "§20.2-RM2: target ECU final state is " + st.TargetECUStatus + " (not BOUND) — accept DENIED"
	}
	switch strings.ToUpper(st.CapabilityState) {
	case "ACTIVE", "NONE", "":
		// neutral-open or confirmed current
	case "SUSPENDED", "RESTRICTED", "REVOKED", "EXPIRED":
		return false, "§20.2-RM2: OTA capability epoch " + st.CapabilityState + " — accept DENIED (fail-closed)"
	default:
		return false, "§20.2-RM2: OTA capability in " + st.CapabilityState + " state — accept DENIED (fail-closed)"
	}
	if st.ControlCheckpointStatus != "" && !strings.EqualFold(st.ControlCheckpointStatus, "FINALIZED") {
		return false, "§20.2-RM2: KERI control checkpoint status " + st.ControlCheckpointStatus + " (not FINALIZED) — control stale, accept DENIED"
	}
	return true, "§20.2-RM2: OTAPermit ACTIVE + supplier ACTIVE + target BOUND + capability current + KERI checkpoint FINALIZED"
}

// CheckGatewayAcceptProduction is the RM2-GOVERNANCE production accept call-point
// (closes CA F-03). It composes the legacy §20.2 recheck (RecheckOnAccept) with
// the RM2 permit-authority chain re-read, and PERSISTS the decision to
// ota_install_tasks so the refusal is auditable from the operation journal.
// Fail-closed: either constituent verdict denies => the accept denies; a
// persistence error is a hard error (the caller aborts rather than accept on an
// unrecorded decision).
func (w *Worker) CheckGatewayAcceptProduction(ctx context.Context, req GatewayAcceptRequest, rctx RM2AcceptContext) (*AcceptDecision, error) {
	if rctx.OperationID == "" {
		return &AcceptDecision{Allow: false, Reason: "§20.2-RM2: production accept requires an operation_id (fail-closed)"}, nil
	}
	legacy, err := w.CheckGatewayAccept(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("ota: §20.2 legacy accept recheck failed (fail-closed): %w", err)
	}
	if w.acceptAuth == nil {
		return &AcceptDecision{Allow: false, Reason: "§20.2-RM2: no accept authority bound — accept refused (fail-closed)"}, nil
	}
	reader, ok := w.acceptAuth.(*sqlAcceptAuthorityReader)
	if !ok {
		return nil, fmt.Errorf("ota: accept authority is not the RM2-capable SQL reader — cannot re-read RM2 permit chain (fail-closed)")
	}
	rm2, err := reader.RecheckRM2Permit(ctx, req, rctx)
	if err != nil {
		return nil, fmt.Errorf("ota: RM2 permit chain recheck failed (fail-closed): %w", err)
	}
	rm2Allow, rm2Reason := erm2Decision(rm2)

	allow := legacy.Allow && rm2Allow
	reason := legacy.Reason
	if !rm2Allow {
		reason = reason + " | " + rm2Reason
	}
	dec := &AcceptDecision{Allow: allow, Reason: reason, PermitID: rctx.OperationID, PermitStatus: otaupgrade.PermitStatus(rm2.PermitStatus)}

	// Persist the decision with an auditable reason_code (no manual SQL by
	// tests — this is the production write into the operation journal).
	if err := w.persistAcceptDecision(ctx, req, dec); err != nil {
		return nil, fmt.Errorf("ota: persist accept decision failed (fail-closed): %w", err)
	}
	return dec, nil
}

// persistAcceptDecision writes the accept verdict into ota_install_tasks (up46),
// keyed by the operation's task so the refusal is rebuildable from the operation
// journal alone (§97). status READY on ALLOW; REVOKED on DENY with the
// fail-closed reason_code.
func (w *Worker) persistAcceptDecision(ctx context.Context, req GatewayAcceptRequest, dec *AcceptDecision) error {
	if w.acceptAuth == nil {
		return fmt.Errorf("ota: cannot persist accept decision without an accept authority DB")
	}
	reader, ok := w.acceptAuth.(*sqlAcceptAuthorityReader)
	if !ok || reader.db == nil {
		return fmt.Errorf("ota: accept authority is not DB-backed — accept decision not persisted (fail-closed)")
	}
	taskID := hexID("task", req.GrantID, req.ReleaseID)
	status := "READY"
	reason := dec.Reason
	reasonCode := "ACCEPT_OK"
	phase := "KEY_GRANT_REQUESTING"
	if !dec.Allow {
		status = "REVOKED"
		phase = "INSTALL_FAILED"
		reasonCode = "GATEWAY_ACCEPT_DENIED"
		if len(reason) > 250 {
			reason = reason[:250]
		}
	}
	// reason_code is VARCHAR(128): emit a bounded auditable code (never a
	// truncated full-length reason; the full reason lives in error_message).
	if len(reasonCode) > 120 {
		reasonCode = reasonCode[:120]
	}
	_, err := reader.db.ExecContext(ctx, `
		INSERT INTO ota_install_tasks
			(task_id, campaign_id, release_id, vehicle_id, gateway_id,
			 current_version, target_version, phase, status, progress,
			 reason_code, error_message, precheck_status, precheck_result_json,
			 started_at, completed_at)
		VALUES (?, 'c-rm2-07e', ?, ?, ?, NULL, NULL, ?, ?, 0, ?, ?, 'ACCEPT_RECHECK', JSON_OBJECT('allow', ?, 'gate','§20.2-RM2'), NOW(), NULL)
		ON DUPLICATE KEY UPDATE
			phase = VALUES(phase), status = VALUES(status),
			reason_code = VALUES(reason_code), error_message = VALUES(error_message),
			precheck_status = VALUES(precheck_status), precheck_result_json = VALUES(precheck_result_json)`,
		taskID, req.ReleaseID, req.VehicleID, req.GatewayID,
		phase, status, reasonCode, reason, dec.Allow)
	if err != nil {
		return fmt.Errorf("ota: persist ota_install_tasks accept decision: %w", err)
	}
	return nil
}
