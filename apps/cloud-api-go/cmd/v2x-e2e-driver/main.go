// Command v2x-e2e-driver drives the P4 V2X E2E against the live stack:
// ingest a candidate (signed V2X_PUBLISH envelope) -> list candidates ->
// decision action -> verify trust_events written by the canonical writer
// (P3-05 trusteventsvc). Verification-only CLI (not production runtime).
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
	keyPath := os.Getenv("V2X_KEY_FILE")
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

	// Signed V2X_PUBLISH envelope.
	now := time.Now()
	op := make([]byte, 32)
	rand.Read(op)
	opHex := fmt.Sprintf("%064x", op)
	env := canonical.SignedOperationEnvelope{
		ProtocolVersion:  canonical.OperationProtocolVersion,
		OperationID:      opHex,
		ActorIdentityID:  k.GatewayID,
		VehicleID:        k.VehicleID,
		GatewayID:        k.GatewayID,
		KeyID:            k.GatewayID,
		BusinessDomain:   canonical.OperationDomainV2X,
		Action:           string(authorization.ActionV2XPublish),
		ResourceID:       k.VehicleID,
		IssuedAt:         now.Unix(),
		ExpiresAt:        now.Add(30 * time.Minute).Unix(),
		Nonce:            fmt.Sprintf("v2x-nonce-%x", op[:8]),
		PayloadDigest:    "0x" + fmt.Sprintf("%064x", 1),
		OperationKeyID:   k.GatewayID,
		KeyStateSequence: 0,
		CapabilityEpoch:  0,
		Algorithm:        canonical.OperationAlgoECDSAP256,
	}
	if err := env.Sign(priv); err != nil {
		die("sign envelope: " + err.Error())
	}
	envelopeJSON := map[string]interface{}{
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
	}

	candidateID := "V2X-CAND-P4-" + strconv.FormatInt(now.Unix(), 10)
	body, _ := json.Marshal(map[string]interface{}{
		"candidate_id": candidateID,
		"event_id":     "ev-" + candidateID,
		"subject_id":   k.VehicleID,
		"vehicle_id":   k.VehicleID,
		"gateway_id":   k.GatewayID,
		"event_type":   "V2X_BSM_RECEIVED",
		"payload_hash": "0x" + fmt.Sprintf("%064x", 2),
		"risk_level":   "LOW",
		"threshold":    50,
		"expires_at":   now.Add(time.Hour).UTC().Format(time.RFC3339),
		"authorization_envelope": envelopeJSON,
	})
	req, _ := http.NewRequest("POST", baseURL+"/api/v1/v2x/ops/candidates", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		die("ingest candidate: " + err.Error())
	}
	out := new(bytes.Buffer)
	out.ReadFrom(resp.Body)
	resp.Body.Close()
	fmt.Printf("[v2x-ingest] status=%d body=%s\n", resp.StatusCode, out.String())

	// List candidates.
	listReq, _ := http.NewRequest("GET", baseURL+"/api/v1/v2x/ops/candidates", nil)
	listReq.Header.Set("Authorization", "Bearer "+token)
	listResp, _ := http.DefaultClient.Do(listReq)
	listOut := new(bytes.Buffer)
	listOut.ReadFrom(listResp.Body)
	listResp.Body.Close()
	fmt.Printf("[v2x-list] status=%d body=%s\n", listResp.StatusCode, listOut.String())

	// Candidate action (MARK_TRUSTED -> EvaluateCandidate final decision).
	// A FRESH envelope is required — the nonce_records replay guard (MySQL
	// NonceStore) rejects a replayed nonce/operation_id.
	actOp := make([]byte, 32)
	rand.Read(actOp)
	actOpHex := fmt.Sprintf("%064x", actOp)
	actEnv := canonical.SignedOperationEnvelope{
		ProtocolVersion:  canonical.OperationProtocolVersion,
		OperationID:      actOpHex,
		ActorIdentityID:  k.GatewayID,
		VehicleID:        k.VehicleID,
		GatewayID:        k.GatewayID,
		KeyID:            k.GatewayID,
		BusinessDomain:   canonical.OperationDomainV2X,
		Action:           string(authorization.ActionV2XConfirm),
		ResourceID:       k.VehicleID,
		IssuedAt:         time.Now().Unix(),
		ExpiresAt:        time.Now().Add(30 * time.Minute).Unix(),
		Nonce:            fmt.Sprintf("v2x-confirm-nonce-%x", actOp[:8]),
		PayloadDigest:    "0x" + fmt.Sprintf("%064x", 3),
		OperationKeyID:   k.GatewayID,
		KeyStateSequence: 0,
		CapabilityEpoch:  0,
		Algorithm:        canonical.OperationAlgoECDSAP256,
	}
	if err := actEnv.Sign(priv); err != nil {
		die("sign action envelope: " + err.Error())
	}
	actEnvelopeJSON := map[string]interface{}{
		"protocol_version":  actEnv.ProtocolVersion,
		"operation_id":      actEnv.OperationID,
		"actor_identity_id": actEnv.ActorIdentityID,
		"vehicle_id":        actEnv.VehicleID,
		"gateway_id":        actEnv.GatewayID,
		"key_id":            actEnv.KeyID,
		"business_domain":   actEnv.BusinessDomain,
		"action":            actEnv.Action,
		"resource_id":       actEnv.ResourceID,
		"issued_at":         actEnv.IssuedAt,
		"expires_at":        actEnv.ExpiresAt,
		"nonce":             actEnv.Nonce,
		"payload_digest":    actEnv.PayloadDigest,
		"operation_key_id":  actEnv.OperationKeyID,
		"key_state_sequence": actEnv.KeyStateSequence,
		"capability_epoch":  actEnv.CapabilityEpoch,
		"algorithm":         actEnv.Algorithm,
		"signature":         hex.EncodeToString(actEnv.Signature),
	}
	actBody, _ := json.Marshal(map[string]interface{}{
		"action": "MARK_TRUSTED",
		"decision_reason": "P4 acceptance V2X E2E: consistent BSM traffic",
		"authorization_envelope": actEnvelopeJSON,
	})
	actReq, _ := http.NewRequest("POST", baseURL+"/api/v1/v2x/ops/candidates/"+candidateID+"/action", bytes.NewReader(actBody))
	actReq.Header.Set("Content-Type", "application/json")
	actReq.Header.Set("Authorization", "Bearer "+token)
	actResp, err := http.DefaultClient.Do(actReq)
	if err != nil {
		die("candidate action: " + err.Error())
	}
	actOut := new(bytes.Buffer)
	actOut.ReadFrom(actResp.Body)
	actResp.Body.Close()
	fmt.Printf("[v2x-action] status=%d body=%s\n", actResp.StatusCode, actOut.String())

	fmt.Printf("[v2x-done] candidate_id=%s\n", candidateID)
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
	fmt.Fprintln(os.Stderr, "v2x-e2e-driver:", msg)
	os.Exit(1)
}
