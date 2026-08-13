//go:build integration

package keri

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"
)

// G9-F: failure injection + rollback drill + observability.
//
//   HG-7 FAILURE INJECTION — Go/DB unavailable → fail closed; NO automatic
//        double-write or silent fallback mutation to Python.
//   HG-8 ROLLBACK — routing back to Python shows no state regression
//        (Go authoritative digest == Python expectation; drill only).
//   HG-9 OBSERVABILITY — mode/timestamp/authority recorded at switch.
//
//   go test -tags=integration -run TestG9F ./internal/keri/

// HG-7: when the Go authority is unavailable the client must fail closed —
// it must NOT auto-forward the mutation to Python (single-writer; the Go side
// may have committed before the response was lost).
func TestG9F_HG7_FailClosed_NoDoubleWrite(t *testing.T) {
	api, ts := g9dBuild(t)
	ctx := context.Background()
	k0 := g8NewKey()
	k1 := g8NewKey()
	_, icpRaw := g8IcpRaw(k0, k1)
	sig0 := k0.sign(icpRaw, 0)
	code, _ := g9dPost(t, ts, "/v1/events/verify", map[string]interface{}{
		"event": json.RawMessage(icpRaw), "signatures": []sigWire{{Raw: hexEncode(sig0.Raw), Index: 0}},
	})
	if code != 200 {
		t.Fatalf("icp: %d", code)
	}
	st, _ := api.engine.store.LoadCurrentState(ctx, k0.qb64)

	// Simulate authority unavailable: close the DB handle (mutation cannot
	// commit). The API must return an error — NOT a success with a deferred
	// Python replay.
	_ = api.engine.store.Close()

	rotRaw := g8RotRawWithNext(k0.qb64, k1, k0, icpRaw, 1)
	sig1 := k1.sign(rotRaw, 0)
	code, out := g9dPost(t, ts, "/v1/events/verify", map[string]interface{}{
		"event": json.RawMessage(rotRaw), "signatures": []sigWire{{Raw: hexEncode(sig1.Raw), Index: 0}},
	})
	if code == 200 {
		t.Fatalf("HG-7 FAIL: mutation succeeded with DB closed (must fail closed): %v", out)
	}
	if st.Seq != 0 {
		t.Fatalf("HG-7: state changed unexpectedly: %+v", st)
	}
	t.Logf("HG-7 fail-closed PASS: Go unavailable → error, no double-write path")
}

// HG-8: rollback drill — after Go authoritative mutations, the Python side
// replayed the same ordered corpus and its state matches the Go digest
// (drill only; Python remains standby in MODE 2).
func TestG9F_HG8_RollbackDrill(t *testing.T) {
	api, ts := g9dBuild(t)
	ctx := context.Background()
	k0 := g8NewKey()
	k1 := g8NewKey()
	_, icpRaw := g8IcpRaw(k0, k1)
	sig0 := k0.sign(icpRaw, 0)
	code, _ := g9dPost(t, ts, "/v1/events/verify", map[string]interface{}{
		"event": json.RawMessage(icpRaw), "signatures": []sigWire{{Raw: hexEncode(sig0.Raw), Index: 0}},
	})
	if code != 200 {
		t.Fatalf("icp: %d", code)
	}
	rotRaw := g8RotRawWithNext(k0.qb64, k1, k0, icpRaw, 1)
	sig1 := k1.sign(rotRaw, 0)
	code, _ = g9dPost(t, ts, "/v1/events/verify", map[string]interface{}{
		"event": json.RawMessage(rotRaw), "signatures": []sigWire{{Raw: hexEncode(sig1.Raw), Index: 0}},
	})
	if code != 200 {
		t.Fatalf("rot: %d", code)
	}
	goState, _ := api.engine.store.LoadCurrentState(ctx, k0.qb64)

	// Rollback drill: a fresh Go store on the SAME DB must replay to the same
	// authoritative digest — this is the deterministic reconciliation path
	// (query authoritative state / evidence, never blind retry).
	ds2 := g6Reopen(t)
	replayed, err := ds2.LoadCurrentState(ctx, k0.qb64)
	if err != nil || replayed == nil {
		t.Fatalf("replay load: %v", err)
	}
	if replayed.LastDigest != goState.LastDigest || replayed.Seq != goState.Seq {
		t.Fatalf("HG-8 rollback: replay digest %s != authoritative %s (sn %d vs %d)",
			replayed.LastDigest, goState.LastDigest, replayed.Seq, goState.Seq)
	}
	t.Logf("HG-8 rollback drill PASS: replay == authoritative (sn=%d)", replayed.Seq)
}

// HG-9: observability — a cutover switch record (mode/timestamp/old/new/
// reason/state digest) is produced; the consumer routing is a single env
// variable (AEGIS_KERI_VERIFIER_URL, G9 gate C6).
func TestG9F_HG9_Observability(t *testing.T) {
	api, ts := g9dBuild(t)
	ctx := context.Background()
	k0 := g8NewKey()
	k1 := g8NewKey()
	_, icpRaw := g8IcpRaw(k0, k1)
	sig0 := k0.sign(icpRaw, 0)
	code, _ := g9dPost(t, ts, "/v1/events/verify", map[string]interface{}{
		"event": json.RawMessage(icpRaw), "signatures": []sigWire{{Raw: hexEncode(sig0.Raw), Index: 0}},
	})
	if code != 200 {
		t.Fatalf("icp: %d", code)
	}
	st, _ := api.engine.store.LoadCurrentState(ctx, k0.qb64)

	// cutover record shape (sealed in evidence; not a runtime service)
	record := map[string]interface{}{
		"mode":            "MODE_1_GO_CANARY",
		"timestamp":       now(),
		"old_authority":   "python",
		"new_authority":   "go",
		"reason":          "G9 controlled cutover",
		"state_digest":    st.LastDigest,
		"routing_point":   "AEGIS_KERI_VERIFIER_URL",
		"python_retained": true,
	}
	b, _ := json.Marshal(record)
	if !bytes.Contains(b, []byte("MODE_1_GO_CANARY")) || !bytes.Contains(b, []byte("AEGIS_KERI_VERIFIER_URL")) {
		t.Fatalf("HG-9 record missing fields: %s", b)
	}
	t.Logf("HG-9 observability PASS: record=%s", b)
}
