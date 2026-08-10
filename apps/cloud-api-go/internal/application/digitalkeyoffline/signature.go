package digitalkeyoffline

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math/big"
)

// signature.go — reference request signature scheme (canonical digest +
// DER-encoded low-S ECDSA P-256), matching the project's strict JWS/JWT posture:
// algorithm allowlist (P-256 only), low-S mandatory, explicit high-S rejection.
// The signable bytes use the same deterministic canonical-hash convention as
// packages/canonical SignedOperationEnvelope so the C++ verifier (08C) and the
// reference always derive THE SAME bytes for the same request.

var nAmover2 = new(big.Int).Rsh(elliptic.P256().Params().N, 1)

// requestSignableJSON is the exact JSON object a device signs for an offline
// use request (D2 §63). Field names and ordering are frozen — any change
// invalidates every existing request signature and breaks cross-language C++
// conformance (08C must reproduce this byte-for-byte).
type requestSignableJSON struct {
	ProtocolVersion       string `json:"protocol_version"`
	RequestID             string `json:"request_id"`
	LeaseID               string `json:"lease_id"`
	SequenceNo            uint32 `json:"sequence_no"`
	Counter               uint64 `json:"counter"`
	DeviceID              string `json:"device_id"`
	VehicleID             string `json:"vehicle_id"`
	GatewayID             string `json:"gateway_id"`
	Action                string `json:"action"`
	Nonce                 string `json:"nonce"`
	AuthorityCheckpointID string `json:"authority_checkpoint_id"`
	PayloadDigest         string `json:"payload_digest"`
	RequestedAt           string `json:"requested_at"` // RFC3339 UTC seconds
}

// RequestSigningDigest returns the canonical bytes a device signs for an
// offline use request. Exported so test vectors and the C++ conformance suite
// can recompute the exact digest.
func RequestSigningDigest(req *OfflineUseRequest) ([]byte, error) {
	if req == nil {
		return nil, fmt.Errorf("offline request nil")
	}
	obj := requestSignableJSON{
		ProtocolVersion:       req.ProtocolVersion,
		RequestID:             req.RequestID,
		LeaseID:               req.LeaseID,
		SequenceNo:            req.SequenceNo,
		Counter:               req.Counter,
		DeviceID:              req.DeviceID,
		VehicleID:             req.VehicleID,
		GatewayID:             req.GatewayID,
		Action:                req.Action,
		Nonce:                 req.Nonce,
		AuthorityCheckpointID: req.AuthorityCheckpointID,
		PayloadDigest:         req.PayloadDigest,
		RequestedAt:           req.RequestedAt.UTC().Format("2006-01-02T15:04:05Z"),
	}
	b, err := json.Marshal(obj)
	if err != nil {
		return nil, fmt.Errorf("offline request marshal: %w", err)
	}
	h := sha256.Sum256(b)
	return h[:], nil
}

// VerifyOfflineRequestSignature verifies the request signature: DER-decodes the
// ECDSA P-256 (R,S), rejects high-S (S > n/2), requires r,s in (0,n), then
// ECDSA-verifies the deterministic signing digest. low-S is enforced on the
// VERIFY side (project rule: HIGH-S DENY) — a signer that emits the high-S twin
// is rejected. Algorithm allowlist: P-256 only.
func VerifyOfflineRequestSignature(pub *ecdsa.PublicKey, req *OfflineUseRequest, signDER []byte) bool {
	if pub == nil || req == nil || len(signDER) == 0 {
		return false
	}
	// algorithm allowlist: the reference only accepts P-256 — no HS256/RS256/
	// EdDSA fallback in the profile.
	if pub.Curve != elliptic.P256() {
		return false
	}
	digest, err := RequestSigningDigest(req)
	if err != nil {
		return false
	}
	r, s, err := derToRS(signDER, elliptic.P256().Params().N)
	if err != nil {
		return false
	}
	if s.Cmp(nAmover2) > 0 { // high-S -> DENY (team rule)
		return false
	}
	return ecdsa.Verify(pub, digest, r, s)
}

// derToRS decodes an ASN.1 DER SEQUENCE { INTEGER r, INTEGER s } for P-256.
func derToRS(der []byte, n *big.Int) (*big.Int, *big.Int, error) {
	if len(der) < 8 || der[0] != 0x30 { // SEQUENCE tag
		return nil, nil, fmt.Errorf("bad DER SEQUENCE")
	}
	pos := 2 // skip tag + total-length byte (P-256 DER sigs are < 128 bytes)
	r, next, err := derInt(der, pos, n)
	if err != nil {
		return nil, nil, err
	}
	s, _, err := derInt(der, next, n)
	if err != nil {
		return nil, nil, err
	}
	return r, s, nil
}

func derInt(der []byte, pos int, n *big.Int) (*big.Int, int, error) {
	if pos+2 > len(der) || der[pos] != 0x02 { // INTEGER tag
		return nil, 0, fmt.Errorf("bad DER INTEGER")
	}
	lenB := int(der[pos+1])
	start := pos + 2
	end := start + lenB
	if lenB <= 0 || end > len(der) {
		return nil, 0, fmt.Errorf("bad INT length")
	}
	val := new(big.Int).SetBytes(der[start:end])
	if val.Sign() <= 0 || val.Cmp(n) >= 0 {
		return nil, 0, fmt.Errorf("int out of (0,n)")
	}
	return val, end, nil
}
