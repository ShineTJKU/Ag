package mqttc

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
)

// mustTLS builds the mTLS config from PEM files.
func mustTLS(caFile, certFile, keyFile string) *tls.Config {
	pool := x509.NewCertPool()
	ca, err := os.ReadFile(caFile)
	if err != nil {
		panic(fmt.Sprintf("mqttc: read CA: %v", err))
	}
	if !pool.AppendCertsFromPEM(ca) {
		panic("mqttc: invalid CA PEM")
	}
	tc := &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12}
	if certFile != "" && keyFile != "" {
		cert, err := tls.LoadX509KeyPair(certFile, keyFile)
		if err != nil {
			panic(fmt.Sprintf("mqttc: load client cert: %v", err))
		}
		tc.Certificates = []tls.Certificate{cert}
	}
	return tc
}

// canonicalHash implements the frozen SignedEnvelopeV1 canonical hash
// (ADR-015 §2): SHA-256 over the length-prefixed concatenation of the 14
// fields in fixed order. Must match the cloud envelope.CanonicalHashV1.
func canonicalHash(env *Envelope) []byte {
	fields := []string{
		env.Version,
		env.MessageID,
		env.CorrelationID,
		env.MessageType,
		env.VehicleID,
		env.Issuer.AID,
		fmt.Sprintf("%d", env.Authority.KELSequence),
		env.Authority.KELEventDigest,
		fmt.Sprintf("%d", env.Authority.ControlEpoch),
		env.Authority.CapabilityID,
		env.Freshness.CreatedAt,
		env.Freshness.ExpiresAt,
		env.Freshness.Nonce,
		env.PayloadDigest,
	}
	h := sha256.New()
	for _, f := range fields {
		var lb [8]byte
		b := []byte(f)
		n := uint64(len(b))
		for i := 0; i < 8; i++ {
			lb[7-i] = byte(n >> (8 * i))
		}
		h.Write(lb[:])
		h.Write(b)
	}
	return h.Sum(nil)
}

// matchesDigest verifies a payload against its SHA-256 hex digest.
func matchesDigest(payload []byte, digestHex string) bool {
	sum := sha256.Sum256(payload)
	return hex.EncodeToString(sum[:]) == digestHex
}

// PublicKeyFromHex converts a hex-encoded Ed25519 public key.
func PublicKeyFromHex(hexStr string) (ed25519.PublicKey, error) {
	raw, err := hex.DecodeString(hexStr)
	if err != nil {
		return nil, err
	}
	if len(raw) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("ed25519 public key must be %d bytes, got %d", ed25519.PublicKeySize, len(raw))
	}
	return ed25519.PublicKey(raw), nil
}

// signEnvelope computes the payload digest (when missing) and the Ed25519
// signature over the frozen canonical hash (ADR-015 §2), then fills the
// signature block. Signing never covers the signature field or raw JSON.
func signEnvelope(env *Envelope, key ed25519.PrivateKey) error {
	if len(env.Payload) == 0 {
		return fmt.Errorf("sign: empty payload")
	}
	// Compact so the digest covers exactly the transmitted bytes (json.Marshal
	// compacts RawMessage on encode; mirrors envelope.Sign).
	if len(env.Payload) > 0 {
		var buf bytes.Buffer
		if err := json.Compact(&buf, env.Payload); err == nil {
			env.Payload = buf.Bytes()
		}
	}
	if env.PayloadDigest == "" {
		sum := sha256.Sum256(env.Payload)
		env.PayloadDigest = hex.EncodeToString(sum[:])
	}
	sig := ed25519.Sign(key, canonicalHash(env))
	env.Signature.Algorithm = "ed25519"
	env.Signature.SignerIndex = 0
	env.Signature.Value = hex.EncodeToString(sig)
	return nil
}
