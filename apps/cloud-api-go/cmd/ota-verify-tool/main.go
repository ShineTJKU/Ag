// Command ota-verify-tool drives the full AegisDrive OTA end-to-end flow
// against a running cloud-api instance. It performs admin login, vehicle
// registration, gateway enrollment (with a freshly generated P-256 key whose
// proof-of-possession is signed via the protocol contract library), release
// upload/publish, campaign create/start, and the gateway-signed manifest pull,
// chunk download, and key-grant retrieval.
//
// All request signatures and fingerprints are computed through the shared
// protocol/crypto libraries; no signing or fingerprinting is reimplemented
// locally. The tool prints a per-step report and a final summary table.
//
// Usage:
//
//	go run ./cmd/ota-verify-tool
//
// It expects cloud-api at http://localhost:8000 with the default admin account.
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
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	appcrypto "aegisdrive/cloud-api-go/internal/infrastructure/crypto"
	"aegisdrive/cloud-api-go/internal/protocol"
)

const (
	baseURL      = "http://localhost:8000"
	adminUser    = "admin"
	vehicleID    = "VEHICLE_OTA_001"
	vin          = "VIN_OTA_001"
	model        = "TestModel"
	gatewayID    = "GATEWAY_OTA_001"
	releaseID    = "RELEASE_OTA_001"
	publisher    = "OTA_PUBLISHER_TEST"
	version      = "2.0.0"
	encMode      = "AES-256-GCM"
	campaignName = "CAMPAIGN_OTA_001"
	sigAlgorithm = "ECDSA-P256-SHA256"
	tmpDir       = "runtime/tmp"
	keyFile      = "runtime/tmp/ota_verify_key.json"
	chunkFile    = "runtime/tmp/chunk_0.bin"
	maxRespPrint = 500
)

func adminPassword() string {
	// RM2-00A: no hardcoded default admin password. The old default
	// 'AegisDrive@123456' is rejected by cloud-api startup; fail closed
	// when the operator did not provide the env value.
	if value := os.Getenv("AEGIS_ADMIN_PASSWORD"); value != "" {
		return value
	}
	panic("ota-verify-tool: AEGIS_ADMIN_PASSWORD env is required (RM2-00A)")
}

// stepResult captures the outcome of one verification step.
type stepResult struct {
	num      int
	name     string
	method   string
	url      string
	reqBody  string
	status   int
	respBody string
	err      error
}

func (s stepResult) pass() bool {
	return s.err == nil && s.status >= 200 && s.status < 300
}

// verifier carries the shared state accumulated across steps.
type verifier struct {
	client       *http.Client
	priv         *ecdsa.PrivateKey
	publicKey    string // "AEGIS-ECDH-P256:<base64 SEC1>"
	fingerprint  string
	jwt          string
	identityID   string
	campaignID   string
	manifestJSON []byte
	results      []stepResult
}

func main() {
	v := &verifier{client: &http.Client{Timeout: 30 * time.Second}}

	fmt.Println("========================================")
	fmt.Println("AegisDrive OTA End-to-End Verification")
	fmt.Println("========================================")
	fmt.Printf("Base URL: %s\n\n", baseURL)

	// Step 1: Admin login.
	v.runStep(1, "Admin Login", "POST", baseURL+"/api/v1/auth/login",
		mustJSON(map[string]string{"username": adminUser, "password": adminPassword()}),
		func(r *http.Response) error {
			var env apiEnvelope
			if err := decodeJSON(r, &env); err != nil {
				return err
			}
			token, ok := env.Data["access_token"].(string)
			if !ok || token == "" {
				return fmt.Errorf("access_token missing in response")
			}
			v.jwt = token
			return nil
		})

	// Step 2: Register vehicle + capture enrollment token.
	var enrollmentToken string
	v.runStep(2, "Register Vehicle", "POST", baseURL+"/api/v1/vehicles/register",
		mustJSON(map[string]string{"vehicle_id": vehicleID, "vin": vin, "model": model}),
		func(r *http.Response) error {
			var env apiEnvelope
			if err := decodeJSON(r, &env); err != nil {
				return err
			}
			tok, ok := env.Data["enrollment_token_plaintext"].(string)
			if !ok || tok == "" {
				return fmt.Errorf("enrollment_token_plaintext missing in response")
			}
			enrollmentToken = tok
			return nil
		}, withBearer(v.jwt))

	// Step 3: Generate P-256 key + enroll gateway.
	v.generateKey()
	v.runStep(3, "Enroll Gateway (PoP signed)", "POST", baseURL+"/api/v1/gateways/enroll",
		v.buildEnrollBody(enrollmentToken),
		func(r *http.Response) error {
			var env apiEnvelope
			if err := decodeJSON(r, &env); err != nil {
				return err
			}
			// No explicit identity_id is returned; reuse the gateway_id as the
			// identity marker carried in X-Aegis-Identity-Id for signed calls.
			// The GatewaySignature middleware only requires it as a header
			// value; it does not look it up.
			v.identityID = gatewayID
			return nil
		})
	v.savePrivateKey()

	// Step 4: Upload release (multipart).
	v.runStep(4, "Upload Release", "POST", baseURL+"/api/v1/ota/releases/upload",
		"<multipart form: release_id, version, publisher, target_model, encryption_mode, file>",
		func(r *http.Response) error {
			var env apiEnvelope
			if err := decodeJSON(r, &env); err != nil {
				return err
			}
			return nil
		}, withBearer(v.jwt), withMultipart())

	// Step 5: Publish release.
	v.runStep(5, "Publish Release", "POST", baseURL+"/api/v1/ota/releases/"+releaseID+"/publish",
		"",
		func(r *http.Response) error {
			var env apiEnvelope
			return decodeJSON(r, &env)
		}, withBearer(v.jwt))

	// Step 6: Create campaign. The handler requires "name" and generates the
	// campaign_id itself (ignoring any client-supplied campaign_id); the
	// generated id is captured here for the start step.
	v.runStep(6, "Create Campaign", "POST", baseURL+"/api/v1/ota/campaigns",
		mustJSON(map[string]interface{}{
			"name":        campaignName,
			"release_id":  releaseID,
			"campaign_id": campaignName,
			"vehicle_ids": []string{vehicleID},
			"strategy":    "IMMEDIATE",
		}),
		func(r *http.Response) error {
			var env apiEnvelope
			if err := decodeJSON(r, &env); err != nil {
				return err
			}
			if id, ok := env.Data["campaign_id"].(string); ok && id != "" {
				v.campaignID = id
			}
			if v.campaignID == "" {
				return fmt.Errorf("campaign_id missing in response")
			}
			return nil
		}, withBearer(v.jwt))

	// Step 7: Start campaign using the server-generated campaign_id.
	campID := v.campaignID
	if campID == "" {
		campID = campaignName
	}
	v.runStep(7, "Start Campaign", "POST", baseURL+"/api/v1/ota/campaigns/"+campID+"/start",
		"",
		func(r *http.Response) error {
			var env apiEnvelope
			return decodeJSON(r, &env)
		}, withBearer(v.jwt))

	// Step 8: Pull manifest (gateway signed).
	v.runStep(8, "Pull Manifest (gateway signed)", "GET", baseURL+"/api/v1/ota/releases/"+releaseID+"/manifest",
		"",
		func(r *http.Response) error {
			data, err := io.ReadAll(r.Body)
			if err != nil {
				return err
			}
			v.manifestJSON = data
			return nil
		}, withGatewaySignature(v, "GET", baseURL+"/api/v1/ota/releases/"+releaseID+"/manifest", nil))
	v.printManifestSummary()

	// Step 9: Download chunk 0 (gateway signed) and verify its hash.
	v.runStep(9, "Download Chunk 0 (gateway signed)", "GET", baseURL+"/api/v1/ota/releases/"+releaseID+"/chunks/0",
		"",
		func(r *http.Response) error {
			data, err := io.ReadAll(r.Body)
			if err != nil {
				return err
			}
			if err := os.MkdirAll(tmpDir, 0o755); err != nil {
				return fmt.Errorf("create tmp dir: %w", err)
			}
			if err := os.WriteFile(chunkFile, data, 0o644); err != nil {
				return fmt.Errorf("write chunk file: %w", err)
			}
			return v.verifyChunkHash(data)
		}, withGatewaySignature(v, "GET", baseURL+"/api/v1/ota/releases/"+releaseID+"/chunks/0", nil))

	// Step 10: Key grant (gateway signed POST).
	keyGrantBody := mustJSON(map[string]string{"vehicle_id": vehicleID, "gateway_id": gatewayID})
	v.runStep(10, "Key Grant (gateway signed)", "POST", baseURL+"/api/v1/ota/releases/"+releaseID+"/key-grant",
		keyGrantBody,
		func(r *http.Response) error {
			var env apiEnvelope
			return decodeJSON(r, &env)
		}, withGatewaySignature(v, "POST", baseURL+"/api/v1/ota/releases/"+releaseID+"/key-grant", []byte(keyGrantBody)))

	v.printSummary()
	if v.allPassed() {
		fmt.Println("\nOVERALL: PASS")
		os.Exit(0)
	}
	fmt.Println("\nOVERALL: FAIL")
	os.Exit(1)
}

// ---------- request option types ----------

// reqOption mutates an outgoing http.Request.
type reqOption func(*http.Request) error

func withBearer(token string) reqOption {
	return func(r *http.Request) error {
		r.Header.Set("Authorization", "Bearer "+token)
		return nil
	}
}

// withMultipart builds the OTA release upload multipart form in-place.
func withMultipart() reqOption {
	return func(r *http.Request) error {
		// 1024 bytes of 0xAA as the test firmware image.
		fw := make([]byte, 1024)
		for i := range fw {
			fw[i] = 0xAA
		}
		var buf bytes.Buffer
		w := multipart.NewWriter(&buf)
		_ = w.WriteField("release_id", releaseID)
		_ = w.WriteField("version", version)
		_ = w.WriteField("publisher", publisher)
		_ = w.WriteField("target_model", model)
		_ = w.WriteField("encryption_mode", encMode)
		part, err := w.CreateFormFile("file", "firmware.bin")
		if err != nil {
			return err
		}
		if _, err := part.Write(fw); err != nil {
			return err
		}
		if err := w.Close(); err != nil {
			return err
		}
		r.Body = io.NopCloser(&buf)
		r.ContentLength = int64(buf.Len())
		r.Header.Set("Content-Type", w.FormDataContentType())
		return nil
	}
}

// withGatewaySignature computes the AEGIS-SIGN-V1 headers and attaches them.
func withGatewaySignature(v *verifier, method, fullURL string, body []byte) reqOption {
	return func(r *http.Request) error {
		headers, err := v.signedHeaders(method, fullURL, body)
		if err != nil {
			return err
		}
		for k, val := range headers {
			r.Header.Set(k, val)
		}
		return nil
	}
}

// ---------- core execution ----------

// runStep executes one HTTP step, records its outcome, and prints a report.
// post is invoked on the response body (after it has been read into memory)
// to extract any state needed by later steps.
func (v *verifier) runStep(num int, name, method, fullURL, reqBodyDisplay string,
	post func(*http.Response) error, opts ...reqOption) {

	var reqBody io.Reader
	// The multipart option builds its own body; for plain JSON the body is
	// supplied via reqBodyDisplay only for display and re-sent through opts.
	// To support generic JSON bodies we accept a reader when provided.
	if method == "POST" && reqBodyDisplay != "" && !strings.HasPrefix(reqBodyDisplay, "<") {
		reqBody = strings.NewReader(reqBodyDisplay)
	}

	req, err := http.NewRequest(method, fullURL, reqBody)
	if err != nil {
		v.record(num, name, method, fullURL, reqBodyDisplay, 0, "", err)
		return
	}
	for _, opt := range opts {
		if err := opt(req); err != nil {
			v.record(num, name, method, fullURL, reqBodyDisplay, 0, "", err)
			return
		}
	}

	resp, err := v.client.Do(req)
	if err != nil {
		v.record(num, name, method, fullURL, reqBodyDisplay, 0, "", err)
		return
	}
	bodyBytes, _ := io.ReadAll(resp.Body)
	resp.Body.Close()

	// Re-wrap the body so the post-processor can decode it.
	resp.Body = io.NopCloser(bytes.NewReader(bodyBytes))
	if post != nil {
		if perr := post(resp); perr != nil {
			err = perr
		}
	}

	v.record(num, name, method, fullURL, reqBodyDisplay, resp.StatusCode, string(bodyBytes), err)
}

// record stores the result and prints the per-step report.
func (v *verifier) record(num int, name, method, fullURL, reqBodyDisplay string, status int, respBody string, err error) {
	res := stepResult{
		num:      num,
		name:     name,
		method:   method,
		url:      fullURL,
		reqBody:  reqBodyDisplay,
		status:   status,
		respBody: truncate(respBody, maxRespPrint),
		err:      err,
	}
	v.results = append(v.results, res)
	v.printStep(res)
}

func (v *verifier) printStep(r stepResult) {
	fmt.Printf("--- Step %d: %s ---\n", r.num, r.name)
	fmt.Printf("Request : %s %s\n", r.method, r.url)
	if r.reqBody != "" {
		fmt.Printf("Body    : %s\n", truncate(r.reqBody, maxRespPrint))
	}
	if r.err != nil {
		fmt.Printf("Error   : %v\n", r.err)
	}
	fmt.Printf("Status  : %d\n", r.status)
	fmt.Printf("Response: %s\n", r.respBody)
	if r.pass() {
		fmt.Printf("Result  : PASS\n\n")
	} else {
		fmt.Printf("Result  : FAIL\n\n")
	}
}

// ---------- key generation & enrollment ----------

// generateKey creates a fresh P-256 key pair and derives the AEGIS public key
// string plus its fingerprint via the shared protocol library.
func (v *verifier) generateKey() {
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		panic(fmt.Errorf("generate P-256 key: %w", err))
	}
	v.priv = priv

	// SEC1 uncompressed: 0x04 || X(32) || Y(32)
	x := priv.X.FillBytes(make([]byte, 32))
	y := priv.Y.FillBytes(make([]byte, 32))
	sec1 := make([]byte, 0, 65)
	sec1 = append(sec1, 0x04)
	sec1 = append(sec1, x...)
	sec1 = append(sec1, y...)
	v.publicKey = protocol.GatewayPublicKeyPrefix + base64.StdEncoding.EncodeToString(sec1)
	v.fingerprint = protocol.FingerprintFromAegisString(v.publicKey)
}

// buildEnrollBody constructs the enrollment request JSON, signing the
// proof-of-possession signing base with the protocol library helpers.
func (v *verifier) buildEnrollBody(enrollmentToken string) string {
	nonce := randomHex(16)
	// PoP signing base: vehicle_id|gateway_id|fingerprint|pairing_token|nonce
	popBase := protocol.ProofOfPossessionSigningBase(vehicleID, gatewayID, v.fingerprint, enrollmentToken, nonce)
	sig, err := appcrypto.SignGatewaySignature(v.priv, popBase)
	if err != nil {
		panic(fmt.Errorf("sign proof-of-possession: %w", err))
	}
	body := map[string]string{
		"enrollment_token":              enrollmentToken,
		"gateway_id":                    gatewayID,
		"public_key":                    v.publicKey,
		"public_key_fingerprint":        v.fingerprint,
		"nonce":                         nonce,
		"proof_of_possession_signature": sig,
		"software_version":              "ota-verify-tool",
	}
	return mustJSON(body)
}

// savePrivateKey persists the generated P-256 private key to disk as JSON
// with d/x/y base64 fields plus the public key string, so later runs or
// tools can reuse the enrolled identity.
func (v *verifier) savePrivateKey() {
	if v.priv == nil {
		return
	}
	if err := os.MkdirAll(tmpDir, 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "warn: create tmp dir: %v\n", err)
		return
	}
	d := v.priv.D.FillBytes(make([]byte, 32))
	x := v.priv.X.FillBytes(make([]byte, 32))
	y := v.priv.Y.FillBytes(make([]byte, 32))
	out := map[string]string{
		"d_b64":      base64.StdEncoding.EncodeToString(d),
		"x_b64":      base64.StdEncoding.EncodeToString(x),
		"y_b64":      base64.StdEncoding.EncodeToString(y),
		"public_key": v.publicKey,
	}
	data, _ := json.MarshalIndent(out, "", "  ")
	if err := os.WriteFile(keyFile, data, 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "warn: write key file: %v\n", err)
		return
	}
	fmt.Printf("[info] saved private key to %s\n", filepath.ToSlash(keyFile))
}

// ---------- gateway request signing ----------

// signedHeaders builds the AEGIS-SIGN-V1 header set for a gateway request.
// The body hash is computed over the exact request bytes (matching the
// GatewaySignature middleware, which hashes raw body bytes), and the signing
// base is assembled by protocol.RequestSigningBase.
func (v *verifier) signedHeaders(method, fullURL string, body []byte) (map[string]string, error) {
	if v.priv == nil {
		return nil, fmt.Errorf("private key not generated")
	}
	path := pathFromURL(fullURL)
	bodyHash := protocol.SHA256Hex(body) // sha256_hex of raw body bytes (== middleware sha256Hex(string(body)))
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	nonce := randomHex(16)

	signingBase := protocol.RequestSigningBase(
		method, path, bodyHash,
		vehicleID, gatewayID, v.identityID,
		timestamp, nonce,
	)
	sig, err := appcrypto.SignGatewaySignature(v.priv, signingBase)
	if err != nil {
		return nil, fmt.Errorf("sign gateway request: %w", err)
	}
	return map[string]string{
		"X-Aegis-Vehicle-Id":          vehicleID,
		"X-Aegis-Gateway-Id":          gatewayID,
		"X-Aegis-Identity-Id":         v.identityID,
		"X-Aegis-Timestamp":           timestamp,
		"X-Aegis-Nonce":               nonce,
		"X-Aegis-Signature":           sig,
		"X-Aegis-Signature-Algorithm": sigAlgorithm,
	}, nil
}

// ---------- verification helpers ----------

// verifyChunkHash compares the downloaded chunk's sha256 against the chunk_hash
// declared in the manifest for chunk index 0.
func (v *verifier) verifyChunkHash(chunkData []byte) error {
	if len(v.manifestJSON) == 0 {
		return fmt.Errorf("manifest not available for chunk hash comparison")
	}
	var m struct {
		Chunks []struct {
			Index     int    `json:"index"`
			ChunkHash string `json:"chunk_hash"`
			Hash      string `json:"hash"`
		} `json:"chunks"`
	}
	if err := json.Unmarshal(v.manifestJSON, &m); err != nil {
		return fmt.Errorf("parse manifest for chunk hash: %w", err)
	}
	var expected string
	for _, c := range m.Chunks {
		if c.Index == 0 {
			expected = c.ChunkHash
			if expected == "" {
				expected = c.Hash
			}
			break
		}
	}
	if expected == "" {
		return fmt.Errorf("chunk 0 hash not found in manifest")
	}
	sum := sha256.Sum256(chunkData)
	actual := hex.EncodeToString(sum[:])
	if !strings.EqualFold(actual, expected) {
		return fmt.Errorf("chunk hash mismatch: manifest=%s actual=%s", expected, actual)
	}
	fmt.Printf("[info] chunk 0 hash OK: %s\n", actual)
	return nil
}

// printManifestSummary prints the raw manifest JSON (pretty-truncated) after
// the manifest pull step so the operator can inspect chunk hashes at a glance.
func (v *verifier) printManifestSummary() {
	if len(v.manifestJSON) == 0 {
		fmt.Println("[info] manifest: <empty>")
		return
	}
	pretty := prettyJSON(v.manifestJSON)
	fmt.Printf("[info] manifest:\n%s\n", truncate(pretty, 2000))
}

// ---------- summary ----------

func (v *verifier) printSummary() {
	fmt.Println("========================================")
	fmt.Println("Summary")
	fmt.Println("========================================")
	fmt.Printf("%-4s %-32s %-6s %s\n", "Step", "Name", "Status", "Result")
	for _, r := range v.results {
		res := "FAIL"
		if r.pass() {
			res = "PASS"
		}
		fmt.Printf("%-4d %-32s %-6d %s\n", r.num, truncate(r.name, 32), r.status, res)
	}
}

func (v *verifier) allPassed() bool {
	for _, r := range v.results {
		if !r.pass() {
			return false
		}
	}
	return true
}

// ---------- small helpers ----------

// apiEnvelope mirrors the cloud-api response wrapper.
type apiEnvelope struct {
	Success   bool                   `json:"success"`
	Code      string                 `json:"code"`
	Message   string                 `json:"message"`
	Data      map[string]interface{} `json:"data"`
	RequestID string                 `json:"request_id"`
}

func decodeJSON(r *http.Response, env *apiEnvelope) error {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return fmt.Errorf("read response: %w", err)
	}
	if len(body) == 0 {
		return fmt.Errorf("empty response body")
	}
	if err := json.Unmarshal(body, env); err != nil {
		return fmt.Errorf("decode response (status %d): %w (body: %s)", r.StatusCode, err, truncate(string(body), 200))
	}
	return nil
}

func mustJSON(v interface{}) string {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return string(b)
}

func prettyJSON(b []byte) string {
	var out bytes.Buffer
	if err := json.Indent(&out, b, "", "  "); err != nil {
		return string(b)
	}
	return out.String()
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "...(truncated)"
}

func randomHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

func pathFromURL(fullURL string) string {
	// Strip scheme://host so the path matches r.URL.Path seen by the middleware.
	idx := strings.Index(fullURL, "://")
	if idx < 0 {
		return fullURL
	}
	rest := fullURL[idx+3:]
	slash := strings.Index(rest, "/")
	if slash < 0 {
		return "/"
	}
	return rest[slash:]
}
