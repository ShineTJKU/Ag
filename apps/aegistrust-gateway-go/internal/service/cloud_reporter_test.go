package service

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/asn1"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"aegisdrive/aegistrust-gateway/internal/execution"
	protocol "aegisdrive/authorityprotocol"
)

// signerFixture writes a fresh P-256 private key to a temp PEM file and returns
// the path plus the parsed key (used to verify the reporter's signature).
func signerFixture(t *testing.T) (string, *ecdsa.PrivateKey) {
	t.Helper()
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalECPrivateKey(priv)
	if err != nil {
		t.Fatal(err)
	}
	blk := &pem.Block{Type: "EC PRIVATE KEY", Bytes: der}
	path := filepath.Join(t.TempDir(), "signer.pem")
	if err := os.WriteFile(path, pem.EncodeToMemory(blk), 0o600); err != nil {
		t.Fatal(err)
	}
	return path, priv
}

// verifyReportSignature reproduces the cloud GatewaySignature verification
// (algorithm allowlist + low-S mandatory + ECDSA P-256 over the canonical base)
// so the test proves the reporter emits a signature the cloud will accept.
func verifyReportSignature(t *testing.T, pub *ecdsa.PublicKey, method, path, bodyHash, veh, gw, identity, ts, nonce, sigHex string) {
	t.Helper()
	sigBytes, err := hex.DecodeString(sigHex)
	if err != nil {
		t.Fatalf("decode sig: %v", err)
	}
	var sig struct{ R, S *big.Int }
	rest, err := asn1.Unmarshal(sigBytes, &sig)
	if err != nil || len(rest) != 0 || sig.R == nil || sig.S == nil {
		t.Fatalf("malformed DER: %v", err)
	}
	nOver2 := new(big.Int).Rsh(new(big.Int).Set(pub.Curve.Params().N), 1)
	if sig.S.Cmp(nOver2) > 0 {
		t.Fatalf("high-S signature emitted (s=%v, n/2=%v) — cloud will reject", sig.S, nOver2)
	}
	base := requestSigningBase(method, path, bodyHash, veh, gw, identity, ts, nonce)
	digest := sha256.Sum256([]byte(base))
	if !ecdsa.Verify(pub, digest[:], sig.R, sig.S) {
		t.Fatalf("reporter signature does not verify over canonical base")
	}
}

func TestCloudReporterLocalOnlyMode(t *testing.T) {
	r, err := NewCloudReporter("", "")
	if err != nil {
		t.Fatalf("nil-config must not error: %v", err)
	}
	if r != nil {
		t.Fatalf("local-only gateway must have nil reporter, got %#v", r)
	}
}

func TestCloudReporterSignsAndPosts(t *testing.T) {
	keyPath, priv := signerFixture(t)

	// Captures what the cloud would see so we can verify the signature offline.
	var (
		gotHeaders http.Header
		gotBody    string
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotHeaders = r.Header.Clone()
		buf := make([]byte, 0, 4096)
		tm := make([]byte, 4096)
		n, _ := r.Body.Read(tm)
		buf = append(buf, tm[:n]...)
		gotBody = string(buf)

		// Re-run the cloud middleware's checks exactly.
		if gotHeaders.Get("X-Aegis-Signature-Algorithm") != "ECDSA-P256-SHA256" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		bodyHash := sha256HexBytes(buf)
		verifyReportSignature(t, &priv.PublicKey, r.Method, r.URL.Path, bodyHash,
			gotHeaders.Get("X-Aegis-Vehicle-Id"), gotHeaders.Get("X-Aegis-Gateway-Id"), "",
			gotHeaders.Get("X-Aegis-Timestamp"), gotHeaders.Get("X-Aegis-Nonce"),
			gotHeaders.Get("X-Aegis-Signature"))
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"state":"EVIDENCED"}`))
	}))
	defer srv.Close()

	reporter, err := NewCloudReporter(srv.URL, keyPath)
	if err != nil {
		t.Fatalf("new reporter: %v", err)
	}
	if reporter == nil {
		t.Fatalf("configured reporter must not be nil")
	}

	op := strings.Repeat("ab", 32)
	result := execution.GatewayExecutionResult{
		OperationID:          op,
		Domain:               protocol.DomainOTA,
		State:                protocol.StateExecuted,
		ExecutionProvider:    execution.ExecutionProviderSimulated,
		ExecutionOutcome:     "INSTALLED",
		ExecutionEvidence:    map[string]interface{}{"provider": "SIMULATED"},
		ExecutedAt:           time.Now().UTC(),
		TransitionCandidates: []protocol.OperationState{protocol.StateEvidenced},
	}
	if err := reporter.Report(context.Background(), result, "vehicle-42", "gateway-42"); err != nil {
		t.Fatalf("report: %v", err)
	}

	// Assert the wire body carries the canonical envelope fields verbatim.
	var body ExecutionResultWire
	if err := json.Unmarshal([]byte(gotBody), &body); err != nil {
		t.Fatalf("decode posted body: %v", err)
	}
	if body.OperationID != op {
		t.Fatalf("operation_id not passthrough: %q", body.OperationID)
	}
	if body.State != string(protocol.StateExecuted) || body.ExecutionProvider != "SIMULATED" {
		t.Fatalf("envelope terminal fact wrong: state=%q provider=%q", body.State, body.ExecutionProvider)
	}
	if gotHeaders.Get("X-Aegis-Gateway-Id") != "gateway-42" {
		t.Fatalf("gateway id header=%q", gotHeaders.Get("X-Aegis-Gateway-Id"))
	}
}

func TestCloudReporterRejectsMalformedOpID(t *testing.T) {
	keyPath, _ := signerFixture(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()
	reporter, err := NewCloudReporter(srv.URL, keyPath)
	if err != nil {
		t.Fatal(err)
	}
	result := execution.GatewayExecutionResult{
		OperationID:       "not-hex",
		Domain:            protocol.DomainOTA,
		State:             protocol.StateExecuted,
		ExecutionProvider: execution.ExecutionProviderSimulated,
		ExecutedAt:        time.Now().UTC(),
	}
	if err := reporter.Report(context.Background(), result, "v", "g"); err == nil {
		t.Fatalf("malformed operation_id must be rejected, got nil")
	}
}

func sha256HexBytes(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}
