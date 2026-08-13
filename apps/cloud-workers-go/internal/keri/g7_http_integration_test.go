//go:build integration

package keri

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	_ "github.com/go-sql-driver/mysql"
)

// G7 HTTP compatibility black-box tests against the frozen Python API oracle
// (G7-HTTP-ORACLE H1-H6) with a real MySQL durable store.
//
//   go test -tags=integration -run TestG7 ./internal/keri/

func g7APIBuild(t *testing.T) (*VerifierAPI, *httptest.Server) {
	t.Helper()
	db := kelTestBootstrap(t)
	api, err := NewVerifierAPI(db)
	if err != nil {
		t.Fatalf("api init: %v", err)
	}
	ts := httptest.NewServer(api.Handler())
	t.Cleanup(ts.Close)
	return api, ts
}

func g7Post(t *testing.T, ts *httptest.Server, path string, body interface{}) (int, map[string]interface{}) {
	t.Helper()
	b, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	resp, err := http.Post(ts.URL+path, "application/json", bytes.NewReader(b))
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	defer resp.Body.Close()
	var out map[string]interface{}
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

func g7Get(t *testing.T, ts *httptest.Server, path string) (int, map[string]interface{}) {
	t.Helper()
	resp, err := http.Get(ts.URL + path)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer resp.Body.Close()
	var out map[string]interface{}
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

// g7IcpEvent builds an ICP event (canonical JSON wire) + sigs for the API.
// The event is the canonical serialization bytes — the same bytes the
// signature covers (server re-parses them; JSON key order must be stable).
func g7IcpEvent(k0, k1 *g3Key) (json.RawMessage, []sigWire) {
	evm := g3Icp([]*g3Key{k0}, "1", []*g3Key{k1}, "1")
	raw := canonicalJSON(evm)
	sig := k0.sign(raw, 0)
	return json.RawMessage(raw), []sigWire{{Raw: hexEncode(sig.Raw), Index: sig.Index}}
}

func hexEncode(b []byte) string {
	const hexdigits = "0123456789abcdef"
	out := make([]byte, len(b)*2)
	for i, c := range b {
		out[i*2] = hexdigits[c>>4]
		out[i*2+1] = hexdigits[c&0xf]
	}
	return string(out)
}

// --- H2: valid ICP verify → 200 {valid:true} --------------------------------

func TestG7_H2_VerifyValidICP(t *testing.T) {
	_, ts := g7APIBuild(t)
	k0 := g3NewKey()
	k1 := g3NewKey()
	evm, sigs := g7IcpEvent(k0, k1)
	code, out := g7Post(t, ts, "/v1/events/verify", map[string]interface{}{
		"event": evm, "signatures": sigs,
	})
	if code != 200 {
		t.Fatalf("status=%d out=%v", code, out)
	}
	if out["valid"] != true {
		t.Fatalf("valid=%v", out["valid"])
	}
	if out["ilk"] != "icp" || out["seq"] != float64(0) {
		t.Fatalf("ilk/seq=%v/%v", out["ilk"], out["seq"])
	}
	if out["status"] != "ACTIVE" {
		t.Fatalf("status=%v", out["status"])
	}
}

// --- H2/H6: bad signature → 400 AUTH_SIGNATURE_INVALID -----------------------

func TestG7_H6_BadSignature(t *testing.T) {
	_, ts := g7APIBuild(t)
	k0 := g3NewKey()
	k1 := g3NewKey()
	kx := g3NewKey()
	evm, _ := g7IcpEvent(k0, k1)
	raw := []byte(evm)        // canonical serialization bytes
	badSig := kx.sign(raw, 0) // wrong signer
	code, out := g7Post(t, ts, "/v1/events/verify", map[string]interface{}{
		"event": evm, "signatures": []sigWire{{Raw: hexEncode(badSig.Raw), Index: 0}},
	})
	if code != 400 {
		t.Fatalf("status=%d out=%v", code, out)
	}
	if out["reason"] != "AUTH_SIGNATURE_INVALID" {
		t.Fatalf("reason=%v", out["reason"])
	}
	if out["valid"] != false {
		t.Fatalf("valid=%v", out["valid"])
	}
}

// --- H4: unknown AID state → 404 AID_UNKNOWN ---------------------------------

func TestG7_H4_UnknownAID(t *testing.T) {
	_, ts := g7APIBuild(t)
	aid := "D" + string(bytes.Repeat([]byte("A"), 43)) // 44-char qb64, unknown
	if !isQB64(aid) {
		t.Fatalf("test aid not qb64 (len=%d)", len(aid))
	}
	code, out := g7Get(t, ts, "/v1/aids/"+aid+"/state")
	if code != 404 {
		t.Fatalf("status=%d out=%v", code, out)
	}
	if out["error"] != "AID_UNKNOWN" {
		t.Fatalf("error=%v", out["error"])
	}
}

// --- H2: malformed body → 400 INVALID_BODY -----------------------------------

func TestG7_H2_MalformedBody(t *testing.T) {
	_, ts := g7APIBuild(t)
	resp, err := http.Post(ts.URL+"/v1/events/verify", "application/json", bytes.NewReader([]byte("{not json")))
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 400 {
		t.Fatalf("status=%d", resp.StatusCode)
	}
}

// --- H3 + G7-HG-1: recovery rewind /state returns authoritative tip ----------

func TestG7_HG1_StateAfterRecovery(t *testing.T) {
	api, ts := g7APIBuild(t)
	ctx := context.Background()
	k0 := g3NewKey()
	k1 := g3NewKey()
	evm, sigs := g7IcpEvent(k0, k1)
	code, out := g7Post(t, ts, "/v1/events/verify", map[string]interface{}{"event": evm, "signatures": sigs})
	if code != 200 {
		t.Fatalf("icp: %d %v", code, out)
	}
	// ixn1..3
	cur, _ := api.engine.store.LoadCurrentState(ctx, k0.qb64)
	var ixn3d string
	for i := int64(1); i <= 3; i++ {
		evm := g3Ixn(cur, i)
		raw := canonicalJSON(evm)
		ev, err := ParseEvent(raw)
		if err != nil {
			t.Fatalf("ixn parse: %v", err)
		}
		sig := k0.sign(raw, 0)
		if err := verifySigWithKey(cur.Keys[0], raw, sig); err != nil {
			t.Fatalf("ixn sig: %v", err)
		}
		cur, err = api.engine.store.ApplyIxn(ctx, ev, []int{0})
		if err != nil {
			t.Fatalf("ixn %d: %v", i, err)
		}
		if i == 3 {
			ixn3d = cur.LastDigest
		}
	}
	// recovery rot sn=2 via /recover (canonical wire bytes for signing)
	slot1, _ := api.engine.store.SlotLast(ctx, k0.qb64, 1)
	rotm := g3Rot(cur, []*g3Key{k1}, "1", nil, "1")
	rotm["p"] = slot1
	rotm["s"] = "2"
	d, _ := SAIDCompute(rotm)
	rotm["d"] = d
	rawR := canonicalJSON(rotm)
	sigR := k1.sign(rawR, 0)
	code, out = g7Post(t, ts, "/v1/aids/"+k0.qb64+"/recover", map[string]interface{}{
		"event": json.RawMessage(rawR), "signatures": []sigWire{{Raw: hexEncode(sigR.Raw), Index: 0}},
	})
	if code != 200 {
		t.Fatalf("recover: %d %v", code, out)
	}
	// G7-HG-1: /state must return sn=2 ilk=rot (authoritative tip)
	code, out = g7Get(t, ts, "/v1/aids/"+k0.qb64+"/state")
	if code != 200 {
		t.Fatalf("state: %d %v", code, out)
	}
	if out["sequence"] != float64(2) {
		t.Fatalf("HG-1 FAIL: sequence=%v (want 2)", out["sequence"])
	}
	if out["status"] != "ACTIVE" {
		t.Fatalf("HG-1: status=%v", out["status"])
	}
	// history preserved: sn3 still in DB but NOT returned as current
	has3, _ := api.engine.store.HistoryHas(ctx, k0.qb64, ixn3d)
	if !has3 {
		t.Fatalf("HG-1: IXN3 must remain in history")
	}
}

// --- H5: recover AID mismatch → 400 AID_MISMATCH -----------------------------

func TestG7_H5_RecoverAIDMismatch(t *testing.T) {
	_, ts := g7APIBuild(t)
	k0 := g3NewKey()
	k1 := g3NewKey()
	other := g3NewKey()
	evm, sigs := g7IcpEvent(k0, k1)
	code, out := g7Post(t, ts, "/v1/events/verify", map[string]interface{}{"event": evm, "signatures": sigs})
	if code != 200 {
		t.Fatalf("icp: %d %v", code, out)
	}
	// recover with mismatched path aid (event aid != path aid)
	code, out = g7Post(t, ts, "/v1/aids/"+other.qb64+"/recover", map[string]interface{}{
		"event": evm, "signatures": sigs,
	})
	if code != 400 {
		t.Fatalf("status=%d out=%v", code, out)
	}
	if out["error"] != "AID_MISMATCH" {
		t.Fatalf("error=%v", out["error"])
	}
}

// --- H6: fork → 400 CONTROL_FORKED -------------------------------------------

func TestG7_H6_Fork(t *testing.T) {
	_, ts := g7APIBuild(t)
	k0 := g3NewKey()
	k1 := g3NewKey()
	evm, sigs := g7IcpEvent(k0, k1)
	code, out := g7Post(t, ts, "/v1/events/verify", map[string]interface{}{"event": evm, "signatures": sigs})
	if code != 200 {
		t.Fatalf("icp: %d %v", code, out)
	}
	// conflicting icp (different next commitment)
	k1b := g3NewKey()
	evm2, sigs2 := g7IcpEvent(k0, k1b)
	code, out = g7Post(t, ts, "/v1/events/verify", map[string]interface{}{"event": evm2, "signatures": sigs2})
	if code != 400 {
		t.Fatalf("fork status=%d out=%v", code, out)
	}
	if out["reason"] != "CONTROL_FORKED" {
		t.Fatalf("fork reason=%v", out["reason"])
	}
	if out["status"] != "FORKED" {
		t.Fatalf("fork status=%v", out["status"])
	}
}

// --- H1: aid from event.i when body aid missing ------------------------------

func TestG7_H1_AidFromEvent(t *testing.T) {
	_, ts := g7APIBuild(t)
	k0 := g3NewKey()
	k1 := g3NewKey()
	evm, sigs := g7IcpEvent(k0, k1)
	// no body-level aid; must derive from event.i
	code, out := g7Post(t, ts, "/v1/events/verify", map[string]interface{}{
		"event": evm, "signatures": sigs,
	})
	if code != 200 {
		t.Fatalf("status=%d out=%v", code, out)
	}
	if out["aid"] != k0.qb64 {
		t.Fatalf("aid=%v want %s", out["aid"], k0.qb64)
	}
}

var _ = sql.ErrNoRows
