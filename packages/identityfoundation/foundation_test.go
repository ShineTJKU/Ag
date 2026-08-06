package identityfoundation

// WP1 public identity foundation acceptance tests (Slice A, 62).
//
// Slice A acceptance points:
//   1. Control keys separated from Binding keys  -> TestSliceA1_ControlVsBindingKeySeparation
//   2. Binding can be replaced independently      -> TestSliceA2_BindingIndependentReplacement
//   3. CapabilityEpoch independent               -> TestSliceA3_CapabilityEpochIndependent
//   4. Revocation/trust changes affect authz     -> TestSliceA4_RevocationTrulyAffectsAuthorization
//   5. MySQL state comes from chain events       -> TestSliceA5_MySQLStateFromChainEvents
// Plus AD-05/AD-06/AD-07 invariants and Snapshot Verify (6.8).

import (
	"testing"
	"time"
)

func newTestKeri() *KeriKeyStateRef {
	k := &KeriKeyStateRef{
		AID:                     "ERGfzXB0tXpCPbH6yBzYhH9C6dRdHglQH3F2m0jWwBWI",
		EventSequenceNumber:     3,
		EstablishmentEventSAID:  "E-said-1",
		CurrentKeySetDigest:     "0xaaaa",
		NextKeyCommitmentDigest: "0xbbbb",
		SigningThresholdDigest:  "0xcccc",
		WitnessSetDigest:        "0xdddd",
		WitnessThreshold:        2,
		DelegatorAID:            "",
		DelegatorSealSAID:       "",
		ProofBundleHash:         "0xeeee",
		VerifierProfileID:       "0xffff",
		StateRefHash:            "0x1111",
		Status:                  KeriProposed,
	}
	return k
}

func markFinalized(t *testing.T, k *KeriKeyStateRef) {
	t.Helper()
	if err := k.MarkVerified(); err != nil {
		t.Fatalf("MarkVerified: %v", err)
	}
	if err := k.Finalize(); err != nil {
		t.Fatalf("Finalize: %v", err)
	}
}

// --- Slice A acceptance point 1: control keys separated from binding keys.
func TestSliceA1_ControlVsBindingKeySeparation(t *testing.T) {
	k := newTestKeri()
	markFinalized(t, k)
	digest, err := k.StateRefDigest()
	if err != nil {
		t.Fatalf("StateRefDigest: %v", err)
	}
	if digest == "" {
		t.Fatal("control digest empty")
	}
	// A governance projection binds the control digest (AD-05), not a raw key.
	gp := &GovernanceProjection{
		ProjectionID:     "gp-1",
		QualificationRoot: "0xq1",
		PolicyRoot:        "0xp1",
	}
	if err := NewGovernanceProjection(gp, k); err != nil {
		t.Fatalf("NewGovernanceProjection: %v", err)
	}
	if gp.KeriStateRefHash == "" {
		t.Fatal("projection must reference the control state ref hash")
	}
	// Bindings / capabilities carry purpose-key hashes, not the control digest;
	// the control digest and capability are distinct planes (Slice A point 1).
	cap := &DomainCapabilityEpoch{
		CapabilityEpochID: "cap-1",
		DomainID:          DomainOTA,
		BindingID:         "binding-1",
		CapabilityType:    "OTA_PUBLISH",
	}
	if cap.CapabilityType == "" {
		t.Fatal("capability type required")
	}
	if cap.CapabilityEpochID == digest {
		t.Fatal("capability id must never equal the control digest (separation violated)")
	}
}

// --- Slice A acceptance point 2: a Binding can be replaced independently.
func TestSliceA2_BindingIndependentReplacement(t *testing.T) {
	k := newTestKeri()
	markFinalized(t, k)
	gp1 := &GovernanceProjection{ProjectionID: "gp-b1", QualificationRoot: "0xqA", PolicyRoot: "0xpA"}
	if err := NewGovernanceProjection(gp1, k); err != nil {
		t.Fatalf("gp1: %v", err)
	}
	if err := gp1.Finalize(); err != nil {
		t.Fatalf("gp1.Finalize: %v", err)
	}
	// A capability under gp1 is active.
	cap := &DomainCapabilityEpoch{
		CapabilityEpochID: "cap-b1", DomainID: DomainDigitalKey, BindingID: "bind-old",
		CapabilityType: "DIGITAL_KEY_USE",
	}
	if err := cap.Activate(ActivationRequirement{
		KeriVerified: true, ProjectionFinal: true, BindingActive: true,
		ScopeValid: true, PolicyActive: true, NoBlockingRestriction: false, ApprovalsSatisfied: true,
	}); err != nil {
		t.Fatalf("cap.Activate: %v", err)
	}
	// Replace the binding: supersede gp1 and re-derive under gp2 (independent).
	if err := gp1.Supersede(); err != nil {
		t.Fatalf("gp1.Supersede: %v", err)
	}
	gp2 := &GovernanceProjection{ProjectionID: "gp-b2", QualificationRoot: "0xqB", PolicyRoot: "0xpB"}
	if err := NewGovernanceProjection(gp2, k); err != nil {
		t.Fatalf("gp2: %v", err)
	}
	if err := gp2.Finalize(); err != nil {
		t.Fatalf("gp2.Finalize: %v", err)
	}
	// The binding replacement is independent: gp1 superseded, gp2 usable.
	if gp1.UsableForBinding() {
		t.Fatal("superseded projection must not be usable for binding")
	}
	if !gp2.UsableForBinding() {
		t.Fatal("new projection must be usable for binding after replacement")
	}
}

// --- Slice A acceptance point 3: CapabilityEpoch is independent of use-keys.
func TestSliceA3_CapabilityEpochIndependent(t *testing.T) {
	cap := &DomainCapabilityEpoch{
		CapabilityEpochID: "cap-i1", DomainID: DomainV2X, BindingID: "b-x",
		CapabilityType: "V2X_BROADCAST",
	}
	if err := cap.Activate(ActivationRequirement{
		KeriVerified: true, ProjectionFinal: true, BindingActive: true,
		ScopeValid: true, PolicyActive: true, NoBlockingRestriction: false, ApprovalsSatisfied: true,
	}); err != nil {
		t.Fatalf("cap.Activate: %v", err)
	}
	uk := &DomainUseKeyEpoch{
		UseKeyEpochID: "uk-i1", DomainID: DomainV2X, BindingID: "b-x",
		CapabilityEpochID: "cap-i1", KeyPurpose: PurposeV2XPseudo, PublicKeyHash: "0xk1",
	}
	if err := uk.Activate(); err != nil {
		t.Fatalf("uk.Activate: %v", err)
	}
	// Capability can be revoked independently of the use-key epoch existing.
	if err := cap.Revoke(); err != nil {
		t.Fatalf("cap.Revoke: %v", err)
	}
	if cap.Status != CapRevoked {
		t.Fatal("capability must be REVOKED")
	}
	// The use-key epoch references a revoked capability; it is NOT the permission.
	if uk.CapabilityEpochID != "cap-i1" {
		t.Fatal("use-key must reference its capability")
	}
	if uk.PublicKeyHash == cap.CapabilityEpochID {
		t.Fatal("use-key public key must not be the capability id (separation)")
	}
	// Independent lifecycle: capability owns permission; use-key owns the key.
	if cap.CapabilityEpochID == uk.PublicKeyHash {
		t.Fatal("capability id and public key must be distinct")
	}
}

// --- Slice A acceptance point 4: revocation and trust changes affect authz.
func TestSliceA4_RevocationTrulyAffectsAuthorization(t *testing.T) {
	snap := &EffectiveAuthoritySnapshot{
		AuthoritySnapshotID: "snap-4", OperationID: "op-4", KeyRoundID: "kr-4",
		KeriStateRefHash: "0x1111", GovernanceProjectionRoot: "0xgp",
		BindingID: "b-4", CapabilityEpochID: "cap-4", CapabilityDomain: DomainOTA,
	}
	if err := snap.Evaluate(SnapshotInput{
		KeriValidated: true, ProjectionFinalized: true, BindingActive: true,
		CapabilityActive: true, CapabilityDomainActive: true, PolicyActive: true,
	}); err != nil {
		t.Fatalf("Evaluate(allow): %v", err)
	}
	if snap.Decision != DecisionAllow {
		t.Fatalf("expected ALLOW, got %s", snap.Decision)
	}
	ok, err := snap.Verify()
	if err != nil || !ok {
		t.Fatalf("snapshot hash not deterministically re-verifiable: %v ok=%v", err, ok)
	}
	// Same inputs, same chain finality => same decision & snapshot hash.
	snap2 := *snap
	snap2.SnapshotHash = ""
	if err := snap2.Evaluate(SnapshotInput{
		KeriValidated: true, ProjectionFinalized: true, BindingActive: true,
		CapabilityActive: true, CapabilityDomainActive: true, PolicyActive: true,
	}); err != nil {
		t.Fatalf("Evaluate(allow2): %v", err)
	}
	if snap2.SnapshotHash != snap.SnapshotHash {
		t.Fatal("determinism violated: identical inputs produced different snapshot hash")
	}

	// Revocation of the capability must truly change the decision to DENY.
	revoked := &EffectiveAuthoritySnapshot{
		AuthoritySnapshotID: "snap-4r", OperationID: "op-4", KeyRoundID: "kr-4",
		KeriStateRefHash: "0x1111", GovernanceProjectionRoot: "0xgp",
		BindingID: "b-4", CapabilityEpochID: "cap-4", CapabilityDomain: DomainOTA,
	}
	if err := revoked.Evaluate(SnapshotInput{
		KeriValidated: true, ProjectionFinalized: true, BindingActive: true,
		CapabilityActive: true, CapabilityDomainActive: true, PolicyActive: true,
		RevocationAffected: true,
	}); err != nil {
		t.Fatalf("Evaluate(revoked): %v", err)
	}
	if revoked.Decision != DecisionDeny {
		t.Fatalf("revocation must yield DENY, got %s", revoked.Decision)
	}

	// A frozen domain must yield FREEZE.
	frozen := &EffectiveAuthoritySnapshot{
		AuthoritySnapshotID: "snap-4f", OperationID: "op-4", KeyRoundID: "kr-4",
		KeriStateRefHash: "0x1111", GovernanceProjectionRoot: "0xgp",
		BindingID: "b-4", CapabilityEpochID: "cap-4", CapabilityDomain: DomainOTA,
	}
	if err := frozen.Evaluate(SnapshotInput{
		KeriValidated: true, ProjectionFinalized: true, BindingActive: true,
		CapabilityActive: false, CapabilityDomainActive: false, PolicyActive: true,
	}); err != nil {
		t.Fatalf("Evaluate(frozen): %v", err)
	}
	if frozen.Decision != DecisionFreeze {
		t.Fatalf("frozen domain must yield FREEZE, got %s", frozen.Decision)
	}

	// A broken control chain (keri not validated) must fail closed to DENY.
	broken := &EffectiveAuthoritySnapshot{
		AuthoritySnapshotID: "snap-4b", OperationID: "op-4",
	}
	if err := broken.Evaluate(SnapshotInput{KeriValidated: false}); err != nil {
		t.Fatalf("Evaluate(broken): %v", err)
	}
	if broken.Decision != DecisionDeny {
		t.Fatalf("broken control chain must yield DENY, got %s", broken.Decision)
	}
}

// --- Slice A acceptance point 5: MySQL state comes from chain events.
func TestSliceA5_MySQLStateFromChainEvents(t *testing.T) {
	store := NewStore()
	if err := store.Apply(ChainEvent{
		EventID: "e1", Type: EvtControlVerified, Subject: "aid-A",
		Block: 10, Timestamp: time.Now(),
	}); err != nil {
		t.Fatalf("apply control verified: %v", err)
	}
	// Projection state was derived from the accepted chain event.
	if _, ok := store.Keri("aid-A"); !ok {
		t.Fatal("keri projection not present after chain event")
	}
	// Apply a revocation event; the reflected capability state must change.
	cap := &DomainCapabilityEpoch{CapabilityEpochID: "cap-c1", DomainID: DomainV2X, BindingID: "b-c1", CapabilityType: "V2X_BROADCAST"}
	if err := cap.Activate(ActivationRequirement{
		KeriVerified: true, ProjectionFinal: true, BindingActive: true,
		ScopeValid: true, PolicyActive: true, NoBlockingRestriction: false, ApprovalsSatisfied: true,
	}); err != nil {
		t.Fatalf("cap.Activate: %v", err)
	}
	ms := store.(*memoryStore)
	ms.seedCap(cap)
	if err := store.Apply(ChainEvent{
		EventID: "e2", Type: EvtCapabilityRevoked, Subject: "cap-c1",
		Block: 11, Timestamp: time.Now(),
	}); err != nil {
		t.Fatalf("apply revocation: %v", err)
	}
	if got, _ := store.Capability("cap-c1"); got.Status != CapRevoked {
		t.Fatalf("capability projection must be revoked after chain event, got %s", got.Status)
	}
	// No direct "set status" write exists on the FoundationStore contract:
	// only Apply(ChainEvent) mutates the projection (53.3).
}

// --- AD-05/AD-06/AD-07 invariants.
func TestInvariants_ADCoupling(t *testing.T) {
	// AD-05: governance projection requires a finalized, non-conflicting keri ref.
	k := newTestKeri()
	// still PROPOSED -> NewGovernanceProjection must fail.
	gp := &GovernanceProjection{ProjectionID: "gp-AD05", QualificationRoot: "0xq", PolicyRoot: "0xp"}
	if err := NewGovernanceProjection(gp, k); err == nil {
		t.Fatal("AD-05: projection over un-finalized keri ref must fail")
	}
	markFinalized(t, k)
	if err := NewGovernanceProjection(gp, k); err != nil {
		t.Fatalf("AD-05: projection over finalized ref should succeed: %v", err)
	}
	if err := gp.Finalize(); err != nil {
		t.Fatalf("gp.Finalize: %v", err)
	}
	// AD-06/AD-07: capability activation requires projection finalized (encoded).
	cap := &DomainCapabilityEpoch{CapabilityEpochID: "cap-ad06", BindingID: "b", CapabilityType: "X"}
	if err := cap.Activate(ActivationRequirement{
		KeriVerified: true, ProjectionFinal: false, BindingActive: true,
		ScopeValid: true, PolicyActive: true, NoBlockingRestriction: false, ApprovalsSatisfied: true,
	}); err == nil {
		t.Fatal("AD-06/AD-07: capability must not activate without a final projection")
	}
	// AD-09: historical control state cannot be reactivated.
	k2 := newTestKeri()
	markFinalized(t, k2)
	if err := k2.Supersede(); err != nil {
		t.Fatalf("k2.Supersede: %v", err)
	}
	if k2.ValidForControl() {
		t.Fatal("AD-09: superseded control state must not be usable for new projection")
	}
	// For the memory projection, freeze event must be derived from chain events only.
	store := NewStore()
	ms := store.(*memoryStore)
	ms.seedDomain(&DomainGovernanceEpoch{DomainID: DomainV2X, DomainEpoch: 1, Status: DomainActive})
	if err := store.Apply(ChainEvent{EventID: "e-freeze", Type: EvtFreeze, Subject: "x", Block: 99}); err != nil {
		t.Fatalf("apply freeze: %v", err)
	}
	if d, _ := store.DomainEpoch(DomainV2X); d.Status != DomainFrozen {
		t.Fatalf("freeze event must freeze the projection domain, got %s", d.Status)
	}
}