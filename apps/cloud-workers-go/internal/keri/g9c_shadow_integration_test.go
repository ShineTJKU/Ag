//go:build integration

package keri

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// G9-C: Python-primary + Go-shadow harness.
//
// Python is the mutation authority (MODE 0). Go runs as SHADOW with an
// isolated throwaway DB — it replays the same traffic and compares
// observations, but NEVER becomes authoritative (HG-2 single writer).
//
// The shadow DB is isolated: each scenario uses a fresh kel_* schema on the
// test MySQL; shadow state is never read by business consumers.
//
//   go test -tags=integration -run TestG9C ./internal/keri/

const g9PySidePath = "/tmp/g8side.py" // reuse the G8 python HTTP executor

// g9cShadowRun replays a request sequence against the Go shadow API (fresh
// throwaway DB per call) and returns observations.
func g9cShadowRun(t *testing.T, requests []g8Request) []g8Obs {
	t.Helper()
	db := kelTestBootstrap(t)
	api, err := NewVerifierAPI(db)
	if err != nil {
		t.Fatalf("shadow api: %v", err)
	}
	ts := httptest.NewServer(api.Handler())
	defer ts.Close()

	obs := make([]g8Obs, 0, len(requests))
	for _, req := range requests {
		url := ts.URL + req.Path
		var resp *http.Response
		switch req.Method {
		case "POST":
			bodyBytes, _ := json.Marshal(req.Body)
			resp, err = http.Post(url, "application/json", bytes.NewReader(bodyBytes))
		case "GET":
			resp, err = http.Get(url)
		}
		if err != nil {
			t.Fatalf("shadow http: %v", err)
		}
		var out map[string]interface{}
		_ = json.NewDecoder(resp.Body).Decode(&out)
		resp.Body.Close()
		obs = append(obs, g8Obs{Method: req.Method, Path: req.Path, Status: resp.StatusCode, Body: out})
	}
	return obs
}

// g9cPythonRun replays the same sequence against Python (falcon TestClient in
// the container — Python primary in MODE 0).
func g9cPythonRun(t *testing.T, requests []g8Request) []g8Obs {
	t.Helper()
	payload := map[string]interface{}{"id": "g9c", "requests": requests}
	b, _ := json.Marshal(payload)
	local := os.TempDir() + "/g9c_scen.json"
	_ = os.WriteFile(local, b, 0o644)
	defer os.Remove(local)
	_ = exec.Command("docker", "cp", local, "aegisdrive-keri-verifier:/tmp/g9c_scen.json").Run()
	out, err := exec.Command("docker", "exec", "aegisdrive-keri-verifier", "sh", "-c", "python /tmp/g8side.py < /tmp/g9c_scen.json").CombinedOutput()
	if err != nil {
		t.Fatalf("python primary: %v %s", err, out)
	}
	var res struct {
		Observations []g8Obs `json:"observations"`
	}
	if err := json.Unmarshal(out, &res); err != nil {
		t.Fatalf("parse python: %v", err)
	}
	return res.Observations
}

// TestG9C_PythonPrimaryGoShadow — replay a mutation sequence against both
// sides; the shadow (Go) must match Python's observations without becoming
// authoritative. HG-2: only Python mutates in MODE 0.
//
// TEST_ONLY_LEGACY_ORACLE: requires the Python keri-verifier container.
// After G10-B the Python runtime is OFF (B3) and MODE 0 is retired —
// this test is skipped when the legacy oracle is absent (decommission
// rehearsal, HG-1: Python process NOT RUNNING).
func TestG9C_PythonPrimaryGoShadow(t *testing.T) {
	if !g10bPythonAvailable() {
		t.Skip("TEST_ONLY_LEGACY_ORACLE: Python keri-verifier OFF (G10-B); MODE 0 retired")
	}
	k0 := g8NewKey()
	k1 := g8NewKey()
	_, raw := g8IcpRaw(k0, k1)
	sig := k0.sign(raw, 0)
	r1 := g8VerifyReq(json.RawMessage(raw), []sigWire{{Raw: hexEncode(sig.Raw), Index: 0}}, "")

	rotRaw := g8RotRawB(k0.qb64, k1, k0, raw, 1)
	sig1 := k1.sign(rotRaw, 0)
	r2 := g8VerifyReq(json.RawMessage(rotRaw), []sigWire{{Raw: hexEncode(sig1.Raw), Index: 0}}, "")

	requests := []g8Request{r1, r2, g8StateReq(k0.qb64)}

	py := g9cPythonRun(t, requests)
	shadow := g9cShadowRun(t, requests)

	if len(py) != len(shadow) {
		t.Fatalf("obs count %d vs %d", len(py), len(shadow))
	}
	for i := range py {
		diff := g8Significant(py[i].Body, shadow[i].Body)
		if py[i].Status != shadow[i].Status || diff != "" {
			t.Fatalf("G9-C req[%d] %s: py=%d go=%d %s", i, py[i].Path, py[i].Status, shadow[i].Status, diff)
		}
	}
	// HG-2: shadow DB must NOT be authoritative — nothing reads it. The
	// shadow store used a throwaway schema (kelTestBootstrap dropped + created).
	_ = context.Background()
	t.Logf("G9-C MODE-0 shadow parity PASS: %d requests, statuses match", len(requests))
}

var _ = strings.TrimSpace

// g10bPythonAvailable reports whether the legacy Python keri-verifier
// container is running (G10-B: after B3 it must be OFF — used to skip
// TEST_ONLY_LEGACY_ORACLE tests without failing the Go-only rehearsal).
// G10-C: the Go keri-verifier reuses the SAME container name, so a running
// container is NOT sufficient — the legacy Python oracle exists only if
// `python` is actually present inside it.
func g10bPythonAvailable() bool {
	out, err := exec.Command("docker", "ps", "--filter", "name=aegisdrive-keri-verifier", "--format", "{{.Names}} {{.Status}}").CombinedOutput()
	if err != nil {
		return false
	}
	if len(out) == 0 || strings.Contains(string(out), "Exited") || strings.Contains(string(out), "Created") {
		return false
	}
	probe := exec.Command("docker", "exec", "aegisdrive-keri-verifier", "sh", "-c", "command -v python >/dev/null 2>&1")
	return probe.Run() == nil
}
