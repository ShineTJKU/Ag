package v2xclosure

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/big"
)

// ---------------------------------------------------------------------------
// Issuer / pseudonym state machine (29, 40.1-40.2)
// ---------------------------------------------------------------------------

// IssueAllocation creates a V2XPseudonymAllocation bound to an ACTIVE grant.
// Fail-closed: a grant that is not ACTIVE, or a subject that does not meet the
// grant's minimum trust tier, cannot receive an allocation (81 / 83 / 63.4 #83).
func IssueAllocation(grant *V2XCommunicationGrant, binding *V2XCommunicationBinding, up *UnifiedV2XContext, now uint64) (*V2XPseudonymAllocation, error) {
	if grant == nil {
		return nil, fmt.Errorf("%s", ErrGrantNotActive)
	}
	if grant.Status != GrantActive {
		return nil, fmt.Errorf("%s: grant status %s", ErrGrantNotActive, grant.Status)
	}
	if !grant.Active(now) {
		return nil, fmt.Errorf("%s: outside validity window", ErrGrantNotActive)
	}
	if binding == nil || !binding.Active(now) {
		return nil, fmt.Errorf("%s", ErrBindingNotActive)
	}
	if grant.V2xBindingID != binding.V2xBindingID {
		return nil, fmt.Errorf("%s: binding mismatch", ErrAllocationInvalid)
	}
	if up != nil {
		rank := up.EffectiveTierRank(grant.VehicleID)
		// 38.4 / 63.4 #106: HIGH_RISK pauses new Allocations, FROZEN revokes the
		// grant (-> recovery). A restricted subject must NOT receive a new allocation.
		if rank >= tierRank(TierHighRisk) {
			return nil, fmt.Errorf("%s: tier %s pauses new allocation", ErrGrantNotActive, TierFromRank(rank))
		}
		// a grant only serves subjects at least as trusted as its declared minimum.
		if rank > int(grant.MinimumTrustTier) {
			return nil, fmt.Errorf("%s: subject tier %s exceeds grant minimum tier", ErrGrantNotActive, TierFromRank(rank))
		}
	}
	if uint16(upActiveAllocations(up, grant.GrantID)) >= grant.MaximumActivePseudonyms {
		return nil, fmt.Errorf("%s", ErrQuotaExceeded)
	}
	id := h256("AEGIS:V2X:ALLOC:v1", bytes32(grant.GrantID), bytes32(binding.V2xBindingID), be64(now))
	return &V2XPseudonymAllocation{
		AllocationID:                   id,
		GrantID:                        grant.GrantID,
		VehicleIdentityCommitment:      h256("AEGIS:V2X:VEH_COMMIT", bytes32(grant.VehicleID)),
		V2xBindingID:                   binding.V2xBindingID,
		PseudonymEpochStart:            now,
		PseudonymEpochEnd:              now + 3600,
		MaximumEpochs:                  4,
		MaximumSimultaneousEpochs:      2,
		PseudonymRoot:                  "",
		AllocationResolutionCommitment: "",
		GeographicScopeRoot:            grant.GeographicScopeRoot,
		MessageProfileBitmap:           grant.AllowedMessageProfileBitmap,
		IssuedAt:                       now,
		ValidUntil:                     grant.ValidUntil,
		SourceTrustProfileVersion:      1,
		V2xTrustViewHash:               grant.V2xTrustViewHash,
		LegitimacySnapshotRoot:         grant.LegitimacySnapshotRoot,
		Status:                         AllocIssued,
	}, nil
}

// ActivateAllocation promotes an allocation to ACTIVE (40.1 ISSUED -> INSTALLED -> ACTIVE).
func ActivateAllocation(a *V2XPseudonymAllocation) error {
	if a == nil {
		return fmt.Errorf("%s", ErrAllocationInvalid)
	}
	if a.Status == AllocIssued {
		a.Status = AllocInstalled
	}
	if a.Status == AllocInstalled {
		a.Status = AllocActive
		return nil
	}
	return fmt.Errorf("%s: cannot activate from %s", ErrAllocationInvalid, a.Status)
}

// NewPseudonymEpoch opens a short-lived pseudonym epoch under an ACTIVE
// allocation. Each epoch gets its own short-term signing key (28.4 BASELINE).
func NewPseudonymEpoch(a *V2XPseudonymAllocation, now, validitySeconds uint64, quota uint32, profileBitmap uint64) (*V2XPseudonymEpoch, []byte, error) {
	if a == nil {
		return nil, nil, fmt.Errorf("%s", ErrAllocationInvalid)
	}
	if a.Status != AllocActive {
		return nil, nil, fmt.Errorf("%s: allocation status %s", ErrAllocationInvalid, a.Status)
	}
	if now > a.PseudonymEpochEnd {
		return nil, nil, fmt.Errorf("%s", ErrEpochExpired)
	}
	// short-term deterministic signing key (28.4 BASELINE)
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, nil, err
	}
	pubRaw := elliptic.MarshalCompressed(elliptic.P256(), priv.X, priv.Y)
	keyHash := h256("AEGIS:V2X:PSEUDO_KEY", pubRaw)
	epochID := h256("AEGIS:V2X:EPOCH:v1", bytes32(a.AllocationID), bytes32(keyHash), be64(now))
	pseudonymID := h256("AEGIS:V2X:PSEUDO:v1", bytes32(epochID))
	return &V2XPseudonymEpoch{
		PseudonymEpochID:            epochID,
		AllocationID:                a.AllocationID,
		PseudonymID:                 pseudonymID,
		PseudonymPublicKey:          pubRaw,
		PseudonymKeyHash:            keyHash,
		CapabilityEpoch:             1,
		MessageIndexStart:           0,
		MessageIndexEnd:             quota - 1,
		AllowedMessageProfileBitmap: profileBitmap,
		GeographicScopeHash:         a.GeographicScopeRoot,
		ValidFrom:                   now,
		ValidUntil:                  now + validitySeconds,
		NextEpochCommitment:         "",
		StatefulVerificationRoot:    "",
		Status:                      EpochCommitted,
	}, priv.D.Bytes(), nil
}

// ActivateEpoch promotes a COMMITTED epoch to ACTIVE (40.2).
func ActivateEpoch(e *V2XPseudonymEpoch) error {
	if e == nil {
		return fmt.Errorf("%s", ErrEpochUnknown)
	}
	if e.Status != EpochCommitted {
		return fmt.Errorf("%s: cannot activate from %s", ErrEpochUnknown, e.Status)
	}
	e.Status = EpochActive
	return nil
}

// BuildCredentialBundle produces the V2XCredentialBundle a sender carries so a
// receiver can verify offline (30.2). Proofs are commitments/hashes in the
// simulated adapter; a real V2X stack would carry Merkle membership proofs.
func BuildCredentialBundle(cp *V2XTrustCheckpoint, epoch *V2XPseudonymEpoch, grant *V2XCommunicationGrant) V2XCredentialBundle {
	return V2XCredentialBundle{
		Checkpoint:                   *cp,
		PseudonymEpoch:               *epoch,
		PseudonymMembershipProof:     h256("AEGIS:V2X:MEMBERSHIP", bytes32(epoch.PseudonymEpochID), bytes32(epoch.AllocationID)),
		CommunicationGrantCommitment: h256("AEGIS:V2X:GRANT_COMMIT", bytes32(grant.GrantID)),
		GrantScopeProof:              h256("AEGIS:V2X:GRANT_SCOPE", be64(grant.AllowedMessageProfileBitmap), bytes32(grant.GeographicScopeRoot)),
		CapabilityEpochProof:         h256("AEGIS:V2X:CAP", be64(epoch.CapabilityEpoch)),
		RevocationNonMembershipProof: h256("AEGIS:V2X:NONREVOKED", be64(cp.RevocationSequence)),
		TrustTierProof:               h256("AEGIS:V2X:TIER", bytes32(grant.V2xTrustViewHash)),
		PolicyProof:                  h256("AEGIS:V2X:POLICY", be32(grant.PolicyVersion)),
	}
}

// CredentialBundleHash derives the bundle commitment bound into the envelope.
func CredentialBundleHash(b V2XCredentialBundle) string {
	return h256("AEGIS:V2X:CRED_BUNDLE",
		bytes32(b.Checkpoint.CheckpointID),
		bytes32(b.PseudonymEpoch.PseudonymEpochID),
		bytes32(b.PseudonymMembershipProof),
		bytes32(b.CommunicationGrantCommitment),
		bytes32(b.GrantScopeProof),
		bytes32(b.CapabilityEpochProof),
		bytes32(b.RevocationNonMembershipProof),
		bytes32(b.TrustTierProof),
		bytes32(b.PolicyProof),
	)
}

// SignMessage signs the canonical message hash with the epoch private key.
func SignMessage(epochPrivBytes []byte, canon string) ([]byte, error) {
	d := new(big.Int).SetBytes(epochPrivBytes)
	priv := &ecdsa.PrivateKey{PublicKey: ecdsa.PublicKey{Curve: elliptic.P256(), X: nil, Y: nil}, D: d}
	// recompute public key
	X, Y := elliptic.P256().ScalarBaseMult(epochPrivBytes)
	priv.X, priv.Y = X, Y
	h := sha256.Sum256(strip0x(canon))
	r, s, err := ecdsa.Sign(rand.Reader, priv, h[:])
	if err != nil {
		return nil, err
	}
	out := make([]byte, 64)
	r.FillBytes(out[:32])
	s.FillBytes(out[32:])
	return out, nil
}

func strip0x(s string) []byte {
	if len(s) >= 2 && s[:2] == "0x" {
		b, err := hex.DecodeString(s[2:])
		if err == nil {
			return b
		}
	}
	return []byte(s)
}
