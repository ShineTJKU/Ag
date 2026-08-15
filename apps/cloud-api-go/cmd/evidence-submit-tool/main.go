// evidence-submit-tool is a verification-only CLI that:
//  1. Logs in as admin
//  2. Registers a vehicle (returns enrollment_token_plaintext)
//  3. Generates a fresh P-256 keypair
//  4. Enrolls a gateway via proof-of-possession
//  5. Submits signed evidence events to POST /api/v1/evidence/events
//
// Used to drive evidence-worker → anchor-worker → Besu closure verification.
// Not part of production runtime.
package main

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"flag"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"os"
	"strconv"
	"time"

	"aegisdrive/cloud-api-go/internal/infrastructure/crypto"
	"aegisdrive/protocol"
)

var baseURL = func() string { if v := os.Getenv("E2E_BASE_URL"); v != "" { return v }; return "http://localhost:8000" }()

// resumeKeyFile, when set via -resume-key, skips registration/enrollment and
// submits evidence for an ALREADY-ACTIVE gateway (identity reached ACTIVE via
// the outbox chain-registration writeback). The saved key file is produced by
// a prior full run (runtime/tmp/evidence_key.json).
func main() {
	resume := flag.String("resume-key", "", "path to a saved evidence_key.json (skip register/enroll; gateway must already be ACTIVE)")
	flag.Parse()

	if *resume != "" {
		key, err := os.ReadFile(*resume)
		if err != nil {
			die("read resume key: " + err.Error())
		}
		var saved struct {
			VehicleID  string `json:"vehicle_id"`
			GatewayID  string `json:"gateway_id"`
			DB64       string `json:"d_b64"`
			XB64       string `json:"x_b64"`
			YB64       string `json:"y_b64"`
			PublicKey  string `json:"public_key"`
			Fingerprint string `json:"fingerprint"`
		}
		if err := json.Unmarshal(key, &saved); err != nil {
			die("parse resume key: " + err.Error())
		}
		dBytes, err := base64.StdEncoding.DecodeString(saved.DB64)
		if err != nil {
			die("decode d_b64: " + err.Error())
		}
		xBytes, err := base64.StdEncoding.DecodeString(saved.XB64)
		if err != nil {
			die("decode x_b64: " + err.Error())
		}
		yBytes, err := base64.StdEncoding.DecodeString(saved.YB64)
		if err != nil {
			die("decode y_b64: " + err.Error())
		}
		priv := &ecdsa.PrivateKey{
			PublicKey: ecdsa.PublicKey{
				Curve: elliptic.P256(),
				X:     new(big.Int).SetBytes(xBytes),
				Y:     new(big.Int).SetBytes(yBytes),
			},
			D: new(big.Int).SetBytes(dBytes),
		}
		submitEvidence(saved.VehicleID, saved.GatewayID, saved.GatewayID, priv)
		fmt.Printf("[resume-done] evidence submitted for gateway=%s (identity ACTIVE)\n", saved.GatewayID)
		return
	}

	// Step 1: login as admin
	jwt := login()
	fmt.Printf("[1/5] login OK (jwt len=%d)\n", len(jwt))

	// Step 2: register vehicle
	vehicleID := "VEHICLE_EV_" + strconv.FormatInt(time.Now().Unix()%100000, 10)
	gatewayID := "GATEWAY_EV_" + strconv.FormatInt(time.Now().Unix()%100000, 10)
	token := registerVehicle(jwt, vehicleID)
	fmt.Printf("[2/5] register vehicle OK vehicle_id=%s token=%s\n", vehicleID, token[:12]+"...")

	// Step 3: generate P-256 keypair
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		die("generate key: " + err.Error())
	}
	pub := priv.PublicKey
	xBytes := pub.X.Bytes()
	yBytes := pub.Y.Bytes()
	sec1 := make([]byte, 65)
	sec1[0] = 0x04
	copy(sec1[1:33], xBytes)
	copy(sec1[33:65], yBytes)
	pubKeyStr := "AEGIS-ECDH-P256:" + base64.StdEncoding.EncodeToString(sec1)
	fingerprint := protocol.FingerprintFromAegisString(pubKeyStr)
	fmt.Printf("[3/5] P-256 keypair generated fingerprint=%s\n", fingerprint)

	// Step 4: enroll gateway with PoP
	nonce := randHex(16)
	popBase := protocol.ProofOfPossessionSigningBase(vehicleID, gatewayID, fingerprint, token, nonce)
	// P0-6: the PoP signature MUST be low-S normalized — the production
	// GatewaySignature verifier rejects high-S (s > n/2) unconditionally.
	// Raw ecdsa.SignASN1 emits high-S ~50% of the time; crypto.SignGatewaySignature
	// normalizes before DER-encoding (P4 gate fix, 2026-08-15).
	derSigHex, err := crypto.SignGatewaySignature(priv, popBase)
	if err != nil {
		die("sign PoP: " + err.Error())
	}
	enrollBody := map[string]string{
		"enrollment_token":              token,
		"vehicle_id":                    vehicleID,
		"gateway_id":                    gatewayID,
		"public_key":                    pubKeyStr,
		"public_key_fingerprint":        fingerprint,
		"nonce":                         nonce,
		"proof_of_possession_signature": derSigHex,
		"software_version":              "evidence-submit-tool",
	}
	enrollResp := postJSON(baseURL+"/api/v1/gateways/enroll", enrollBody, "")
	fmt.Printf("[4/5] enroll gateway status=%s body=%s\n", enrollResp.status, enrollResp.body)

	// Step 5: pull profile
	profResp := getURL(fmt.Sprintf("%s/api/v1/gateways/%s/profile", baseURL, gatewayID))
	fmt.Printf("[5a] profile status=%s body=%s\n", profResp.status, profResp.body)

	// Step 5b: submit 3 evidence events
	submitEvidence(vehicleID, gatewayID, gatewayID, priv)

	// Save key for later use (e.g., digital-key test)
	keyOut := map[string]string{
		"vehicle_id":  vehicleID,
		"gateway_id":  gatewayID,
		"d_b64":       base64.StdEncoding.EncodeToString(priv.D.Bytes()),
		"x_b64":       base64.StdEncoding.EncodeToString(xBytes),
		"y_b64":       base64.StdEncoding.EncodeToString(yBytes),
		"public_key":  pubKeyStr,
		"fingerprint": fingerprint,
	}
	keyBytes, _ := json.MarshalIndent(keyOut, "", "  ")
	_ = os.WriteFile("runtime/tmp/evidence_key.json", keyBytes, 0644)
	fmt.Printf("[done] saved key to runtime/tmp/evidence_key.json vehicle_id=%s gateway_id=%s\n", vehicleID, gatewayID)
}

// submitEvidence posts 3 gateway-signed evidence events for a vehicle/gateway.
func submitEvidence(vehicleID, gatewayID, identityID string, priv *ecdsa.PrivateKey) {
	for i := 1; i <= 3; i++ {
		evType := fmt.Sprintf("V2X_BSM_RECEIVED_%d", i)
		body := map[string]interface{}{
			"event_type":  evType,
			"entity_type": "vehicle",
			"entity_id":   vehicleID,
			"actor":       "evidence-submit-tool",
			"vehicle_id":  vehicleID,
			"gateway_id":  gatewayID,
			"domain":      "V2X",
			"decision":    "ALLOW",
			"reason_code": "BSM_OK",
			"data":        fmt.Sprintf(`{"seq":%d,"ts":"%s","src":"evidence-submit-tool"}`, i, time.Now().Format(time.RFC3339Nano)),
		}
		bodyBytes, _ := json.Marshal(body)
		bodyHash := protocol.SHA256Hex(bodyBytes)
		ts := strconv.FormatInt(time.Now().Unix(), 10)
		n := randHex(16)
		path := "/api/v1/evidence/events"
		signingBase := protocol.RequestSigningBase("POST", path, bodyHash, vehicleID, gatewayID, gatewayID, ts, n)
		sig, err := crypto.SignGatewaySignature(priv, signingBase)
		if err != nil {
			die("sign evidence: " + err.Error())
		}
		req, _ := http.NewRequest("POST", baseURL+path, bytes.NewReader(bodyBytes))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set(protocol.HeaderVehicleID, vehicleID)
		req.Header.Set(protocol.HeaderGatewayID, gatewayID)
		req.Header.Set(protocol.HeaderIdentityID, gatewayID)
		req.Header.Set(protocol.HeaderTimestamp, ts)
		req.Header.Set(protocol.HeaderNonce, n)
		req.Header.Set(protocol.HeaderBodyHash, bodyHash)
		req.Header.Set(protocol.HeaderSignature, sig)
		req.Header.Set(protocol.HeaderSigAlgorithm, "ECDSA-P256-SHA256")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			die("http evidence: " + err.Error())
		}
		respBody, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		fmt.Printf("[5b-%d] evidence %s status=%d body=%s\n", i, evType, resp.StatusCode, string(respBody))
		time.Sleep(500 * time.Millisecond)
	}
}

type httpResp struct {
	status string
	body   string
}

func login() string {
	password := os.Getenv("AEGIS_ADMIN_PASSWORD")
	if password == "" {
		// RM2-00A: no hardcoded default admin password. The old default
		// 'AegisDrive@123456' is now rejected by cloud-api startup; a tool
		// without AEGIS_ADMIN_PASSWORD must fail closed instead of using a
		// known credential.
		die("login: AEGIS_ADMIN_PASSWORD env is required (RM2-00A)")
	}
	body := map[string]string{"username": "admin", "password": password}
	r := postJSON(baseURL+"/api/v1/auth/login", body, "")
	if r.status != "200" {
		die("login failed: " + r.status + " " + r.body)
	}
	var parsed struct {
		Data struct {
			AccessToken string `json:"access_token"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(r.body), &parsed); err != nil {
		die("parse login: " + err.Error())
	}
	return parsed.Data.AccessToken
}

func registerVehicle(jwt, vehicleID string) string {
	body := map[string]string{
		"vehicle_id": vehicleID,
		"vin":        "VIN_" + vehicleID,
		"model":      "TestModel",
	}
	r := postJSON(baseURL+"/api/v1/vehicles/register", body, jwt)
	if r.status != "200" {
		die("register failed: " + r.status + " " + r.body)
	}
	var parsed struct {
		Data struct {
			EnrollmentTokenPlaintext string `json:"enrollment_token_plaintext"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(r.body), &parsed); err != nil {
		die("parse register: " + err.Error())
	}
	return parsed.Data.EnrollmentTokenPlaintext
}

func postJSON(url string, body interface{}, jwt string) httpResp {
	bodyBytes, _ := json.Marshal(body)
	req, _ := http.NewRequest("POST", url, bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	if jwt != "" {
		req.Header.Set("Authorization", "Bearer "+jwt)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		die("http: " + err.Error())
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(resp.Body)
	return httpResp{status: strconv.Itoa(resp.StatusCode), body: string(respBody)}
}

func getURL(url string) httpResp {
	resp, err := http.DefaultClient.Get(url)
	if err != nil {
		die("http get: " + err.Error())
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(resp.Body)
	return httpResp{status: strconv.Itoa(resp.StatusCode), body: string(respBody)}
}

func randHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		die("rand: " + err.Error())
	}
	return hex.EncodeToString(b)
}

func die(msg string) {
	fmt.Fprintln(os.Stderr, "ERROR:", msg)
	os.Exit(1)
}

// Silence unused import (x509/pem are referenced for future SPKI path).
var _ = x509.MarshalPKIXPublicKey
var _ = pem.EncodeToMemory

