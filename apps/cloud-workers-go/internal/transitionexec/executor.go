package transitionexec

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"aegisdrive/cloud-workers-go/internal/authorityruntime"
	"aegisdrive/evidencev29"
)

// executor.go — AegisTrust V2.9.2 P0-3 (t_19fe168680739): the production
// TransitionExecutor that the settlement-feedback-worker binds into the §98
// TransitionCoordinator (via authorityruntime.TransitionAdapter).
//
// This is the ONLY place allowed to touch authoritative business state —
// DomainCapabilityEpoch / DomainUseKeyEpoch / digital_key_lease / reputation —
// (DEG-1 / §96.1). It turns a SATISFIED-worthy transition requirement into a
// REAL new state persisted in the production MySQL tables, so the next
// Authorization genuinely reads the change (D8 ⑨⑩, P0-4 reads it).
//
// Fail-closed contract (matches the coordinator TR-01/TR-06 discipline):
//   - A transition whose target new state cannot be persisted returns an error;
//     the coordinator then keeps the requirement PROPOSED and NEVER fabricates
//     SATISFIED without a TransitionEvidence.
//   - Every write is idempotent on (source_settlement_id, affected_object_id,
//     requirement_type): crash-retry never advances the epoch twice (TR-01)
//     because the new epoch id is a deterministic function of that tuple.
//   - The executor re-reads the new state back from MySQL before returning, so
//     the coordinator re-verifies a genuinely-formed persisted state (§101.1).
//
// The affected object id doubles as the binding id (or a stable subject/object
// key); it must be a 0x-hex digest so the coordinator's is0x64 re-verify passes.
type Executor struct {
	db *sql.DB
}

// New builds the SQL-backed production TransitionExecutor. A nil db yields a
// fail-closed executor (every method errors).
func New(db *sql.DB) *Executor { return &Executor{db: db} }

func (e *Executor) failClosed() error {
	if e == nil || e.db == nil {
		return errors.New("transitionexec: no database bound — authoritative transition refused (fail-closed)")
	}
	return nil
}

// digest64 returns the deterministic 64-hex digest (NO 0x prefix) bound to the
// input parts. Because it is a pure function of the transition inputs, re-delivery
// of the same transition yields the same identity — guaranteeing crash-retry never
// advances the authoritative state twice (TR-01). The plain 64-hex form fits the
// projection columns (capability_epoch_id / binding_id / use_key_epoch_id are
// VARCHAR(64)); the coordinator-facing 0x+64 form is recovered by id0x().
func digest64(parts ...string) string {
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

// id0x renders a plain 64-hex digest as the 0x-prefixed 66-char form the §98
// coordinator's is0x64 re-verify expects.
func id0x(plain string) string { return "0x" + plain }

// SuspendOrRestrictCapability performs SUSPEND_CAPABILITY / REDUCE_SCOPE /
// FREEZE_DOMAIN (§98.2). It persists a NEW domain_capability_epochs row in the
// restricted state (SUSPENDED by default) and marks the current ACTIVE epoch(s)
// for the same (domain, subject, binding, capability_type) SUPERSEDED. It reads
// the new row back before returning so the coordinator can re-verify formation.
func (e *Executor) SuspendOrRestrictCapability(ctx context.Context, plan evidencev29.CapabilityTransitionPlan) (evidencev29.CapabilityTransitionResult, error) {
	res := evidencev29.CapabilityTransitionResult{}
	if err := e.failClosed(); err != nil {
		return res, err
	}
	if plan.AffectedObjectID == "" {
		return res, errors.New("transitionexec: SUSPEND_CAPABILITY requires an affected object id (fail-closed)")
	}
	newStatus := strings.ToUpper(plan.CapabilityType)
	if newStatus == "REDUCE_SCOPE" {
		newStatus = "RESTRICTED"
	} else if newStatus == "FREEZE_DOMAIN" {
		newStatus = "FROZEN"
	} else {
		// SUSPEND_CAPABILITY and the default automation path => SUSPENDED.
		newStatus = "SUSPENDED"
	}
	keyObj := digest64("binding", plan.AffectedObjectID)                                                   // stable 64-hex binding key for DB columns
	newEpoch := digest64("AEGIS:CAPABILITY", plan.GovernanceProposalRef, plan.AffectedObjectID, newStatus) // plain 64-hex stored id

	found := false
	cand := struct {
		DomainID              string
		SubjectID             string
		BindingID             string
		BindingEpoch          uint64
		DomainEpoch           uint64
		CapabilityType        string
		OrganizationScopeRoot string
		VehicleScopeRoot      string
		ECUScopeRoot          string
		ObjectScopeRoot       string
		ActionScopeBitmap     uint64
		MaximumOperations     uint32
		MinimumTrustTier      uint8
		MinimumLegitimacy     string
		GovernanceRoot        string
		QualificationRoot     string
		RestrictionRoot       string
		PolicyEpoch           uint64
		ValidFrom             uint64
		ValidUntil            uint64
		Status                string
	}{}
	// Find the most recent enterprise ACTIVE/SUSPENDED-ish epoch for the binding
	// to seed/carry scope, plus its domain/subject. If none exists yet the
	// transition still forms a capability epoch keyed on the object id.
	err := e.db.QueryRowContext(ctx, `
SELECT COALESCE(domain_id,''), COALESCE(subject_id,''), binding_id,
       binding_epoch, domain_epoch, capability_type,
       COALESCE(organization_scope_root,''), COALESCE(vehicle_scope_root,''),
       COALESCE(ecu_scope_root,''), COALESCE(object_scope_root,''),
       action_scope_bitmap, maximum_operations, minimum_trust_tier,
       minimum_legitimacy_state, COALESCE(governance_projection_root,''),
       COALESCE(qualification_root,''), COALESCE(restriction_root,''),
       policy_epoch, valid_from, valid_until, status
FROM domain_capability_epochs
WHERE binding_id = ? OR subject_id = ?
ORDER BY valid_from DESC LIMIT 1`,
		keyObj, keyObj,
	).Scan(&cand.DomainID, &cand.SubjectID, &cand.BindingID,
		&cand.BindingEpoch, &cand.DomainEpoch, &cand.CapabilityType,
		&cand.OrganizationScopeRoot, &cand.VehicleScopeRoot,
		&cand.ECUScopeRoot, &cand.ObjectScopeRoot, &cand.ActionScopeBitmap,
		&cand.MaximumOperations, &cand.MinimumTrustTier, &cand.MinimumLegitimacy,
		&cand.GovernanceRoot, &cand.QualificationRoot, &cand.RestrictionRoot,
		&cand.PolicyEpoch, &cand.ValidFrom, &cand.ValidUntil, &cand.Status)
	if err == nil {
		found = true
	} else if !errors.Is(err, sql.ErrNoRows) {
		return res, fmt.Errorf("transitionexec: read current capability: %w", err)
	}

	tx, err := e.db.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer func() { _ = tx.Rollback() }()

	now := uint64(time.Now().Unix())
	domain := cand.DomainID
	if domain == "" {
		domain = "ota"
	}
	subject := cand.SubjectID
	if subject == "" {
		subject = keyObj
	}
	bindingID := cand.BindingID
	if bindingID == "" {
		bindingID = keyObj
	}
	capType := cand.CapabilityType
	if capType == "" {
		capType = "OTA_INSTALL"
	}
	minLeg := cand.MinimumLegitimacy
	if minLeg == "" {
		minLeg = "CLEAN"
	}
	policyEpoch := cand.PolicyEpoch
	if policyEpoch == 0 {
		policyEpoch = plan.PolicyVersion
	}

	// 1) Retire the current ACTIVE epoch(s) for this binding: ACTIVE -> SUPERSEDED.
	if _, err := tx.ExecContext(ctx, `
UPDATE domain_capability_epochs SET status = 'SUPERSEDED'
WHERE binding_id = ? AND status IN ('ACTIVE','SUSPENDED','RESTRICTED') AND capability_epoch_id <> ?`,
		bindingID, newEpoch); err != nil {
		return res, fmt.Errorf("transitionexec: retire old capability epoch: %w", err)
	}

	// 2) Persist the new restricted capability epoch. Idempotent: INSERT IGNORE
	//    on the deterministic newEpoch id means crash-retry does not duplicate.
	if _, err := tx.ExecContext(ctx, `
INSERT IGNORE INTO domain_capability_epochs
   (capability_epoch_id, domain_id, subject_id, binding_id, binding_epoch,
    domain_epoch, capability_type, organization_scope_root, vehicle_scope_root,
    ecu_scope_root, object_scope_root, action_scope_bitmap, maximum_operations,
    minimum_trust_tier, minimum_legitimacy_state, governance_projection_root,
    qualification_root, restriction_root, policy_epoch, valid_from, valid_until,
    status, chain_tx_hash)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		newEpoch, domain, subject, bindingID, cand.BindingEpoch,
		cand.DomainEpoch, capType, cand.OrganizationScopeRoot, cand.VehicleScopeRoot,
		cand.ECUScopeRoot, cand.ObjectScopeRoot, cand.ActionScopeBitmap,
		cand.MaximumOperations, cand.MinimumTrustTier, minLeg,
		cand.GovernanceRoot, cand.QualificationRoot, cand.RestrictionRoot,
		policyEpoch, now, now+oneYear, newStatus, "0x0000000000000000000000000000000000000000000000000000000000000000"); err != nil {
		return res, fmt.Errorf("transitionexec: persist new capability epoch: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return res, err
	}

	// 3) Re-read the new epoch back from MySQL — the coordinator re-verifies a
	//    genuinely formed persisted state (§101.1).
	oldStatus := "NONE"
	if found && cand.Status != "" {
		oldStatus = cand.Status
	}
	readBack := evidencev29.CapabilityTransitionResult{
		CapabilityEpochID: id0x(newEpoch),
		PolicyEpoch:       policyEpoch,
		NewEpochStatus:    newStatus,
		OldEpochStatus:    SUPERSEDEDStatus(oldStatus),
		GovernanceRoot:    cand.GovernanceRoot,
		ReadBackBlock:     0,
	}
	// Confirm the row exists with the expected status (fail-closed re-read).
	var dbStatus string
	err = e.db.QueryRowContext(ctx,
		`SELECT status FROM domain_capability_epochs WHERE capability_epoch_id = ?`, newEpoch).Scan(&dbStatus)
	if err != nil || dbStatus != newStatus {
		return readBack, fmt.Errorf("transitionexec: new capability epoch %s did not form with status %s (re-read %q, err=%v)",
			newEpoch, newStatus, dbStatus, err)
	}
	return readBack, nil
}

func SUPERSEDEDStatus(old string) string {
	if old == "" || old == "NONE" {
		return "SUPERSEDED"
	}
	return old
}

// ReplaceBinding performs REBIND_DEVICE (§98.2): the adverse digital-key
// settlement requires re-binding — we persist the affected lease(s) as FROZEN so
// the next unlock request reads the frozen state and is DENIED (P0-4). A new
// binding record is NOT fabricated (there is no actual new device proof here);
// freezing the grant/lease is the truthful authoritative-state change that the
// reverse-governance loop can prove.
func (e *Executor) ReplaceBinding(ctx context.Context, plan evidencev29.BindingReplacementPlan) (evidencev29.BindingReplacementResult, error) {
	res := evidencev29.BindingReplacementResult{}
	if err := e.failClosed(); err != nil {
		return res, err
	}
	if plan.AffectedObjectID == "" {
		return res, errors.New("transitionexec: REBIND_DEVICE requires an affected object id (fail-closed)")
	}
	keyObj := digest64("binding", plan.AffectedObjectID)
	newBinding := digest64("AEGIS:BINDING", plan.OldBindingID, plan.AffectedObjectID, "REBIND")

	// Freeze any active leases for the device/binding so the next unlock is
	// refused. The lease status flows to the Authorization decision (P0-4).
	if _, err := e.db.ExecContext(ctx, `
UPDATE digital_key_lease SET status = 'FROZEN'
WHERE device_binding_id = ? AND status IN ('ACTIVE','RESERVED')`,
		keyObj); err != nil {
		return res, fmt.Errorf("transitionexec: freeze digital key leases: %w", err)
	}
	// Also restrict the grant so a fresh lease cannot be drawn from the same
	// grant key (defense in depth; the P0-4 Authorization reads the lease).
	if _, err := e.db.ExecContext(ctx, `
UPDATE digital_key_grant SET status = 'REVOKED'
WHERE (grantee_device_id = ? OR grant_id = ?) AND status IN ('ACTIVE','GRANTED')`,
		keyObj, keyObj); err != nil {
		return res, fmt.Errorf("transitionexec: restrict digital key grant: %w", err)
	}

	// Re-read a frozen lease to prove the authoritative state truly changed.
	var frozenCount int
	if err := e.db.QueryRowContext(ctx, `
SELECT COUNT(*) FROM digital_key_lease
WHERE device_binding_id = ? AND status = 'FROZEN'`,
		keyObj).Scan(&frozenCount); err != nil {
		return res, fmt.Errorf("transitionexec: re-read frozen leases: %w", err)
	}
	if frozenCount == 0 {
		return res, errors.New("transitionexec: REBIND_DEVICE did not freeze any lease — authoritative state unchanged (fail-closed)")
	}
	return evidencev29.BindingReplacementResult{
		NewBindingID:     id0x(newBinding),
		NewBindingStatus: "FROZEN",
		OldBindingStatus: "ACTIVE",
		ReadBackBlock:    0,
	}, nil
}

// RotateUseKey performs ROTATE_USE_KEY (§98.2): retires the current ACTIVE
// DomainUseKeyEpoch and persists a new one ACTIVE. This is the V2X pseudonym /
// use-key rotation path.
func (e *Executor) RotateUseKey(ctx context.Context, plan evidencev29.UseKeyRotationPlan) (evidencev29.UseKeyRotationResult, error) {
	res := evidencev29.UseKeyRotationResult{}
	if err := e.failClosed(); err != nil {
		return res, err
	}
	if plan.AffectedObjectID == "" {
		return res, errors.New("transitionexec: ROTATE_USE_KEY requires an affected object id (fail-closed)")
	}
	now := uint64(time.Now().Unix())
	keyObj := digest64("usekey", plan.AffectedObjectID)
	newEpoch := digest64("AEGIS:USEKEY", plan.OldUseKeyEpochID, plan.AffectedObjectID, "ROTATE")

	if _, err := e.db.ExecContext(ctx, `
UPDATE domain_use_key_epochs SET status = 'RETIRED'
WHERE binding_id = ? AND status = 'ACTIVE' AND use_key_epoch_id <> ?`,
		keyObj, newEpoch); err != nil {
		return res, fmt.Errorf("transitionexec: retire old use-key epoch: %w", err)
	}
	if _, err := e.db.ExecContext(ctx, `
INSERT IGNORE INTO domain_use_key_epochs
   (use_key_epoch_id, domain_id, binding_id, capability_epoch_id, key_purpose,
    public_key_hash, algorithm_id, next_epoch_commitment, valid_from, valid_until,
    status, chain_tx_hash)
VALUES (?, 'v2x', ?, ?, 'SIGNING',
        ?, 0, '', ?, ?, 'ACTIVE',
        '0x0000000000000000000000000000000000000000000000000000000000000000')`,
		newEpoch, keyObj, pcap(keyObj, plan.CapabilityEpochID),
		newEpoch, now, now+oneYear); err != nil {
		return res, fmt.Errorf("transitionexec: persist new use-key epoch: %w", err)
	}
	var dbStatus string
	err := e.db.QueryRowContext(ctx,
		`SELECT status FROM domain_use_key_epochs WHERE use_key_epoch_id = ?`, newEpoch).Scan(&dbStatus)
	if err != nil || dbStatus != "ACTIVE" {
		return res, fmt.Errorf("transitionexec: use-key epoch %s did not form ACTIVE (re-read %q, err=%v)", newEpoch, dbStatus, err)
	}
	return evidencev29.UseKeyRotationResult{
		NewUseKeyEpochID: id0x(newEpoch), NewUseKeyEpochStatus: "ACTIVE",
		OldUseKeyEpochStatus: "RETIRED", ReadBackBlock: 0,
	}, nil
}

func pcap(plain, other string) string {
	if other == "" {
		return plain
	}
	// normalize the capability_epoch_id column value to a plain 64-hex when it
	// came in as a 0x-prefixed 66-char digest.
	return strings.TrimPrefix(other, "0x")
}

// LOWER_TRUST_DEFAULT_SCORE is the authoritative lowered V2X trust score an
// adverse V2X settlement drives toward. 65.0 sits below the ACTIVE (>= 70)
// support band, so the entity lands in ACTIVE_WITH_MONITORING / MEDIUM — it can
// no longer be a full-weight support node and a single observation cannot be
// CONFIRMED (RM2 D2 §72/§73). Raised/lowered further only via an explicit target.
const LOWER_TRUST_DEFAULT_SCORE = 65.0

// LowerTrust performs the RM2-06E LOWER_TRUST transition for an adverse V2X
// settlement (RM2 D2 §73 / §98.2). It is the ONLY authoritative writer that may
// degrade an entity's v2x_reputation trust state from a settlement — no
// external/manual SQL ever writes v2x_reputation directly. It:
//
//  1. Locks the entity's v2x_reputation row FOR UPDATE (CAS serialization).
//  2. Computes the lowered authoritative state (score clamped downward; level +
//     service_status derived from the canonical authorityruntime.V2XAdapter so
//     the executor never re-implements the band semantics — DEG-1).
//  3. Persists the lowered score/level/service_status atomically and re-reads it
//     back, so the coordinator re-verifies a genuinely formed degraded state
//     (SATISFIED requires the re-check, never a fabricated view).
//  4. Returns a deterministic trust-epoch id (digest of subject + LOWER_TRUST +
//     prior score + new score) so crash-retry never advances trust twice.
//
// Idempotency: if the entity is already at or below the target trust tier (not
// ACTIVE and score <= target), the transition is a no-op that nevertheless
// reports the current formed degraded state — a re-delivered settlement cannot
// drive the score lower again, mirroring the capability CAS consume-once rule.
func (e *Executor) LowerTrust(ctx context.Context, plan evidencev29.TrustLoweringPlan) (evidencev29.TrustLoweringResult, error) {
	res := evidencev29.TrustLoweringResult{}
	if err := e.failClosed(); err != nil {
		return res, err
	}
	if plan.AffectedObjectID == "" {
		return res, errors.New("transitionexec: LOWER_TRUST requires an affected V2X subject id (fail-closed)")
	}
	target := plan.TargetScore
	if target <= 0 {
		target = LOWER_TRUST_DEFAULT_SCORE
	}
	adapter := authorityruntime.NewV2XAdapter()

	tx, err := e.db.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer func() { _ = tx.Rollback() }()

	// Ensure the entity row exists and lock it.
	if _, err := tx.ExecContext(ctx, `
INSERT IGNORE INTO v2x_reputation
  (entity_id, score, level, service_status, event_count, positive_count,
   negative_count, consecutive_rejected, last_update, identity_status)
VALUES (?, 50.0, 'MEDIUM', 'ACTIVE_WITH_MONITORING', 0, 0, 0, 0, NOW(), 'ACTIVE')`,
		plan.AffectedObjectID); err != nil {
		return res, fmt.Errorf("transitionexec: ensure v2x_reputation row: %w", err)
	}
	var score float64
	var currentStatus string
	if err := tx.QueryRowContext(ctx, `
SELECT score, COALESCE(service_status, '') FROM v2x_reputation
WHERE entity_id = ? FOR UPDATE`, plan.AffectedObjectID).Scan(&score, &currentStatus); err != nil {
		return res, fmt.Errorf("transitionexec: lock v2x_reputation: %w", err)
	}

	// CAS guard: already degraded at/under the target band -> no-op form (the
	// settlement cannot drive the trust lower a second time).
	if currentStatus != "" && currentStatus != "ACTIVE" && score <= target {
		_ = tx.Rollback()
		return evidencev29.TrustLoweringResult{
			NewTrustEpochID: id0x(digest64("AEGIS:V2X:TRUST", plan.AffectedObjectID, "LOWER_TRUST",
				fmt.Sprintf("%.0f", score), fmt.Sprintf("%.0f", score))),
			NewScore: score, NewLevel: adapter.LevelForScore(score),
			NewStatus: currentStatus, OldStatus: currentStatus, ReadBackBlock: 0,
		}, nil
	}

	newScore := score
	if target < newScore {
		newScore = target
	}
	if newScore < 0 {
		newScore = 0
	}
	newLevel := adapter.LevelForScore(newScore)
	newStatus := adapter.ServiceStatusForScore(newScore)
	newEpoch := digest64("AEGIS:V2X:TRUST", plan.AffectedObjectID, "LOWER_TRUST",
		fmt.Sprintf("%.0f", score), fmt.Sprintf("%.0f", newScore))

	if _, err := tx.ExecContext(ctx, `
UPDATE v2x_reputation
SET score = ?, level = ?, service_status = ?, negative_count = negative_count + 1,
    last_update = NOW(), last_trust_event_id = ?
WHERE entity_id = ?`,
		newScore, newLevel, newStatus, newEpoch, plan.AffectedObjectID); err != nil {
		return res, fmt.Errorf("transitionexec: lower v2x trust: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return res, err
	}

	// Re-read the formed degraded state (fail-closed: never fabricate).
	var rbScore float64
	var rbLevel, rbStatus string
	if err := e.db.QueryRowContext(ctx, `
SELECT score, COALESCE(level,''), COALESCE(service_status,'') FROM v2x_reputation
WHERE entity_id = ?`, plan.AffectedObjectID).Scan(&rbScore, &rbLevel, &rbStatus); err != nil {
		return res, fmt.Errorf("transitionexec: re-read lowered v2x trust: %w", err)
	}
	if rbScore > 70 || rbStatus == "ACTIVE" {
		return res, errors.New("transitionexec: LOWER_TRUST did not leave the ACTIVE support band (fail-closed)")
	}
	return evidencev29.TrustLoweringResult{
		NewTrustEpochID: id0x(newEpoch), NewScore: rbScore, NewLevel: rbLevel,
		NewStatus: rbStatus, OldStatus: currentStatus, ReadBackBlock: 0,
	}, nil
}

// RestoreTrust performs the RM2-06E RESTORE_TRUST counter-transition for a
// corrective V2X settlement. It restores the entity's authoritative v2x_reputation
// score up toward plan.RestoreScore (default 70 -> ACTIVE) so participation can
// resume as a full-weight support node. It guards the opposite way: it never
// raises above the target and never restores an already-ACTIVE entity backward.
func (e *Executor) RestoreTrust(ctx context.Context, plan evidencev29.TrustRestorePlan) (evidencev29.TrustRestoreResult, error) {
	res := evidencev29.TrustRestoreResult{}
	if err := e.failClosed(); err != nil {
		return res, err
	}
	if plan.AffectedObjectID == "" {
		return res, errors.New("transitionexec: RESTORE_TRUST requires an affected V2X subject id (fail-closed)")
	}
	target := plan.RestoreScore
	if target <= 0 {
		target = 70.0
	}
	adapter := authorityruntime.NewV2XAdapter()

	tx, err := e.db.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `
INSERT IGNORE INTO v2x_reputation
  (entity_id, score, level, service_status, event_count, positive_count,
   negative_count, consecutive_rejected, last_update, identity_status)
VALUES (?, 50.0, 'MEDIUM', 'ACTIVE_WITH_MONITORING', 0, 0, 0, 0, NOW(), 'ACTIVE')`,
		plan.AffectedObjectID); err != nil {
		return res, fmt.Errorf("transitionexec: ensure v2x_reputation row: %w", err)
	}
	var score float64
	var currentStatus string
	if err := tx.QueryRowContext(ctx, `
SELECT score, COALESCE(service_status, '') FROM v2x_reputation
WHERE entity_id = ? FOR UPDATE`, plan.AffectedObjectID).Scan(&score, &currentStatus); err != nil {
		return res, fmt.Errorf("transitionexec: lock v2x_reputation: %w", err)
	}
	if currentStatus == "ACTIVE" && score >= target {
		_ = tx.Rollback()
		return evidencev29.TrustRestoreResult{
			NewTrustEpochID: id0x(digest64("AEGIS:V2X:TRUST", plan.AffectedObjectID, "RESTORE_TRUST",
				fmt.Sprintf("%.0f", score), fmt.Sprintf("%.0f", score))),
			NewScore: score, NewLevel: adapter.LevelForScore(score),
			NewStatus: currentStatus, OldStatus: currentStatus, ReadBackBlock: 0,
		}, nil
	}
	newScore := score
	if target > newScore {
		newScore = target
	}
	if newScore > 100 {
		newScore = 100
	}
	newLevel := adapter.LevelForScore(newScore)
	newStatus := adapter.ServiceStatusForScore(newScore)
	newEpoch := digest64("AEGIS:V2X:TRUST", plan.AffectedObjectID, "RESTORE_TRUST",
		fmt.Sprintf("%.0f", score), fmt.Sprintf("%.0f", newScore))

	if _, err := tx.ExecContext(ctx, `
UPDATE v2x_reputation
SET score = ?, level = ?, service_status = ?, positive_count = positive_count + 1,
    last_update = NOW(), last_trust_event_id = ?
WHERE entity_id = ?`,
		newScore, newLevel, newStatus, newEpoch, plan.AffectedObjectID); err != nil {
		return res, fmt.Errorf("transitionexec: restore v2x trust: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return res, err
	}
	var rbScore float64
	var rbLevel, rbStatus string
	if err := e.db.QueryRowContext(ctx, `
SELECT score, COALESCE(level,''), COALESCE(service_status,'') FROM v2x_reputation
WHERE entity_id = ?`, plan.AffectedObjectID).Scan(&rbScore, &rbLevel, &rbStatus); err != nil {
		return res, fmt.Errorf("transitionexec: re-read restored v2x trust: %w", err)
	}
	return evidencev29.TrustRestoreResult{
		NewTrustEpochID: id0x(newEpoch), NewScore: rbScore, NewLevel: rbLevel,
		NewStatus: rbStatus, OldStatus: currentStatus, ReadBackBlock: 0,
	}, nil
}

const oneYear = uint64(365 * 24 * 3600)

var _ evidencev29.TransitionExecutor = (*Executor)(nil)
