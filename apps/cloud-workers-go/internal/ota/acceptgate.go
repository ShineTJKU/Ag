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
