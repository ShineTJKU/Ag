package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"

	"aegisdrive/cloud-api-go/internal/protocol"
)

type enrollRequest struct {
	EnrollmentToken            string `json:"enrollment_token"`
	GatewayID                  string `json:"gateway_id"`
	PublicKey                  string `json:"public_key"`
	PublicKeyFingerprint       string `json:"public_key_fingerprint"`
	Nonce                      string `json:"nonce"`
	ProofOfPossessionSignature string `json:"proof_of_possession_signature"`
	SoftwareVersion            string `json:"software_version"`
}

func main() {
	if len(os.Args) < 4 {
		fmt.Fprintln(os.Stderr, "usage: enroll-tool <vehicle_id> <gateway_id> <enrollment_token>")
		os.Exit(1)
	}
	vehicleID := os.Args[1]
	gatewayID := os.Args[2]
	token := os.Args[3]

	// Generate P-256 key
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		panic(err)
	}

	// SEC1 uncompressed public key (65 bytes: 0x04 || X(32) || Y(32))
	x := priv.X.FillBytes(make([]byte, 32))
	y := priv.Y.FillBytes(make([]byte, 32))
	sec1 := make([]byte, 0, 65)
	sec1 = append(sec1, 0x04)
	sec1 = append(sec1, x...)
	sec1 = append(sec1, y...)
	sec1B64 := base64.StdEncoding.EncodeToString(sec1)
	publicKey := "AEGIS-ECDH-P256:" + sec1B64

	// Compute fingerprint via protocol library
	fingerprint := protocol.FingerprintFromAegisString(publicKey)

	// Generate nonce
	nonceBytes := make([]byte, 16)
	rand.Read(nonceBytes)
	nonce := hex.EncodeToString(nonceBytes)

	// PoP signing base: vehicle_id|gateway_id|public_key_fingerprint|pairing_token|nonce
	signingBase := vehicleID + "|" + gatewayID + "|" + fingerprint + "|" + token + "|" + nonce

	// Sign with ECDSA-P256-SHA256 (ASN.1 DER, matching ecdsa.VerifyASN1 on cloud-api side)
	hash := sha256.Sum256([]byte(signingBase))
	der, err := ecdsa.SignASN1(rand.Reader, priv, hash[:])
	if err != nil {
		panic(err)
	}
	signature := hex.EncodeToString(der)

	// Build request
	req := enrollRequest{
		EnrollmentToken:            token,
		GatewayID:                  gatewayID,
		PublicKey:                  publicKey,
		PublicKeyFingerprint:       fingerprint,
		Nonce:                      nonce,
		ProofOfPossessionSignature: signature,
		SoftwareVersion:            "enroll-tool-e2e",
	}

	// Output JSON
	out, _ := json.MarshalIndent(req, "", "  ")
	fmt.Println(string(out))

	// Also output debug info to stderr
	fmt.Fprintln(os.Stderr, "PUBLIC_KEY:", publicKey)
	fmt.Fprintln(os.Stderr, "FINGERPRINT:", fingerprint)
	fmt.Fprintln(os.Stderr, "SIGNING_BASE:", signingBase)
	fmt.Fprintln(os.Stderr, "SIGNATURE:", signature)
}
