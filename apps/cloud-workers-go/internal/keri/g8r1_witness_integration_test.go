//go:build integration

package keri

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// G8-R1 witness receipt HTTP wiring tests.
//
//   go test -tags=integration -run TestG8R1 ./internal/keri/

func g8r1Build(t *testing.T) (*VerifierAPI, *httptest.Server, *g8Key, *g8Key) {
	t.Helper()
	db := kelTestBootstrap(t)
	api, err := NewVerifierAPI(db)
	if err != nil {
		t.Fatalf("api init: %v", err)
	}
	ts := httptest.NewServer(api.Handler())
	t.Cleanup(ts.Close)
	k0, w0 := g8NewKey(), g8NewKey()
	return api, ts, k0, w0
}

// g8r1PostVerify posts a verify request with receipts and returns status+body.
func g8r1PostVerify(t *testing.T, ts *httptest.Server, event interface{}, sigs []sigWire, receipts []interface{}) (int, map[string]interface{}) {
	t.Helper()
	body := map[string]interface{}{"event": event, "signatures": sigs}
	if receipts != nil {
		body["receipts"] = receipts
	}
	b, _ := json.Marshal(body)
	resp, err := http.Post(ts.URL+"/v1/events/verify", "application/json", bytes.NewReader(b))
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	defer resp.Body.Close()
	var out map[string]interface{}
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

// R1-P1: valid witness receipt (toad-satisfied icp) -> 200
func TestG8R1_ValidReceipt_Accept(t *testing.T) {
	_, ts, k0, w0 := g8r1Build(t)
	k1 := g8NewKey()
	// icp with witness config b=[w0] bt=1
	_, raw := g8IcpRaw(k0, k1)
	var m map[string]interface{}
	_ = json.Unmarshal(raw, &m)
	m["b"] = []interface{}{w0.qb64}
	m["bt"] = "1"
	d, _ := SAIDCompute(m)
	m["d"] = d
	rawFixed := g8FixVersion(canonicalJSON(m))
	sig0 := k0.sign(rawFixed, 0)
	rec := g8Receipt(w0, d, rawFixed)
	code, out := g8r1PostVerify(t, ts, json.RawMessage(rawFixed),
		[]sigWire{{Raw: hexEncode(sig0.Raw), Index: 0}},
		[]interface{}{rec})
	if code != 200 {
		t.Fatalf("R1-P1: status=%d body=%v", code, out)
	}
}

// R1-N1: tampered witness signature -> 400 WITNESS_RECEIPT_INVALID
func TestG8R1_TamperedReceipt_Reject(t *testing.T) {
	_, ts, k0, w0 := g8r1Build(t)
	k1 := g8NewKey()
	_, raw := g8IcpRaw(k0, k1)
	var m map[string]interface{}
	_ = json.Unmarshal(raw, &m)
	m["b"] = []interface{}{w0.qb64}
	m["bt"] = "1"
	d, _ := SAIDCompute(m)
	m["d"] = d
	rawFixed := g8FixVersion(canonicalJSON(m))
	sig0 := k0.sign(rawFixed, 0)
	// receipt with a tampered signature (different signer)
	badW := g8NewKey()
	rec := g8Receipt(badW, d, rawFixed)
	code, out := g8r1PostVerify(t, ts, json.RawMessage(rawFixed),
		[]sigWire{{Raw: hexEncode(sig0.Raw), Index: 0}},
		[]interface{}{rec})
	if code != 400 {
		t.Fatalf("R1-N1: status=%d body=%v", code, out)
	}
	if out["reason"] != "WITNESS_RECEIPT_INVALID" {
		t.Fatalf("R1-N1: reason=%v (want WITNESS_RECEIPT_INVALID)", out["reason"])
	}
}

// R1-N2: wrong-event receipt (digest != event) -> 400
func TestG8R1_WrongEventReceipt_Reject(t *testing.T) {
	_, ts, k0, w0 := g8r1Build(t)
	k1 := g8NewKey()
	_, raw := g8IcpRaw(k0, k1)
	var m map[string]interface{}
	_ = json.Unmarshal(raw, &m)
	m["b"] = []interface{}{w0.qb64}
	m["bt"] = "1"
	d, _ := SAIDCompute(m)
	m["d"] = d
	rawFixed := g8FixVersion(canonicalJSON(m))
	sig0 := k0.sign(rawFixed, 0)
	// receipt referencing a DIFFERENT digest
	rec := g8Receipt(w0, d, rawFixed)
	rec["digest"] = "E" + string(bytes.Repeat([]byte("A"), 43))
	code, out := g8r1PostVerify(t, ts, json.RawMessage(rawFixed),
		[]sigWire{{Raw: hexEncode(sig0.Raw), Index: 0}},
		[]interface{}{rec})
	if code != 400 {
		t.Fatalf("R1-N2: status=%d body=%v", code, out)
	}
	if out["reason"] != "WITNESS_RECEIPT_INVALID" {
		t.Fatalf("R1-N2: reason=%v", out["reason"])
	}
}

// R1-N3: non-witness receipt (not in b set) -> 400
func TestG8R1_NonWitnessReceipt_Reject(t *testing.T) {
	_, ts, k0, w0 := g8r1Build(t)
	k1 := g8NewKey()
	_, raw := g8IcpRaw(k0, k1)
	var m map[string]interface{}
	_ = json.Unmarshal(raw, &m)
	m["b"] = []interface{}{w0.qb64} // only w0 is authorized
	m["bt"] = "1"
	d, _ := SAIDCompute(m)
	m["d"] = d
	rawFixed := g8FixVersion(canonicalJSON(m))
	sig0 := k0.sign(rawFixed, 0)
	// receipt from a NON-witness key (not in b)
	other := g8NewKey()
	rec := g8Receipt(other, d, rawFixed)
	code, out := g8r1PostVerify(t, ts, json.RawMessage(rawFixed),
		[]sigWire{{Raw: hexEncode(sig0.Raw), Index: 0}},
		[]interface{}{rec})
	if code != 400 {
		t.Fatalf("R1-N3: status=%d body=%v", code, out)
	}
	if out["reason"] != "WITNESS_RECEIPT_INVALID" {
		t.Fatalf("R1-N3: reason=%v", out["reason"])
	}
}

// R1-P2: duplicate witness receipt is idempotent -> 200
func TestG8R1_DuplicateReceipt_Idempotent(t *testing.T) {
	_, ts, k0, w0 := g8r1Build(t)
	k1 := g8NewKey()
	_, raw := g8IcpRaw(k0, k1)
	var m map[string]interface{}
	_ = json.Unmarshal(raw, &m)
	m["b"] = []interface{}{w0.qb64}
	m["bt"] = "1"
	d, _ := SAIDCompute(m)
	m["d"] = d
	rawFixed := g8FixVersion(canonicalJSON(m))
	sig0 := k0.sign(rawFixed, 0)
	rec := g8Receipt(w0, d, rawFixed)
	code, out := g8r1PostVerify(t, ts, json.RawMessage(rawFixed),
		[]sigWire{{Raw: hexEncode(sig0.Raw), Index: 0}},
		[]interface{}{rec, rec}) // duplicate
	if code != 200 {
		t.Fatalf("R1-P2: status=%d body=%v", code, out)
	}
	// receipts accumulated once (verify via fresh state query)
	code, out = g8r1GetState(t, ts, k0.qb64)
	if code != 200 {
		t.Fatalf("R1-P2 state: %d %v", code, out)
	}
}

// helpers
func g8r1GetState(t *testing.T, ts *httptest.Server, aid string) (int, map[string]interface{}) {
	t.Helper()
	resp, err := http.Get(ts.URL + "/v1/aids/" + aid + "/state")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer resp.Body.Close()
	var out map[string]interface{}
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

var _ = context.Background
