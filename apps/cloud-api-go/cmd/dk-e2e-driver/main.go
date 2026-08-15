// Command dk-e2e-driver drives the P4 Digital Key E2E against the live stack:
// creates a signed RM2 DK_ISSUE envelope with the gateway's P-256 key and
// calls POST /api/v1/digital-key/authorizations, then revokes it. It is a
// verification-only CLI (not part of production runtime).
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

var baseURL = func() string { if v := os.Getenv("E2E_BASE_URL"); v != "" { return v }; return "http://127.0.0.1:8000" }()

type savedKey struct {
	VehicleID  string `json:"vehicle_id"`
	GatewayID  string `json:"gateway_id"`
	DB64       string `json:"d_b64"`
	XB64       string `json:"x_b64"`
	YB64       string `json:"y_b64"`
	PublicKey  string `json:"public_key"`
	Fingerprint string `json:"fingerprint"`
}

func main() {
	keyPath := os.Getenv("DK_KEY_FILE")
	if keyPath == "" {
		keyPath = "runtime/tmp/evidence_key.json"
	}
	kb, err := os.ReadFile(keyPath)
	if err != nil {
		die("read key: " + err.Error())
	}
	var k savedKey
	if err := json.Unmarshal(kb, &k); err != nil {
		die("parse key: " + err.Error())
	}
	dBytes, _ := base64.StdEncoding.DecodeString(k.DB64)
	xBytes, _ := base64.StdEncoding.DecodeString(k.XB64)
	yBytes, _ := base64.StdEncoding.DecodeString(k.YB64)
	priv := &ecdsa.PrivateKey{
		PublicKey: ecdsa.PublicKey{Curve: elliptic.P256(),
			X: new(big.Int).SetBytes(xBytes), Y: new(big.Int).SetBytes(yBytes)},
		D: new(big.Int).SetBytes(dBytes),
	}

	adminPass := os.Getenv("AEGIS_ADMIN_PASSWORD")
	if adminPass == "" {
		die("AEGIS_ADMIN_PASSWORD required")
	}
	token := login(adminPass)

	// Build a signed RM2 DK_ISSUE envelope (canonical package, low-S).
	op := make([]byte, 32)
	rand.Read(op)
	opHex := fmt.Sprintf("%064x", op)
	now := time.Now()
	env := canonical.SignedOperationEnvelope{
		ProtocolVersion:  canonical.OperationProtocolVersion,
		OperationID:      opHex,
		ActorIdentityID:  k.GatewayID,
		VehicleID:        k.VehicleID,
		GatewayID:        k.GatewayID,
		KeyID:            k.GatewayID,
		BusinessDomain:   canonical.OperationDomainDigitalKey,
		Action:           string(authorization.ActionDKIssue),
		ResourceID:       k.VehicleID,
		IssuedAt:         now.Unix(),
		ExpiresAt:        now.Add(30 * time.Minute).Unix(),
		Nonce:            fmt.Sprintf("dk-nonce-%x", op[:8]),
		PayloadDigest:    "0x" + fmt.Sprintf("%064x", 1),
		OperationKeyID:   k.GatewayID,
		KeyStateSequence: 0,
		CapabilityEpoch:  1,
		Algorithm:        canonical.OperationAlgoECDSAP256,
	}
	if err := env.Sign(priv); err != nil {
		die("sign envelope: " + err.Error())
	}

	authID := "DK-AUTH-P4-" + strconv.FormatInt(now.Unix(), 10)
	body := map[string]interface{}{
		"authorization_id": authID,
		"key_id":           "DK-KEY-P4-" + strconv.FormatInt(now.Unix(), 10),
		"subject_id":       k.VehicleID,
		"vehicle_id":       k.VehicleID,
		"gateway_id":       k.GatewayID,
		"scopes":           []string{"unlock", "start"},
		"valid_from":       now.UTC().Format(time.RFC3339),
		"valid_until":      now.Add(24 * time.Hour).UTC().Format(time.RFC3339),
		"reason":           "P4 acceptance DK E2E",
		"authorization_envelope": map[string]interface{}{
			"protocol_version":  env.ProtocolVersion,
			"operation_id":      env.OperationID,
			"actor_identity_id": env.ActorIdentityID,
			"vehicle_id":        env.VehicleID,
			"gateway_id":        env.GatewayID,
			"key_id":            env.KeyID,
			"business_domain":   env.BusinessDomain,
			"action":            env.Action,
			"resource_id":       env.ResourceID,
			"issued_at":         env.IssuedAt,
			"expires_at":        env.ExpiresAt,
			"nonce":             env.Nonce,
			"payload_digest":    env.PayloadDigest,
			"operation_key_id":  env.OperationKeyID,
			"key_state_sequence": env.KeyStateSequence,
			"capability_epoch":  env.CapabilityEpoch,
			"algorithm":         env.Algorithm,
			"signature":         hex.EncodeToString(env.Signature),
		},
	}
	bb, _ := json.Marshal(body)
	req, _ := http.NewRequest("POST", baseURL+"/api/v1/digital-key/authorizations", bytes.NewReader(bb))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		die("dk create http: " + err.Error())
	}
	respBody := new(bytes.Buffer)
	respBody.ReadFrom(resp.Body)
	resp.Body.Close()
	fmt.Printf("[dk-create] status=%d body=%s\n", resp.StatusCode, respBody.String())

	// List
	listReq, _ := http.NewRequest("GET", baseURL+"/api/v1/digital-key/authorizations?vehicle_id="+k.VehicleID, nil)
	listReq.Header.Set("Authorization", "Bearer "+token)
	listResp, err := http.DefaultClient.Do(listReq)
	if err != nil {
		die("dk list http: " + err.Error())
	}
	listBody := new(bytes.Buffer)
	listBody.ReadFrom(listResp.Body)
	listResp.Body.Close()
	fmt.Printf("[dk-list] status=%d body=%s\n", listResp.StatusCode, listBody.String())

	// Revoke with a signed DK_REVOKE envelope (key_id in path; the revoke is
	// itself a governed typed action per RM2-04P-WIRE).
	revEnv := canonical.SignedOperationEnvelope{
		ProtocolVersion:  canonical.OperationProtocolVersion,
		OperationID:      opHex,
		ActorIdentityID:  k.GatewayID,
		VehicleID:        k.VehicleID,
		GatewayID:        k.GatewayID,
		KeyID:            k.GatewayID,
		BusinessDomain:   canonical.OperationDomainDigitalKey,
		Action:           string(authorization.ActionDKRevoke),
		ResourceID:       k.VehicleID,
		IssuedAt:         time.Now().Unix(),
		ExpiresAt:        time.Now().Add(30 * time.Minute).Unix(),
		Nonce:            fmt.Sprintf("dk-revoke-nonce-%x", op[:8]),
		PayloadDigest:    "0x" + fmt.Sprintf("%064x", 1),
		OperationKeyID:   k.GatewayID,
		KeyStateSequence: 0,
		CapabilityEpoch:  1,
		Algorithm:        canonical.OperationAlgoECDSAP256,
	}
	if err := revEnv.Sign(priv); err != nil {
		die("sign revoke envelope: " + err.Error())
	}
	revBody, _ := json.Marshal(map[string]interface{}{
		"reason": "P4 acceptance revoke",
		"authorization_envelope": map[string]interface{}{
			"protocol_version":  revEnv.ProtocolVersion,
			"operation_id":      revEnv.OperationID,
			"actor_identity_id": revEnv.ActorIdentityID,
			"vehicle_id":        revEnv.VehicleID,
			"gateway_id":        revEnv.GatewayID,
			"key_id":            revEnv.KeyID,
			"business_domain":   revEnv.BusinessDomain,
			"action":            revEnv.Action,
			"resource_id":       revEnv.ResourceID,
			"issued_at":         revEnv.IssuedAt,
			"expires_at":        revEnv.ExpiresAt,
			"nonce":             revEnv.Nonce,
			"payload_digest":    revEnv.PayloadDigest,
			"operation_key_id":  revEnv.OperationKeyID,
			"key_state_sequence": revEnv.KeyStateSequence,
			"capability_epoch":  revEnv.CapabilityEpoch,
			"algorithm":         revEnv.Algorithm,
			"signature":         hex.EncodeToString(revEnv.Signature),
		},
	})
	keyIDParam := fmt.Sprintf("DK-KEY-P4-%d", now.Unix())
	revReq, _ := http.NewRequest("POST", baseURL+"/api/v1/digital-key/authorizations/"+keyIDParam+"/revoke", bytes.NewReader(revBody))
	revReq.Header.Set("Content-Type", "application/json")
	revReq.Header.Set("Authorization", "Bearer "+token)
	revResp, err := http.DefaultClient.Do(revReq)
	if err != nil {
		die("dk revoke http: " + err.Error())
	}
	revBodyOut := new(bytes.Buffer)
	revBodyOut.ReadFrom(revResp.Body)
	revResp.Body.Close()
	fmt.Printf("[dk-revoke] status=%d body=%s\n", revResp.StatusCode, revBodyOut.String())
	fmt.Printf("[dk-done] auth_id=%s key_id=%s\n", authID, keyIDParam)
}

func login(password string) string {
	body, _ := json.Marshal(map[string]string{"username": "admin", "password": password})
	resp, err := http.Post(baseURL+"/api/v1/auth/login", "application/json", bytes.NewReader(body))
	if err != nil {
		die("login: " + err.Error())
	}
	defer resp.Body.Close()
	var parsed struct {
		Data struct {
			AccessToken string `json:"access_token"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		die("parse login: " + err.Error())
	}
	if parsed.Data.AccessToken == "" {
		die("login returned no token")
	}
	return parsed.Data.AccessToken
}

func die(msg string) {
	fmt.Fprintln(os.Stderr, "dk-e2e-driver:", msg)
	os.Exit(1)
}
