// Command gateway-sign-rig is a minimal vehicle-gateway signing rig for the
// AegisTrust V2.9.2 production-chain E2E (P0-9 Digital Key, P0-10 V2X) and for
// the cross-language low-S golden-vector check required by decision D5.
//
// Usage:
//
//	go run ./cmd/gateway-sign-rig golden           # print 3 reproducible golden vectors (JSON)
//	go run ./cmd/gateway-sign-rig sign            # sign a sample envelope -> DER hex (stochastic low-S)
//
// The rig signs the AEGIS-SIGN-V1 canonical signing base
// (protocol.RequestSigningBase) with ECDSA-P256-SHA256 and MANDATORY low-S
// normalization, in EXACTLY the format the Cloud API GatewaySignature verifier
// accepts. Golden vectors are RFC 6979 deterministic and are meant to be
// reproduced byte-for-byte by the C++ gateway.
package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"os"

	"aegisdrive/cloud-api-go/internal/gatewaysigrig"
	appcrypto "aegisdrive/cloud-api-go/internal/infrastructure/crypto"
	"aegisdrive/cloud-api-go/internal/protocol"
)

// fixedPrivHex is a fixed 64-hex P-256 private scalar used only for
// reproducible golden vectors (RFC6979_USAGE = TEST_VECTOR_ONLY). It is test
// material, never a production secret.
const fixedPrivHex = "9f8f6a9a2f0f3e1c7b4d5e6a7b8c9d0e1f2a3b4c5d6e7f8091a2b3c4d5e6f7a8"

func sampleEnv(method, path, veh, gw, id, ts, nonce string) gatewaysigrig.SignedOperationEnvelope {
	bodyHash, err := protocol.BodyHash(map[string]any{"scenario": "gateway-sign-rig"})
	if err != nil {
		panic(err)
	}
	return gatewaysigrig.SignedOperationEnvelope{
		ProtocolVersion: protocol.SignatureVersion,
		Method:          method,
		Path:            path,
		BodyHash:        bodyHash,
		VehicleID:       veh,
		GatewayID:       gw,
		IdentityID:      id,
		Timestamp:       ts,
		Nonce:           nonce,
		KeyID:           "key-cn-01",
	}
}

func main() {
	cmd := "golden"
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}
	switch cmd {
	case "sign":
		if err := runSign(); err != nil {
			fmt.Fprintln(os.Stderr, "sign:", err)
			os.Exit(1)
		}
	case "golden":
		if err := runGolden(); err != nil {
			fmt.Fprintln(os.Stderr, "golden:", err)
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q (want: golden|sign)\n", cmd)
		os.Exit(2)
	}
}

func privateKeyFromHex(privHex string) (*ecdsa.PrivateKey, error) {
	d, err := hex.DecodeString(privHex)
	if err != nil {
		return nil, err
	}
	if len(d) != 32 {
		return nil, fmt.Errorf("private key must be 32 bytes")
	}
	priv := &ecdsa.PrivateKey{
		PublicKey: ecdsa.PublicKey{Curve: elliptic.P256()},
		D:         new(big.Int).SetBytes(d),
	}
	priv.PublicKey.X, priv.PublicKey.Y = elliptic.P256().ScalarBaseMult(d)
	return priv, nil
}

func aegisPublicKeyStr(priv *ecdsa.PrivateKey) string {
	sec1 := append([]byte{0x04}, priv.PublicKey.X.FillBytes(make([]byte, 32))...)
	sec1 = append(sec1, priv.PublicKey.Y.FillBytes(make([]byte, 32))...)
	return protocol.GatewayPublicKeyPrefix + base64.StdEncoding.EncodeToString(sec1)
}

func runSign() error {
	priv, err := privateKeyFromHex(fixedPrivHex)
	if err != nil {
		return err
	}
	env := sampleEnv("POST", "/api/v1/digital-keys/unlock", "VEH-P09-0001", "GW-P09-0001", "ID-P09-0001", "1720000000", "nonce-rig-01")
	sig, err := gatewaysigrig.SignEnvelopeLowS(priv, env)
	if err != nil {
		return err
	}
	// Cross-check against the Cloud API production verifier (fail closed).
	pubStr := aegisPublicKeyStr(priv)
	pub, err := appcrypto.ParseGatewayPublicKey(pubStr)
	if err != nil {
		return fmt.Errorf("parse pub: %w", err)
	}
	if err := appcrypto.VerifyGatewaySignature(pub, env.RequestSigningBase(), sig); err != nil {
		return fmt.Errorf("self-check verifier rejected rig signature: %w", err)
	}
	out := map[string]string{
		"signing_base":      env.RequestSigningBase(),
		"algorithm":         protocol.SignatureAlgorithmECDSA,
		"public_key_aegis":  pubStr,
		"signature_hex_der": sig,
	}
	b, _ := json.MarshalIndent(out, "", "  ")
	fmt.Println(string(b))
	return nil
}

func runGolden() error {
	vectors := []struct {
		name                                 string
		method, path, veh, gw, id, ts, nonce string
	}{
		{"digital-key-unlock", "POST", "/api/v1/digital-keys/unlock", "VEH-DK-001", "GW-DK-001", "ID-DK-001", "1720000010", "dk-nonce-01"},
		{"ota-manifest-fetch", "GET", "/api/v1/ota/releases/REL-001/manifest", "VEH-OTA-001", "GW-OTA-001", "ID-OTA-001", "1720000020", "ota-nonce-01"},
		{"v2x-event-report", "POST", "/api/v1/v2x/events", "VEH-V2X-001", "GW-V2X-001", "ID-V2X-001", "1720000030", "v2x-nonce-01"},
	}
	priv, err := privateKeyFromHex(fixedPrivHex)
	if err != nil {
		return err
	}
	for _, v := range vectors {
		env := sampleEnv(v.method, v.path, v.veh, v.gw, v.id, v.ts, v.nonce)
		gv, err := gatewaysigrig.GenerateGoldenVector(fixedPrivHex, env)
		if err != nil {
			return err
		}
		// Determinism guard: same key + payload -> byte-identical signature.
		gv2, _ := gatewaysigrig.GenerateGoldenVector(fixedPrivHex, env)
		if gv2 == nil || gv2.SignatureHexDER != gv.SignatureHexDER {
			return fmt.Errorf("%s: golden not deterministic", v.name)
		}
		gv.PublicKeyAegis = aegisPublicKeyStr(priv)
		b, _ := json.MarshalIndent(map[string]any{"name": v.name, "golden": gv}, "", "  ")
		fmt.Println(string(b))
	}
	return nil
}
