// p01e_opsproof: FIX-P0-1e runtime evidence driver (probe only, not committed).
// Full production path against live cloud-api: login -> register vehicle -> enroll
// gateway (P-256 PoP) -> POST signed evidence w/ explicit X-Aegis-Operation-Id ->
// authenticated GET /operations/{id} (200 state machine).
package main

import (
    "bytes"
    "crypto/ecdsa"
    "crypto/elliptic"
    "crypto/rand"
    "crypto/sha256"
    "encoding/base64"
    "encoding/hex"
    "encoding/json"
    "fmt"
    "io"
    "net/http"
    "os"
    "strconv"
    "time"

    "aegisdrive/cloud-api-go/internal/infrastructure/crypto"
    "aegisdrive/cloud-api-go/internal/protocol"
)

const baseURL = "http://127.0.0.1:8000"

func main() {
    jwt := login()
    fmt.Printf("[1] login OK jwt_len=%d\n", len(jwt))

    vehicleID := "VEH_P01E_" + strconv.FormatInt(time.Now().Unix()%100000, 10)
    gatewayID := "GAT_P01E_" + strconv.FormatInt(time.Now().Unix()%100000, 10)
    token := registerVehicle(jwt, vehicleID)
    fmt.Printf("[2] vehicle registered vehicle_id=%s token_len=%d\n", vehicleID, len(token))

    priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
    if err != nil { die("gen key: " + err.Error()) }
    pub := priv.PublicKey
    sec1 := make([]byte, 65); sec1[0] = 0x04
    copy(sec1[1:33], pub.X.Bytes()); copy(sec1[33:65], pub.Y.Bytes())
    pubKeyStr := "AEGIS-ECDH-P256:" + base64.StdEncoding.EncodeToString(sec1)
    fingerprint := protocol.FingerprintFromAegisString(pubKeyStr)

    nonce := randHex(16)
    popBase := protocol.ProofOfPossessionSigningBase(vehicleID, gatewayID, fingerprint, token, nonce)
    popHash := sha256.Sum256([]byte(popBase))
    derSig, err := ecdsa.SignASN1(rand.Reader, priv, popHash[:])
    if err != nil { die("sign pop: " + err.Error()) }
    enrollBody := map[string]string{
        "enrollment_token": token, "vehicle_id": vehicleID, "gateway_id": gatewayID,
        "public_key": pubKeyStr, "public_key_fingerprint": fingerprint,
        "nonce": nonce, "proof_of_possession_signature": hex.EncodeToString(derSig),
        "software_version": "p01e-opsproof",
    }
    er := postJSON(baseURL+"/api/v1/gateways/enroll", enrollBody, "")
    fmt.Printf("[3] enroll gateway status=%s body=%s\n", er.status, er.body)

    // One evidence event with an explicit canonical operation id.
    opID := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
    body := map[string]interface{}{
        "event_type": "P01E_OPSPROOF_EVENT", "entity_type": "vehicle",
        "entity_id": vehicleID, "actor": "p01e-opsproof",
        "vehicle_id": vehicleID, "gateway_id": gatewayID,
        "domain": "V2X", "decision": "ALLOW", "reason_code": "OPSPROOF_OK",
        "data": fmt.Sprintf(`{"ts":"%s","src":"p01e-opsproof"}`, time.Now().Format(time.RFC3339Nano)),
    }
    bodyBytes, _ := json.Marshal(body)
    bodyHash := protocol.SHA256Hex(bodyBytes)
    ts := strconv.FormatInt(time.Now().Unix(), 10)
    n := randHex(16)
    path := "/api/v1/evidence/events"
    signingBase := protocol.RequestSigningBase("POST", path, bodyHash, vehicleID, gatewayID, gatewayID, ts, n)
    sig, err := crypto.SignGatewaySignature(priv, signingBase)
    if err != nil { die("sign evidence: " + err.Error()) }
    req, _ := http.NewRequest("POST", baseURL+path, bytes.NewReader(bodyBytes))
    req.Header.Set("Content-Type", "application/json")
    req.Header.Set("X-Aegis-Operation-Id", opID)
    req.Header.Set(protocol.HeaderVehicleID, vehicleID)
    req.Header.Set(protocol.HeaderGatewayID, gatewayID)
    req.Header.Set(protocol.HeaderIdentityID, gatewayID)
    req.Header.Set(protocol.HeaderTimestamp, ts)
    req.Header.Set(protocol.HeaderNonce, n)
    req.Header.Set(protocol.HeaderBodyHash, bodyHash)
    req.Header.Set(protocol.HeaderSignature, sig)
    req.Header.Set(protocol.HeaderSigAlgorithm, "ECDSA-P256-SHA256")
    resp, err := http.DefaultClient.Do(req)
    if err != nil { die("http evidence: " + err.Error()) }
    rb, _ := io.ReadAll(resp.Body); resp.Body.Close()
    fmt.Printf("[4] evidence POST status=%d body=%s\n", resp.StatusCode, string(rb))

    // Authenticated GET /operations/{id} -> expect 200 + state machine.
    gr := authedGet(baseURL+"/api/v1/operations/"+opID, jwt)
    fmt.Printf("[5] GET /operations/{id} status=%s body=%s\n", gr.status, gr.body)
    fmt.Printf("OPID=%s\n", opID)
}

type httpResp struct{ status, body string }

func login() string {
    b := map[string]string{"username": "admin", "password": "AegisDrive@123456"}
    r := postJSON(baseURL+"/api/v1/auth/login", b, "")
    if r.status != "200" { die("login failed: " + r.status + " " + r.body) }
    var p struct{ Data struct{ AccessToken string `json:"access_token"` } `json:"data"` }
    if err := json.Unmarshal([]byte(r.body), &p); err != nil { die("parse login: " + err.Error()) }
    return p.Data.AccessToken
}
func registerVehicle(jwt, vehicleID string) string {
    b := map[string]string{"vehicle_id": vehicleID, "vin": "VIN_" + vehicleID, "model": "TestModel"}
    r := postJSON(baseURL+"/api/v1/vehicles/register", b, jwt)
    if r.status != "200" { die("register failed: " + r.status + " " + r.body) }
    var p struct{ Data struct{ EnrollmentTokenPlaintext string `json:"enrollment_token_plaintext"` } `json:"data"` }
    if err := json.Unmarshal([]byte(r.body), &p); err != nil { die("parse register: " + err.Error()) }
    return p.Data.EnrollmentTokenPlaintext
}
func postJSON(url string, body interface{}, jwt string) httpResp {
    bb, _ := json.Marshal(body)
    req, _ := http.NewRequest("POST", url, bytes.NewReader(bb))
    req.Header.Set("Content-Type", "application/json")
    if jwt != "" { req.Header.Set("Authorization", "Bearer "+jwt) }
    return do(req)
}
func authedGet(url, jwt string) httpResp {
    req, _ := http.NewRequest("GET", url, nil)
    req.Header.Set("Authorization", "Bearer "+jwt)
    return do(req)
}
func do(req *http.Request) httpResp {
    resp, err := http.DefaultClient.Do(req)
    if err != nil { die("http: " + err.Error()) }
    defer resp.Body.Close()
    rb, _ := io.ReadAll(resp.Body)
    return httpResp{status: strconv.Itoa(resp.StatusCode), body: string(rb)}
}
func randHex(n int) string {
    b := make([]byte, n)
    if _, err := rand.Read(b); err != nil { die("rand: " + err.Error()) }
    return hex.EncodeToString(b)
}
func die(m string) { fmt.Fprintln(os.Stderr, "ERROR:", m); os.Exit(1) }
