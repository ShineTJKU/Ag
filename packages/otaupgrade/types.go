// Package otaupgrade implements the AegisTrust V2.4 OTA governance and
// multi-ECU upgrade foundation (04 §WP6 / 06 V-OTA). Rooted in the V2.4 total
// baseline §18 (Release/Campaign/KeyGrant/UpgradePermit) and §78 (multi-ECU
// dependency graph, atomic update groups, gateway self-update, fleet rollout
// waves, campaign health gate).
//
// It is a pure, deterministic library with no database or chain coupling. It
// is the OFF-CHAIN authority for OTA governance decisions, producing
// deterministic hashes (via aegisdrive/canonical) that can be anchored
// on-chain as cross-subject evidence, and it references aegisdrive/trust
// TrustDecisionSnapshots as the governing trust input for a Release/Campaign/
// Permit (a Permit is never allowed outside the governing decision).
//
// Key invariants the package enforces (fail-closed):
//   - KeyGrant is NOT an independent authorization: a grant is only derivable
//     from an ISSUED UpgradePermit bound to a governing TrustDecisionSnapshot
//     (V2.4 §18.5). No permit -> no key grant.
//   - CEK is a separate cryptographic object from authorization: the existing
//     AES-GCM CEK wrap fields (wrapped_cek, wrap_nonce, wrap_tag) are preserved
//     verbatim by the permit flow, so the legacy AES-GCM delivery path is not
//     broken (PACKAGE_AEAD_THEN_CHUNK CURRENT mode regression).
//   - partial success of a safety-critical atomic group is never directly
//     settled as a trusted vehicle upgrade (V2.4 §78.2).
//   - a fleet rollout wave with critical failures auto-pauses the campaign;
//     the health gate failure stops the next wave (no manual-frontend-only
//     override) (V2.4 §78.5/§78.6).
//   - gateway self-update must never lose the recovery channel, the permit,
//     the execution index or the evidence journal (V2.4 §78.4).
package otaupgrade

// ===========================================================================
// Enumerations (V2.4 status machines)
// ===========================================================================

// CampaignStatus is the UpgradeCampaignAuthorization status machine
// (V2.4 §18.2).
type CampaignStatus string

const (
	CampaignProposed CampaignStatus = "PROPOSED"
	CampaignApproved CampaignStatus = "APPROVED"
	CampaignActive   CampaignStatus = "ACTIVE"
	CampaignPaused   CampaignStatus = "PAUSED"
	CampaignRevoked  CampaignStatus = "REVOKED"
	CampaignExpired  CampaignStatus = "EXPIRED"
	CampaignClosed   CampaignStatus = "CLOSED"
)

// PermitStatus is the UpgradePermit status machine (V2.4 §18.7).
type PermitStatus string

const (
	PermitProposed          PermitStatus = "PROPOSED"
	PermitIssued            PermitStatus = "ISSUED"
	PermitAccepted          PermitStatus = "ACCEPTED"
	PermitExecuting         PermitStatus = "EXECUTING"
	PermitConsumed          PermitStatus = "CONSUMED"
	PermitSettlementPending PermitStatus = "SETTLEMENT_PENDING"
	PermitSettled           PermitStatus = "SETTLED"
	PermitRevoked           PermitStatus = "REVOKED"
	PermitExpired           PermitStatus = "EXPIRED"
	PermitConflicted        PermitStatus = "CONFLICTED"
)

// KeyGrantStatus is the KeyGrantCommitment status machine (V2.4 §18.5/§18.6).
type KeyGrantStatus string

const (
	KeyGrantIssued     KeyGrantStatus = "ISSUED"
	KeyGrantDelivered  KeyGrantStatus = "DELIVERED"
	KeyGrantConsumed   KeyGrantStatus = "CONSUMED"
	KeyGrantExpired    KeyGrantStatus = "EXPIRED"
	KeyGrantRevoked    KeyGrantStatus = "REVOKED"
	KeyGrantConflicted KeyGrantStatus = "CONFLICTED"
)

// SuccessPolicy is the AtomicUpdateGroup settlement policy (V2.4 §78.2).
type SuccessPolicy string

const (
	SuccessAllRequired     SuccessPolicy = "ALL_REQUIRED"
	SuccessQuorum          SuccessPolicy = "QUORUM"
	SuccessPrimaryRequired SuccessPolicy = "PRIMARY_REQUIRED"
)

// UpgradeStage is the VehicleUpgradeTransaction stage machine (V2.4 §78.3).
type UpgradeStage string

const (
	StagePrepare               UpgradeStage = "PREPARE"
	StageValidateDependencies  UpgradeStage = "VALIDATE_DEPENDENCIES"
	StageReserveAllIndices     UpgradeStage = "RESERVE_ALL_INDICES"
	StageDownloadVerify        UpgradeStage = "DOWNLOAD_VERIFY"
	StageFlashGroups           UpgradeStage = "FLASH_GROUPS"
	StageRebootGroups          UpgradeStage = "REBOOT_GROUPS"
	StageCollectAttestations   UpgradeStage = "COLLECT_ATTESTATIONS"
	StageValidateVersionVector UpgradeStage = "VALIDATE_VERSION_VECTOR"
	StageCommitVehicleState    UpgradeStage = "COMMIT_VEHICLE_STATE"
)

// FailureBranch is the upgrade transaction failure outcome (V2.4 §78.3).
type FailureBranch string

const (
	FailureSafeAbort               FailureBranch = "SAFE_ABORT"
	FailureRollbackGroup           FailureBranch = "ROLLBACK_GROUP"
	FailureCompleteCurrentGroup    FailureBranch = "COMPLETE_CURRENT_GROUP_THEN_STOP"
	FailureRecoveryRequired        FailureBranch = "RECOVERY_REQUIRED"
	FailurePartialStateQuarantined FailureBranch = "PARTIAL_STATE_QUARANTINED"
)

// WaveStatus is the FleetRolloutWave status machine (V2.4 §78.5).
type WaveStatus string

const (
	WavePlanned   WaveStatus = "PLANNED"
	WaveActive    WaveStatus = "ACTIVE"
	WaveObserving WaveStatus = "OBSERVING"
	WavePassed    WaveStatus = "PASSED"
	WavePaused    WaveStatus = "PAUSED"
	WaveFailed    WaveStatus = "FAILED"
	WaveClosed    WaveStatus = "CLOSED"
)

// HealthVerdict is the CampaignHealthGate decision (V2.4 §78.6).
type HealthVerdict string

const (
	HealthPass  HealthVerdict = "PASS"
	HealthPause HealthVerdict = "PAUSE"
	HealthFail  HealthVerdict = "FAIL"
)

// EcuExecStatus is a per-ECU execution outcome inside an upgrade transaction.
type EcuExecStatus string

const (
	EcuSucceeded   EcuExecStatus = "SUCCEEDED"
	EcuFailed      EcuExecStatus = "FAILED"
	EcuRolledBack  EcuExecStatus = "ROLLED_BACK"
	EcuQuarantined EcuExecStatus = "QUARANTINED"
	EcuSkipped     EcuExecStatus = "SKIPPED"
	EcuPending     EcuExecStatus = "PENDING"
)

// EncryptScope mirrors ReleaseCryptoCommitment.encryption_scope
// (V2.4 §18.4): PACKAGE (CURRENT AES-GCM mode) or CHUNK (TARGET profile).
type EncryptScope string

const (
	ScopePackage EncryptScope = "PACKAGE"
	ScopeChunk   EncryptScope = "CHUNK"
)
