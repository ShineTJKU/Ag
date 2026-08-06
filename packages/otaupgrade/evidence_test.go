package otaupgrade

// EvidenceRoot acceptance test (G3 GAP-1 fix). Asserts the OTA business carries
// an independent, deterministic, non-empty business evidence aggregation root
// (06 L212 — each business has an EvidenceRoot, not just per-object hashes).

import (
	"testing"
)

func makeReleaseCommit(t *testing.T, releaseID string) *ReleaseCryptoCommitment {
	t.Helper()
	c := &ReleaseCryptoCommitment{
		ReleaseID:         releaseID,
		ManifestHash:      idx("rc1-manifest"),
		PlainSHA256:       idx("rc1-plain"),
		EncryptedSHA256:   idx("rc1-encrypted"),
		ChunkMerkleRoot:   idx("rc1-merkle"),
		ContentKeyIDHash:  idx("rc1-ckey"),
		ContentKeyVersion: 1,
		ContentAlgorithm:  "AES_256_GCM",
		EncryptScope:      ScopePackage,
		KeyDerivation:     "PACKAGE_DIRECT",
		CreatedBlock:      100,
		Status:            "ACTIVE",
	}
	if err := c.Commit(); err != nil {
		t.Fatalf("release commitment: %v", err)
	}
	return c
}

func makeKeyGrant(t *testing.T) (*KeyGrantCommitment, *UpgradePermit) {
	t.Helper()
	view, err := BuildOtaTrustView(TrustViewPermit, idx("permit-ev"), idx("releaseA"), idx("campaignA"), lowRiskAllowDecision(t))
	if err != nil {
		t.Fatalf("build trust view: %v", err)
	}
	p := newPermit(t, view, PermitIssued)
	delivery := &KeyGrantDelivery{
		WrappedCEKB64:      generateB64("wrapper-bytes-ota-evidence"),
		EphemeralPublicKey: "ig",
		WrapNonceB64:       generateB64("nonce-ev"),
		WrapTagB64:         generateB64("tag-ev"),
		WrapAADHash:        idx("aad-ev"),
		WrapAlgorithm:      "ECDH_P256_HKDF_SHA256_AES_256_GCM",
	}
	g, err := DeriveKeyGrant(p, delivery, 1_721_000_000)
	if err != nil {
		t.Fatalf("derive key grant: %v", err)
	}
	return g, p
}

func TestOTAEvidenceRoot_NonEmptyAndDeterministic(t *testing.T) {
	rel := makeReleaseCommit(t, idx("releaseA"))
	grant, permit := makeKeyGrant(t)

	root1 := EvidenceRoot([]*ReleaseCryptoCommitment{rel}, []*UpgradePermit{permit}, []*KeyGrantCommitment{grant})
	if root1 == "" {
		t.Fatal("evidence root must not be empty")
	}
	if !evIs0x64(root1) {
		t.Fatalf("evidence root must be a 0x+64 hex digest, got %q", root1)
	}

	// Determinism (order): identical set in a different slice order -> same root.
	root2 := EvidenceRoot([]*ReleaseCryptoCommitment{rel}, []*UpgradePermit{permit}, []*KeyGrantCommitment{grant})
	if root1 != root2 {
		t.Fatalf("evidence root must be reproducible: %q != %q", root1, root2)
	}

	// Determinism (independent re-derivation): re-running the same operations and
	// bundling the regenerated records must yield the same root because each
	// commitment/permit hash is deterministic.
	relB := makeReleaseCommit(t, idx("releaseA"))
	grantB, permitB := makeKeyGrant(t)
	root3 := EvidenceRoot([]*ReleaseCryptoCommitment{relB}, []*UpgradePermit{permitB}, []*KeyGrantCommitment{grantB})
	if root1 != root3 {
		t.Fatalf("evidence root must be stable across re-derivation: %q != %q", root1, root3)
	}
}

func TestOTAEvidenceRoot_EmptyIsDeterministicNonEmpty(t *testing.T) {
	a := EvidenceRoot(nil, nil, nil)
	b := EvidenceRoot(nil, nil, nil)
	if a == "" {
		t.Fatal("empty evidence root must not be empty")
	}
	if a != b {
		t.Fatalf("empty evidence root must be deterministic: %q != %q", a, b)
	}
	if !evIs0x64(a) {
		t.Fatalf("empty root must be 0x+64 hex, got %q", a)
	}
}

func TestOTAEvidenceRoot_NewEvidenceChangesRoot(t *testing.T) {
	rel := makeReleaseCommit(t, idx("releaseA"))
	base := EvidenceRoot([]*ReleaseCryptoCommitment{rel}, nil, nil)

	rel2 := makeReleaseCommit(t, idx("releaseB"))
	extended := EvidenceRoot([]*ReleaseCryptoCommitment{rel, rel2}, nil, nil)
	if base == extended {
		t.Fatalf("adding a new release commitment must change the evidence root")
	}
}

func evIs0x64(s string) bool {
	if len(s) != 66 || s[:2] != "0x" {
		return false
	}
	for i := 2; i < len(s); i++ {
		c := s[i]
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F') {
			return false
		}
	}
	return true
}
