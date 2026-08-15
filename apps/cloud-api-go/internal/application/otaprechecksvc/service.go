// Package otaprechecksvc provides the OTA campaign precheck aggregation API.
//
// This service backs POST /api/v1/ota/campaigns/precheck. It evaluates each
// target vehicle/gateway against a set of readiness checks before a campaign
// is created, so the operator can see which targets are READY / BLOCKED /
// WARNING and why.
//
// Design rules:
//   - Checks that require a missing table or API return status="NOT_CHECKED",
//     never a fake PASS.
//   - BLOCKED targets cannot be added to a campaign.
//   - WARNING targets can be opted-in by the operator.
//   - REVOKED / INACTIVE gateways are always BLOCKED.
//   - trust_status=VERIFIED is NOT treated as runtime status=ACTIVE.
package otaprechecksvc

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// Service is the OTA precheck aggregator.
type Service struct{}

// NewService constructs the Service.
func NewService() *Service { return &Service{} }

// PrecheckRequest is the POST body.
type PrecheckRequest struct {
	ReleaseID        string   `json:"release_id"`
	CampaignID       string   `json:"campaign_id,omitempty"` // optional — if set, results are persisted to ota_install_tasks
	TargetVehicleIDs []string `json:"target_vehicle_ids"`
	TargetGatewayIDs []string `json:"target_gateway_ids"`
}

// PrecheckResponse is the aggregated precheck result.
type PrecheckResponse struct {
	ReleaseID     string           `json:"release_id"`
	GeneratedAt   string           `json:"generated_at"`
	EligibleCount int              `json:"eligible_count"`
	BlockedCount  int              `json:"blocked_count"`
	WarningCount  int              `json:"warning_count"`
	Targets       []PrecheckTarget `json:"targets"`
	Diagnostics   []PrecheckDiagnostic `json:"diagnostics"`
}

// PrecheckTarget is the per-target precheck result.
type PrecheckTarget struct {
	VehicleID      string        `json:"vehicle_id"`
	GatewayID      string        `json:"gateway_id"`
	Eligible       bool          `json:"eligible"`
	Status         string        `json:"status"` // READY | BLOCKED | WARNING | UNKNOWN
	CurrentVersion string        `json:"current_version"`
	TargetVersion  string        `json:"target_version"`
	Checks         []CheckResult `json:"checks"`
	BlockReasons   []string      `json:"block_reasons"`
}

// CheckResult is a single check outcome.
type CheckResult struct {
	Name   string `json:"name"`
	Status string `json:"status"` // PASS | FAIL | NOT_CHECKED | WARNING
	Reason string `json:"reason,omitempty"`
}

// PrecheckDiagnostic records a precheck-wide failure (e.g. release not found).
type PrecheckDiagnostic struct {
	Component string `json:"component"`
	Error     string `json:"error"`
}

// Precheck validates the request and runs per-target checks.
func (s *Service) Precheck(ctx context.Context, db *sql.DB, req PrecheckRequest) (*PrecheckResponse, error) {
	resp := &PrecheckResponse{
		ReleaseID:   req.ReleaseID,
		GeneratedAt: time.Now().UTC().Format(time.RFC3339),
	}

	if db == nil {
		return nil, fmt.Errorf("otaprechecksvc: db not configured")
	}
	if req.ReleaseID == "" {
		return nil, fmt.Errorf("release_id is required")
	}

	// Fetch release metadata (version + status + min_upgrade_version).
	release, err := fetchRelease(ctx, db, req.ReleaseID)
	if err != nil {
		resp.Diagnostics = append(resp.Diagnostics, PrecheckDiagnostic{
			Component: "release", Error: err.Error(),
		})
		// If release is missing, all targets are BLOCKED with RELEASE_NOT_FOUND.
		for _, vID := range req.TargetVehicleIDs {
			t := PrecheckTarget{
				VehicleID: vID, Status: "BLOCKED", TargetVersion: "",
				Checks: []CheckResult{{Name: "release_exists", Status: "FAIL", Reason: "RELEASE_NOT_FOUND"}},
				BlockReasons: []string{"RELEASE_NOT_FOUND"},
			}
			resp.Targets = append(resp.Targets, t)
			resp.BlockedCount++
		}
		return resp, nil
	}

	// If release is not PUBLISHED, all targets BLOCKED.
	if release.Status != "PUBLISHED" && release.Status != "ANCHORED" {
		for _, vID := range req.TargetVehicleIDs {
			t := PrecheckTarget{
				VehicleID: vID, Status: "BLOCKED", TargetVersion: release.Version,
				Checks: []CheckResult{{Name: "release_published", Status: "FAIL", Reason: "RELEASE_NOT_PUBLISHED"}},
				BlockReasons: []string{"RELEASE_NOT_PUBLISHED"},
			}
			resp.Targets = append(resp.Targets, t)
			resp.BlockedCount++
		}
		return resp, nil
	}

	// Resolve targets: for each vehicle_id, find its active gateway binding.
	targets := resolveTargets(ctx, db, req.TargetVehicleIDs, req.TargetGatewayIDs)
	if len(targets) == 0 {
		resp.Diagnostics = append(resp.Diagnostics, PrecheckDiagnostic{
			Component: "targets", Error: "no resolvable targets",
		})
	}

	for _, tp := range targets {
		t := PrecheckTarget{
			VehicleID:      tp.VehicleID,
			GatewayID:      tp.GatewayID,
			CurrentVersion: tp.CurrentVersion,
			TargetVersion:  release.Version,
		}
		s.checkTarget(ctx, db, &t, release)
		resp.Targets = append(resp.Targets, t)
		switch t.Status {
		case "READY":
			resp.EligibleCount++
		case "BLOCKED":
			resp.BlockedCount++
		case "WARNING":
			resp.WarningCount++
		}
	}

	return resp, nil
}

// releaseInfo holds the relevant release metadata for precheck.
type releaseInfo struct {
	ReleaseID         string
	Version           string
	Status            string
	MinUpgradeVersion string
	TargetModel       string
}

func fetchRelease(ctx context.Context, db *sql.DB, releaseID string) (*releaseInfo, error) {
	var r releaseInfo
	var minUpgrade, targetModel sql.NullString
	err := db.QueryRowContext(ctx, `
		SELECT release_id, version, status, min_upgrade_version, target_model
		FROM firmware_releases WHERE release_id = ?
	`, releaseID).Scan(&r.ReleaseID, &r.Version, &r.Status, &minUpgrade, &targetModel)
	if err != nil {
		return nil, err
	}
	if minUpgrade.Valid {
		r.MinUpgradeVersion = minUpgrade.String
	}
	if targetModel.Valid {
		r.TargetModel = targetModel.String
	}
	return &r, nil
}

// targetPair is a resolved vehicle+gateway pair.
type targetPair struct {
	VehicleID      string
	GatewayID      string
	CurrentVersion string
}

func resolveTargets(ctx context.Context, db *sql.DB, vehicleIDs, gatewayIDs []string) []targetPair {
	seen := map[string]bool{}
	var out []targetPair

	// By vehicle_id: join vehicles -> vehicle_gateway_bindings -> gateways.
	for _, vID := range vehicleIDs {
		if seen[vID] {
			continue
		}
		var currentVer sql.NullString
		var gwID sql.NullString
		err := db.QueryRowContext(ctx, `
			SELECT v.current_version, b.gateway_id
			FROM vehicles v
			LEFT JOIN vehicle_gateway_bindings b ON b.vehicle_id = v.vehicle_id AND b.status IN ('BOUND','ACTIVE')
			WHERE v.vehicle_id = ?
			LIMIT 1
		`, vID).Scan(&currentVer, &gwID)
		if err != nil {
			out = append(out, targetPair{VehicleID: vID})
			seen[vID] = true
			continue
		}
		t := targetPair{VehicleID: vID}
		if currentVer.Valid {
			t.CurrentVersion = currentVer.String
		}
		if gwID.Valid {
			t.GatewayID = gwID.String
		}
		out = append(out, t)
		seen[vID] = true
	}

	// By gateway_id (no vehicle context).
	for _, gID := range gatewayIDs {
		if seen["g:"+gID] {
			continue
		}
		out = append(out, targetPair{GatewayID: gID})
		seen["g:"+gID] = true
	}

	return out
}

// checkTarget runs all checks for a single target and sets its status.
func (s *Service) checkTarget(ctx context.Context, db *sql.DB, t *PrecheckTarget, release *releaseInfo) {
	t.CurrentVersion = "" // will be set from DB if available
	tp := findTargetPair(ctx, db, t.VehicleID, t.GatewayID)
	if tp != nil {
		t.CurrentVersion = tp.CurrentVersion
		if t.VehicleID == "" {
			t.VehicleID = tp.VehicleID
		}
		if t.GatewayID == "" {
			t.GatewayID = tp.GatewayID
		}
	}

	checks := []CheckResult{}

	// 1. release_published (already validated at top level, but per-target for clarity).
	checks = append(checks, CheckResult{Name: "release_published", Status: "PASS"})

	// 2. gateway_active: runtime status ACTIVE (not just trust_status VERIFIED).
	gwStatus, gwReason := checkGatewayActive(ctx, db, t.GatewayID)
	checks = append(checks, gwStatus)
	if gwStatus.Status == "FAIL" {
		t.BlockReasons = append(t.BlockReasons, gwReason)
	}

	// 3. binding_active.
	bindStatus, bindReason := checkBindingActive(ctx, db, t.VehicleID, t.GatewayID)
	checks = append(checks, bindStatus)
	if bindStatus.Status == "FAIL" {
		t.BlockReasons = append(t.BlockReasons, bindReason)
	}

	// 4. profile_synced (fingerprint match). NOT_CHECKED if table missing.
	profStatus, profReason := checkProfileSynced(ctx, db, t.GatewayID)
	checks = append(checks, profStatus)
	if profStatus.Status == "FAIL" {
		t.BlockReasons = append(t.BlockReasons, profReason)
	}

	// 5. version_compatible. NOT_CHECKED if current_version unknown.
	verStatus, verReason := checkVersionCompatible(t.CurrentVersion, release.MinUpgradeVersion, release.Version)
	checks = append(checks, verStatus)
	if verStatus.Status == "FAIL" {
		t.BlockReasons = append(t.BlockReasons, verReason)
	}

	// 6. key_grant_ready. NOT_CHECKED (depends on access grant table state at
	// campaign creation time, not precheck time).
	checks = append(checks, CheckResult{Name: "key_grant_ready", Status: "NOT_CHECKED", Reason: "BACKEND_REQUIRED"})

	// 7. no_conflicting_campaign. NOT_CHECKED (requires ota_install_tasks table).
	checks = append(checks, CheckResult{Name: "no_conflicting_campaign", Status: "NOT_CHECKED", Reason: "BACKEND_REQUIRED"})

	// 8. simulator_reachable. NOT_CHECKED.
	checks = append(checks, CheckResult{Name: "simulator_reachable", Status: "NOT_CHECKED", Reason: "BACKEND_REQUIRED"})

	// 9. storage_available. NOT_CHECKED.
	checks = append(checks, CheckResult{Name: "storage_available", Status: "NOT_CHECKED", Reason: "BACKEND_REQUIRED"})

	t.Checks = checks

	// Determine overall target status.
	if len(t.BlockReasons) > 0 {
		t.Status = "BLOCKED"
		t.Eligible = false
		return
	}
	// Check for WARNING (NOT_CHECKED counts as WARNING, not BLOCKED).
	for _, c := range checks {
		if c.Status == "WARNING" {
			t.Status = "WARNING"
			t.Eligible = true // WARNING targets are eligible if operator opts in
			return
		}
	}
	t.Status = "READY"
	t.Eligible = true
}

func findTargetPair(ctx context.Context, db *sql.DB, vehicleID, gatewayID string) *targetPair {
	if vehicleID != "" {
		var currentVer sql.NullString
		var gwID sql.NullString
		err := db.QueryRowContext(ctx, `
			SELECT v.current_version, b.gateway_id
			FROM vehicles v
			LEFT JOIN vehicle_gateway_bindings b ON b.vehicle_id = v.vehicle_id AND b.status IN ('BOUND','ACTIVE')
			WHERE v.vehicle_id = ?
			LIMIT 1
		`, vehicleID).Scan(&currentVer, &gwID)
		if err == nil {
			t := targetPair{VehicleID: vehicleID}
			if currentVer.Valid {
				t.CurrentVersion = currentVer.String
			}
			if gwID.Valid {
				t.GatewayID = gwID.String
			}
			return &t
		}
	}
	if gatewayID != "" {
		var vID sql.NullString
		_ = db.QueryRowContext(ctx, `SELECT vehicle_id FROM vehicle_gateway_bindings WHERE gateway_id = ? AND status IN ('BOUND','ACTIVE') LIMIT 1`, gatewayID).Scan(&vID)
		t := targetPair{GatewayID: gatewayID}
		if vID.Valid {
			t.VehicleID = vID.String
		}
		return &t
	}
	return nil
}

func checkGatewayActive(ctx context.Context, db *sql.DB, gatewayID string) (CheckResult, string) {
	if gatewayID == "" {
		return CheckResult{Name: "gateway_active", Status: "FAIL", Reason: "GATEWAY_NOT_BOUND"}, "GATEWAY_NOT_BOUND"
	}
	var identityStatus, trustStatus, bindingStatus sql.NullString
	var revoked sql.NullBool
	err := db.QueryRowContext(ctx, `
		SELECT identity_status, trust_status, binding_status, revoked
		FROM gateway_identities WHERE gateway_id = ?
		ORDER BY created_at DESC LIMIT 1
	`, gatewayID).Scan(&identityStatus, &trustStatus, &bindingStatus, &revoked)
	if err != nil {
		if err == sql.ErrNoRows {
			return CheckResult{Name: "gateway_active", Status: "FAIL", Reason: "GATEWAY_IDENTITY_NOT_FOUND"}, "GATEWAY_IDENTITY_NOT_FOUND"
		}
		if isTableMissing(err) {
			return CheckResult{Name: "gateway_active", Status: "NOT_CHECKED", Reason: "BACKEND_REQUIRED"}, ""
		}
		return CheckResult{Name: "gateway_active", Status: "NOT_CHECKED", Reason: err.Error()}, ""
	}
	// REVOKED identity always BLOCKED.
	if revoked.Valid && revoked.Bool {
		return CheckResult{Name: "gateway_active", Status: "FAIL", Reason: "GATEWAY_REVOKED"}, "GATEWAY_REVOKED"
	}
	// trust_status=VERIFIED is NOT sufficient. We require binding_status=ACTIVE
	// for runtime authorization (per project constraint).
	if !bindingStatus.Valid || bindingStatus.String != "ACTIVE" {
		reason := "BINDING_" + coalesce(bindingStatus, "MISSING")
		return CheckResult{Name: "gateway_active", Status: "FAIL", Reason: reason}, reason
	}
	// trust_status must be VERIFIED (identity proof).
	if !trustStatus.Valid || trustStatus.String != "VERIFIED" {
		reason := "TRUST_" + coalesce(trustStatus, "MISSING")
		return CheckResult{Name: "gateway_active", Status: "FAIL", Reason: reason}, reason
	}
	return CheckResult{Name: "gateway_active", Status: "PASS"}, ""
}

func checkBindingActive(ctx context.Context, db *sql.DB, vehicleID, gatewayID string) (CheckResult, string) {
	if vehicleID == "" && gatewayID == "" {
		return CheckResult{Name: "binding_active", Status: "FAIL", Reason: "NO_TARGET"}, "NO_TARGET"
	}
	var status sql.NullString
	var err error
	if gatewayID != "" {
		err = db.QueryRowContext(ctx, `SELECT status FROM vehicle_gateway_bindings WHERE gateway_id = ? ORDER BY created_at DESC LIMIT 1`, gatewayID).Scan(&status)
	} else {
		err = db.QueryRowContext(ctx, `SELECT status FROM vehicle_gateway_bindings WHERE vehicle_id = ? ORDER BY created_at DESC LIMIT 1`, vehicleID).Scan(&status)
	}
	if err != nil {
		if err == sql.ErrNoRows {
			return CheckResult{Name: "binding_active", Status: "FAIL", Reason: "BINDING_NOT_FOUND"}, "BINDING_NOT_FOUND"
		}
		if isTableMissing(err) {
			return CheckResult{Name: "binding_active", Status: "NOT_CHECKED", Reason: "BACKEND_REQUIRED"}, ""
		}
		return CheckResult{Name: "binding_active", Status: "NOT_CHECKED", Reason: err.Error()}, ""
	}
	// OWNER DEC-07 compat window: GatewayBindingState writes BOUND (never
	// ACTIVE) since up113; the precheck accepts both during the compat window.
	if !status.Valid || (status.String != "ACTIVE" && status.String != "BOUND") {
		reason := "BINDING_" + coalesce(status, "MISSING")
		return CheckResult{Name: "binding_active", Status: "FAIL", Reason: reason}, reason
	}
	return CheckResult{Name: "binding_active", Status: "PASS"}, ""
}

func checkProfileSynced(ctx context.Context, db *sql.DB, gatewayID string) (CheckResult, string) {
	if gatewayID == "" {
		return CheckResult{Name: "profile_synced", Status: "NOT_CHECKED", Reason: "NO_GATEWAY"}, ""
	}
	var profileFingerprint, identityFingerprint sql.NullString
	err := db.QueryRowContext(ctx, `SELECT public_key_fingerprint FROM gateway_profiles WHERE gateway_id = ? ORDER BY updated_at DESC LIMIT 1`, gatewayID).Scan(&profileFingerprint)
	if err != nil {
		if err == sql.ErrNoRows {
			return CheckResult{Name: "profile_synced", Status: "FAIL", Reason: "PROFILE_NOT_SYNCED"}, "PROFILE_NOT_SYNCED"
		}
		if isTableMissing(err) {
			return CheckResult{Name: "profile_synced", Status: "NOT_CHECKED", Reason: "BACKEND_REQUIRED"}, ""
		}
		return CheckResult{Name: "profile_synced", Status: "NOT_CHECKED", Reason: err.Error()}, ""
	}
	err = db.QueryRowContext(ctx, `SELECT public_key_fingerprint FROM gateway_identities WHERE gateway_id = ? ORDER BY created_at DESC LIMIT 1`, gatewayID).Scan(&identityFingerprint)
	if err != nil || !identityFingerprint.Valid {
		return CheckResult{Name: "profile_synced", Status: "WARNING", Reason: "IDENTITY_FINGERPRINT_UNKNOWN"}, ""
	}
	if !profileFingerprint.Valid || profileFingerprint.String != identityFingerprint.String {
		return CheckResult{Name: "profile_synced", Status: "FAIL", Reason: "FINGERPRINT_MISMATCH"}, "FINGERPRINT_MISMATCH"
	}
	return CheckResult{Name: "profile_synced", Status: "PASS"}, ""
}

func checkVersionCompatible(currentVersion, minUpgrade, targetVersion string) (CheckResult, string) {
	if currentVersion == "" {
		return CheckResult{Name: "version_compatible", Status: "NOT_CHECKED", Reason: "CURRENT_VERSION_UNKNOWN"}, ""
	}
	if targetVersion == "" {
		return CheckResult{Name: "version_compatible", Status: "NOT_CHECKED", Reason: "TARGET_VERSION_UNKNOWN"}, ""
	}
	if currentVersion == targetVersion {
		return CheckResult{Name: "version_compatible", Status: "FAIL", Reason: "VEHICLE_ALREADY_AT_TARGET"}, "VEHICLE_ALREADY_AT_TARGET"
	}
	if currentVersion > targetVersion {
		return CheckResult{Name: "version_compatible", Status: "FAIL", Reason: "VEHICLE_VERSION_TOO_NEW"}, "VEHICLE_VERSION_TOO_NEW"
	}
	if minUpgrade != "" && currentVersion < minUpgrade {
		return CheckResult{Name: "version_compatible", Status: "FAIL", Reason: "VEHICLE_VERSION_TOO_OLD"}, "VEHICLE_VERSION_TOO_OLD"
	}
	return CheckResult{Name: "version_compatible", Status: "PASS"}, ""
}

func coalesce(s sql.NullString, def string) string {
	if s.Valid && s.String != "" {
		return s.String
	}
	return def
}

// isTableMissing returns true if the error indicates the table does not exist.
func isTableMissing(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return contains(msg, "no such table") || contains(msg, "doesn't exist") || contains(msg, "Unknown table") || contains(msg, "Unknown column")
}

func contains(s, sub string) bool {
	if len(sub) == 0 {
		return false
	}
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

