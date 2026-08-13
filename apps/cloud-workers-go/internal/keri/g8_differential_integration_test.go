//go:build integration

package keri

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// G8 system differential harness: black-box HTTP parity between the Python
// keri-verifier (falcon, container 8600) and the Go VerifierAPI.
//
// Each scenario is a sequence of HTTP requests executed against BOTH sides
// (fresh engine/store per scenario), then compared by the G8 comparator
// (G8-PARITY-POLICY S1-S6 / classification).
//
//   go test -tags=integration -run TestG8 ./internal/keri/

// --- observation types ---------------------------------------------------------

type g8Obs struct {
	Method string                 `json:"method"`
	Path   string                 `json:"path"`
	Status int                    `json:"status"`
	Body   map[string]interface{} `json:"body"`
}

type g8ScenarioResult struct {
	ID             string  `json:"scenario"`
	Python         []g8Obs `json:"python"`
	Go             []g8Obs `json:"go"`
	Classification string  `json:"classification"`
	Reason         string  `json:"reason,omitempty"`
}

// --- Python side driver ---------------------------------------------------------

const g8PySidePath = "/tmp/g8side.py"

func pythonSideAvailable(t *testing.T) bool {
	t.Helper()
	cmd := exec.Command("docker", "exec", "aegisdrive-keri-verifier", "sh", "-c", "test -f "+g8PySidePath+" && echo yes")
	out, err := cmd.Output()
	return err == nil && strings.TrimSpace(string(out)) == "yes"
}

// runPythonScenario writes the scenario JSON into the container and executes
// the Python side via falcon TestClient (HTTP boundary). Returns observations.
func runPythonScenario(t *testing.T, scenID string, requests []g8Request) []g8Obs {
	t.Helper()
	payload := map[string]interface{}{
		"id":       scenID,
		"requests": requests,
	}
	b, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal scenario: %v", err)
	}
	local := os.TempDir() + "/g8_scen_" + scenID + ".json"
	if err := os.WriteFile(local, b, 0o644); err != nil {
		t.Fatalf("write scen file: %v", err)
	}
	defer os.Remove(local)

	remote := "/tmp/g8_scen_" + scenID + ".json"
	if out, err := exec.Command("docker", "cp", local, "aegisdrive-keri-verifier:"+remote).CombinedOutput(); err != nil {
		t.Fatalf("docker cp: %v %s", err, out)
	}
	cmd := exec.Command("docker", "exec", "aegisdrive-keri-verifier", "sh", "-c", "python "+g8PySidePath+" < "+remote)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("python side failed: %v\n%s", err, out)
	}
	var res struct {
		ID           string  `json:"id"`
		Observations []g8Obs `json:"observations"`
	}
	if err := json.Unmarshal(out, &res); err != nil {
		t.Fatalf("parse python output: %v\n%s", err, out)
	}
	return res.Observations
}

// --- Go side driver --------------------------------------------------------------

func runGoScenario(t *testing.T, requests []g8Request) []g8Obs {
	t.Helper()
	db := kelTestBootstrap(t)
	api, err := NewVerifierAPI(db)
	if err != nil {
		t.Fatalf("api init: %v", err)
	}
	ts := httptest.NewServer(api.Handler())
	defer ts.Close()

	obs := make([]g8Obs, 0, len(requests))
	for _, req := range requests {
		url := ts.URL + req.Path
		var resp *http.Response
		var rerr error
		switch req.Method {
		case "POST":
			var bodyBytes []byte
			if req.Body != nil {
				bodyBytes, _ = json.Marshal(req.Body)
			}
			resp, rerr = http.Post(url, "application/json", strings.NewReader(string(bodyBytes)))
		case "GET":
			resp, rerr = http.Get(url)
		default:
			t.Fatalf("unsupported method %s", req.Method)
		}
		if rerr != nil {
			t.Fatalf("go http %s %s: %v", req.Method, req.Path, rerr)
		}
		var out map[string]interface{}
		_ = json.NewDecoder(resp.Body).Decode(&out)
		resp.Body.Close()
		obs = append(obs, g8Obs{Method: req.Method, Path: req.Path, Status: resp.StatusCode, Body: out})
	}
	return obs
}

// --- comparator -------------------------------------------------------------------

// normalize drops non-deterministic fields (S2).
func normalizeBody(b map[string]interface{}) map[string]interface{} {
	out := map[string]interface{}{}
	for k, v := range b {
		switch k {
		case "verified_at", "detail":
			continue // normalization (S2)
		default:
			out[k] = v
		}
	}
	return out
}

// g8Significant compares the semantic fields (S3) and returns "" if equal.
func g8Significant(a, b map[string]interface{}) string {
	na, nb := normalizeBody(a), normalizeBody(b)
	if len(na) != len(nb) {
		return fmt.Sprintf("field-count %d vs %d", len(na), len(nb))
	}
	for k, va := range na {
		vb, ok := nb[k]
		if !ok {
			return fmt.Sprintf("missing field %s", k)
		}
		sa, _ := json.Marshal(va)
		sb, _ := json.Marshal(vb)
		if string(sa) != string(sb) {
			return fmt.Sprintf("field %s: %s vs %s", k, sa, sb)
		}
	}
	return ""
}

// compareScenario classifies parity per request pair (HG-5: compare status +
// machine code, not detail wording).
func compareScenario(t *testing.T, scenID string, py, goObs []g8Obs) g8ScenarioResult {
	t.Helper()
	res := g8ScenarioResult{ID: scenID, Python: py, Go: goObs, Classification: "PARITY"}
	if len(py) != len(goObs) {
		res.Classification = "HARNESS_ISSUE"
		res.Reason = fmt.Sprintf("observation count %d vs %d", len(py), len(goObs))
		return res
	}
	for i := range py {
		diff := g8Significant(py[i].Body, goObs[i].Body)
		if py[i].Status != goObs[i].Status || diff != "" {
			// classify: known expected divergences first
			if reason := expectedDivergence(scenID, i, py[i], goObs[i]); reason != "" {
				res.Classification = "EXPECTED_DIVERGENCE"
				res.Reason = reason
				return res
			}
			res.Classification = "MISMATCH"
			res.Reason = fmt.Sprintf("req[%d] %s %s: status %d vs %d; %s",
				i, py[i].Method, py[i].Path, py[i].Status, goObs[i].Status, diff)
			return res
		}
	}
	return res
}

// expectedDivergence returns a reason if this mismatch is a KNOWN intentional
// divergence (S4 classification: LEGACY_PYTHON_DEFECT etc).
func expectedDivergence(scenID string, idx int, py, goObs g8Obs) string {
	// Multi-key next-commitment: legacy Python concat bug (O4) — Go follows
	// keripy per-ondex semantics. Scenario families S14/S15/S17.
	switch {
	case strings.HasPrefix(scenID, "S14"), strings.HasPrefix(scenID, "S15"), strings.HasPrefix(scenID, "S17"):
		return "LEGACY_PYTHON_MULTIKEY_NEXT_COMMITMENT_BUG"
	}
	// current_key_digest: Python _keys_digest concatenates ALL keys
	// (Digest(concat(keys))); Go uses the keripy single-key digest. For
	// multi-key scenarios this is a legacy Python defect (O4 family).
	if strings.HasPrefix(scenID, "S13") || strings.HasPrefix(scenID, "S16") {
		pyBody, _ := json.Marshal(py.Body)
		goBody, _ := json.Marshal(goObs.Body)
		if strings.Contains(string(pyBody), "current_key_digest") && strings.Contains(string(goBody), "current_key_digest") {
			return "LEGACY_PYTHON_KEY_DIGEST_CONCAT"
		}
	}
	// Witness receipts: Python kel_engine VALIDATES supplied receipts
	// (WITNESS_RECEIPT_INVALID on bad/missing signature); the Go G7 API treats
	// receipts as a placeholder field (accepted without validation). This is
	// an architectural divergence of the G7 surface, recorded not hidden.
	if strings.HasPrefix(scenID, "S18") || strings.HasPrefix(scenID, "S20") {
		pyBody, _ := json.Marshal(py.Body)
		if strings.Contains(string(pyBody), "WITNESS_RECEIPT_INVALID") {
			return "PYTHON_WITNESS_RECEIPT_VALIDATION_VS_GO_PLACEHOLDER"
		}
	}
	// ixn events: Python kel_engine requires a `k` field (INVALID_KEYS when
	// absent); keripy 1.3.6 (and Go) correctly handle ixn with no k/kt —
	// keys are inherited from the prior establishment. G9 fixed the Go ixn
	// path (prior-key verification); the Python side remains limited.
	if strings.HasPrefix(scenID, "S23") {
		pyBody, _ := json.Marshal(py.Body)
		if strings.Contains(string(pyBody), "INVALID_KEYS") {
			return "PYTHON_IXN_NO_KEYS_LIMIT"
		}
	}
	return ""
}

// --- scenario request builders -----------------------------------------------------

type g8Request struct {
	Method string      `json:"method"`
	Path   string      `json:"path"`
	Body   interface{} `json:"body,omitempty"`
}

// g8VerifyReq builds a POST /v1/events/verify request.
func g8VerifyReq(event interface{}, sigs []sigWire, aid string) g8Request {
	body := map[string]interface{}{"event": event, "signatures": sigs}
	if aid != "" {
		body["aid"] = aid
	}
	return g8Request{Method: "POST", Path: "/v1/events/verify", Body: body}
}

func g8StateReq(aid string) g8Request {
	return g8Request{Method: "GET", Path: "/v1/aids/" + aid + "/state"}
}

func g8RecoverReq(aid string, event interface{}, sigs []sigWire) g8Request {
	return g8Request{Method: "POST", Path: "/v1/aids/" + aid + "/recover", Body: map[string]interface{}{
		"event": event, "signatures": sigs,
	}}
}

// TestG8_S08_MalformedJSON asserts fail-closed INVALID_BODY at the Go HTTP
// layer for a raw non-JSON body (Python side: falcon TestClient cannot send
// a raw malformed body; the Python container service itself returns 400
// INVALID_BODY — covered by G7 H2 MalformedBody test).
func TestG8_S08_MalformedJSON(t *testing.T) {
	db := kelTestBootstrap(t)
	api, err := NewVerifierAPI(db)
	if err != nil {
		t.Fatalf("api init: %v", err)
	}
	ts := httptest.NewServer(api.Handler())
	defer ts.Close()
	resp, err := http.Post(ts.URL+"/v1/events/verify", "application/json", strings.NewReader("{not json"))
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 400 {
		t.Fatalf("S08: status=%d (want 400)", resp.StatusCode)
	}
	var out map[string]interface{}
	_ = json.NewDecoder(resp.Body).Decode(&out)
	if out["reason"] != "INVALID_BODY" {
		t.Fatalf("S08: reason=%v (want INVALID_BODY)", out["reason"])
	}
}

// --- G8 entry ------------------------------------------------------------------------

func TestG8_SystemDifferential(t *testing.T) {
	if !pythonSideAvailable(t) {
		t.Skip("python side harness not installed in container (run: docker cp g8_py_side.py)")
	}
	scenarios := g8Scenarios(t)
	results := make([]g8ScenarioResult, 0, len(scenarios))
	for _, scen := range scenarios {
		scen := scen
		t.Run(scen.ID, func(t *testing.T) {
			py := runPythonScenario(t, scen.ID, scen.Requests)
			goObs := runGoScenario(t, scen.Requests)
			res := compareScenario(t, scen.ID, py, goObs)
			results = append(results, res)
			if res.Classification != "PARITY" && res.Classification != "EXPECTED_DIVERGENCE" {
				t.Logf("G8 %s: %s (%s)", scen.ID, res.Classification, res.Reason)
			}
		})
	}
	// summary + hard gates
	g8Summary(t, results)
}
