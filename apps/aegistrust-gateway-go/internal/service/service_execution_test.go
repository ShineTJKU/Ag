package service

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"aegisdrive/aegistrust-gateway/internal/config"
	"aegisdrive/aegistrust-gateway/internal/journal"
	protocol "aegisdrive/authorityprotocol"
)

// TestOperationsIngressRunsExecutionPlane is the WP2 production-ingress wiring
// test: a signed operation + permit posted to the real 8081 operations handler
// must be carried through the Gateway-v2 execution plane to EXECUTED, returning
// the GatewayExecutionResult envelope with operation_id preserved verbatim and
// execution_provider=SIMULATED. It also asserts the journal reached EXECUTED
// (the execution plane's terminal vehicle-side state) rather than being left at
// ACCEPTED.
func TestOperationsIngressRunsExecutionPlane(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "gateway.db")
	j, err := journal.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	cloudKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	controlServer := activeControlServer()
	defer controlServer.Close()
	cfg := config.Config{ListenAddr: "127.0.0.1:0", DatabasePath: path, GatewayID: "gateway-1", AuthorityTrustAnchor: publicKeyPEM(t, &cloudKey.PublicKey), KeriVerifierURL: controlServer.URL, VehicleAdapter: "simulator", KeyProvider: "file-explicit"}
	g, err := New(cfg, j)
	if err != nil {
		t.Fatal(err)
	}
	defer g.Close()

	for _, tc := range []struct {
		name     string
		domain   string
		action   string
		resource string
		outcome  string
	}{
		{name: "OTA", domain: protocol.DomainOTA, action: "install", resource: "release-42", outcome: "INSTALLED"},
		{name: "DigitalKey", domain: protocol.DomainDigitalKey, action: "unlock", resource: "key-7", outcome: "UNLOCK"},
		{name: "V2X", domain: protocol.DomainV2X, action: "publish", resource: "pseudo-1", outcome: "V2X_CONFIRMED"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := postSignedOperation(t, g, cloudKey, tc.domain, tc.action, tc.resource, int64(len(tc.name)))
			if rec.Code != http.StatusAccepted {
				t.Fatalf("ingress status=%d body=%s", rec.Code, rec.Body.String())
			}
			var payload struct {
				Operation       json.RawMessage `json:"operation"`
				ExecutionResult json.RawMessage `json:"execution_result"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
				t.Fatalf("response json: %v", err)
			}
			if len(payload.ExecutionResult) == 0 {
				t.Fatalf("response missing execution_result: %s", rec.Body.String())
			}
			var er struct {
				OperationID       string                 `json:"operation_id"`
				Domain            string                 `json:"domain"`
				State             string                 `json:"state"`
				ExecutionProvider string                 `json:"execution_provider"`
				ExecutionOutcome  string                 `json:"execution_outcome"`
				ExecutionEvidence map[string]interface{} `json:"execution_evidence"`
			}
			if err := json.Unmarshal(payload.ExecutionResult, &er); err != nil {
				t.Fatalf("execution_result json: %v", err)
			}
			if er.State != string(protocol.StateExecuted) {
				t.Fatalf("%s: state=%q want EXECUTED body=%s", tc.name, er.State, rec.Body.String())
			}
			if er.ExecutionProvider != "SIMULATED" {
				t.Fatalf("%s: provider=%q want SIMULATED", tc.name, er.ExecutionProvider)
			}
			if er.ExecutionOutcome != tc.outcome {
				t.Fatalf("%s: outcome=%q want %q", tc.name, er.ExecutionOutcome, tc.outcome)
			}
			if er.OperationID == "" || len(er.OperationID) != 64 {
				t.Fatalf("%s: operation_id passthrough broken: %q", tc.name, er.OperationID)
			}
			if er.ExecutionEvidence["provider"] != "SIMULATED" {
				t.Fatalf("%s: evidence provider=%v want SIMULATED", tc.name, er.ExecutionEvidence["provider"])
			}
			// Journal must have reached the execution-plane terminal state.
			op, getErr := g.journal.Get(ctx, er.OperationID)
			if getErr != nil {
				t.Fatalf("%s: journal lookup: %v", tc.name, getErr)
			}
			if op.State != protocol.StateExecuted {
				t.Fatalf("%s: journal state=%s want EXECUTED", tc.name, op.State)
			}
		})
	}
}

// postSignedOperation signs an envelope for the given domain and posts it with
// a matching AuthorityPermit to the production operations ingress. It returns
// the recorder so the caller can assert the expected enrollment-state contract.
func postSignedOperation(t *testing.T, g *Gateway, cloudKey *ecdsa.PrivateKey, domain, action, resource string, nonce int64) *httptest.ResponseRecorder {
	t.Helper()
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	// Deterministic unique operation id per domain/action so the three subtests
	// never collide (a shared operation_id would reject the later permits as
	// replays). SHA-256 of (domain|action|resource|nonce) is collision-free here.
	sum := sha256.Sum256([]byte(domain + "|" + action + "|" + resource + "|" + string(toHex([]byte{byte(nonce)}))))
	id := string(toHex(sum[:]))

	env := protocol.SignedOperationEnvelope{
		ProtocolVersion:  "v1",
		OperationID:      id,
		ActorIdentityID:  "actor-1",
		VehicleID:        "vehicle-1",
		GatewayID:        "gateway-1",
		BusinessDomain:   domain,
		Action:           action,
		ResourceID:       resource,
		IssuedAt:         time.Now().Add(-time.Minute).Unix(),
		ExpiresAt:        time.Now().Add(time.Hour).Unix(),
		Nonce:            "nonce-" + string(toHex([]byte{byte(nonce)})) + "-" + id[len(id)-4:],
		PayloadDigest:    "0x" + id,
		KeyStateSequence: 7,
		CapabilityEpoch:  3,
		Algorithm:        protocol.AlgorithmP256,
	}
	if err := env.Sign(priv); err != nil {
		t.Fatal(err)
	}
	permit := protocol.AuthorityPermit{
		PermitID: "permit-" + id[:8], OperationID: env.OperationID, DecisionID: "decision-" + id[:8],
		AuthoritySnapshotDigest: "0xroot", ActorIdentityID: env.ActorIdentityID,
		VehicleID: env.VehicleID, GatewayID: env.GatewayID, Domain: env.BusinessDomain,
		Action: env.Action, ResourceID: resource, ControlStateDigest: "0xcontrol",
		KeyStateSequence: 7, CapabilityEpoch: 3, Decision: "ALLOW",
		IssuedAt: env.IssuedAt, ExpiresAt: env.ExpiresAt, PolicyVersion: "v1", SignerKeyID: "cloud-key",
	}
	if err := permit.Sign(cloudKey); err != nil {
		t.Fatal(err)
	}
	pubDER, err := x509.MarshalPKIXPublicKey(&priv.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	req := OperationRequest{
		Envelope:     env,
		Permit:       &permit,
		PublicKeyPEM: string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pubDER})),
	}
	body, _ := json.Marshal(req)
	rec := httptest.NewRecorder()
	g.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v2/gateway/operations", bytes.NewReader(body)))
	return rec
}

func toHex(b []byte) []byte {
	const hexc = "0123456789abcdef"
	out := make([]byte, len(b)*2)
	for i, v := range b {
		out[i*2] = hexc[v>>4]
		out[i*2+1] = hexc[v&0x0f]
	}
	return out
}
