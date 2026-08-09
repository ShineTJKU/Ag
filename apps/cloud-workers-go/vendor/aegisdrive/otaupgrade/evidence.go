package otaupgrade

// evidence.go implements a deterministic *business evidence aggregation root* for
// the OTA governance and multi-ECU upgrade engine (G3 GAP-1 fix). It mirrors the
// WP7 ObservationSetRoot pattern: instead of only per-object commitment hashes
// (ReleaseCryptoCommitment / UpgradePermit / KeyGrantCommitment) the OTA business
// now bundles those evidence records into a single Merkle-style commitment.
// 06 L212 requires each business (digital key / OTA / V2X) to carry an
// independent EvidenceRoot; the on-chain anchoring of this root is deferred to
// WP8 — this package only produces the deterministic off-chain commitment.
//
// The root is pure and deterministic: identical evidence sets always yield the
// same digest, independent of slice order (leaves are sorted before the tree).
// Every leaf is domain-prefixed so cross-record and cross-package roots cannot
// collide and a future auditor can re-derive each leaf independently.

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"sort"
)

// evU64 renders v as a big-endian 8-byte slice.
func evU64(v uint64) []byte {
	b := make([]byte, 8)
	binary.BigEndian.PutUint64(b, v)
	return b
}

// evH256 computes a length-prefixed, domain-prefixed deterministic digest.
func evH256(prefix string, parts ...[]byte) string {
	h := sha256.New()
	h.Write([]byte(prefix))
	for _, p := range parts {
		var lb [8]byte
		binary.BigEndian.PutUint64(lb[:], uint64(len(p)))
		h.Write(lb[:])
		h.Write(p)
	}
	return "0x" + hex.EncodeToString(h.Sum(nil))
}

// releaseEvidenceLeaf is the deterministic evidence leaf over a
// ReleaseCryptoCommitment. It binds the release id, the RC-01 immutable manifest
// hash, the content commitment and the scope/status so the leaf is a faithful
// evidence record of the release.
func releaseEvidenceLeaf(c *ReleaseCryptoCommitment) []byte {
	if c == nil {
		return []byte(evH256("AEGIS:OTA:RELEASE:LEAF:v1"))
	}
	return []byte(evH256("AEGIS:OTA:RELEASE:LEAF:v1",
		[]byte(c.ReleaseID), []byte(c.ManifestHash), []byte(c.PlainSHA256),
		[]byte(c.EncryptedSHA256), []byte(c.ChunkMerkleRoot), []byte(c.ContentKeyIDHash),
		evU64(uint64(c.ContentKeyVersion)), []byte(c.ContentAlgorithm),
		[]byte(string(c.EncryptScope)), []byte(c.KeyDerivation),
		evU64(c.CreatedBlock), []byte(c.Status), []byte(c.CommitmentHash),
	))
}

// permitEvidenceLeaf is the deterministic evidence leaf over an issued
// UpgradePermit. It binds the permit id to the full authorization context so the
// leaf is a faithful evidence record of the permit (including its governing trust
// decision snapshot and the release crypto commitment it authorizes).
func permitEvidenceLeaf(p *UpgradePermit) []byte {
	if p == nil {
		return []byte(evH256("AEGIS:OTA:PERMIT:LEAF:v1"))
	}
	return []byte(evH256("AEGIS:OTA:PERMIT:LEAF:v1",
		[]byte(p.PermitID), []byte(p.TransitionID), []byte(p.TransitionIntentHash),
		[]byte(p.ReleaseID), []byte(p.CampaignID), []byte(p.VehicleID),
		[]byte(p.GatewayBindingID), evU64(p.GatewayExecuteEpoch), []byte(p.TargetEcuSetRoot),
		[]byte(p.ManifestHash), []byte(p.ReleaseCryptoCommitmentHash), []byte(p.ChunkMerkleRoot),
		[]byte(p.ContentKeyIDHash), evU64(p.RequiredGatewayKeyAgreementEpoch),
		[]byte(p.ExpectedPostStateHash), []byte(p.TrustDecisionSnapshotID),
		[]byte(p.OtaTrustViewRoot), []byte(p.LegitimacySnapshotRoot),
		evU64(p.GatewayExecutionIndex), evU64(uint64(p.MaximumAttempts)),
		evU64(p.IssueBlock), evU64(p.ValidUntil), []byte(string(p.Status)),
	))
}

// keyGrantEvidenceLeaf is the deterministic evidence leaf over a
// KeyGrantCommitment. It binds the grant to its authorizing permit and the
// wrapped-CEK hash (never the CEK itself), so the leaf is a faithful evidence
// record of grant delivery.
func keyGrantEvidenceLeaf(g *KeyGrantCommitment) []byte {
	if g == nil {
		return []byte(evH256("AEGIS:OTA:KEYGRANT:LEAF:v1"))
	}
	return []byte(evH256("AEGIS:OTA:KEYGRANT:LEAF:v1",
		[]byte(g.KeyGrantID), []byte(g.PermitID), []byte(g.TransitionID),
		[]byte(g.ReleaseID), []byte(g.CampaignID), []byte(g.VehicleID),
		[]byte(g.GatewayBindingID), []byte(g.ContentKeyIDHash),
		evU64(uint64(g.ContentKeyVersion)), evU64(g.GatewayKeyAgreementEpoch),
		[]byte(g.WrappedCEKHash), []byte(g.WrapContextHash),
		[]byte(string(g.Status)), []byte(g.CommitmentHash),
	))
}

// merkleRootEvidence builds a deterministic binary Merkle root over the given
// leaf digests (domain-prefixed at every internal node). A nil/empty leaf set
// collapses to the domain-prefixed zero commitment, never an empty string.
func merkleRootEvidence(prefix string, leaves [][]byte) string {
	if len(leaves) == 0 {
		return evH256(prefix)
	}
	cur := make([][]byte, len(leaves))
	copy(cur, leaves)
	for len(cur) > 1 {
		next := make([][]byte, 0, (len(cur)+1)/2)
		for i := 0; i < len(cur); i += 2 {
			if i+1 < len(cur) {
				next = append(next, []byte(evH256(prefix, cur[i], cur[i+1])))
			} else {
				next = append(next, cur[i])
			}
		}
		cur = next
	}
	return evH256(prefix, cur[0])
}

// EvidenceRoot computes the deterministic business evidence aggregation root for
// the OTA governance engine over the supplied release commitments, upgrade
// permits and key-grant commitments. It is order-independent (leaves are sorted
// by hex digest before the tree) and reproducible. The empty set yields the
// deterministic zero commitment, still non-empty.
func EvidenceRoot(releases []*ReleaseCryptoCommitment, permits []*UpgradePermit, keyGrants []*KeyGrantCommitment) string {
	leaves := make([][]byte, 0, len(releases)+len(permits)+len(keyGrants))
	for _, c := range releases {
		leaves = append(leaves, releaseEvidenceLeaf(c))
	}
	for _, p := range permits {
		leaves = append(leaves, permitEvidenceLeaf(p))
	}
	for _, g := range keyGrants {
		leaves = append(leaves, keyGrantEvidenceLeaf(g))
	}
	sort.Slice(leaves, func(i, j int) bool { return string(leaves[i]) < string(leaves[j]) })
	return merkleRootEvidence("AEGIS:OTA:EVIDENCE:NODE:v1", leaves)
}
