package controlstate

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"time"
)

// VerifierClient is the production HTTP consumer of the keri-verifier service.
// It forwards control events for REAL verification (keripy) and reads the
// verified control state. The verifier is the ONLY KERI protocol truth; this
// client trusts only valid=true verdicts and never fabricates one.
type VerifierClient struct {
	baseURL string
	http    *http.Client
}

// NewVerifierClient builds a client for the keri-verifier HTTP endpoint
// (e.g. http://keri-verifier:8600 or http://127.0.0.1:8600 in dev).
func NewVerifierClient(baseURL string) *VerifierClient {
	return &VerifierClient{
		baseURL: baseURL,
		http:    &http.Client{Timeout: 15 * time.Second},
	}
}

// verifyResponse is the wire shape returned by POST /v1/events/verify.
type verifyResponse struct {
	Valid              bool     `json:"valid"`
	AID                string   `json:"aid"`
	Seq                int64    `json:"seq"`
	Ilk                string   `json:"ilk,omitempty"`
	EventDigest        string   `json:"event_digest"`
	CurrentKeyDigest   string   `json:"current_key_digest"`
	NextCommitment     []string `json:"next_commitment"`
	Keys               []string `json:"keys"`
	WitnessStateDigest string   `json:"witness_state_digest"`
	Status             string   `json:"status"`
	Reason             string   `json:"reason,omitempty"`
	Detail             string   `json:"detail,omitempty"`
	VerificationSource string   `json:"verification_source,omitempty"`
}

// keriFieldOrder is the canonical KERI JSON event field order. keri's
// size-prefixed parser (SerderKERI._inhale) is order-sensitive and REJECTS a
// JSON event whose fields appear in any other order. Go's json.Marshal sorts
// map keys alphabetically, which would corrupt the event — so the client must
// emit the fields in exactly this order.
var keriFieldOrder = []string{"v", "t", "d", "i", "s", "p", "kt", "k", "nt", "n",
	"bt", "b", "br", "ba", "c", "a", "f", "dt", "di"}

// marshalKERIEvent renders a KERI event dict as canonical JSON with fields in
// keri's required order (not Go's alphabetical map order). Arrays (k/n/a/br/ba/
// b/c) are emitted inline; scalar strings/numbers preserve their JSON types.
func marshalKERIEvent(event map[string]interface{}) ([]byte, error) {
	buf := &bytes.Buffer{}
	buf.WriteByte('{')
	first := true
	keys := make([]string, 0, len(event))
	for k := range event {
		keys = append(keys, k)
	}
	sort.Strings(keys) // deterministic emit
	// build an index of the canonical order
	order := make(map[string]int, len(keriFieldOrder))
	for i, k := range keriFieldOrder {
		order[k] = i
	}
	sort.Slice(keys, func(i, j int) bool {
		oi, okI := order[keys[i]]
		oj, okJ := order[keys[j]]
		if okI && okJ {
			return oi < oj
		}
		if okI {
			return true
		}
		if okJ {
			return false
		}
		return keys[i] < keys[j]
	})
	for _, k := range keys {
		if !first {
			buf.WriteByte(',')
		}
		first = false
		kb, _ := json.Marshal(k)
		buf.Write(kb)
		buf.WriteByte(':')
		vb, err := json.Marshal(event[k])
		if err != nil {
			return nil, fmt.Errorf("controlstate: marshal event field %s: %w", k, err)
		}
		buf.Write(vb)
	}
	buf.WriteByte('}')
	return buf.Bytes(), nil
}

// VerifyEvent posts a control event to keri-verifier and returns the verified
// verdict. On valid=false or a transport error it returns an error carrying the
// verifier reason code (CONTROL_FORKED / AUTH_SIGNATURE_INVALID / ...). The
// verifier never returns valid=true for an unverifiable event (fail-closed).
func (c *VerifierClient) VerifyEvent(ctx context.Context, event ControlEvent) (verifyResponse, error) {
	var out verifyResponse
	// marshal the event in KERI canonical field order (never Go map order)
	evBytes, err := marshalKERIEvent(event.Event)
	if err != nil {
		return out, err
	}
	// build the request body: {aid, event: <ordered>, signatures, receipts}
	bodyBuf := &bytes.Buffer{}
	bodyBuf.WriteString(`{"aid":`)
	ab, _ := json.Marshal(event.AID)
	bodyBuf.Write(ab)
	bodyBuf.WriteString(`,"event":`)
	bodyBuf.Write(evBytes)
	if len(event.Signatures) > 0 {
		sb, _ := json.Marshal(event.Signatures)
		bodyBuf.WriteString(`,"signatures":`)
		bodyBuf.Write(sb)
	}
	if len(event.Receipts) > 0 {
		rb, _ := json.Marshal(event.Receipts)
		bodyBuf.WriteString(`,"receipts":`)
		bodyBuf.Write(rb)
	}
	bodyBuf.WriteByte('}')

	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		c.baseURL+"/v1/events/verify", bytes.NewReader(bodyBuf.Bytes()))
	if err != nil {
		return out, fmt.Errorf("controlstate: build verify request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return out, fmt.Errorf("controlstate: keri-verifier unreachable: %w", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return out, fmt.Errorf("controlstate: read verify response: %w", err)
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return out, fmt.Errorf("controlstate: unmarshal verify response: %w", err)
	}
	if !out.Valid {
		reason := out.Reason
		if reason == "" {
			reason = "KERI_REJECTED"
		}
		return out, &VerifierRejectedError{
			Reason: reason, AID: event.AID, Detail: out.Detail,
		}
	}
	return out, nil
}

// VerifierRejectedError carries the fail-closed rejection from the verifier so
// the caller (and the audit trail) can record the exact reason code.
type VerifierRejectedError struct {
	Reason string
	AID    string
	Detail string
}

func (e *VerifierRejectedError) Error() string {
	return "controlstate: keri-verifier rejected aid=" + e.AID + " reason=" + e.Reason + " detail=" + e.Detail
}
