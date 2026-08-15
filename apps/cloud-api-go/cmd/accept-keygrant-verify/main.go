// Command accept-keygrant-verify drives F-039 (KEY_DECRYPT grant creation +
// KeyGrant happy path) verification against the live acceptance instance.
// Verification-only CLI (not part of production runtime).
package main

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"mime/multipart"
	"net/http"
	"os"
	"crypto/sha256"
	"strconv"
	"time"

	"aegisdrive/cloud-api-go/internal/infrastructure/crypto"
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

	// login
	lr, _ := http.Post(baseURL+"/api/v1/auth/login", "application/json", bytes.NewReader([]byte(fmt.Sprintf(`{"username":"admin","password":"%s"}`, adminPass))))
	var lp struct { Data struct { AccessToken string `json:"access_token"` } `json:"data"` }
	json.NewDecoder(lr.Body).Decode(&lp)
	lr.Body.Close()
	token := lp.Data.AccessToken

	uid := strconv.FormatInt(time.Now().Unix(), 10)
	releaseID := "REL-KG-" + uid

	// 1. upload release (multipart) targeting the ACTIVE gateway vehicle
	body := &bytes.Buffer{}
	mw := multipart.NewWriter(body)
	mw.WriteField("release_id", releaseID)
	mw.WriteField("version", "1.0.0-kg")
	mw.WriteField("publisher", "OTA_PUBLISHER_ACC")
	mw.WriteField("target_model", "MODEL-X")
	mw.WriteField("target_vehicle", k.VehicleID)
	mw.WriteField("encryption_mode", "none")
	fw, _ := mw.CreateFormFile("file", "firmware.bin")
	fw.Write([]byte("F039-KEYGRANT-BLOB-0123456789"))
	mw.Close()
	req, _ := http.NewRequest("POST", baseURL+"/api/v1/ota/releases/upload", body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+token)
	resp, _ := http.DefaultClient.Do(req)
	b, _ := io.ReadAll(resp.Body); resp.Body.Close()
	fmt.Printf("[upload] %d %s\n", resp.StatusCode, trunc(string(b)))

	// 2. create KEY_DECRYPT grant via API (F-039: previously impossible)
	grantBody, _ := json.Marshal(map[string]string{
		"firmware_id": releaseID, "scope_type": "vehicle", "vehicle_id": k.VehicleID,
		"gateway_id": k.GatewayID, "scope": "KEY_DECRYPT",
	})
	req2, _ := http.NewRequest("POST", baseURL+"/api/v1/ota/access-grants", bytes.NewReader(grantBody))
	req2.Header.Set("Content-Type", "application/json")
	req2.Header.Set("Authorization", "Bearer "+token)
	resp2, _ := http.DefaultClient.Do(req2)
	b2, _ := io.ReadAll(resp2.Body); resp2.Body.Close()
	fmt.Printf("[grant KEY_DECRYPT] %d %s\n", resp2.StatusCode, trunc(string(b2)))

	// 3. publish release
	req3, _ := http.NewRequest("POST", baseURL+"/api/v1/ota/releases/"+releaseID+"/publish", bytes.NewReader([]byte("{}")))
	req3.Header.Set("Content-Type", "application/json")
	req3.Header.Set("Authorization", "Bearer "+token)
	resp3, _ := http.DefaultClient.Do(req3)
	b3, _ := io.ReadAll(resp3.Body); resp3.Body.Close()
	fmt.Printf("[publish] %d %s\n", resp3.StatusCode, trunc(string(b3)))

	// 4. signed key-grant request
	path := "/api/v1/ota/releases/" + releaseID + "/key-grant"
	payload, _ := json.Marshal(map[string]string{
		"release_id": releaseID, "vehicle_id": k.VehicleID, "gateway_id": k.GatewayID, "identity_id": k.GatewayID,
	})
	bodyHash := sha256Hex(string(payload))
	now := time.Now()
	nonce := "kg-nonce-" + uid
	signBase := crypto.RequestSigningBase("POST", path, bodyHash, k.VehicleID, k.GatewayID, k.GatewayID, strconv.FormatInt(now.Unix(), 10), nonce)
	sig, err := crypto.SignGatewaySignature(priv, signBase)
	if err != nil { die("sign: %v", err) }
	req4, _ := http.NewRequest("POST", baseURL+path, bytes.NewReader(payload))
	req4.Header.Set("Content-Type", "application/json")
	req4.Header.Set("X-Aegis-Vehicle-Id", k.VehicleID)
	req4.Header.Set("X-Aegis-Gateway-Id", k.GatewayID)
	req4.Header.Set("X-Aegis-Identity-Id", k.GatewayID)
	req4.Header.Set("X-Aegis-Timestamp", strconv.FormatInt(now.Unix(), 10))
	req4.Header.Set("X-Aegis-Nonce", nonce)
	req4.Header.Set("X-Aegis-Signature", sig)
	req4.Header.Set("X-Aegis-Signature-Algorithm", "ECDSA-P256-SHA256")
	resp4, _ := http.DefaultClient.Do(req4)
	b4, _ := io.ReadAll(resp4.Body); resp4.Body.Close()
	fmt.Printf("[key-grant signed] %d %s\n", resp4.StatusCode, trunc(string(b4)))

	if resp2.StatusCode == 200 && resp4.StatusCode == 200 {
		fmt.Println("F-039 VERIFY PASS")
	} else {
		fmt.Println("F-039 VERIFY FAIL")
	}
}

func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func trunc(s string) string { if len(s) > 220 { return s[:220] }; return s }
