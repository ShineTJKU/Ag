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

// G9-D/E: Go primary authority gates.
//
//   HG-4 MUTATION CANARY — ICP/ROT/witness/recovery succeed under Go primary
//   HG-5 BACKWARD RECOVERY — Go primary: ICP0..IXN3 -> ROT2, /state sn2, sn3 retained
//   HG-6 RESTART — Go primary restart preserves authoritative state
//
//   go test -tags=integration -run TestG9D ./internal/keri/

func g9dBuild(t *testing.T) (*VerifierAPI, *httptest.Server) {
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

func g9dPost(t *testing.T, ts *httptest.Server, path string, body map[string]interface{}) (int, map[string]interface{}) {
	t.Helper()
	b, _ := json.Marshal(body)
	resp, err := http.Post(ts.URL+path, "application/json", bytes.NewReader(b))
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	defer resp.Body.Close()
	var out map[string]interface{}
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

func g9dGet(t *testing.T, ts *httptest.Server, path string) (int, map[string]interface{}) {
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

// HG-4: mutation canary — ICP -> ROT -> ixn -> recovery all succeed on Go primary.
func TestG9D_HG4_MutationCanary(t *testing.T) {
	api, ts := g9dBuild(t)
	ctx := context.Background()
	k0 := g8NewKey()
	k1 := g8NewKey()

	// ICP
	_, icpRaw := g8IcpRaw(k0, k1)
	sig0 := k0.sign(icpRaw, 0)
	code, out := g9dPost(t, ts, "/v1/events/verify", map[string]interface{}{
		"event": json.RawMessage(icpRaw), "signatures": []sigWire{{Raw: hexEncode(sig0.Raw), Index: 0}},
	})
	if code != 200 {
		t.Fatalf("HG-4 icp: %d %v", code, out)
	}

	// ROT to k1 with pre-commit k2 (recovery target needs prior ndigers)
	k2 := g8NewKey()
	rotRaw := g8RotRawWithNext(k0.qb64, k1, k2, icpRaw, 1)
	sig1 := k1.sign(rotRaw, 0)
	code, out = g9dPost(t, ts, "/v1/events/verify", map[string]interface{}{
		"event": json.RawMessage(rotRaw), "signatures": []sigWire{{Raw: hexEncode(sig1.Raw), Index: 0}},
	})
	if code != 200 {
		t.Fatalf("HG-4 rot: %d %v", code, out)
	}

	// ixn2 + ixn3 (backward recovery setup)
	cur, _ := api.engine.store.LoadCurrentState(ctx, k0.qb64)
	for i := int64(2); i <= 3; i++ {
		ixnRaw := g8IxnRawB(k0.qb64, k1, []byte(digestOfRaw(rotRaw)), i)
		// prior for ixn2 is rot, for ixn3 is ixn2 — build via chain
		prev := cur
		_ = prev
		// use actual prior digest from current state
		ixnEvm := map[string]interface{}{
			"v": "KERI10JSON0000b4_", "t": "ixn",
			"d": "E" + string(make([]byte, 43)), "i": k0.qb64, "s": itoa(i), "p": cur.LastDigest,
			"a": []interface{}{},
		}
		d, _ := SAIDCompute(ixnEvm)
		ixnEvm["d"] = d
		ixnFixed := g8FixVersion(canonicalJSON(ixnEvm))
		sigI := k1.sign(ixnFixed, 0)
		code, out = g9dPost(t, ts, "/v1/events/verify", map[string]interface{}{
			"event": json.RawMessage(ixnFixed), "signatures": []sigWire{{Raw: hexEncode(sigI.Raw), Index: 0}},
		})
		if code != 200 {
			t.Fatalf("HG-4 ixn%d: %d %v", i, code, out)
		}
		cur, _ = api.engine.store.LoadCurrentState(ctx, k0.qb64)
		_ = ixnRaw
	}

	// recovery ROT2 via /recover (backward from sn3 to sn2) — to k2,
	// satisfying rot1's pre-committed ndigers
	slot1, _ := api.engine.store.SlotLast(ctx, k0.qb64, 1)
	recRaw := g8RotRawWithNext(k0.qb64, k2, k0, []byte(slot1), 2)
	// rewrite prior to slot1 digest and seq 2
	var recEvm map[string]interface{}
	_ = json.Unmarshal(recRaw, &recEvm)
	recEvm["p"] = slot1
	recEvm["s"] = "2"
	recFixed := g8FixVersion(canonicalJSON(recEvm))
	sigR := k2.sign(recFixed, 0)
	code, out = g9dPost(t, ts, "/v1/aids/"+k0.qb64+"/recover", map[string]interface{}{
		"event": json.RawMessage(recFixed), "signatures": []sigWire{{Raw: hexEncode(sigR.Raw), Index: 0}},
	})
	if code != 200 {
		t.Fatalf("HG-4 recovery: %d %v", code, out)
	}
	t.Logf("HG-4 mutation canary PASS: icp/rot/ixn/recovery all 200")
}

// HG-6: restart — Go primary restart preserves authoritative state.
func TestG9D_HG6_Restart(t *testing.T) {
	api, ts := g9dBuild(t)
	ctx := context.Background()
	k0 := g8NewKey()
	k1 := g8NewKey()
	_, icpRaw := g8IcpRaw(k0, k1)
	sig0 := k0.sign(icpRaw, 0)
	code, out := g9dPost(t, ts, "/v1/events/verify", map[string]interface{}{
		"event": json.RawMessage(icpRaw), "signatures": []sigWire{{Raw: hexEncode(sig0.Raw), Index: 0}},
	})
	if code != 200 {
		t.Fatalf("icp: %d %v", code, out)
	}
	stateBefore, _ := api.engine.store.LoadCurrentState(ctx, k0.qb64)

	// "restart": new store on same DB (no table drop)
	ds2 := g6Reopen(t)
	stateAfter, err := ds2.LoadCurrentState(ctx, k0.qb64)
	if err != nil || stateAfter == nil {
		t.Fatalf("restart load: %v", err)
	}
	if stateAfter.Seq != stateBefore.Seq || stateAfter.LastDigest != stateBefore.LastDigest ||
		stateAfter.Keys[0] != stateBefore.Keys[0] {
		t.Fatalf("HG-6 restart mismatch: before=%+v after=%+v", stateBefore, stateAfter)
	}
	t.Logf("HG-6 restart PASS: sn=%d tip=%s unchanged", stateAfter.Seq, stateAfter.LastDigest)
}

// HG-5: backward recovery authoritative tip (state after recovery = sn2).
func TestG9D_HG5_BackwardRecoveryTip(t *testing.T) {
	api, ts := g9dBuild(t)
	ctx := context.Background()
	k0 := g8NewKey()
	k1 := g8NewKey()
	k2 := g8NewKey()
	_, icpRaw := g8IcpRaw(k0, k1)
	sig0 := k0.sign(icpRaw, 0)
	code, _ := g9dPost(t, ts, "/v1/events/verify", map[string]interface{}{
		"event": json.RawMessage(icpRaw), "signatures": []sigWire{{Raw: hexEncode(sig0.Raw), Index: 0}},
	})
	if code != 200 {
		t.Fatalf("icp: %d", code)
	}
	rotRaw := g8RotRawWithNext(k0.qb64, k1, k2, icpRaw, 1)
	sig1 := k1.sign(rotRaw, 0)
	code, _ = g9dPost(t, ts, "/v1/events/verify", map[string]interface{}{
		"event": json.RawMessage(rotRaw), "signatures": []sigWire{{Raw: hexEncode(sig1.Raw), Index: 0}},
	})
	if code != 200 {
		t.Fatalf("rot: %d", code)
	}
	// ixn2..3
	cur, _ := api.engine.store.LoadCurrentState(ctx, k0.qb64)
	var ixn3d string
	for i := int64(2); i <= 3; i++ {
		ixnEvm := map[string]interface{}{
			"v": "KERI10JSON0000b4_", "t": "ixn",
			"d": "E" + string(make([]byte, 43)), "i": k0.qb64, "s": itoa(i), "p": cur.LastDigest,
			"a": []interface{}{},
		}
		d, _ := SAIDCompute(ixnEvm)
		ixnEvm["d"] = d
		ixnFixed := g8FixVersion(canonicalJSON(ixnEvm))
		sigI := k1.sign(ixnFixed, 0)
		code, _ = g9dPost(t, ts, "/v1/events/verify", map[string]interface{}{
			"event": json.RawMessage(ixnFixed), "signatures": []sigWire{{Raw: hexEncode(sigI.Raw), Index: 0}},
		})
		if code != 200 {
			t.Fatalf("ixn%d: %d", i, code)
		}
		cur, _ = api.engine.store.LoadCurrentState(ctx, k0.qb64)
		if i == 3 {
			ixn3d = cur.LastDigest
		}
	}
	// backward recovery: rot sn=2, p=slot1
	slot1, _ := api.engine.store.SlotLast(ctx, k0.qb64, 1)
	recEvm := map[string]interface{}{
		"v": "KERI10JSON0000fd_", "t": "rot",
		"d": "E" + string(make([]byte, 43)), "i": k0.qb64, "s": "2", "p": slot1,
		"kt": "1", "k": []interface{}{k2.qb64},
		"nt": "1", "n": []interface{}{g8DigestOfKey(k0)},
		"bt": "0", "br": []interface{}{}, "ba": []interface{}{}, "a": []interface{}{},
	}
	d, _ := SAIDCompute(recEvm)
	recEvm["d"] = d
	recFixed := g8FixVersion(canonicalJSON(recEvm))
	sigR := k2.sign(recFixed, 0)
	code, out := g9dPost(t, ts, "/v1/aids/"+k0.qb64+"/recover", map[string]interface{}{
		"event": json.RawMessage(recFixed), "signatures": []sigWire{{Raw: hexEncode(sigR.Raw), Index: 0}},
	})
	if code != 200 {
		t.Fatalf("recover: %d %v", code, out)
	}
	// /state must return sn=2
	code, out = g9dGet(t, ts, "/v1/aids/"+k0.qb64+"/state")
	if code != 200 {
		t.Fatalf("state: %d", code)
	}
	if out["sequence"] != float64(2) {
		t.Fatalf("HG-5 FAIL: sequence=%v (want 2)", out["sequence"])
	}
	// history sn3 retained
	has3, _ := api.engine.store.HistoryHas(ctx, k0.qb64, ixn3d)
	if !has3 {
		t.Fatalf("HG-5: IXN3 must be retained in history")
	}
	t.Logf("HG-5 backward recovery PASS: /state sn=2, IXN3 history retained")
}
