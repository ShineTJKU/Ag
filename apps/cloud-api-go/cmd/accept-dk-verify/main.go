// Command accept-dk-verify drives F-013 (DK valid_until RFC3339 validation)
// verification against the live acceptance instance using a real signed RM2
// DK_ISSUE envelope (verification-only CLI, not part of production runtime).
package main

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"os"
	"strconv"
	"time"

	"aegisdrive/canonical"
	"aegisdrive/cloud-api-go/internal/authorization"
)

var baseURL = func() string { if v := os.Getenv("E2E_BASE_URL"); v != "" { return v }; return "http://127.0.0.1:8100" }()

func die(format string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}

func main() {
	adminPass := os.Getenv("AEGIS_ADMIN_PASSWORD")
	if adminPass == "" { die("AEGIS_ADMIN_PASSWORD required") }
	kb, err := os.ReadFile("runtime/tmp/evidence_key.json")
	if err != nil { die("read key: %v", err) }
	var k struct {
		VehicleID string `json:"vehicle_id"`
		GatewayID string `json:"gateway_id"`
		DB64      string `json:"d_b64"`
		XB64      string `json:"x_b64"`
		YB64      string `json:"y_b64"`
	}
	if err := json.Unmarshal(kb, &k); err != nil { die("parse key: %v", err) }
	dB, _ := base64.StdEncoding.DecodeString(k.DB64)
	xB, _ := base64.StdEncoding.DecodeString(k.XB64)
	yB, _ := base64.StdEncoding.DecodeString(k.YB64)
	priv := &ecdsa.PrivateKey{PublicKey: ecdsa.PublicKey{Curve: elliptic.P256(), X: new(big.Int).SetBytes(xB), Y: new(big.Int).SetBytes(yB)}, D: new(big.Int).SetBytes(dB)}

	loginBody, _ := json.Marshal(map[string]string{"username": "admin", "password": adminPass})
	lr, err := http.Post(baseURL+"/api/v1/auth/login", "application/json", bytes.NewReader(loginBody))
	if err != nil { die("login: %v", err) }
	var lp struct { Data struct { AccessToken string `json:"access_token"` } `json:"data"` }
	json.NewDecoder(lr.Body).Decode(&lp)
	lr.Body.Close()
	token := lp.Data.AccessToken

	// Build a signed DK_ISSUE envelope (mirrors dk-e2e-driver).
	op := make([]byte, 32)
	rand.Read(op)
	now := time.Now()
	env := canonical.SignedOperationEnvelope{
		ProtocolVersion: canonical.OperationProtocolVersion,
		OperationID:     fmt.Sprintf("%064x", op),
		ActorIdentityID: k.GatewayID,
		VehicleID:       k.VehicleID,
		GatewayID:       k.GatewayID,
		KeyID:           k.GatewayID,
		BusinessDomain:  canonical.OperationDomainDigitalKey,
		Action:          string(authorization.ActionDKIssue),
		ResourceID:      k.VehicleID,
		IssuedAt:        now.Unix(),
		ExpiresAt:       now.Add(30 * time.Minute).Unix(),
		Nonce:           fmt.Sprintf("f13-nonce-%x", op[:8]),
		PayloadDigest:   "0x" + fmt.Sprintf("%064x", 1),
		OperationKeyID:  k.GatewayID,
		KeyStateSequence: 0,
		CapabilityEpoch:  1,
		Algorithm:        canonical.OperationAlgoECDSAP256,
	}
	if err := env.Sign(priv); err != nil { die("sign: %v", err) }

	newEnv := func() canonical.SignedOperationEnvelope {
		op := make([]byte, 32)
		rand.Read(op)
		e := canonical.SignedOperationEnvelope{
			ProtocolVersion: canonical.OperationProtocolVersion,
			OperationID:     fmt.Sprintf("%064x", op),
			ActorIdentityID: k.GatewayID, VehicleID: k.VehicleID, GatewayID: k.GatewayID,
			KeyID: k.GatewayID, BusinessDomain: canonical.OperationDomainDigitalKey,
			Action: string(authorization.ActionDKIssue), ResourceID: k.VehicleID,
			IssuedAt: time.Now().Unix(), ExpiresAt: time.Now().Add(30 * time.Minute).Unix(),
			Nonce: fmt.Sprintf("f13-nonce-%x", op[:8]), PayloadDigest: "0x" + fmt.Sprintf("%064x", 1),
			OperationKeyID: k.GatewayID, KeyStateSequence: 0, CapabilityEpoch: 1,
			Algorithm: canonical.OperationAlgoECDSAP256,
		}
		if err := e.Sign(priv); err != nil { die("sign: %v", err) }
		return e
	}

	post := func(validUntil string) (int, string) {
		e := newEnv()
		body, _ := json.Marshal(map[string]interface{}{
			"authorization_id": "F13AUTH-" + strconv.FormatInt(time.Now().UnixNano(), 10),
			"key_id":           "F13KEY-" + strconv.FormatInt(time.Now().UnixNano(), 10),
			"subject_id":       k.VehicleID,
			"vehicle_id":       k.VehicleID,
			"gateway_id":       k.GatewayID,
			"scopes":           []string{"unlock"},
			"valid_from":       time.Now().UTC().Format(time.RFC3339),
			"valid_until":      validUntil,
			"authorization_envelope": map[string]interface{}{
				"protocol_version": e.ProtocolVersion, "operation_id": e.OperationID,
				"actor_identity_id": e.ActorIdentityID, "vehicle_id": e.VehicleID, "gateway_id": e.GatewayID,
				"key_id": e.KeyID, "business_domain": e.BusinessDomain, "action": e.Action,
				"resource_id": e.ResourceID, "issued_at": e.IssuedAt, "expires_at": e.ExpiresAt,
				"nonce": e.Nonce, "payload_digest": e.PayloadDigest, "operation_key_id": e.OperationKeyID,
				"key_state_sequence": e.KeyStateSequence, "capability_epoch": e.CapabilityEpoch,
				"algorithm": e.Algorithm, "signature": hex.EncodeToString(e.Signature),
			},
		})
		req, _ := http.NewRequest("POST", baseURL+"/api/v1/digital-key/authorizations", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)
		resp, err := http.DefaultClient.Do(req)
		if err != nil { die("post: %v", err) }
		defer resp.Body.Close()
		buf := new(bytes.Buffer)
		buf.ReadFrom(resp.Body)
		return resp.StatusCode, buf.String()
	}

	st, body := post(time.Now().Add(24 * time.Hour).UTC().Format(time.RFC3339))
	fmt.Printf("[valid] status=%d body=%s\n", st, body[:min(len(body), 200)])
	st2, body2 := post("not-a-rfc3339-date")
	fmt.Printf("[invalid] status=%d body=%s\n", st2, body2[:min(len(body2), 200)])

	if st == 200 && st2 == 400 {
		fmt.Println("F-013 VERIFY PASS")
	} else {
		fmt.Println("F-013 VERIFY FAIL")
	}
}

func min(a, b int) int { if a < b { return a }; return b }
