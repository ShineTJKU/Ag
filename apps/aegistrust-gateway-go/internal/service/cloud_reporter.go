package service

// cloud_reporter.go — RM2-INT-GWV2 (a2) Gateway-v2 cloud evidence reporter.
//
// Per RM2_INT_GWV2_APLUS_BOUNDARY.md (RATIFIED) Gateway-v2 is the
// vehicle-side execution / result plane and MUST stop at execution +
// execution result/evidence. The AegisTrust cloud owns evidence ingestion,
// settlement and transition. This reporter closes the vehicle->cloud handoff:
// after an operation is carried through the execution plane, it POSTs the
// canonical GatewayExecutionResult envelope to the AegisTrust
// /api/v1/gateway/execution-result ingress, authenticated with an ECDSA P-256
// request signature over the AEGIS-SIGN-V1 canonical signing base — the exact
// scheme the cloud GatewaySignature middleware verifies (algorithm allowlist,
// low-S mandatory).
//
// The reporter is optional and fail-open at the wiring level: a gateway that
// is not configured with a cloud base URL / signer key runs in local-only
// execution mode and simply records nothing; a transient cloud outage never
// causes the vehicle operation to fail (the terminal EXECUTED/FAILED result is
// already durable in the local journal). This matches the A+ boundary where
// evidence upload is the cloud's ingestion concern.
import (
	"bytes"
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
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"aegisdrive/aegistrust-gateway/internal/execution"
)

// Cloud signature header names — MUST match the cloud protocol library
// (apps/cloud-api-go/internal/protocol/signature.go) and the C++ gateway.
const (
	cloudHeaderVehicleID    = "X-Aegis-Vehicle-Id"
	cloudHeaderGatewayID    = "X-Aegis-Gateway-Id"
	cloudHeaderIdentityID   = "X-Aegis-Identity-Id"
	cloudHeaderTimestamp    = "X-Aegis-Timestamp"
	cloudHeaderNonce        = "X-Aegis-Nonce"
	cloudHeaderSignature    = "X-Aegis-Signature"
	cloudHeaderSigAlgorithm = "X-Aegis-Signature-Algorithm"

	// cloudSigAlgorithm is the exact algorithm id the cloud middleware
	// requires (protocol.SignatureAlgorithmECDSA == "ECDSA-P256-SHA256").
	cloudSigAlgorithm = "ECDSA-P256-SHA256"

	// cloudExecutionResultPath is the AegisTrust evidence/result ingress path
	// (matching cloud-api-go internal/http/router.go registration).
	cloudExecutionResultPath = "/api/v1/gateway/execution-result"
)

// ExecutionResultWire mirrors the cloud handler's ExecutionResultWire shape so
// an auditor reconstructing the POST body sees the exact canonical envelope.
// operation_id is passed through verbatim; gateway_id/vehicle_id are stamped
// from the request headers by the cloud middleware (never trusted from body).
type ExecutionResultWire struct {
	GatewayID               string                 `json:"gateway_id,omitempty"`
	VehicleID               string                 `json:"vehicle_id,omitempty"`
	OperationID             string                 `json:"operation_id,omitempty"`
	Domain                  string                 `json:"domain,omitempty"`
	State                   string                 `json:"state,omitempty"`
	ExecutionProvider       string                 `json:"execution_provider,omitempty"`
	ExecutionOutcome        string                 `json:"execution_outcome,omitempty"`
	ExecutionEvidence       map[string]interface{} `json:"execution_evidence,omitempty"`
	AuthoritySnapshotDigest string                 `json:"authority_snapshot_digest,omitempty"`
	ExecutedAt              string                 `json:"executed_at,omitempty"`
}

// GatewayCloudReporter POSTs a GatewayExecutionResult to the AegisTrust cloud
// evidence ingress with an ECDSA P-256 AEGIS-SIGN-V1 request signature.
type GatewayCloudReporter struct {
	baseURL string
	priv    *ecdsa.PrivateKey
	http    *http.Client
}

// NewCloudReporter returns a ready reporter when CloudBaseURL and the signer
// key path are both configured; returns (nil, nil) in local-only mode so the
// gateway keeps running without cloud reporting. When a signer path IS set but
// cannot be loaded it fails closed (returns an error) — a misconfigured signer
// is an operator-visible defect, not something to silently skip.
func NewCloudReporter(baseURL, signerKeyPath string) (*GatewayCloudReporter, error) {
	if strings.TrimSpace(baseURL) == "" && strings.TrimSpace(signerKeyPath) == "" {
		return nil, nil
	}
	if strings.TrimSpace(baseURL) == "" && strings.TrimSpace(signerKeyPath) != "" {
		return nil, errors.New("cloud reporter: signer key configured without cloud base URL")
	}
	priv, err := loadECPrivateKeyFile(signerKeyPath)
	if err != nil {
		return nil, fmt.Errorf("cloud reporter: load signer key: %w", err)
	}
	return &GatewayCloudReporter{
		baseURL: strings.TrimRight(baseURL, "/"),
		priv:    priv,
		http:    &http.Client{Timeout: 10 * time.Second},
	}, nil
}

func loadECPrivateKeyFile(path string) (*ecdsa.PrivateKey, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	blk, _ := pem.Decode(raw)
	if blk == nil {
		return nil, errors.New("signer key is not PEM")
	}
	key, err := x509.ParseECPrivateKey(blk.Bytes)
	if err != nil {
		return nil, fmt.Errorf("parse EC private key: %w", err)
	}
	if key.Curve != elliptic.P256() {
		return nil, fmt.Errorf("signer key must be P-256, got %s", key.Curve.Params().Name)
	}
	return key, nil
}

// Report signs and POSTs the execution result envelope to the cloud ingress.
// The envelope is validated fail-closed first (must be a terminal SIMULATED
// EXECUTED|FAILED result with a canonical 64-hex operation id) so the gateway
// never emits a malformed evidence.
func (r *GatewayCloudReporter) Report(ctx context.Context, result execution.GatewayExecutionResult, vehicleID, gatewayID string) error {
	if r == nil {
		return nil
	}
	if err := result.Validate(); err != nil {
		return fmt.Errorf("cloud reporter: result validate: %w", err)
	}
	rawOp, err := hex.DecodeString(result.OperationID)
	if err != nil || len(rawOp) != 32 {
		return errors.New("cloud reporter: operation_id must be 64 hex chars")
	}
	wire := ExecutionResultWire{
		GatewayID:               gatewayID,
		VehicleID:               vehicleID,
		OperationID:             result.OperationID,
		Domain:                  result.Domain,
		State:                   string(result.State),
		ExecutionProvider:       result.ExecutionProvider,
		ExecutionOutcome:        result.ExecutionOutcome,
		ExecutionEvidence:       result.ExecutionEvidence,
		AuthoritySnapshotDigest: result.AuthoritySnapshot,
		ExecutedAt:              result.ExecutedAt.UTC().Format(time.RFC3339),
	}
	body, err := json.Marshal(wire)
	if err != nil {
		return fmt.Errorf("cloud reporter: marshal body: %w", err)
	}

	tsStr := strconv.FormatInt(time.Now().Unix(), 10)
	nonce := fmt.Sprintf("%d-%s", time.Now().UnixNano(), strings.Repeat("0x", 8))
	sum := sha256.Sum256(body)
	bodyHash := hex.EncodeToString(sum[:])
	identityID := ""
	base := requestSigningBase(http.MethodPost, cloudExecutionResultPath, bodyHash, vehicleID, gatewayID, identityID, tsStr, nonce)
	sig, err := signLowS(r.priv, base)
	if err != nil {
		return fmt.Errorf("cloud reporter: sign: %w", err)
	}

	url := r.baseURL + cloudExecutionResultPath
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("cloud reporter: new request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(cloudHeaderVehicleID, vehicleID)
	req.Header.Set(cloudHeaderGatewayID, gatewayID)
	req.Header.Set(cloudHeaderIdentityID, identityID)
	req.Header.Set(cloudHeaderTimestamp, tsStr)
	req.Header.Set(cloudHeaderNonce, nonce)
	req.Header.Set(cloudHeaderSignature, sig)
	req.Header.Set(cloudHeaderSigAlgorithm, cloudSigAlgorithm)

	resp, err := r.http.Do(req)
	if err != nil {
		return fmt.Errorf("cloud reporter: post %s: %w", url, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("cloud reporter: cloud rejected result (status=%d)", resp.StatusCode)
	}
	slog.Info("cloud: execution result reported", "op", result.OperationID, "state", result.State, "status", resp.StatusCode)
	return nil
}

// requestSigningBase reproduces AEGIS-SIGN-V1:
//
//	method|path|body_hash|vehicle_id|gateway_id|identity_id|timestamp|nonce
//
// It MUST stay byte-for-byte identical to cloud-api-go protocol.RequestSigningBase.
func requestSigningBase(method, path, bodyHash, vehicleID, gatewayID, identityID, timestamp, nonce string) string {
	return strings.Join([]string{method, path, bodyHash, vehicleID, gatewayID, identityID, timestamp, nonce}, "|")
}

// signLowS signs the digest with P-256 and normalises to low-S (s <= n/2) per
// P0-6 before DER-encoding, exactly as the cloud's SignGatewaySignature helper
// (which computes nOver2 from the curve: Rsh(N, 1)). The curve-derived bound is
// authoritative — a hardcoded constant risks drifting from the curve order.
func signLowS(priv *ecdsa.PrivateKey, base string) (string, error) {
	digest := sha256.Sum256([]byte(base))
	r, s, err := ecdsa.Sign(rand.Reader, priv, digest[:])
	if err != nil {
		return "", err
	}
	nOver2 := new(big.Int).Rsh(new(big.Int).Set(priv.Curve.Params().N), 1)
	if s.Cmp(nOver2) > 0 {
		s = new(big.Int).Sub(priv.Curve.Params().N, s)
	}
	der, err := asn1.Marshal(struct{ R, S *big.Int }{r, s})
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(der), nil
}
