// Command dk-ops-dup (AUDIT-ONLY tool, not production): replays F-012 -
// duplicate digital-key ops request_id must return 409 CONFLICT. It drives the
// live acceptance instance with FRESH signed DK_CONTROL envelopes (new
// operation_id/nonce per call) and the same request_id.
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
)

var baseURL = func() string { if v := os.Getenv("E2E_BASE_URL"); v != "" { return v }; return "http://127.0.0.1:8100" }()

func die(msg string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, "dk-ops-dup: "+msg+"\n", args...)
	os.Exit(1)
}

func main() {
	adminPass := os.Getenv("AEGIS_ADMIN_PASSWORD")
	if adminPass == "" { die("AEGIS_ADMIN_PASSWORD required") }
	keyPath := os.Getenv("DK_KEY_FILE")
	if keyPath == "" { keyPath = "runtime/tmp/evidence_key.json" }
	kb, err := os.ReadFile(keyPath)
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

	// login
	lb, _ := json.Marshal(map[string]string{"username": "admin", "password": adminPass})
	lr, err := http.Post(baseURL+"/api/v1/auth/login", "application/json", bytes.NewReader(lb))
	if err != nil { die("login: %v", err) }
	var lp struct{ Data struct{ AccessToken string `json:"access_token"` } `json:"data"` }
	json.NewDecoder(lr.Body).Decode(&lp)
	lr.Body.Close()
	token := lp.Data.AccessToken
	if token == "" { die("no token") }

	newEnvelope := func(noncePrefix string) map[string]interface{} {
		op := make([]byte, 32)
		rand.Read(op)
		now := time.Now()
		e := canonical.SignedOperationEnvelope{
			ProtocolVersion: canonical.OperationProtocolVersion,
			OperationID:     fmt.Sprintf("%064x", op),
			ActorIdentityID: k.GatewayID,
			VehicleID:       k.VehicleID,
			GatewayID:       k.GatewayID,
			KeyID:           k.GatewayID,
			BusinessDomain:  canonical.OperationDomainDigitalKey,
			Action:          "DK_CONTROL",
			ResourceID:      k.VehicleID,
			IssuedAt:        now.Unix(),
			ExpiresAt:       now.Add(30 * time.Minute).Unix(),
			Nonce:           fmt.Sprintf("%s-nonce-%x", noncePrefix, op[:8]),
			PayloadDigest:   "0x" + fmt.Sprintf("%064x", 1),
			OperationKeyID:  k.GatewayID,
			KeyStateSequence: 0,
			CapabilityEpoch: 1,
			Algorithm:       canonical.OperationAlgoECDSAP256,
		}
		if err := e.Sign(priv); err != nil { die("sign: %v", err) }
		return map[string]interface{}{
			"protocol_version": e.ProtocolVersion, "operation_id": e.OperationID,
			"actor_identity_id": e.ActorIdentityID, "vehicle_id": e.VehicleID, "gateway_id": e.GatewayID,
			"key_id": e.KeyID, "business_domain": e.BusinessDomain, "action": e.Action,
			"resource_id": e.ResourceID, "issued_at": e.IssuedAt, "expires_at": e.ExpiresAt,
			"nonce": e.Nonce, "payload_digest": e.PayloadDigest, "operation_key_id": e.OperationKeyID,
			"key_state_sequence": e.KeyStateSequence, "capability_epoch": e.CapabilityEpoch,
			"algorithm": e.Algorithm, "signature": hex.EncodeToString(e.Signature),
		}
	}

	requestID := "ACC-AUD-REQ-" + strconv.FormatInt(time.Now().UnixNano(), 10)
	post := func() (int, string) {
		body, _ := json.Marshal(map[string]interface{}{
			"request_id": requestID,
			"vehicle_id": k.VehicleID,
			"gateway_id": k.GatewayID,
			"requester_id": "ACC-AUD-OPERATOR",
			"requested_scopes": []string{"unlock"},
			"valid_until": time.Now().Add(24 * time.Hour).UTC().Format(time.RFC3339),
			"reason": "audit replay F-012 duplicate request_id",
			"authorization_envelope": newEnvelope("aud-dk-ctl"),
		})
		req, _ := http.NewRequest("POST", baseURL+"/api/v1/digital-key/ops/requests", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)
		resp, err := http.DefaultClient.Do(req)
		if err != nil { die("post: %v", err) }
		defer resp.Body.Close()
		buf := new(bytes.Buffer)
		buf.ReadFrom(resp.Body)
		return resp.StatusCode, buf.String()
	}

	st1, b1 := post()
	fmt.Printf("[first] status=%d body=%s\n", st1, trunc(b1, 300))
	st2, b2 := post()
	fmt.Printf("[second-same-request-id] status=%d body=%s\n", st2, trunc(b2, 300))
	fmt.Printf("request_id=%s\n", requestID)
	if st1 == 200 && st2 == 409 {
		fmt.Println("F-012 AUDIT VERIFY PASS")
	} else {
		fmt.Println("F-012 AUDIT VERIFY FAIL")
	}
}

func trunc(s string, n int) string {
	if len(s) <= n { return s }
	return s[:n]
}
