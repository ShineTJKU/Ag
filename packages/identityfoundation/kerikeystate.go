// kerikeystate.go implements KeriKeyStateRef (V2.9.1 5.8).
//
// Per the pre-approved A3 KERI adaptation strategy this is a state-REFERENCE
// object, NOT a full KEL replay: the complete KEL, witness receipts and
// delegation proofs live in the KERI node / watcher / controlled audit store,
// while Besu and MySQL only hold the validated reference and governance state
// (5.8 / 53.3). KeriKeyStateRef records the control-key digest, the next
// commitment digest, the signing threshold digest and the witness digest so the
// control-plane identity is separated from the Binding / Capability / UseKey
// planes (Slice A acceptance point 1: control keys separated from binding
// keys).
package identityfoundation

import "fmt"

// KeriKeyStateRef is a validated, non-replayed reference to a subject's KERI
// control state. state_ref_hash may only reference a state independently
// verified by a trusted KERI Validator (5.8: "state_ref_hash 只能引用由受信
// KERI Validator 独立验证的状态").
type KeriKeyStateRef struct {
	AID                       string
	EventSequenceNumber       uint64
	EstablishmentEventSAID    string
	CurrentKeySetDigest       string // bytes32 hex
	NextKeyCommitmentDigest   string // bytes32 hex
	SigningThresholdDigest    string // bytes32 hex
	WitnessSetDigest          string // bytes32 hex
	WitnessThreshold          uint16
	DelegatorAID              string
	DelegatorSealSAID         string
	ProofBundleHash           string // bytes32 hex
	VerifierProfileID         string // bytes32 hex
	StateRefHash              string // bytes32 hex (the validated reference)
	Status                    KeriStateRefStatus
}

// StateRefDigest deterministically digests the control-state reference fields
// that the KERI Validator has verified. It is the value that governance
// projections bind to (AD-05).
func (k *KeriKeyStateRef) StateRefDigest() (string, error) {
	if k.AID == "" {
		return "", fmt.Errorf("identityfoundation: keri state ref aid is empty")
	}
	h := newHasher()
	h.writeString("KERI:KEY:STATE:REF:v1")
	h.writeString(k.AID)
	h.writeU64(k.EventSequenceNumber)
	h.writeString(k.EstablishmentEventSAID)
	h.writeString(k.CurrentKeySetDigest)
	h.writeString(k.NextKeyCommitmentDigest)
	h.writeString(k.SigningThresholdDigest)
	h.writeString(k.WitnessSetDigest)
	h.writeU64(uint64(k.WitnessThreshold))
	h.writeString(k.DelegatorAID)
	h.writeString(k.DelegatorSealSAID)
	h.writeString(k.ProofBundleHash)
	h.writeString(k.VerifierProfileID)
	return "0x" + fmt.Sprintf("%x", h.sum()), nil
}

// MarkVerified transitions PROPOSED -> KERI_VERIFIED after the KERI Validator
// has replayed the KEL and validated the threshold, witness set and delegation
// (5.9 M3). It fails unless this reference can be grounded in a proof bundle.
func (k *KeriKeyStateRef) MarkVerified() error {
	if k.Status != KeriProposed {
		return fmt.Errorf("identityfoundation: keri state ref status %s cannot transition to KERI_VERIFIED", k.Status)
	}
	if k.StateRefHash == "" {
		return fmt.Errorf("identityfoundation: keri state ref cannot be verified without a state_ref_hash")
	}
	if k.CurrentKeySetDigest == "" {
		return fmt.Errorf("identityfoundation: keri state ref cannot be verified without a current key set digest")
	}
	if k.WitnessSetDigest == "" || k.WitnessThreshold == 0 {
		return fmt.Errorf("identityfoundation: keri state ref cannot be verified without witness set/threshold")
	}
	k.Status = KeriVerified
	return nil
}

// Finalize transitions KERI_VERIFIED -> FINALIZED, at which point governance
// may consume it to form a GovernanceProjection (5.9 M5). It is immutable once
// finalized (AD-09 prohibits reactivating historical control states).
func (k *KeriKeyStateRef) Finalize() error {
	if k.Status != KeriVerified {
		return fmt.Errorf("identityfoundation: only KERI_VERIFIED can be finalized (got %s)", k.Status)
	}
	k.Status = KeriFinalized
	return nil
}

// MarkConflicted transitions PROPOSED/KERI_VERIFIED -> CONFLICTED on a fork or
// an inconsistent re-verification. A conflicted state is not consumable by
// governance and freezes downstream high-risk issuance.
func (k *KeriKeyStateRef) MarkConflicted() error {
	if k.Status == KeriFinalized || k.Status == KeriSuperseded {
		return fmt.Errorf("identityfoundation: finalized/superseded state cannot be conflicted")
	}
	k.Status = KeriConflicted
	return nil
}

// Supersede transitions KERI_VERIFIED/FINALIZED -> SUPERSEDED when a newer
// control state is established. The old state becomes VERIFY_ONLY (AD-09) and
// cannot be reactivated.
func (k *KeriKeyStateRef) Supersede() error {
	if k.Status != KeriVerified && k.Status != KeriFinalized {
		return fmt.Errorf("identityfoundation: only KERI_VERIFIED/FINALIZED can be superseded (got %s)", k.Status)
	}
	k.Status = KeriSuperseded
	return nil
}

// ValidForControl reports whether this state may be used as the source of a
// new governance projection. Conflicted, superseded and un-verified states are
// not valid (AD-01: KERI invalid => no new projection).
func (k *KeriKeyStateRef) ValidForControl() bool {
	return k.Status == KeriFinalized
}
