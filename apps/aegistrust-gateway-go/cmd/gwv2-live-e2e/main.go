// RM2-INT-GWV2 (Layer 2) live positive-scenario driver.
//
// backend-dev implementer (kanban RM2-INT-GWV2, run 77). This is a SEPARATE
// standalone module (own go.mod) so it builds offline (no modernc.org/sqlite)
// while importing the REAL authorityprotocol/canonical signing contract. It
// constructs a valid cloud-signed envelope + AuthorityPermit and drives the
// live gateway-v2 production ingress (8081) through permit-verify -> execution
// -> GatewayExecutionResult, exercising the exact positive chain the A+
// boundary requires. It does NOT duplicate Settlement/Transition/Capability/
// Eligibility/Trust — that authority stays with AegisTrust.
package main

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	protocol "aegisdrive/authorityprotocol"
)

var (
	flagSignerKey  = flag.String("permit-signer-key", "", "P-256 private key PEM (cloud OTA permit-signer, TEST-ONLY) used to sign the AuthorityPermit")
	flagGatewayURL = flag.String("gateway-url", "http://127.0.0.1:8081", "gateway-v2 production base URL")
	flagActorAID   = flag.String("actor-aid", "", "KERI ACTIVE actor identity id (AID) bound to the operation actor")
	flagDomain     = flag.String("domain", "OTA", "OTA | DIGITAL_KEY | V2X")
	flagAction     = flag.String("action", "install", "business action")
	flagResource   = flag.String("resource", "release-42", "resource id")
	flagVehicle    = flag.String("vehicle-id", "vehicle-v2-live", "vehicle id")
	flagGatewayID  = flag.String("gateway-id", "GATEWAY_V2_TEST_001", "gateway id (must equal enrolled gateway identity)")
)

func main() {
	flag.Parse()
	key, err := loadECPrivateKeyFile(*flagSignerKey)
	if err != nil {
		fatal("load permit signer key: %v", err)
	}
	if *flagActorAID == "" {
		fatal("actor-aid is required (seeded KERI ACTIVE AID)")
	}
	// 64-hex (32-byte) unique operation_id + nonce for replay protection.
	id := uniqueID(*flagDomain + "|" + *flagAction + "|" + *flagResource + "|" + fmt.Sprintf("%d", time.Now().UnixNano()))
	nonce := "nonce-live-" + id[40:60]

	// Fresh P-256 operation-actor key signs the envelope (vertex of the request
	// public_key_pem the gateway verifies the envelope signature against).
	actorKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		fatal("generate actor key: %v", err)
	}

	now := time.Now().UTC()
	env := protocol.NewEnvelope() // ProtocolVersion set to canonical "v1" by NewEnvelope
	// (do NOT override ProtocolVersion here; NewEnvelope sets canonical "v1" which
	//  SignedOperationEnvelope.Validate allowlists)
	env.OperationID = id
	env.ActorIdentityID = *flagActorAID
	env.VehicleID = *flagVehicle
	env.GatewayID = *flagGatewayID
	env.BusinessDomain = *flagDomain
	env.Action = *flagAction
	env.ResourceID = *flagResource
	env.IssuedAt = now.Add(-time.Minute).Unix()
	env.ExpiresAt = now.Add(time.Hour).Unix()
	env.Nonce = nonce
	env.PayloadDigest = "0x" + id
	// KeyStateSequence=0 matches the seeded KERI AID (seq=0). CapabilityEpoch=3
	// mirrors the production wiring. Both must agree between envelope/permit and
	// the KERI control state for VerifyAndConsume to accept.
	env.KeyStateSequence = 0
	env.CapabilityEpoch = 3
	env.Algorithm = protocol.AlgorithmP256
	if err := env.Sign(actorKey); err != nil {
		fatal("sign envelope: %v", err)
	}

	permit := protocol.AuthorityPermit{
		PermitID:                "permit-live-" + id[:16],
		OperationID:             id,
		DecisionID:              "decision-live-" + id[:16],
		AuthoritySnapshotID:     "snapshot-live-" + id[:16],
		AuthoritySnapshotDigest: "0x" + id[:32],
		ActorIdentityID:         *flagActorAID,
		VehicleID:               *flagVehicle,
		GatewayID:               *flagGatewayID,
		Domain:                  *flagDomain,
		Action:                  *flagAction,
		ResourceID:              *flagResource,
		ControlStateDigest:      "0x" + id[32:64],
		KeyStateSequence:        0,
		CapabilityEpoch:         3,
		Decision:                "ALLOW",
		Restrictions:            []string{},
		IssuedAt:                env.IssuedAt,
		ExpiresAt:               env.ExpiresAt,
		PolicyVersion:           "v1",
		SignerKeyID:             "ota-permit-signer-test",
	}
	if err := permit.Sign(key); err != nil {
		fatal("sign permit: %v", err)
	}

	pubDER, err := x509.MarshalPKIXPublicKey(&actorKey.PublicKey)
	if err != nil {
		fatal("marshal actor pubkey: %v", err)
	}
	req := map[string]interface{}{
		"envelope":       env,
		"permit":         permit,
		"public_key_pem": string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pubDER})),
	}
	body, err := json.Marshal(req)
	if err != nil {
		fatal("marshal request: %v", err)
	}
	fmt.Printf("op_id=%s domain=%s action=%s actor_aid=%s\n", id, *flagDomain, *flagAction, *flagActorAID)
	fmt.Printf("posting %d bytes to %s/api/v2/gateway/operations\n", len(body), *flagGatewayURL)

	out, status, err := postJSON(context.Background(), *flagGatewayURL+"/api/v2/gateway/operations", body)
	if err != nil {
		fmt.Fprintf(os.Stderr, "request error: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("HTTP %d\n%s\n", status, out)
	if status != http.StatusAccepted {
		os.Exit(2)
	}
	var resp struct {
		Operation       json.RawMessage `json:"operation"`
		ExecutionResult json.RawMessage `json:"execution_result"`
	}
	if err := json.Unmarshal(out, &resp); err != nil {
		fatal("unmarshal response: %v", err)
	}
	var er struct {
		OperationID       string `json:"operation_id"`
		State             string `json:"state"`
		ExecutionProvider string `json:"execution_provider"`
		ExecutionOutcome  string `json:"execution_outcome"`
	}
	if err := json.Unmarshal(resp.ExecutionResult, &er); err != nil {
		fatal("unmarshal execution_result: %v", err)
	}
	if er.OperationID != id {
		fmt.Fprintf(os.Stderr, "FAIL: operation_id passthrough broken: got=%q want=%q\n", er.OperationID, id)
		os.Exit(3)
	}
	if er.State != string(protocol.StateExecuted) {
		fmt.Fprintf(os.Stderr, "FAIL: state=%q want EXECUTED\n", er.State)
		os.Exit(4)
	}
	if er.ExecutionProvider != "SIMULATED" {
		fmt.Fprintf(os.Stderr, "FAIL: provider=%q want SIMULATED\n", er.ExecutionProvider)
		os.Exit(5)
	}
	fmt.Printf("PASS: envelope+permit accepted, executed state=%s provider=%s outcome=%s\n",
		er.State, er.ExecutionProvider, er.ExecutionOutcome)
	os.Exit(0)
}

func loadECPrivateKeyFile(path string) (*ecdsa.PrivateKey, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	blk, _ := pem.Decode(raw)
	if blk == nil {
		return nil, os.ErrNotExist
	}
	key, err := x509.ParseECPrivateKey(blk.Bytes)
	if err != nil {
		return nil, err
	}
	if key.Curve != elliptic.P256() {
		return nil, fmt.Errorf("key must be P-256")
	}
	return key, nil
}

func uniqueID(seed string) string {
	sum := sha256.Sum256([]byte(seed))
	return hex.EncodeToString(sum[:])
}

func postJSON(ctx context.Context, url string, body []byte) ([]byte, int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, err
	}
	return b, resp.StatusCode, nil
}

func fatal(format string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, "error: "+format+"\n", args...)
	os.Exit(99)
}
