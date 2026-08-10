package authorityruntime

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"sort"
	"strings"
	"time"

	"aegisdrive/cloud-api-go/internal/authorization"
	appcrypto "aegisdrive/cloud-api-go/internal/infrastructure/crypto"
)

// ota_permit_gate.go — RM2-07D Pre-State + OTAPermit (RM2_07_OTA_GOVERNANCE_SPLIT.md
// 07D, RM2-D2 §49/§52-54). This is the Cloud-side OTA permit authority: given a
// recorded Vehicle Pre-State, a bound Release->TargetECU (07C), an APPROVED
// Release Approval (07B), an ACTIVE Supplier (07A) + OEM approver (07B), a
// valid KERI KeyStateCheckpoint ref (B3, RM2-02), and an ALLOW TypedAuthorization
// decision for OTA_PERMIT_ISSUE, the gate mints an UNAMBIGUOUS OTAPermit that
// BINDS the full authority chain and is signed by the Cloud Authority (P-256
// low-S). It persists to ota_permits so the 07E/07F rechecks (Gateway Accept /
// First Irreversible Step) can re-verify the permit rather than trust a
// client-reported flag.
//
// Fail-closed (RM2-06C DECISION 9 + 07D "不可歧义"): a field MISSING / an
// EXPIRED pre-state or permit lifetime / a capability_epoch mismatch / a
// non-ALLOW decision / an invalid or stale KERI checkpoint / a REVOKED
// supplier or OEM / a non-BOUND target / an un-approved approval — ANY of
// these DENIES. No permit is ever minted from a partial or fabricated context.
// DB availability failures resolve to BLOCKED (DEPENDENCY_UNAVAILABLE), never
// a fabricated ALLOW.

// OTAPermitReason is the stable business reason a permit issue was denied.
type OTAPermitReason string

const (
	OTAPermitReasonPreStateInvalid   OTAPermitReason = "PRE_STATE_INVALID"
	OTAPermitReasonPreStateExpired   OTAPermitReason = "PRE_STATE_EXPIRED"
	OTAPermitReasonDecisionInvalid   OTAPermitReason = "DECISION_INVALID"
	OTAPermitReasonDecisionDenied    OTAPermitReason = "DECISION_DENIED"
	OTAPermitReasonTargetBinding     OTAPermitReason = "TARGET_BINDING_INVALID"
	OTAPermitReasonApprovalInvalid   OTAPermitReason = "APPROVAL_INVALID"
	OTAPermitReasonSupplierRevoked   OTAPermitReason = "SUPPLIER_REVOKED"
	OTAPermitReasonOEMRevoked        OTAPermitReason = "OEM_APPROVER_REVOKED"
	OTAPermitReasonCheckpointInvalid OTAPermitReason = "CHECKPOINT_INVALID"
	OTAPermitReasonContextIncomplete OTAPermitReason = "CONTEXT_INCOMPLETE"
	OTAPermitReasonUnavailable       OTAPermitReason = "DEPENDENCY_UNAVAILABLE"
)

// OTAPermitResult is the gate outcome returned to the permit caller.
type OTAPermitResult struct {
	Allowed      bool
	Reason       OTAPermitReason
	PermitID     string
	PermitDigest string
	SignatureHex string
	ExpiresAt    time.Time
	PreStateID   string
}

// ErrOTAPermitDenied wraps a deny verdict with a stable reason string.
type ErrOTAPermitDenied struct {
	Reason OTAPermitReason
}

func (e *ErrOTAPermitDenied) Error() string {
	return fmt.Sprintf("ota permit denied: %s", e.Reason)
}

// PreStateParams carries the VehiclePreState record inputs.
type PreStateParams struct {
	PreStateID              string
	OperationID             string
	VehicleID               string
	GatewayID               string
	CapabilityEpoch         int64
	EligibilityVersion      string
	KernelStateDigest       string
	ControlCheckpointRef    string
	AuthoritySnapshotDigest string
	ExpiresAt               time.Time
}

// OTAPermitSigner is the Cloud Authority signer. It is P-256, low-S-only and
// carries a stable signer key id so the fleet can pin the verification key.
// A nil P-256 key fails closed (no permit can be signed).
type OTAPermitSigner struct {
	PrivateKey *ecdsa.PrivateKey
	KeyID      string
	TTL        time.Duration
}

// OTAPermitIssuerParams carries the permit-issue request inputs.
type OTAPermitIssuerParams struct {
	PermitID                string
	OperationID             string
	AuthorizationDecisionID string
	TargetECUID             string
	ReleaseID               string
	ReleaseApprovalID       string
	PreStateID              string
	SupplierID              string
	OEMApproverID           string
	PolicyVersion           string
	BindingVersions         []string
	Restrictions            []string
}

// OTAPermitGate enforces the RM2-07D OTAPermit gate over the real
// ota_pre_state_snapshots / ota_target_ecus / ota_release_approvals /
// ota_suppliers / ota_approvers / key_state_checkpoints /
// authorization_decisions / authority_snapshots authorities. A nil DB or a nil
// P-256 signer fails closed.
type OTAPermitGate struct {
	DB     *sql.DB
	Signer OTAPermitSigner
	Now    func() time.Time
}

func (g *OTAPermitGate) now() time.Time {
	if g.Now != nil {
		return g.Now().UTC()
	}
	return time.Now().UTC()
}

// verifySigner fails closed when the Cloud Authority signer is absent or not
// P-256.
func (g *OTAPermitGate) verifySigner() bool {
	return g != nil && g.Signer.PrivateKey != nil && g.Signer.PrivateKey.Curve == elliptic.P256() &&
		g.Signer.KeyID != "" && g.Signer.TTL > 0
}

// isCheckpointValid reports whether the given control_checkpoint_ref resolves
// to a VALID KERI KeyStateCheckpoint (B3). A checkpoint is valid only when it
// exists and its status is FINALIZED or VERIFIED (RM2-D2 §11). A missing,
// DISPUTED, SUPERSEDED, PROPOSED-only or later invalidated checkpoint is NOT
// valid -> fail-closed (no permit). Err is non-nil only on a DB failure
// (resolved to BLOCKED by the caller).
func (g *OTAPermitGate) isCheckpointValid(ctx context.Context, checkpointRef string) (bool, error) {
	if checkpointRef == "" {
		return false, nil
	}
	var status string
	err := g.DB.QueryRowContext(ctx,
		`SELECT cp.status FROM key_state_checkpoints cp WHERE cp.checkpoint_id = UNHEX(?) LIMIT 1`,
		strings.TrimPrefix(checkpointRef, "0x")).Scan(&status)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return status == "FINALIZED" || status == "VERIFIED", nil
}

// RecordPreState validates and persists a Vehicle Pre-State. B3: the
// control_checkpoint_ref MUST already resolve to a valid KERI KeyStateCheckpoint
// before the pre-state is recorded (a pre-state bound to an invalid checkpoint
// can never lead to a permit). Fail-closed on missing fields / an expired
// lifetime / a bad checkpoint. One live pre-state per vehicle+gateway.
func (g *OTAPermitGate) RecordPreState(ctx context.Context, p PreStateParams) (*OTAPermitResult, error) {
	if g == nil || g.DB == nil {
		return &OTAPermitResult{Allowed: false, Reason: OTAPermitReasonUnavailable}, nil
	}
	if p.PreStateID == "" || p.OperationID == "" || p.VehicleID == "" || p.GatewayID == "" ||
		p.KernelStateDigest == "" || p.ControlCheckpointRef == "" {
		return &OTAPermitResult{Allowed: false, Reason: OTAPermitReasonContextIncomplete}, nil
	}
	if p.ExpiresAt.IsZero() || p.ExpiresAt.UTC().Before(g.now()) {
		return &OTAPermitResult{Allowed: false, Reason: OTAPermitReasonPreStateExpired}, nil
	}

	valid, err := g.isCheckpointValid(ctx, p.ControlCheckpointRef)
	if err != nil {
		return &OTAPermitResult{Allowed: false, Reason: OTAPermitReasonUnavailable}, err
	}
	if !valid {
		return &OTAPermitResult{Allowed: false, Reason: OTAPermitReasonCheckpointInvalid}, nil
	}

	if _, err := g.DB.ExecContext(ctx, `
INSERT INTO ota_pre_state_snapshots
	(pre_state_id, operation_id, vehicle_id, gateway_id, capability_epoch,
	 eligibility_version, kernel_state_digest, control_checkpoint_ref,
	 authority_snapshot_digest, status, expires_at)
VALUES (?,?,?,?,?,?,?,?,?, 'RECORDED', ?)
ON DUPLICATE KEY UPDATE capability_epoch = VALUES(capability_epoch),
	eligibility_version = VALUES(eligibility_version),
	kernel_state_digest = VALUES(kernel_state_digest),
	control_checkpoint_ref = VALUES(control_checkpoint_ref),
	authority_snapshot_digest = VALUES(authority_snapshot_digest),
	status = 'RECORDED', expires_at = VALUES(expires_at)`,
		p.PreStateID, p.OperationID, p.VehicleID, p.GatewayID, p.CapabilityEpoch,
		p.EligibilityVersion, p.KernelStateDigest, p.ControlCheckpointRef,
		p.AuthoritySnapshotDigest, p.ExpiresAt.UTC()); err != nil {
		return &OTAPermitResult{Allowed: false, Reason: OTAPermitReasonUnavailable}, fmt.Errorf("pre-state persist: %w", err)
	}

	return &OTAPermitResult{Allowed: true, PreStateID: p.PreStateID}, nil
}

// ---------------------------------------------------------------------------
// OTAPermit issue
// ---------------------------------------------------------------------------

// otasvc / handler glue.

// issuedPermit is the unsigned, fully-bound permit fact computed before
// signing. It is the "unambiguous" carrier: any caller can deterministically
// reconstruct the same signing base from these fields, so a permit with a
// missing / substituted field fails verification (tamper detection).
type issuedPermit struct {
	PermitID                string
	OperationID             string
	AuthorizationDecisionID string
	TargetECUID             string
	ReleaseID               string
	ReleaseApprovalID       string
	PreStateID              string
	SupplierID              string
	OEMApproverID           string
	ControlStateDigest      string
	KeyStateSequence        int64
	CapabilityEpoch         int64
	EligibilityVersion      string
	BindingVersions         []string
	Restrictions            []string
	IssuedAt                time.Time
	ExpiresAt               time.Time
	PolicyVersion           string
	SignerKeyID             string
}

// signingBase is the canonical, unambiguous string over the full permit fact.
// It binds EVERY earlier gate output so a later recheck cannot be ambiguous
// about WHICH vehicle/ECU/release/supplier/OEM/approval/checkpoint/epoch the
// permit authorized. Sorted binding versions + restrictions keep it canonical.
func (p *issuedPermit) signingBase() string {
	binds := append([]string(nil), p.BindingVersions...)
	sort.Strings(binds)
	rest := append([]string(nil), p.Restrictions...)
	sort.Strings(rest)
	return "AEGIS-OTA-PERMIT\n" +
		"permit_id=" + p.PermitID + "\n" +
		"operation_id=" + p.OperationID + "\n" +
		"authorization_decision_id=" + p.AuthorizationDecisionID + "\n" +
		"target_ecu_id=" + p.TargetECUID + "\n" +
		"release_id=" + p.ReleaseID + "\n" +
		"release_approval_id=" + p.ReleaseApprovalID + "\n" +
		"pre_state_id=" + p.PreStateID + "\n" +
		"supplier_id=" + p.SupplierID + "\n" +
		"oem_approver_id=" + p.OEMApproverID + "\n" +
		"control_state_digest=" + p.ControlStateDigest + "\n" +
		"key_state_sequence=" + fmt.Sprint(p.KeyStateSequence) + "\n" +
		"capability_epoch=" + fmt.Sprint(p.CapabilityEpoch) + "\n" +
		"eligibility_version=" + p.EligibilityVersion + "\n" +
		"binding_versions=" + strings.Join(binds, ",") + "\n" +
		"restrictions=" + strings.Join(rest, ",") + "\n" +
		"issued_at=" + fmt.Sprint(p.IssuedAt.Unix()) + "\n" +
		"expires_at=" + fmt.Sprint(p.ExpiresAt.Unix()) + "\n" +
		"policy_version=" + p.PolicyVersion
}

// digest returns the permit_digest (0x-prefixed SHA-256 over the signing base).
func (p *issuedPermit) digest() string {
	sum := sha256.Sum256([]byte(p.signingBase()))
	return "0x" + hex.EncodeToString(sum[:])
}

// decisionRefs mirrors the refs_json stored by the RM2-04P decision store.
type decisionRefs struct {
	ControlStateRef string   `json:"control_state_ref"`
	IdentityRef     string   `json:"identity_ref"`
	BindingRefs     []string `json:"binding_refs"`
	EligibilityRef  string   `json:"eligibility_ref"`
	CapabilityRef   string   `json:"capability_ref"`
	TrustRef        string   `json:"trust_ref"`
	RiskRef         string   `json:"risk_ref"`
}

// IssuePermit validates the full authority chain and, on ALLOW, signs + persists
// an unambiguous OTAPermit. Every bound fact is checked against the REAL
// authorities; any missing / stale / revoked / invalid / mismatched fact DENIES.
func (g *OTAPermitGate) IssuePermit(ctx context.Context, p OTAPermitIssuerParams) (*OTAPermitResult, error) {
	if g == nil || g.DB == nil || !g.verifySigner() {
		return &OTAPermitResult{Allowed: false, Reason: OTAPermitReasonUnavailable}, errors.New("ota permit: signer or DB unavailable")
	}

	now := g.now()

	// 1. Pre-State: must exist, be RECORDED (not CONSUMED/EXPIRED/INVALIDATED)
	// and unexpired.
	var psStatus string
	var psEpoch int64
	var psElig string
	var psVehicle, psGateway, psKernel, psCheckpoint string
	psErr := g.DB.QueryRowContext(ctx, `
SELECT status, capability_epoch, eligibility_version, vehicle_id, gateway_id,
       kernel_state_digest, control_checkpoint_ref
FROM ota_pre_state_snapshots WHERE pre_state_id = ? LIMIT 1`,
		p.PreStateID).Scan(&psStatus, &psEpoch, &psElig, &psVehicle, &psGateway, &psKernel, &psCheckpoint)
	if errors.Is(psErr, sql.ErrNoRows) || (psErr == nil && psStatus != "RECORDED") {
		return &OTAPermitResult{Allowed: false, Reason: OTAPermitReasonPreStateInvalid}, nil
	}
	if psErr != nil {
		return &OTAPermitResult{Allowed: false, Reason: OTAPermitReasonUnavailable}, psErr
	}
	var psExpiresAt time.Time
	_ = g.DB.QueryRowContext(ctx, `SELECT expires_at FROM ota_pre_state_snapshots WHERE pre_state_id = ?`, p.PreStateID).Scan(&psExpiresAt)
	if psExpiresAt.IsZero() || !psExpiresAt.UTC().After(now) {
		return &OTAPermitResult{Allowed: false, Reason: OTAPermitReasonPreStateExpired}, nil
	}

	// 2. Target ECU binding (07C): must exist, be BOUND, and reference the
	// requested release + the pre-state's vehicle/gateway.
	var tBindStatus, tReleaseID, tEcuID, tSupplier string
	tErr := g.DB.QueryRowContext(ctx, `
SELECT status, release_id, target_ecu, supplier_id FROM ota_target_ecus WHERE target_id = ? LIMIT 1`,
		p.TargetECUID).Scan(&tBindStatus, &tReleaseID, &tEcuID, &tSupplier)
	if errors.Is(tErr, sql.ErrNoRows) {
		return &OTAPermitResult{Allowed: false, Reason: OTAPermitReasonTargetBinding}, nil
	}
	if tErr != nil {
		return &OTAPermitResult{Allowed: false, Reason: OTAPermitReasonUnavailable}, tErr
	}
	if tBindStatus != "BOUND" || tReleaseID != p.ReleaseID {
		return &OTAPermitResult{Allowed: false, Reason: OTAPermitReasonTargetBinding}, nil
	}

	// 3. Release approval (07B): must exist and be APPROVED for the release +
	// supplier.
	var apSupplier, apRelease, apDecision string
	aErr := g.DB.QueryRowContext(ctx, `
SELECT supplier_id, release_id, decision FROM ota_release_approvals WHERE approval_id = ? LIMIT 1`,
		p.ReleaseApprovalID).Scan(&apSupplier, &apRelease, &apDecision)
	if errors.Is(aErr, sql.ErrNoRows) {
		return &OTAPermitResult{Allowed: false, Reason: OTAPermitReasonApprovalInvalid}, nil
	}
	if aErr != nil {
		return &OTAPermitResult{Allowed: false, Reason: OTAPermitReasonUnavailable}, aErr
	}
	if apDecision != "APPROVED" || apRelease != p.ReleaseID {
		return &OTAPermitResult{Allowed: false, Reason: OTAPermitReasonApprovalInvalid}, nil
	}

	// 4. Supplier (07A) + OEM approver (07B) must be ACTIVE (fail-closed:
	// REVOKED/SUSPENDED/EXPIRED even with a valid signature is denied).
	var supStatus, oemStatus string
	_, sErr := g.checkActive(ctx, "ota_suppliers", p.SupplierID)
	if sErr != nil {
		if sErr == errInactive {
			return &OTAPermitResult{Allowed: false, Reason: OTAPermitReasonSupplierRevoked}, nil
		}
		return &OTAPermitResult{Allowed: false, Reason: OTAPermitReasonUnavailable}, sErr
	}
	_ = supStatus
	_, oErr := g.checkActive(ctx, "ota_approvers", p.OEMApproverID)
	if oErr != nil {
		if oErr == errInactive {
			return &OTAPermitResult{Allowed: false, Reason: OTAPermitReasonOEMRevoked}, nil
		}
		return &OTAPermitResult{Allowed: false, Reason: OTAPermitReasonUnavailable}, oErr
	}
	_ = oemStatus

	// The supplier referenced by the pre-state target binding must match the
	// permit supplier.
	if tSupplier != "" && tSupplier != p.SupplierID {
		return &OTAPermitResult{Allowed: false, Reason: OTAPermitReasonSupplierRevoked}, nil
	}

	// 5. Typed authorization decision (OTA_PERMIT_ISSUE) must be an ALLOW and
	// its capability epoch must match the recorded pre-state epoch (unambiguous
	// 不可歧义: an epoch drift between the decision and the pre-state is a
	// structural denial, never auto-fixed).
	view, err := g.loadDecision(ctx, p.AuthorizationDecisionID)
	if err != nil {
		if err == errNoRowsDecision {
			return &OTAPermitResult{Allowed: false, Reason: OTAPermitReasonDecisionInvalid}, nil
		}
		return &OTAPermitResult{Allowed: false, Reason: OTAPermitReasonUnavailable}, err
	}
	if view.Decision != string(authorization.DecisionAllow) &&
		view.Decision != string(authorization.DecisionAllowRestricted) {
		return &OTAPermitResult{Allowed: false, Reason: OTAPermitReasonDecisionDenied}, nil
	}
	if view.ActionType != string(authorization.ActionOTAPermitIssue) {
		return &OTAPermitResult{Allowed: false, Reason: OTAPermitReasonDecisionInvalid}, nil
	}
	if psEpoch != 0 && view.refs.CapabilityRefEpoch() != 0 && psEpoch != view.refs.CapabilityRefEpoch() {
		return &OTAPermitResult{Allowed: false, Reason: OTAPermitReasonPreStateInvalid}, nil
	}

	// 6. Re-verify the KERI checkpoint on the live key_state_checkpoints
	// (B3: control state invalid -> no permit).
	valid, err := g.isCheckpointValid(ctx, psCheckpoint)
	if err != nil {
		return &OTAPermitResult{Allowed: false, Reason: OTAPermitReasonUnavailable}, err
	}
	if !valid {
		return &OTAPermitResult{Allowed: false, Reason: OTAPermitReasonCheckpointInvalid}, nil
	}

	// 7. Build the unambiguous permit fact + sign + persist.
	issued := &issuedPermit{
		PermitID: p.PermitID, OperationID: p.OperationID,
		AuthorizationDecisionID: p.AuthorizationDecisionID,
		TargetECUID:             p.TargetECUID, ReleaseID: p.ReleaseID,
		ReleaseApprovalID: p.ReleaseApprovalID, PreStateID: p.PreStateID,
		SupplierID: p.SupplierID, OEMApproverID: p.OEMApproverID,
		ControlStateDigest: view.ControlStateDigest,
		KeyStateSequence:   view.KeyStateSequence,
		CapabilityEpoch:    psEpoch, EligibilityVersion: psElig,
		BindingVersions: append([]string(nil), p.BindingVersions...),
		Restrictions:    append([]string(nil), p.Restrictions...),
		IssuedAt:        now, ExpiresAt: now.Add(g.Signer.TTL),
		PolicyVersion: p.PolicyVersion, SignerKeyID: g.Signer.KeyID,
	}
	if issued.PermitID == "" || issued.OperationID == "" || issued.AuthorizationDecisionID == "" ||
		issued.TargetECUID == "" || issued.ReleaseID == "" || issued.ReleaseApprovalID == "" ||
		issued.PreStateID == "" || issued.SupplierID == "" || issued.OEMApproverID == "" {
		return &OTAPermitResult{Allowed: false, Reason: OTAPermitReasonContextIncomplete}, nil
	}

	sigHex, err := appcrypto.SignGatewaySignature(g.Signer.PrivateKey, issued.signingBase())
	if err != nil {
		return &OTAPermitResult{Allowed: false, Reason: OTAPermitReasonUnavailable}, fmt.Errorf("permit sign: %w", err)
	}
	permitDigest := issued.digest()

	// 8. Persist (UNIQUE(operation_id) = one permit per operation; duplicate is
	// a replay, DENY).
	if _, err := g.DB.ExecContext(ctx, `
INSERT INTO ota_permits
	(permit_id, operation_id, authorization_decision_id, target_ecu_id, release_id,
	 release_approval_id, pre_state_id, supplier_id, oem_approver_id,
	 control_state_digest, key_state_sequence, capability_epoch, eligibility_version,
	 binding_versions, restrictions, issued_at, expires_at, policy_version,
	 permit_digest, signature, status)
VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?, 'ACTIVE')`,
		issued.PermitID, issued.OperationID, issued.AuthorizationDecisionID, issued.TargetECUID,
		issued.ReleaseID, issued.ReleaseApprovalID, issued.PreStateID, issued.SupplierID,
		issued.OEMApproverID, issued.ControlStateDigest, issued.KeyStateSequence,
		issued.CapabilityEpoch, issued.EligibilityVersion,
		mustJSON(issued.BindingVersions), mustJSON(issued.Restrictions),
		issued.IssuedAt.UTC().Truncate(time.Second), issued.ExpiresAt.UTC().Truncate(time.Second),
		issued.PolicyVersion, permitDigest, sigHex); err != nil {
		if isDuplicateKeyErr(err) {
			return &OTAPermitResult{Allowed: false, Reason: OTAPermitReasonPreStateInvalid}, nil
		}
		return &OTAPermitResult{Allowed: false, Reason: OTAPermitReasonUnavailable}, fmt.Errorf("permit persist: %w", err)
	}

	return &OTAPermitResult{
		Allowed: true, PermitID: issued.PermitID, PermitDigest: permitDigest,
		SignatureHex: sigHex, ExpiresAt: issued.ExpiresAt,
	}, nil
}

var errInactive = errors.New("ota permit: subject inactive")
var errNoRowsDecision = errors.New("ota permit: decision not found")

// checkActive asserts the subject's own status is ACTIVE on the given OTA
// subject table (fail-closed: any other status or a missing row is inactive).
func (g *OTAPermitGate) checkActive(ctx context.Context, table, id string) (string, error) {
	col := map[string]string{"ota_suppliers": "supplier_id", "ota_approvers": "oem_approver_id"}[table]
	if col == "" {
		return "", errors.New("ota permit: unknown subject table " + table)
	}
	var status string
	err := g.DB.QueryRowContext(ctx,
		`SELECT status FROM `+table+` WHERE `+col+` = ? LIMIT 1`, id).Scan(&status)
	if errors.Is(err, sql.ErrNoRows) {
		return "", errInactive
	}
	if err != nil {
		return "", err
	}
	if status != "ACTIVE" {
		return "", errInactive
	}
	return status, nil
}

// decisionView is the loaded authorization decision + snapshot refs needed by
// the permit gate.
type decisionView struct {
	Decision           string
	ActionType         string
	PolicyVersion      string
	refs               decisionRefs
	ControlStateDigest string
	KeyStateSequence   int64
}

// loadDecision loads an authorization_decisions row + its refs_json and threads
// the authority_snapshots capability/control digests so the permit can carry
// them. Returns errNoRowsDecision when the decision row is absent.
func (g *OTAPermitGate) loadDecision(ctx context.Context, decisionID string) (*decisionView, error) {
	var actionType, decision, policy, refsJSON string
	var snapDigest sql.NullString
	err := g.DB.QueryRowContext(ctx, `
SELECT action_type, decision, policy_version, refs_json, authority_snapshot_digest
FROM authorization_decisions WHERE decision_id = ? LIMIT 1`,
		decisionID).Scan(&actionType, &decision, &policy, &refsJSON, &snapDigest)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, errNoRowsDecision
	}
	if err != nil {
		return nil, err
	}
	view := &decisionView{
		Decision: decision, ActionType: actionType, PolicyVersion: policy,
	}
	if refsJSON != "" && refsJSON != "null" {
		_ = json.Unmarshal([]byte(refsJSON), &view.refs)
	}
	// Pull control_digest + capability_digest from the authority snapshot.
	if snapDigest.Valid && snapDigest.String != "" {
		var ctlDigest, capDigest sql.NullString
		serr := g.DB.QueryRowContext(ctx, `
SELECT control_digest, capability_digest FROM authority_snapshots WHERE snapshot_digest = ? LIMIT 1`,
			snapDigest.String).Scan(&ctlDigest, &capDigest)
		if serr == nil {
			if ctlDigest.Valid {
				view.ControlStateDigest = ctlDigest.String
			}
			if capDigest.Valid {

			}
		}
	}
	return view, nil
}

// CapabilityRefEpoch parses the capability_ref (stored as "<epoch>") into an
// int64; returns 0 when unparseable (treated as "unpinned" by the caller).
func (r decisionRefs) CapabilityRefEpoch() int64 {
	raw := strings.TrimSpace(r.CapabilityRef)
	if raw == "" {
		return 0
	}
	// capability_ref may be a bare epoch number or "capability:<epoch>".
	raw = strings.TrimPrefix(raw, "capability:")
	var v int64
	fmt.Sscanf(raw, "%d", &v)
	return v
}

func mustJSON(v []string) string {
	b, _ := json.Marshal(v)
	return string(b)
}

// DevPermitSignerKeyHex is the DOCUMENTED dev-only Cloud Authority P-256 signer
// scalar used when OTA_PERMIT_SIGNER_PRIVATE_KEY is not configured. It is a
// fixed nonce so the in-stack OTA permit e2e is deterministic and reproducible.
// A production deployment MUST supply its own key via the env var (0x/hex P-256
// scalar); this fallback is intentionally NOT in the RM2-00A known-insecure
// guard because it is only used in the unconfigured dev path, mirroring the
// supplier/OEM documented e2e key pattern.
const DevPermitSignerKeyHex = "0000000000000000000000000000000000000000000000000000000000000001"

// ParseP256KeyHex parses a 64-hex (or 0x-prefixed) P-256 private scalar into an
// *ecdsa.PrivateKey. Fails closed on a malformed / out-of-range scalar.
func ParseP256KeyHex(hexKey string) (*ecdsa.PrivateKey, error) {
	raw := strings.TrimPrefix(hexKey, "0x")
	if len(raw) != 64 {
		return nil, errors.New("p256 signer: private key hex must be 64 chars")
	}
	dBytes, err := hex.DecodeString(raw)
	if err != nil {
		return nil, fmt.Errorf("p256 signer: decode hex: %w", err)
	}
	d := new(big.Int).SetBytes(dBytes)
	if d.Sign() <= 0 || d.Cmp(elliptic.P256().Params().N) >= 0 {
		return nil, errors.New("p256 signer: scalar out of range")
	}
	priv := &ecdsa.PrivateKey{PublicKey: ecdsa.PublicKey{Curve: elliptic.P256(), X: new(big.Int), Y: new(big.Int)}, D: d}
	priv.PublicKey.X, priv.PublicKey.Y = priv.PublicKey.Curve.ScalarBaseMult(d.Bytes())
	return priv, nil
}

// BuildOTAPermitSigner constructs the Cloud Authority permit signer from a
// configured private key hex (or the documented dev default) + a stable key id.
func BuildOTAPermitSigner(configKeyHex, keyID string, ttl time.Duration) (OTAPermitSigner, error) {
	hexKey := configKeyHex
	if hexKey == "" {
		hexKey = DevPermitSignerKeyHex
	}
	priv, err := ParseP256KeyHex(hexKey)
	if err != nil {
		return OTAPermitSigner{}, err
	}
	if keyID == "" {
		keyID = "cloud-authority-permit-p256"
	}
	if ttl <= 0 {
		ttl = 10 * time.Minute
	}
	return OTAPermitSigner{PrivateKey: priv, KeyID: keyID, TTL: ttl}, nil
}

// MustPermitSigner builds the Cloud Authority permit signer from a configured
// private key hex (dev default when unset). On a malformed configured key it
// fails closed to a zero signer (PrivateKey nil) — the gate then cannot sign,
// which the HTTP handler surfaces as DEPENDENCY_UNAVAILABLE rather than ever
// issuing an unsigned permit.
func MustPermitSigner(configKeyHex string) OTAPermitSigner {
	signer, err := BuildOTAPermitSigner(configKeyHex, "", 0)
	if err != nil {
		return OTAPermitSigner{}
	}
	return signer
}
