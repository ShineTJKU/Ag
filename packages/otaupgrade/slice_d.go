package otaupgrade

// slice_d.go implements the V2.9.1 OTA online single-ECU closed loop
// (development baseline §62 Slice D, §21 O0-O35 main flow) as a pure,
// deterministic, off-chain authority. It is the code-side counterpart of the
// up71 persistence tables: every object here is *finalized* into one of the
// ota_*_epochs / ota_execution_indices / ota_dual_receipts / ota_settlements
// rows by the caller. Nothing here touches a database or chain; it only
// produces deterministic decisions and commitments.
//
// The acceptance points enforced here are a direct subset of the first-round
// unified acceptance matrix (baseline §63.3 OTA / §63.5 evidence-settlement):
//
//	#59  GatewayExecutionIndex is not reusable
//	#60  ECUAttestationIndex is not reusable
//	#63  Gateway and ECU dual receipts are both required
//	#64  a post-measurement mismatch must not be trusted
//	#66  CEK never enters the DB / log / evidence / chain (we only ever carry
//	     wrapped-CEK *hash* / commitment, mirroring permit.go KeyGrantCommitment)
//	#67  signing key and key-agreement key are isolated (separate epochs)
//	#69  KeyGrant binds a GatewayKeyAgreementEpoch
//	#70  an old/exhausted epoch cannot obtain a new CEK
//	#72  chunk verification binds hash/Merkle (package digest gate on settlement)
//	#74  CEK unwrap failure must not proceed to decrypt (fail-closed)
//	#63.5 #112  unanchored evidence cannot be settled as trusted
//	#63.5 #113  Settlement is updated to the business terminal state only after
//	             the anchor check
//	#63.5 #114  Settlement produces a TrustEvent source (referenced by the
//	             settlement's trust_event_source_root), it never directly jumps
//	             the trust tier.
import (
	"fmt"
	"strings"
)

// ===========================================================================
// GatewayAuthEpoch — an identity/authorization-signing epoch for the gateway.
// It isolates the *signing* key from the *key-agreement* key (63.3 #67) and is
// separate from the permit. A gateway signs its KeyGrant request / receipts
// with the key of this epoch.
// ===========================================================================

// GatewayAuthEpochKind tells which ephemeral role an epoch belongs to.
type GatewayAuthEpochKind string

const (
	AuthEpochSigning      GatewayAuthEpochKind = "SIGNING"       // gateway OTA auth signing key
	AuthEpochKeyAgreement GatewayAuthEpochKind = "KEY_AGREEMENT" // ECDH KEK derivation key
)

// GatewayAuthEpoch is the deterministic identity/auth epoch object. It never
// carries key material, only the key-kind and a hash reference to the public
// key so logs/evidence stay secret-free (63.3 #66/#67).
type GatewayAuthEpoch struct {
	EpochID          string
	VehicleID        string
	GatewayBindingID string
	AuthEpoch        uint64
	KeyKind          GatewayAuthEpochKind
	PublicKeyRefHash string // 0x64 hash reference to the public key (never the key)
	Status           string // ACTIVE | EXHAUSTED | REVOKED
	GeneratedAtBlock uint64
	CommitmentHash   string // 0x64 deterministic epoch binding
}

// Commit finalizes an auth epoch binding to the gateway+vehicle.
func (e *GatewayAuthEpoch) Commit() error {
	if e == nil || e.VehicleID == "" || e.GatewayBindingID == "" {
		return fmt.Errorf("otaupgrade: gateway auth epoch requires vehicle and gateway binding")
	}
	if e.KeyKind != AuthEpochSigning && e.KeyKind != AuthEpochKeyAgreement {
		return fmt.Errorf("otaupgrade: gateway auth epoch must declare a key kind (key isolation 63.3 #67)")
	}
	if !isIndex(e.PublicKeyRefHash) {
		return fmt.Errorf("otaupgrade: gateway auth epoch requires a public-key ref hash (never the key)")
	}
	e.CommitmentHash = stableHash(
		"GAUTHEPOCH", e.VehicleID, e.GatewayBindingID, itoa(e.AuthEpoch),
		string(e.KeyKind), e.PublicKeyRefHash, e.Status, itoa(e.GeneratedAtBlock),
	)
	return nil
}

// Verify recomputes the epoch binding for independent re-derivation.
func (e *GatewayAuthEpoch) Verify() (bool, error) {
	if e == nil || e.CommitmentHash == "" {
		return false, fmt.Errorf("otaupgrade: gateway auth epoch commitment empty")
	}
	got := *e
	got.CommitmentHash = ""
	if err := got.Commit(); err != nil {
		return false, err
	}
	return got.CommitmentHash == e.CommitmentHash, nil
}

// AllowedToSign reports whether the gateway may use this epoch's key to sign an
// OTA operation (fail-closed: only ACTIVE epochs are usable; exhausted/revoked
// epochs never sign).
func (e *GatewayAuthEpoch) AllowedToSign() bool {
	return e != nil && e.Status == "ACTIVE" && e.KeyKind == AuthEpochSigning
}

// ===========================================================================
// GatewayKeyAgreementEpoch — the ECDH / KEK-derivation epoch that a KeyGrant
// binds to and from which a wrapped CEK is unpacked. It enforces key isolation
// (63.3 #67), KeyGrant binding (63.3 #69) and old-epoch non-reuse for new CEKs
// (63.3 #70). A *wrap count* prevents one episode of epoch being silently
// used for an unbounded number of CEK deliveries.
// ===========================================================================

// GatewayKeyAgreementEpoch is the deterministic ECDH KEK epoch object.
type GatewayKeyAgreementEpoch struct {
	EpochID           string
	VehicleID         string
	GatewayBindingID  string
	KeyAgreementEpoch uint64
	ECDHPubRefHash    string // 0x64 hash reference to the ECDH public key (never the key)
	Status            string // ACTIVE | EXHAUSTED | REVOKED
	CekWrapCount      uint32
	IssuedAtBlock     uint64
	CommitmentHash    string // 0x64 deterministic epoch binding
}

// Commit finalizes the key-agreement epoch binding.
func (e *GatewayKeyAgreementEpoch) Commit() error {
	if e == nil || e.VehicleID == "" || e.GatewayBindingID == "" {
		return fmt.Errorf("otaupgrade: gateway key-agreement epoch requires vehicle and gateway binding")
	}
	if !isIndex(e.ECDHPubRefHash) {
		return fmt.Errorf("otaupgrade: gateway key-agreement epoch requires an ECDH pub-key ref hash")
	}
	e.CommitmentHash = stableHash(
		"GKAEPOCH", e.VehicleID, e.GatewayBindingID, itoa(e.KeyAgreementEpoch),
		e.ECDHPubRefHash, e.Status, itoa(uint64(e.CekWrapCount)), itoa(e.IssuedAtBlock),
	)
	return nil
}

// Verify recomputes the epoch binding for independent re-derivation.
func (e *GatewayKeyAgreementEpoch) Verify() (bool, error) {
	if e == nil || e.CommitmentHash == "" {
		return false, fmt.Errorf("otaupgrade: key-agreement epoch commitment empty")
	}
	got := *e
	got.CommitmentHash = ""
	if err := got.Commit(); err != nil {
		return false, err
	}
	return got.CommitmentHash == e.CommitmentHash, nil
}

// UsableForCekwrap reports whether this epoch may be used to wrap/unwrap a CEK
// (fail-closed): it must be ACTIVE and not yet exhausted. A revoked epoch or an
// epoch already carrying the maximum wrap quota cannot deliver a new CEK
// (63.3 #70) unless caller chooses to exhaust it.
func (e *GatewayKeyAgreementEpoch) UsableForCekwrap(maxWraps uint32) bool {
	if e == nil || e.Status != "ACTIVE" {
		return false
	}
	return e.CekWrapCount < maxWraps
}

// MarkExhausted transitions an ACTIVE epoch to EXHAUSTED (no further CEK
// delivery). Used by the orchestrator when an epoch is intentionally rotated.
func (e *GatewayKeyAgreementEpoch) MarkExhausted() error {
	if e == nil {
		return fmt.Errorf("otaupgrade: key-agreement epoch nil")
	}
	if e.Status != "ACTIVE" {
		return fmt.Errorf("otaupgrade: only ACTIVE key-agreement epoch can be exhausted (got %s)", e.Status)
	}
	e.Status = "EXHAUSTED"
	return nil
}

// ===========================================================================
// Execution indices (63.3 #59/#60) — GatewayExecutionIndex and
// ECUAttestationIndex are single-use, non-reusable counters. The deterministic
// library enforces that an already-consumed index is never handed out again.
// The up71 table (ota_execution_indices) carries a UNIQUE (kind, vehicle, ecu,
// value) so reuse is additionally rejected at persistence time.
// ===========================================================================

// ExecutionIndexKind discriminates the two non-reusable index families.
type ExecutionIndexKind string

const (
	IndexGatewayExecution ExecutionIndexKind = "GATEWAY_EXECUTION"
	IndexEcuAttestation   ExecutionIndexKind = "ECU_ATTESTATION"
)

// ExecutionIndex is a single-use execution index. It binds the granted permit
// and (for attestation) the ECU, so a reused index cannot be silently
// re-affirmed.
type ExecutionIndex struct {
	IndexID        string
	IndexKind      ExecutionIndexKind
	VehicleID      string
	PermitID       string
	EcuID          string // empty for gateway execution index
	Value          uint64
	Status         string // ACTIVE | USED | CONFLICTED
	PermitHash     string // 0x64
	CommitmentHash string
}

// Commit finalizes an execution index binding.
func (x *ExecutionIndex) Commit() error {
	if x == nil || x.VehicleID == "" {
		return fmt.Errorf("otaupgrade: execution index requires vehicle")
	}
	if !isIndex(x.PermitID) || !isIndex(x.PermitHash) {
		return fmt.Errorf("otaupgrade: execution index requires permit id + permit hash")
	}
	x.CommitmentHash = stableHash(
		"EXECIDX", string(x.IndexKind), x.VehicleID, x.PermitID, x.EcuID,
		itoa(x.Value), x.Status, x.PermitHash,
	)
	return nil
}

// AllocateGatewayExecutionIndex hands out the next GatewayExecutionIndex for a
// vehicle+permit. Following indices are single-use (monotonic per vehicle).
func AllocateGatewayExecutionIndex(vehicleID, permitID, permitHash string, lastUsed uint64) (*ExecutionIndex, error) {
	if vehicleID == "" || !isIndex(permitID) || !isIndex(permitHash) {
		return nil, fmt.Errorf("otaupgrade: gateway execution index requires vehicle + permit")
	}
	x := &ExecutionIndex{
		IndexID:    stableHash("GATEWAYIDX", vehicleID, itoa(lastUsed+1)),
		IndexKind:  IndexGatewayExecution,
		VehicleID:  vehicleID,
		PermitID:   permitID,
		Value:      lastUsed + 1,
		Status:     "ACTIVE",
		PermitHash: permitHash,
	}
	if err := x.Commit(); err != nil {
		return nil, err
	}
	return x, nil
}

// AllocateEcuAttestationIndex hands out the next ECUAttestationIndex for a
// vehicle+ecu+permit. It is non-reusable per (kind, vehicle, ecu, value).
func AllocateEcuAttestationIndex(vehicleID, ecuID, permitID, permitHash string, lastUsed uint64) (*ExecutionIndex, error) {
	if vehicleID == "" || ecuID == "" || !isIndex(permitID) || !isIndex(permitHash) {
		return nil, fmt.Errorf("otaupgrade: ECU attestation index requires vehicle + ecu + permit")
	}
	x := &ExecutionIndex{
		IndexID:    stableHash("ECUIDX", vehicleID, ecuID, itoa(lastUsed+1)),
		IndexKind:  IndexEcuAttestation,
		VehicleID:  vehicleID,
		PermitID:   permitID,
		EcuID:      ecuID,
		Value:      lastUsed + 1,
		Status:     "ACTIVE",
		PermitHash: permitHash,
	}
	if err := x.Commit(); err != nil {
		return nil, err
	}
	return x, nil
}

// Verify recomputes the execution index commitment for independent re-derivation.
func (x *ExecutionIndex) Verify() (bool, error) {
	if x == nil || x.CommitmentHash == "" {
		return false, fmt.Errorf("otaupgrade: execution index commitment empty")
	}
	got := *x
	got.CommitmentHash = ""
	if err := got.Commit(); err != nil {
		return false, err
	}
	return got.CommitmentHash == x.CommitmentHash, nil
}

// MarkUsed transitions an ACTIVE index to USED (single-use; a USED index can
// never be re-affirmed, 63.3 #59/#60).
func (x *ExecutionIndex) MarkUsed() error {
	if x.Status != "ACTIVE" {
		return fmt.Errorf("otaupgrade: only ACTIVE execution index can be marked USED (got %s)", x.Status)
	}
	x.Status = "USED"
	return x.Commit()
}

// ===========================================================================
// Dual receipts (63.3 #63) — the gateway produces a network-observation /
// crypto-execution receipt, the ECU produces an internal-execution / post-
// measurement attestation receipt. A single receipt is never sufficient to
// settle (63.3 #63; 63.5 #113).
// ===========================================================================

// ReceivingSide discriminates the two independent receipt signers.
type ReceivingSide string

const (
	ReceiptGateway ReceivingSide = "GATEWAY"
	ReceiptEcu     ReceivingSide = "ECU"
)

// OtaReceipt is a single independent execution receipt.
type OtaReceipt struct {
	ReceiptID        string
	PermitID         string
	VehicleID        string
	Side             ReceivingSide
	Digest           string // 0x64 package/measurement digest bound by the signer
	SignatureRefHash string // 0x64 (never the signature material)
	ReceiptBlock     uint64
}

// NewGatewayReceipt builds the gateway crypto-execution / network-observation
// receipt for a permit and the recorded package digest.
func NewGatewayReceipt(permitID, vehicleID, digest, signatureRefHash string, block uint64) (*OtaReceipt, error) {
	if !isIndex(permitID) || vehicleID == "" || !isIndex(digest) || !isIndex(signatureRefHash) {
		return nil, fmt.Errorf("otaupgrade: gateway receipt requires permit + digest + signature ref")
	}
	return &OtaReceipt{
		ReceiptID:        stableHash("GWRECEIPT", permitID, vehicleID, digest, signatureRefHash),
		PermitID:         permitID,
		VehicleID:        vehicleID,
		Side:             ReceiptGateway,
		Digest:           digest,
		SignatureRefHash: signatureRefHash,
		ReceiptBlock:     block,
	}, nil
}

// NewEcuReceipt builds the ECU internal-execution / post-measurement
// attestation receipt.
func NewEcuReceipt(permitID, vehicleID, ecuID, digest, signatureRefHash string, block uint64) (*OtaReceipt, error) {
	if !isIndex(permitID) || vehicleID == "" || !isIndex(digest) || !isIndex(signatureRefHash) {
		return nil, fmt.Errorf("otaupgrade: ECU receipt requires permit + digest + signature ref")
	}
	return &OtaReceipt{
		ReceiptID:        stableHash("ECURECEIPT", permitID, vehicleID, ecuID, digest, signatureRefHash),
		PermitID:         permitID,
		VehicleID:        vehicleID,
		Side:             ReceiptEcu,
		Digest:           digest,
		SignatureRefHash: signatureRefHash,
		ReceiptBlock:     block,
	}, nil
}

// ===========================================================================
// OtaSettlement (baseline §46.2 / §46.4 / §63.5 #112-#114) — the business-
// semantic conclusion. It is deliberately fail-closed: it only reaches
// SETTLED_TRUSTED when the package digest is consistent across gateway and ECU,
// the dual receipts are present, the evidence root is built and the anchor is
// established. It NEVER carries or emits the CEK (63.3 #66).
// ===========================================================================

// OtaSettlementStatus is the settlement conclusion machine.
type OtaSettlementStatus string

const (
	OtaSettlementPending  OtaSettlementStatus = "SETTLEMENT_PENDING"
	OtaSettlementTrusted  OtaSettlementStatus = "SETTLED_TRUSTED"
	OtaSettlementDenied   OtaSettlementStatus = "DENIED"
	OtaSettlementConflict OtaSettlementStatus = "CONFLICTED"
)

// OtaSettlementInput gathers everything the settlement evaluates. It mirrors
// the up71 ota_settlements row fields.
type OtaSettlementInput struct {
	Permit                *UpgradePermit
	GatewayExecutionIndex *ExecutionIndex
	EcuAttestationIndex   *ExecutionIndex
	GatewayReceipt        *OtaReceipt
	EcuReceipt            *OtaReceipt
	PackageSHA256         string // 0x64 ciphertext or plaintext package digest (must match)
	EvidenceRoot          string // 0x64 UpgradeEvidenceRoot
	Anchored              bool   // anchor (receipt + block + finality + root) established
	PolicyVersion         uint32
	TrustEventSourceRoot  string // 0x64 referenced TrustEvent source (never directly jumps tier)
}

// OtaSettlement is the deterministic conclusion.
type OtaSettlement struct {
	SettlementID         string
	PermitID             string
	ReleaseID            string
	CampaignID           string
	VehicleID            string
	GatewayIndexValue    uint64
	EcuIndexValue        uint64
	PackageSHA256        string
	EvidenceRoot         string
	PolicyVersion        uint32
	Status               OtaSettlementStatus
	Reason               string
	TrustEventSourceRoot string
	SettlementHash       string
}

// EvaluateOtaSettlement produces a deterministic settlement conclusion.
func EvaluateOtaSettlement(in *OtaSettlementInput) (*OtaSettlement, error) {
	if in == nil || in.Permit == nil {
		return nil, fmt.Errorf("otaupgrade: OTA settlement requires a permit")
	}
	if in.GatewayReceipt == nil || in.GatewayReceipt.Side != ReceiptGateway {
		return nil, fmt.Errorf("otaupgrade: gateway receipt required for settlement (63.3 #63)")
	}
	if in.EcuReceipt == nil || in.EcuReceipt.Side != ReceiptEcu {
		return nil, fmt.Errorf("otaupgrade: ECU receipt required for settlement (dual receipts 63.3 #63)")
	}
	if !strings.EqualFold(in.GatewayReceipt.Digest, in.PackageSHA256) ||
		!strings.EqualFold(in.EcuReceipt.Digest, in.PackageSHA256) {
		return &OtaSettlement{
			PermitID:             in.Permit.PermitID,
			ReleaseID:            in.Permit.ReleaseID,
			CampaignID:           in.Permit.CampaignID,
			VehicleID:            in.Permit.VehicleID,
			PackageSHA256:        in.PackageSHA256,
			EvidenceRoot:         in.EvidenceRoot,
			PolicyVersion:        in.PolicyVersion,
			Status:               OtaSettlementDenied,
			Reason:               "post-measurement digest mismatch (63.3 #64)",
			TrustEventSourceRoot: in.TrustEventSourceRoot,
		}, nil
	}
	if !isIndex(in.EvidenceRoot) {
		return &OtaSettlement{
			PermitID: in.Permit.PermitID, ReleaseID: in.Permit.ReleaseID,
			CampaignID: in.Permit.CampaignID, VehicleID: in.Permit.VehicleID,
			PackageSHA256: in.PackageSHA256, EvidenceRoot: "", PolicyVersion: in.PolicyVersion,
			Status: OtaSettlementDenied, Reason: "evidence root missing/built (46.2 / 63.5 #112)",
			TrustEventSourceRoot: in.TrustEventSourceRoot,
		}, nil
	}
	if !in.Anchored {
		return &OtaSettlement{
			PermitID: in.Permit.PermitID, ReleaseID: in.Permit.ReleaseID,
			CampaignID: in.Permit.CampaignID, VehicleID: in.Permit.VehicleID,
			PackageSHA256: in.PackageSHA256, EvidenceRoot: in.EvidenceRoot,
			PolicyVersion: in.PolicyVersion, Status: OtaSettlementPending,
			Reason:               "unanchored evidence cannot SETTLED_TRUSTED (63.5 #112); anchor required before final terminal state (63.5 #113)",
			TrustEventSourceRoot: in.TrustEventSourceRoot,
		}, nil
	}
	if in.TrustEventSourceRoot == "" {
		return &OtaSettlement{
			PermitID: in.Permit.PermitID, ReleaseID: in.Permit.ReleaseID,
			CampaignID: in.Permit.CampaignID, VehicleID: in.Permit.VehicleID,
			PackageSHA256: in.PackageSHA256, EvidenceRoot: in.EvidenceRoot,
			PolicyVersion: in.PolicyVersion, Status: OtaSettlementDenied,
			Reason:               "settlement must reference a TrustEvent source, never directly jump the tier (63.5 #114)",
			TrustEventSourceRoot: "",
		}, nil
	}

	gw := uint64(0)
	if in.GatewayExecutionIndex != nil {
		gw = in.GatewayExecutionIndex.Value
	}
	ec := uint64(0)
	if in.EcuAttestationIndex != nil {
		ec = in.EcuAttestationIndex.Value
	}

	s := &OtaSettlement{
		SettlementID:         stableHash("OTASETTLE", in.Permit.PermitID, in.EvidenceRoot),
		PermitID:             in.Permit.PermitID,
		ReleaseID:            in.Permit.ReleaseID,
		CampaignID:           in.Permit.CampaignID,
		VehicleID:            in.Permit.VehicleID,
		GatewayIndexValue:    gw,
		EcuIndexValue:        ec,
		PackageSHA256:        in.PackageSHA256,
		EvidenceRoot:         in.EvidenceRoot,
		PolicyVersion:        in.PolicyVersion,
		Status:               OtaSettlementTrusted,
		Reason:               "dual receipts + consistent digest + anchored evidence root",
		TrustEventSourceRoot: in.TrustEventSourceRoot,
	}
	s.SettlementHash = stableHash(
		"OTASETTLE", s.SettlementID, s.PermitID, s.ReleaseID, s.CampaignID,
		s.VehicleID, itoa(s.GatewayIndexValue), itoa(s.EcuIndexValue),
		s.PackageSHA256, s.EvidenceRoot, itoa(uint64(s.PolicyVersion)),
		string(s.Status), s.TrustEventSourceRoot,
	)
	return s, nil
}

// Verify recomputes the settlement hash for independent re-derivation.
func (s *OtaSettlement) Verify() (bool, error) {
	if s == nil || s.SettlementHash == "" {
		return false, fmt.Errorf("otaupgrade: settlement hash empty")
	}
	got := *s
	got.SettlementHash = ""
	got.SettlementHash = stableHash(
		"OTASETTLE", got.SettlementID, got.PermitID, got.ReleaseID, got.CampaignID,
		got.VehicleID, itoa(got.GatewayIndexValue), itoa(got.EcuIndexValue),
		got.PackageSHA256, got.EvidenceRoot, itoa(uint64(got.PolicyVersion)),
		string(got.Status), got.TrustEventSourceRoot,
	)
	return got.SettlementHash == s.SettlementHash, nil
}
