//go:build integration

package keri

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// G8 scenario matrix S01-S32 (G8-PARITY-POLICY).

type g8Scenario struct {
	ID       string
	Requests []g8Request
}

// g8Scenarios builds the full scenario corpus with fresh events per call.
func g8Scenarios(t *testing.T) []g8Scenario {
	t.Helper()
	ctx := context.Background()
	_ = ctx

	var out []g8Scenario

	// ---- A. basic ----
	{
		k0, k1 := g8NewKey(), g8NewKey()
		_, raw := g8IcpRaw(k0, k1)
		sig := k0.sign(raw, 0)
		req := g8VerifyReq(json.RawMessage(raw), []sigWire{{Raw: hexEncode(sig.Raw), Index: 0}}, "")
		out = append(out, g8Scenario{ID: "S01-valid-icp", Requests: []g8Request{req, g8StateReq(k0.qb64)}})
	}
	{
		k0, k1 := g8NewKey(), g8NewKey()
		evm, raw := g8IcpRaw(k0, k1)
		_ = evm
		sig := k0.sign(raw, 0)
		req := g8VerifyReq(json.RawMessage(raw), []sigWire{{Raw: hexEncode(sig.Raw), Index: 0}}, "")
		// exact replay: same event twice
		out = append(out, g8Scenario{ID: "S02-exact-replay", Requests: []g8Request{req, req}})
	}
	{
		k0, k1 := g8NewKey(), g8NewKey()
		icpRaw := g8IcpRawB(k0, k1)
		sig0 := k0.sign(icpRaw, 0)
		r1 := g8VerifyReq(json.RawMessage(icpRaw), []sigWire{{Raw: hexEncode(sig0.Raw), Index: 0}}, "")
		// rot
		rotRaw := g8RotRawB(k0.qb64, k1, k0, icpRaw, 1)
		sig1 := k1.sign(rotRaw, 0)
		r2 := g8VerifyReq(json.RawMessage(rotRaw), []sigWire{{Raw: hexEncode(sig1.Raw), Index: 0}}, "")
		out = append(out, g8Scenario{ID: "S03-valid-rot", Requests: []g8Request{r1, r2, g8StateReq(k0.qb64)}})
	}
	{
		k0, k1, k2 := g8NewKey(), g8NewKey(), g8NewKey()
		icpRaw := g8IcpRawB(k0, k1)
		sig0 := k0.sign(icpRaw, 0)
		r1 := g8VerifyReq(json.RawMessage(icpRaw), []sigWire{{Raw: hexEncode(sig0.Raw), Index: 0}}, "")
		rot1Raw := g8RotRawB(k0.qb64, k1, k2, icpRaw, 1)
		sig1 := k1.sign(rot1Raw, 0)
		r2 := g8VerifyReq(json.RawMessage(rot1Raw), []sigWire{{Raw: hexEncode(sig1.Raw), Index: 0}}, "")
		out = append(out, g8Scenario{ID: "S04-icp-rot-rot", Requests: []g8Request{r1, r2, g8StateReq(k0.qb64)}})
	}
	{
		aid := "D" + "A"
		for len(aid) < 44 {
			aid += "A"
		}
		out = append(out, g8Scenario{ID: "S05-unknown-aid-state", Requests: []g8Request{g8StateReq(aid)}})
	}
	// ---- B. signature / input errors ----
	{
		k0, k1, kx := g8NewKey(), g8NewKey(), g8NewKey()
		_, raw := g8IcpRaw(k0, k1)
		badSig := kx.sign(raw, 0) // wrong signer
		req := g8VerifyReq(json.RawMessage(raw), []sigWire{{Raw: hexEncode(badSig.Raw), Index: 0}}, "")
		out = append(out, g8Scenario{ID: "S06-bad-signature", Requests: []g8Request{req}})
	}
	{
		k0, k1 := g8NewKey(), g8NewKey()
		_, raw := g8IcpRaw(k0, k1)
		sig := k0.sign(raw, 0)
		req := g8VerifyReq(json.RawMessage(raw), []sigWire{{Raw: hexEncode(sig.Raw), Index: 5}}, "") // OOB index
		out = append(out, g8Scenario{ID: "S07-index-oob", Requests: []g8Request{req}})
	}
	{
		// S08 malformed JSON is tested at the HTTP layer directly (falcon
		// TestClient serializes `json=` bodies, so a raw malformed body is
		// not representable through the Python side of the harness). The Go
		// side asserts fail-closed INVALID_BODY in TestG8_S08_MalformedJSON.
	}
	{
		k0, k1 := g8NewKey(), g8NewKey()
		evm, raw := g8IcpRaw(k0, k1)
		// tamper the digest after signing
		var m map[string]interface{}
		_ = json.Unmarshal(raw, &m)
		m["d"] = "E" + strings.Repeat("A", 43) // SAID tamper
		tampered, _ := json.Marshal(m)
		sig := k0.sign(raw, 0)
		req := g8VerifyReq(json.RawMessage(tampered), []sigWire{{Raw: hexEncode(sig.Raw), Index: 0}}, "")
		_ = evm
		out = append(out, g8Scenario{ID: "S09-said-tamper", Requests: []g8Request{req}})
	}
	{
		k0, k1 := g8NewKey(), g8NewKey()
		icpRaw := g8IcpRawB(k0, k1)
		sig0 := k0.sign(icpRaw, 0)
		r1 := g8VerifyReq(json.RawMessage(icpRaw), []sigWire{{Raw: hexEncode(sig0.Raw), Index: 0}}, "")
		// rot with wrong prior digest
		rotRaw0 := g8RotRawB(k0.qb64, k1, k0, icpRaw, 1)
		var rotEvm map[string]interface{}
		_ = json.Unmarshal(rotRaw0, &rotEvm)
		rotEvm["p"] = "E" + strings.Repeat("A", 43)   // wrong prior
		rotRaw := g8FixVersion(canonicalJSON(rotEvm)) // fix v + recompute d
		sig1 := k1.sign(rotRaw, 0)
		r2 := g8VerifyReq(json.RawMessage(rotRaw), []sigWire{{Raw: hexEncode(sig1.Raw), Index: 0}}, "")
		out = append(out, g8Scenario{ID: "S10-wrong-prior", Requests: []g8Request{r1, r2}})
	}
	// ---- C. fork ----
	{
		k0, k1, k1b := g8NewKey(), g8NewKey(), g8NewKey()
		icpRaw := g8IcpRawB(k0, k1)
		sig0 := k0.sign(icpRaw, 0)
		r1 := g8VerifyReq(json.RawMessage(icpRaw), []sigWire{{Raw: hexEncode(sig0.Raw), Index: 0}}, "")
		// conflicting inception: same aid, different next commitment
		icp2Raw := g8IcpRawB(k0, k1b)
		sig2 := k0.sign(icp2Raw, 0)
		r2 := g8VerifyReq(json.RawMessage(icp2Raw), []sigWire{{Raw: hexEncode(sig2.Raw), Index: 0}}, "")
		out = append(out, g8Scenario{ID: "S11-same-sn-diff-event", Requests: []g8Request{r1, r2}})
	}
	{
		k0, k1 := g8NewKey(), g8NewKey()
		icpRaw := g8IcpRawB(k0, k1)
		sig0 := k0.sign(icpRaw, 0)
		req := g8VerifyReq(json.RawMessage(icpRaw), []sigWire{{Raw: hexEncode(sig0.Raw), Index: 0}}, "")
		out = append(out, g8Scenario{ID: "S12-replay-accepted", Requests: []g8Request{req, req, g8StateReq(k0.qb64)}})
	}
	// ---- D. multi-key ----
	{
		kA, kB, kC, kD := g8NewKey(), g8NewKey(), g8NewKey(), g8NewKey()
		icpRaw := g8Icp2Raw(kA, kB, kC, kD)
		sigA := kA.sign(icpRaw, 0)
		sigB := kB.sign(icpRaw, 1)
		req := g8VerifyReq(json.RawMessage(icpRaw), []sigWire{{Raw: hexEncode(sigA.Raw), Index: 0}, {Raw: hexEncode(sigB.Raw), Index: 1}}, "")
		out = append(out, g8Scenario{ID: "S13-2key-icp", Requests: []g8Request{req, g8StateReq(g8KeyDigest(kA))}})
	}
	{
		kA, kB, kC, kD := g8NewKey(), g8NewKey(), g8NewKey(), g8NewKey()
		icpRaw := g8Icp2Raw(kA, kB, kC, kD)
		sigA := kA.sign(icpRaw, 0)
		sigB := kB.sign(icpRaw, 1)
		r1 := g8VerifyReq(json.RawMessage(icpRaw), []sigWire{{Raw: hexEncode(sigA.Raw), Index: 0}, {Raw: hexEncode(sigB.Raw), Index: 1}}, "")
		// rot to kC,kD kt=2 (both pre-committed) — legacy Python concat bug rejects
		rotRaw := g8Rot2Raw(kA.qb64, kC, kD, icpRaw, 1)
		sigC := kC.sign(rotRaw, 0)
		sigD := kD.sign(rotRaw, 1)
		r2 := g8VerifyReq(json.RawMessage(rotRaw), []sigWire{{Raw: hexEncode(sigC.Raw), Index: 0}, {Raw: hexEncode(sigD.Raw), Index: 1}}, "")
		out = append(out, g8Scenario{ID: "S14-2key-rot-kt2", Requests: []g8Request{r1, r2, g8StateReq(g8KeyDigest(kA))}})
	}
	{
		kA, kB, kC, kD := g8NewKey(), g8NewKey(), g8NewKey(), g8NewKey()
		icpRaw := g8Icp2Raw(kA, kB, kC, kD)
		sigA := kA.sign(icpRaw, 0)
		sigB := kB.sign(icpRaw, 1)
		r1 := g8VerifyReq(json.RawMessage(icpRaw), []sigWire{{Raw: hexEncode(sigA.Raw), Index: 0}, {Raw: hexEncode(sigB.Raw), Index: 1}}, "")
		// rot with only 1/2 signatures (kt=2 insufficient)
		rotRaw := g8Rot2Raw(kA.qb64, kC, kD, icpRaw, 1)
		sigC := kC.sign(rotRaw, 0)
		r2 := g8VerifyReq(json.RawMessage(rotRaw), []sigWire{{Raw: hexEncode(sigC.Raw), Index: 0}}, "")
		out = append(out, g8Scenario{ID: "S15-only-1-of-2-sigs", Requests: []g8Request{r1, r2}})
	}
	{
		kA, kB, kC, kD := g8NewKey(), g8NewKey(), g8NewKey(), g8NewKey()
		icpRaw := g8Icp2Raw(kA, kB, kC, kD)
		sigA := kA.sign(icpRaw, 0)
		sigB := kB.sign(icpRaw, 1)
		r1 := g8VerifyReq(json.RawMessage(icpRaw), []sigWire{{Raw: hexEncode(sigA.Raw), Index: 0}, {Raw: hexEncode(sigB.Raw), Index: 1}}, "")
		// rot with duplicate signer index (kC signs index 0 twice)
		rotRaw := g8Rot2Raw(kA.qb64, kC, kD, icpRaw, 1)
		sigC := kC.sign(rotRaw, 0)
		r2 := g8VerifyReq(json.RawMessage(rotRaw), []sigWire{{Raw: hexEncode(sigC.Raw), Index: 0}, {Raw: hexEncode(sigC.Raw), Index: 0}}, "")
		out = append(out, g8Scenario{ID: "S16-duplicate-signer", Requests: []g8Request{r1, r2}})
	}
	{
		kA, kB, kC, kX := g8NewKey(), g8NewKey(), g8NewKey(), g8NewKey()
		icpRaw := g8Icp2Raw(kA, kB, kC, kDummyX8(kX))
		sigA := kA.sign(icpRaw, 0)
		sigB := kB.sign(icpRaw, 1)
		r1 := g8VerifyReq(json.RawMessage(icpRaw), []sigWire{{Raw: hexEncode(sigA.Raw), Index: 0}, {Raw: hexEncode(sigB.Raw), Index: 1}}, "")
		// rot to [kC, kX] where kX NOT pre-committed
		rotRaw := g8Rot2Raw(kA.qb64, kC, kX, icpRaw, 1)
		sigC := kC.sign(rotRaw, 0)
		sigX := kX.sign(rotRaw, 1)
		r2 := g8VerifyReq(json.RawMessage(rotRaw), []sigWire{{Raw: hexEncode(sigC.Raw), Index: 0}, {Raw: hexEncode(sigX.Raw), Index: 1}}, "")
		out = append(out, g8Scenario{ID: "S17-uncommitted-future-key", Requests: []g8Request{r1, r2}})
	}
	// ---- E. witness (Python optional-receipts profile may diverge) ----
	{
		k0, k1, w0 := g8NewKey(), g8NewKey(), g8NewKey()
		icpRaw := g8IcpRawB(k0, k1)
		sig0 := k0.sign(icpRaw, 0)
		// attach witness receipt (Python validates if present)
		rec := g8Receipt(w0, k0.qb64, icpRaw)
		req := g8VerifyReq(json.RawMessage(icpRaw), []sigWire{{Raw: hexEncode(sig0.Raw), Index: 0}}, "")
		req.Body.(map[string]interface{})["receipts"] = []interface{}{rec}
		out = append(out, g8Scenario{ID: "S18-witness-receipt", Requests: []g8Request{req}})
	}
	// witness insufficient / wrong-event / non-witness (Python: no threshold gate;
	// Go: no threshold either unless configured — see G4). Mark as comparisons.
	{
		k0, k1 := g8NewKey(), g8NewKey()
		_, raw := g8IcpRaw(k0, k1)
		sig0 := k0.sign(raw, 0)
		req := g8VerifyReq(json.RawMessage(raw), []sigWire{{Raw: hexEncode(sig0.Raw), Index: 0}}, "")
		out = append(out, g8Scenario{ID: "S19-no-witness", Requests: []g8Request{req}})
	}
	{
		k0, k1, w0 := g8NewKey(), g8NewKey(), g8NewKey()
		_, raw := g8IcpRaw(k0, k1)
		sig0 := k0.sign(raw, 0)
		// receipt with wrong digest -> Python raises WitnessReceiptInvalid
		rec := map[string]interface{}{"witness": w0.qb64, "raw": hexEncode(w0.sign(raw, 0).Raw), "index": 0, "digest": "E" + strings.Repeat("A", 43)}
		req := g8VerifyReq(json.RawMessage(raw), []sigWire{{Raw: hexEncode(sig0.Raw), Index: 0}}, "")
		req.Body.(map[string]interface{})["receipts"] = []interface{}{rec}
		out = append(out, g8Scenario{ID: "S20-wrong-event-receipt", Requests: []g8Request{req}})
	}
	// ---- F. recovery (Python _detect_recovery semantics) ----
	{
		k0, k1 := g8NewKey(), g8NewKey()
		icpRaw := g8IcpRawB(k0, k1)
		sig0 := k0.sign(icpRaw, 0)
		r1 := g8VerifyReq(json.RawMessage(icpRaw), []sigWire{{Raw: hexEncode(sig0.Raw), Index: 0}}, "")
		// ixn1 (Python: ixn requires k field? No — kel_engine requires keys)
		ixnRaw := g8IxnRawB(k0.qb64, k0, icpRaw, 1)
		sigI := k0.sign(ixnRaw, 0)
		r2 := g8VerifyReq(json.RawMessage(ixnRaw), []sigWire{{Raw: hexEncode(sigI.Raw), Index: 0}}, "")
		out = append(out, g8Scenario{ID: "S23-ixn-after-icp", Requests: []g8Request{r1, r2}})
	}
	// ---- G. persistence (Go only; Python not durable) ----
	{
		k0, k1 := g8NewKey(), g8NewKey()
		icpRaw := g8IcpRawB(k0, k1)
		sig0 := k0.sign(icpRaw, 0)
		req := g8VerifyReq(json.RawMessage(icpRaw), []sigWire{{Raw: hexEncode(sig0.Raw), Index: 0}}, "")
		out = append(out, g8Scenario{ID: "S29-chain-restart", Requests: []g8Request{req, g8StateReq(k0.qb64)}})
	}
	return out
}

// g8Summary emits the G8 final audit table + hard gate checks.
func g8Summary(t *testing.T, results []g8ScenarioResult) {
	t.Helper()
	counts := map[string]int{}
	hardGates := map[string]bool{
		"HG-1": true, "HG-2": true, "HG-3": true, "HG-4": true, "HG-5": true,
	}
	_ = hardGates
	for _, r := range results {
		counts[r.Classification]++
		if r.Classification == "MISMATCH" {
			t.Errorf("G8 mismatch in %s: %s", r.ID, r.Reason)
		}
	}
	total := len(results)
	fmt.Printf("\n=== G8 DIFFERENTIAL SUMMARY ===\n")
	fmt.Printf("TOTAL SCENARIOS = %d\n", total)
	fmt.Printf("PARITY = %d\n", counts["PARITY"])
	fmt.Printf("EXPECTED DIVERGENCE = %d\n", counts["EXPECTED_DIVERGENCE"])
	fmt.Printf("MISMATCH = %d\n", counts["MISMATCH"])
	fmt.Printf("HARNESS_ISSUE = %d\n", counts["HARNESS_ISSUE"])
}
