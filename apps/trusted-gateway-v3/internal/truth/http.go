// Package truth provides the decision-chain truth boundary.
//
// Two provider families exist:
//
//   - HTTP providers talk to the REAL AegisDrive services (keri-verifier,
//     chain governance endpoint, cloud API). They are the production path;
//     when a service is unreachable the provider returns an error and the
//     chain verdicts BLOCKED (no fabricated facts).
//
//   - The demo provider (DemoTruth) is SIMULATED lab truth. It is only
//     active with AEGIS_DEMO_TRUTH=1 and every verdict it feeds carries
//     source=simulated. It exists so the console can demonstrate the full
//     decision chain offline; it never presents simulated facts as
//     cloud-verified.
package truth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"aegisdrive/trusted-gateway-v3/internal/gate"
)

// ---------------------------------------------------------------------------
// HTTP KERI provider
// ---------------------------------------------------------------------------

// KeriHTTPProvider resolves KERI control state from the isolated
// keri-verifier service: GET /v1/aids/{aid}/state (KEL authority).
//
// The verifier response uses the field name "sequence" (not "seq"). The
// legacy gateway-v2 adapter used "seq" and therefore always decoded 0 on
// the production path; this adapter maps the correct field.
type KeriHTTPProvider struct {
	BaseURL string
	Client  *http.Client
}

type keriStateResponse struct {
	AID                string `json:"aid"`
	Status             string `json:"status"`
	Sequence           int64  `json:"sequence"`
	EventDigest        string `json:"event_digest"`
	CurrentKeyDigest   string `json:"current_key_digest"`
	NextCommitment     any    `json:"next_commitment"`
	VerificationSource string `json:"verification_source"`
	VerifiedAt         string `json:"verified_at"`
}

func (p *KeriHTTPProvider) ResolveKeri(ctx context.Context, aid string, _ int64) (gate.KeriState, error) {
	if p == nil || p.BaseURL == "" {
		return gate.KeriState{}, fmt.Errorf("%w: KERI base URL not configured", gate.ErrNotConfirmed)
	}
	client := p.Client
	if client == nil {
		client = &http.Client{Timeout: 3 * time.Second}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		p.BaseURL+"/v1/aids/"+urlPathEscape(aid)+"/state", nil)
	if err != nil {
		return gate.KeriState{}, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return gate.KeriState{}, fmt.Errorf("keri verifier unreachable: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return gate.KeriState{}, fmt.Errorf("keri verifier: AID_UNKNOWN %s", aid)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return gate.KeriState{}, fmt.Errorf("keri verifier: status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	var st keriStateResponse
	if err := json.NewDecoder(resp.Body).Decode(&st); err != nil {
		return gate.KeriState{}, fmt.Errorf("keri verifier: decode: %w", err)
	}
	// Fork is not a first-class field on /state; when the verifier reports a
	// non-ACTIVE status we surface it. A future fork endpoint can be added
	// without changing this boundary.
	status := st.Status
	if status == "" {
		return gate.KeriState{}, fmt.Errorf("keri verifier: missing status")
	}
	return gate.KeriState{
		AIDKnown:         true,
		Status:           strings.ToUpper(status),
		Sequence:         st.Sequence,
		EventDigest:      st.EventDigest,
		CurrentKeyDigest: st.CurrentKeyDigest,
		Fork:             strings.EqualFold(status, "FORKED") || strings.EqualFold(status, "DISPUTED"),
		VerifiedAt:       st.VerifiedAt,
	}, nil
}

// ---------------------------------------------------------------------------
// HTTP chain governance provider
// ---------------------------------------------------------------------------

// GovernanceHTTPProvider resolves the chain governance state (dual-state
// gate input 2). The endpoint contract is defined by the Gateway v3
// governance bridge; it MUST be fail-closed: a non-ACTIVE status, a
// missing head, or a transport error blocks the operation.
type GovernanceHTTPProvider struct {
	BaseURL string
	Client  *http.Client
}

type governanceHeadResponse struct {
	Status        string `json:"status"`
	ControlEpoch  int64  `json:"control_epoch"`
	EventSaidRef  string `json:"event_said_ref"`
	Sequence      int64  `json:"sequence"`
	TxHash        string `json:"tx_hash"`
	BlockNumber   int64  `json:"block_number"`
	ReceiptStatus string `json:"receipt_status"`
}

func (p *GovernanceHTTPProvider) ResolveGovernance(ctx context.Context, aid string, epoch int64) (gate.ChainHead, error) {
	if p == nil || p.BaseURL == "" {
		return gate.ChainHead{}, fmt.Errorf("%w: chain governance URL not configured", gate.ErrNotConfirmed)
	}
	client := p.Client
	if client == nil {
		client = &http.Client{Timeout: 3 * time.Second}
	}
	body := strings.NewReader(fmt.Sprintf(`{"aid":%q,"capability_epoch":%d}`, aid, epoch))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.BaseURL+"/v1/governance/head", body)
	if err != nil {
		return gate.ChainHead{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return gate.ChainHead{}, fmt.Errorf("chain governance unreachable: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return gate.ChainHead{}, fmt.Errorf("chain governance: status %d: %s", resp.StatusCode, strings.TrimSpace(string(b)))
	}
	var h governanceHeadResponse
	if err := json.NewDecoder(resp.Body).Decode(&h); err != nil {
		return gate.ChainHead{}, fmt.Errorf("chain governance: decode: %w", err)
	}
	if h.Status == "" {
		return gate.ChainHead{}, fmt.Errorf("chain governance: missing status")
	}
	return gate.ChainHead{
		Status:        strings.ToUpper(h.Status),
		ControlEpoch:  h.ControlEpoch,
		EventSaidRef:  h.EventSaidRef,
		Sequence:      h.Sequence,
		TxHash:        h.TxHash,
		BlockNumber:   h.BlockNumber,
		ReceiptStatus: strings.ToUpper(h.ReceiptStatus),
	}, nil
}

// ---------------------------------------------------------------------------
// HTTP binding / trust / policy providers (cloud API read-model)
// ---------------------------------------------------------------------------

// CloudBindingTrustPolicyProvider reads binding/trust/policy facts from the
// AegisDrive cloud API read models. The exact endpoints are the cloud
// projection surface; each resolver returns fail-closed on any non-200.
type CloudBindingTrustPolicyProvider struct {
	BaseURL string
	Client  *http.Client
}

type bindingResponse struct {
	ExpectedGatewayID string `json:"expected_gateway_id"`
	ActorBound        bool   `json:"actor_bound"`
}

type trustResponse struct {
	Score          int `json:"score"`
	Required       int `json:"required"`
	SecurityEvents int `json:"security_events"`
}

type policyResponse struct {
	Permitted    bool     `json:"permitted"`
	Restrictions []string `json:"restrictions"`
}

func (p *CloudBindingTrustPolicyProvider) ResolveBinding(ctx context.Context, actorID, vehicleID string) (gate.BindingFacts, error) {
	if p == nil || p.BaseURL == "" {
		return gate.BindingFacts{}, fmt.Errorf("%w: cloud API not configured", gate.ErrNotConfirmed)
	}
	var out bindingResponse
	if err := p.getJSON(ctx, fmt.Sprintf("/v1/gateway/binding?actor=%s&vehicle=%s",
		urlPathEscape(actorID), urlPathEscape(vehicleID)), &out); err != nil {
		return gate.BindingFacts{}, err
	}
	return gate.BindingFacts{ExpectedGatewayID: out.ExpectedGatewayID, ActorBound: out.ActorBound}, nil
}

func (p *CloudBindingTrustPolicyProvider) ResolveTrust(ctx context.Context, actorID, domain, action string) (gate.TrustFacts, error) {
	if p == nil || p.BaseURL == "" {
		return gate.TrustFacts{}, fmt.Errorf("%w: cloud API not configured", gate.ErrNotConfirmed)
	}
	var out trustResponse
	if err := p.getJSON(ctx, fmt.Sprintf("/v1/gateway/trust?actor=%s&domain=%s&action=%s",
		urlPathEscape(actorID), urlPathEscape(domain), urlPathEscape(action)), &out); err != nil {
		return gate.TrustFacts{}, err
	}
	return gate.TrustFacts{Score: out.Score, Required: out.Required, SecurityEvents: out.SecurityEvents}, nil
}

func (p *CloudBindingTrustPolicyProvider) ResolvePolicy(ctx context.Context, domain, action, resourceID, vehicleID string) (gate.PolicyFacts, error) {
	if p == nil || p.BaseURL == "" {
		return gate.PolicyFacts{}, fmt.Errorf("%w: cloud API not configured", gate.ErrNotConfirmed)
	}
	var out policyResponse
	if err := p.getJSON(ctx, fmt.Sprintf("/v1/gateway/policy?domain=%s&action=%s&resource=%s&vehicle=%s",
		urlPathEscape(domain), urlPathEscape(action), urlPathEscape(resourceID), urlPathEscape(vehicleID)), &out); err != nil {
		return gate.PolicyFacts{}, err
	}
	return gate.PolicyFacts{Permitted: out.Permitted, Restrictions: out.Restrictions}, nil
}

func (p *CloudBindingTrustPolicyProvider) getJSON(ctx context.Context, path string, out any) error {
	client := p.Client
	if client == nil {
		client = &http.Client{Timeout: 3 * time.Second}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.BaseURL+path, nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("cloud API unreachable: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("cloud API: status %d: %s", resp.StatusCode, strings.TrimSpace(string(b)))
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

// urlPathEscape escapes a path segment without Go's net/url import churn.
func urlPathEscape(s string) string {
	replacer := strings.NewReplacer("/", "%2F", "?", "%3F", "&", "%26", "=", "%3D", " ", "%20", "#", "%23")
	return replacer.Replace(s)
}
