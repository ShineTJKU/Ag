package otaupgrade

import (
	"strings"
	"testing"
)

// testPermit builds a valid ISSUED UpgradePermit through the public API so the
// Slice D tests exercise the real permit path (not a hand-built struct).
func testPermit(t *testing.T, label string) *UpgradePermit {
	t.Helper()
	allow := lowRiskAllowDecision(t)
	view, err := BuildOtaTrustView(TrustViewPermit, idx(label+"-permit"), idx("releaseA"), idx("campaignA"), allow)
	if err != nil {
		t.Fatalf("BuildOtaTrustView: %v", err)
	}
	iss, err := IssuePermit(&UpgradePermitAuthorize{
		ReleaseID:                        idx("releaseA"),
		CampaignID:                       idx("campaignA"),
		VehicleID:                        idx("vehicle-1"),
		GatewayBindingID:                 idx("gateway-1"),
		TransitionID:                     idx(label + "-transition"),
		TransitionIntentHash:             idx(label + "-intent"),
		ManifestHash:                     idx(label + "-manifest"),
		ReleaseCryptoCommitmentHash:      idx(label + "-commitment"),
		ChunkMerkleRoot:                  idx(label + "-chunkmerkle"),
		ContentKeyIDHash:                 idx(label + "-cek-idhash"),
		RequiredGatewayKeyAgreementEpoch: 7,
		TargetEcuSetRoot:                 idx(label + "-ecus"),
		ExpectedPostStateHash:            idx(label + "-post"),
		GatewayExecutionIndex:            1,
		MaximumAttempts:                  3,
		Identity: &IdentitySnapshot{
			LegitimacySnapshotID: idx(label + "-legit"),
			TrustEventRoot:       idx(label + "-trustroot"),
		},
		View:       view,
		IssueBlock: 1000,
		ValidUntil: 9000,
	}, 5000)
	if err != nil {
		t.Fatalf("IssuePermit: %v", err)
	}
	if err := iss.Permit.Accept(); err != nil {
		t.Fatalf("Accept: %v", err)
	}
	return iss.Permit
}

// Acceptance helper: issuing a valid gateway execution index and consuming it
// then attempting to consume again must fail (63.3 #59).
func TestSliceD_GatewayExecutionIndexNotReusable(t *testing.T) {
	p := testPermit(t, "gwidx")
	x, err := AllocateGatewayExecutionIndex(idx("vehicle-1"), p.PermitID, idx("permit-hash"), 0)
	if err != nil {
		t.Fatalf("allocate: %v", err)
	}
	if x.Value != 1 {
		t.Fatalf("first gateway execution index should be 1, got %d", x.Value)
	}
	if err := x.MarkUsed(); err != nil {
		t.Fatalf("mark used: %v", err)
	}
	// A USED index must never be re-allocated for the same vehicle position.
	if err := x.MarkUsed(); err == nil {
		t.Fatal("re-marking a USED execution index must fail (63.3 #59 non-reuse)")
	}
	// Deterministic re-derivation.
	if ok, err := x.Verify(); err != nil || !ok {
		t.Fatalf("execution index Verify failed: ok=%v err=%v", ok, err)
	}
	// Invalid permit must be rejected.
	if _, err := AllocateGatewayExecutionIndex(idx("vehicle-1"), "not-an-index", idx("h"), 0); err == nil {
		t.Fatal("gateway execution index must reject a malformed permit id")
	}
}

// Acceptance: ECU attestation index is also single-use and bound to the ECU
// (63.3 #60).
func TestSliceD_EcuAttestationIndexNotReusable(t *testing.T) {
	p := testPermit(t, "ecuatt")
	x, err := AllocateEcuAttestationIndex(idx("vehicle-1"), idx("ecu-b0"), p.PermitID, idx("permit-hash"), 5)
	if err != nil {
		t.Fatalf("allocate ecu attestation: %v", err)
	}
	if x.Value != 6 {
		t.Fatalf("ECU attestation index should be 6, got %d", x.Value)
	}
	if !strings.EqualFold(string(x.IndexKind), string(IndexEcuAttestation)) {
		t.Fatalf("index kind should be ECU_ATTESTATION, got %s", x.IndexKind)
	}
	if x.EcuID != idx("ecu-b0") {
		t.Fatalf("ecu attestation index must be bound to the ECU, got %s", x.EcuID)
	}
	if err := x.MarkUsed(); err != nil {
		t.Fatalf("mark used: %v", err)
	}
	if err := x.MarkUsed(); err == nil {
		t.Fatal("re-marking a USED ECU attestation index must fail (63.3 #60)")
	}
}

// Acceptance: a gateway auth epoch declares its key kind (signing vs key
// agreement) and only ACTIVE SIGNING epochs may sign (63.3 #67, key/signing
// isolation).
func TestSliceD_AuthEpochKeyIsolationAndUsableForSign(t *testing.T) {
	sig := &GatewayAuthEpoch{VehicleID: idx("v"), GatewayBindingID: idx("g"), AuthEpoch: 3, KeyKind: AuthEpochSigning, PublicKeyRefHash: idx("sigpub"), Status: "ACTIVE"}
	if err := sig.Commit(); err != nil {
		t.Fatalf("signing epoch commit: %v", err)
	}
	if !sig.AllowedToSign() {
		t.Fatal("ACTIVE SIGNING epoch must be allowed to sign")
	}
	// A KEY_AGREEMENT-kind epoch is never a signing epoch (isolation).
	ka := &GatewayAuthEpoch{VehicleID: idx("v"), GatewayBindingID: idx("g"), AuthEpoch: 4, KeyKind: AuthEpochKeyAgreement, PublicKeyRefHash: idx("kapub"), Status: "ACTIVE"}
	if err := ka.Commit(); err != nil {
		t.Fatalf("key-agreement auth epoch commit: %v", err)
	}
	if ka.AllowedToSign() {
		t.Fatal("a KEY_AGREEMENT-kind epoch must not be treated as a signing epoch (63.3 #67)")
	}
	// Deterministic re-derivation.
	if ok, err := sig.Verify(); err != nil || !ok {
		t.Fatalf("auth epoch Verify failed: ok=%v err=%v", ok, err)
	}
	// Committing with a missing key-kind must fail (key isolation is mandatory).
	if err := (&GatewayAuthEpoch{VehicleID: idx("v"), GatewayBindingID: idx("g"), AuthEpoch: 5}).Commit(); err == nil {
		t.Fatal("auth epoch with no key kind must be rejected")
	}
}

// Acceptance: a key-agreement epoch can only wrap CEKs up to a quota and an
// exhausted epoch can no longer deliver a new CEK (63.3 #70), and a KeyGrant
// binds the key-agreement epoch (63.3 #69) — verified as the epoch on the
// permit path being preserved by DeriveKeyGrant.
func TestSliceD_OldKeyAgreementEpochCannotWrapNewCek(t *testing.T) {
	ep := &GatewayKeyAgreementEpoch{
		VehicleID: idx("v"), GatewayBindingID: idx("g"), KeyAgreementEpoch: 7,
		ECDHPubRefHash: idx("ecdhpub"), Status: "ACTIVE", CekWrapCount: 0,
	}
	if err := ep.Commit(); err != nil {
		t.Fatalf("key-agreement epoch commit: %v", err)
	}
	// Deterministic re-derivation of the fresh epoch (before any state mutation).
	if ok, err := ep.Verify(); err != nil || !ok {
		t.Fatalf("key-agreement epoch Verify failed: ok=%v err=%v", ok, err)
	}
	if !ep.UsableForCekwrap(3) {
		t.Fatal("fresh ACTIVE epoch with 0 wraps should be usable for a CEK wrap")
	}
	// Consume the wrap quota; the epoch is then no longer usable (63.3 #70).
	ep.CekWrapCount = 3
	if ep.UsableForCekwrap(3) {
		t.Fatal("epoch at wrap-quota must not be usable for a new CEK (63.3 #70)")
	}
	// Exhausting/revoking makes it unusable regardless of quota.
	rotated := &GatewayKeyAgreementEpoch{
		VehicleID: idx("v"), GatewayBindingID: idx("g"), KeyAgreementEpoch: 8,
		ECDHPubRefHash: idx("ecdhpub2"), Status: "ACTIVE",
	}
	if err := rotated.MarkExhausted(); err != nil {
		t.Fatalf("mark exhausted: %v", err)
	}
	if rotated.UsableForCekwrap(99) {
		t.Fatal("an EXHAUSTED epoch must not be usable for a new CEK")
	}

	// 63.3 #69: a KeyGrantCommitment derived from a permit binds the permit's
	// required GatewayKeyAgreementEpoch (the epoch identity is preserved), and
	// preserves the wrapped-CEK *hash* (never the CEK) — 63.3 #66.
	p := testPermit(t, "keyag")
	delivery := &KeyGrantDelivery{WrappedCEKB64: "c2VjcmV0", WrapNonceB64: "bm9uY2U=", WrapTagB64: "dGFn", WrapAlgorithm: "AES-256-GCM", WrapAADHash: idx("aad")}
	grant, err := DeriveKeyGrant(p, delivery, 6000)
	if err != nil {
		t.Fatalf("DeriveKeyGrant: %v", err)
	}
	if grant.GatewayKeyAgreementEpoch != p.RequiredGatewayKeyAgreementEpoch {
		t.Fatalf("KeyGrant must bind the permit's required GatewayKeyAgreementEpoch (63.3 #69): got %d want %d", grant.GatewayKeyAgreementEpoch, p.RequiredGatewayKeyAgreementEpoch)
	}
	if grant.WrappedCEKHash == "c2VjcmV0" {
		t.Fatal("KeyGrant must never store the wrapped CEK plaintext, only its hash (63.3 #66)")
	}
	if !strings.HasPrefix(grant.WrappedCEKHash, "0x") {
		t.Fatalf("wrapped CEK must be stored as a hash commitment, got %q", grant.WrappedCEKHash)
	}
}

// Acceptance: settlement requires BOTH gateway and ECU receipts (dual receipts,
// 63.3 #63) and a single receipt alone cannot settle. Also, an unanchored
// evidence root (or missing evidence root) must not reach SETTLED_TRUSTED
// (63.3 #63 ; 63.5 #112/#113).
func TestSliceD_SettlementRequiresDualReceiptsAndAnchor(t *testing.T) {
	p := testPermit(t, "settle")
	gwIdx, _ := AllocateGatewayExecutionIndex(idx("vehicle-1"), p.PermitID, idx("ph"), 0)
	ecuIdx, _ := AllocateEcuAttestationIndex(idx("vehicle-1"), idx("ecu-b0"), p.PermitID, idx("ph"), 0)
	digest := idx("pkg-digest")
	evRoot := idx("upgrade-evidence-root")
	trustEvent := idx("trust-event-root")

	// Gateway receipt and ECU receipt reference the same package digest.
	gwR, err := NewGatewayReceipt(p.PermitID, idx("vehicle-1"), digest, idx("gwsig"), 2000)
	if err != nil {
		t.Fatalf("gateway receipt: %v", err)
	}
	ecuR, err := NewEcuReceipt(p.PermitID, idx("vehicle-1"), idx("ecu-b0"), digest, idx("ecusig"), 2000)
	if err != nil {
		t.Fatalf("ecu receipt: %v", err)
	}

	// Only the gateway receipt -> not settleable (63.3 #63).
	_, err = EvaluateOtaSettlement(&OtaSettlementInput{
		Permit: p, GatewayReceipt: gwR, EcuReceipt: nil,
		PackageSHA256: digest, EvidenceRoot: evRoot, Anchored: true,
		PolicyVersion: 1, TrustEventSourceRoot: trustEvent,
	})
	if err == nil || !strings.Contains(err.Error(), "ECU receipt required") {
		t.Fatalf("muisst reject missing ECU receipt (63.3 #63), got err=%v", err)
	}

	// Both receipts but unanchored evidence -> SETTLEMENT_PENDING, never
	// SETTLED_TRUSTED (63.5 #112/#113).
	st, err := EvaluateOtaSettlement(&OtaSettlementInput{
		Permit: p, GatewayReceipt: gwR, EcuReceipt: ecuR,
		PackageSHA256: digest, EvidenceRoot: evRoot, Anchored: false,
		PolicyVersion: 1, TrustEventSourceRoot: trustEvent,
	})
	if err != nil {
		t.Fatalf("EvaluateOtaSettlement(unanchored): %v", err)
	}
	if st.Status != OtaSettlementPending {
		t.Fatalf("unanchored settlement must be SETTLEMENT_PENDING (63.5 #112), got %s", st.Status)
	}

	// Everything present + anchored -> SETTLED_TRUSTED, referencing the
	// gateway + ecu + evidence root + a TrustEvent source (63.5 #113/#114).
	st, err = EvaluateOtaSettlement(&OtaSettlementInput{
		Permit: p, GatewayReceipt: gwR, EcuReceipt: ecuR,
		GatewayExecutionIndex: gwIdx, EcuAttestationIndex: ecuIdx,
		PackageSHA256: digest, EvidenceRoot: evRoot, Anchored: true,
		PolicyVersion: 2, TrustEventSourceRoot: trustEvent,
	})
	if err != nil {
		t.Fatalf("EvaluateOtaSettlement(anchored): %v", err)
	}
	if st.Status != OtaSettlementTrusted {
		t.Fatalf("anchored + dual-receipt + consistent digest must SETTLED_TRUSTED, got %s", st.Status)
	}
	if !strings.EqualFold(st.EvidenceRoot, evRoot) {
		t.Fatalf("settlement must reference the UpgradeEvidenceRoot")
	}
	if !strings.EqualFold(st.TrustEventSourceRoot, trustEvent) {
		t.Fatalf("settlement must reference a TrustEvent source (63.5 #114)")
	}
	if ok, err := st.Verify(); err != nil || !ok {
		t.Fatalf("settlement Verify failed: ok=%v err=%v", ok, err)
	}
}

// Acceptance: a post-measurement digest mismatch (gateway and ECU disagree, or
// either disagrees with the recorded package digest) must DENY the settlement
// (63.3 #64), not trust it.
func TestSliceD_PostMeasurementMismatchDenies(t *testing.T) {
	p := testPermit(t, "mismatch")
	digest := idx("recorded-digest")
	other := idx("different-measurement")
	gwR, _ := NewGatewayReceipt(p.PermitID, idx("vehicle-1"), digest, idx("gs"), 1)
	ecuR, _ := NewEcuReceipt(p.PermitID, idx("vehicle-1"), idx("ecu-b0"), other, idx("es"), 1) // ECU measured differently

	st, err := EvaluateOtaSettlement(&OtaSettlementInput{
		Permit: p, GatewayReceipt: gwR, EcuReceipt: ecuR,
		PackageSHA256: digest, EvidenceRoot: idx("root"), Anchored: true,
		PolicyVersion: 1, TrustEventSourceRoot: idx("te"),
	})
	if err != nil {
		t.Fatalf("EvaluateOtaSettlement(mismatch): %v", err)
	}
	if st.Status != OtaSettlementDenied {
		t.Fatalf("post-measurement mismatch must DENY (63.3 #64), got %s", st.Status)
	}
}

// Acceptance: a settlement with no TrustEvent source must be denied rather
// than jumping the trust tier (63.5 #114).
func TestSliceD_SettlementWithoutTrustEventSourceDenied(t *testing.T) {
	p := testPermit(t, "noevent")
	digest := idx("d")
	gwR, _ := NewGatewayReceipt(p.PermitID, idx("v"), digest, idx("gs"), 1)
	ecuR, _ := NewEcuReceipt(p.PermitID, idx("v"), idx("ecu-b0"), digest, idx("es"), 1)
	st, err := EvaluateOtaSettlement(&OtaSettlementInput{
		Permit: p, GatewayReceipt: gwR, EcuReceipt: ecuR,
		PackageSHA256: digest, EvidenceRoot: idx("root"), Anchored: true,
		PolicyVersion: 1, // no TrustEventSourceRoot
	})
	if err != nil {
		t.Fatalf("EvaluateOtaSettlement(no source): %v", err)
	}
	if st.Status != OtaSettlementDenied {
		t.Fatalf("settlement without TrustEvent source must DENY (63.5 #114), got %s", st.Status)
	}
}
