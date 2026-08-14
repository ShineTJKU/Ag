//go:build integration

// PRE-CPDL-KERI-02-E1: real KERI cryptography acceptance matrix.
//
// Proves that the merged production path (keri-verifier-go HTTP surface ->
// APIEngine verify/apply -> durable KEL (kel_*) -> VerifiedControlStateSink
// -> control_events/control_states -> governance_subject_projection) keeps
// REAL KERI crypto semantics end-to-end with REAL KERI-compliant events.
//
// Every event is generated with the repo's real Go KERI implementation:
// real ed25519 keypairs (crypto/rand), canonical JSON serialization
// (canonicalJSON), real SAID computation (SAIDCompute), real next-commitment
// digests (DigestFromBytes), and real Ed25519 signatures over the exact
// event bytes. NO hand-crafted SAID/signature/prior/next material, NO mock
// verifier: the test drives the production HTTP handler
// (NewVerifierAPIWithSink + Handler(), the exact wiring of
// cmd/keri-verifier-go/main.go).
//
// Matrix (11):
//   K1  VALID INCEPTION     K2  VALID ROTATION      K3  DUPLICATE (replay)
//   K4  STALE (seq gap)     K5  INVALID SIGNATURE   K6  PRIOR DIGEST MISMATCH
//   K7  NEXT-COMMITMENT VIO K8  FORK                K9  VALID RECOVERY
//   K10 INVALID RECOVERY    K11 RESTART + REBUILD
//
// Every rejected case asserts ZERO trusted-state mutation across
// kel_events / kel_current_state / control_events / control_states /
// governance_subject_projection (BEFORE/AFTER identical).
//
// Real-DB integration tests are SERIAL (shared aegisdrive_rm2_test).
//
//   $env:E1_EVIDENCE_DIR = "<evidence dir>"   # optional manifest emission
//   go test -p 1 -tags=integration -count=1 -run TestE1 ./internal/keri/
package keri

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strconv"
	"testing"

	"aegisdrive/cloud-workers-go/internal/controlstate"
	"aegisdrive/cloud-workers-go/internal/projection"
)

// ---------------------------------------------------------------------------
// evidence manifest
// ---------------------------------------------------------------------------

type e1Fixture struct {
	Case             string   `json:"case"`
	AID              string   `json:"aid"`
	Seq              int64    `json:"seq"`
	Ilk              string   `json:"ilk"`
	SAID             string   `json:"said"`
	Prior            string   `json:"prior_digest"`
	CurrentKeyDigest string   `json:"current_key_digest"`
	NextCommitment   []string `json:"next_commitment"`
	SigIndexes       []int    `json:"sig_indexes"`
	Threshold        string   `json:"threshold"`
	Expected         string   `json:"expected_result"`
	ActualHTTP       int      `json:"actual_http_status"`
	ActualReason     string   `json:"actual_reason,omitempty"`
	Accepted         bool     `json:"accepted"`
}

var e1Manifest []e1Fixture

func e1EmitManifest(t *testing.T) {
	t.Helper()
	dir := os.Getenv("E1_EVIDENCE_DIR")
	if dir == "" {
		return
	}
	b, err := json.MarshalIndent(e1Manifest, "", "  ")
	if err != nil {
		t.Logf("WARN: marshal manifest: %v", err)
		return
	}
	if err := os.WriteFile(dir+"/fixtures-manifest.json", b, 0644); err != nil {
		t.Logf("WARN: write manifest: %v", err)
	}
}

func e1Record(f e1Fixture) {
	e1Manifest = append(e1Manifest, f)
}

// ---------------------------------------------------------------------------
// DB snapshot (BEFORE/AFTER across all five trusted-state surfaces)
// ---------------------------------------------------------------------------

type e1KelRow struct {
	Seq    int64
	Digest string
	Ilk    string
	Keys   []string
}

type e1CERow struct {
	Seq    int64
	Digest string
	Ilk    string
}

type e1CSRow struct {
	Seq    int64
	Digest string
	KD     string
	NCom   string
	Status string
}

type e1ProjRow struct {
	Status string
	Seq    int64
	AID    string
}

type e1Snap struct {
	KelEvents     int
	KelCurrent    *e1KelRow
	KelSlots      map[int64][]string // sn -> ordered accepted digests (slot versions)
	ControlEvents []e1CERow
	ControlState  *e1CSRow
	Proj          *e1ProjRow
}

func e1StateJSON(t *testing.T, db *sql.DB, aid string) *e1KelRow {
	t.Helper()
	var stateJSON []byte
	err := db.QueryRow(`SELECT state_json FROM kel_current_state WHERE aid=?`, aid).Scan(&stateJSON)
	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		t.Fatalf("read kel_current_state %s: %v", aid, err)
	}
	var st struct {
		Seq        int64
		LastDigest string
		Ilk        string
		Keys       []string
	}
	if err := json.Unmarshal(stateJSON, &st); err != nil {
		t.Fatalf("unmarshal state_json %s: %v", aid, err)
	}
	return &e1KelRow{Seq: st.Seq, Digest: st.LastDigest, Ilk: st.Ilk, Keys: st.Keys}
}

func e1Snapshot(t *testing.T, db *sql.DB, aid, subject string) e1Snap {
	t.Helper()
	s := e1Snap{}
	_ = db.QueryRow(`SELECT COUNT(*) FROM kel_events WHERE aid=?`, aid).Scan(&s.KelEvents)
	s.KelCurrent = e1StateJSON(t, db, aid)
	s.KelSlots = map[int64][]string{}
	rows, err := db.Query(`SELECT sn, digest FROM kel_slot_versions WHERE aid=? ORDER BY fn`, aid)
	if err != nil {
		t.Fatalf("read kel_slot_versions %s: %v", aid, err)
	}
	for rows.Next() {
		var sn int64
		var d string
		if err := rows.Scan(&sn, &d); err != nil {
			rows.Close()
			t.Fatalf("scan slot %s: %v", aid, err)
		}
		s.KelSlots[sn] = append(s.KelSlots[sn], d)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		t.Fatalf("slot iteration %s: %v", aid, err)
	}
	cerows, err := db.Query(`SELECT sequence_number, event_digest, ilk FROM control_events WHERE aid=? ORDER BY sequence_number ASC, id ASC`, aid)
	if err != nil {
		t.Fatalf("read control_events %s: %v", aid, err)
	}
	for cerows.Next() {
		var r e1CERow
		if err := cerows.Scan(&r.Seq, &r.Digest, &r.Ilk); err != nil {
			cerows.Close()
			t.Fatalf("scan control_event %s: %v", aid, err)
		}
		s.ControlEvents = append(s.ControlEvents, r)
	}
	cerows.Close()
	if err := cerows.Err(); err != nil {
		t.Fatalf("control_events iteration %s: %v", aid, err)
	}
	var cs e1CSRow
	err = db.QueryRow(`SELECT sequence_number, latest_event_digest, current_key_digest, next_key_commitment, status
		FROM control_states WHERE subject_id=?`, subject).Scan(&cs.Seq, &cs.Digest, &cs.KD, &cs.NCom, &cs.Status)
	if err == nil {
		s.ControlState = &cs
	} else if err != sql.ErrNoRows {
		t.Fatalf("read control_states %s: %v", subject, err)
	}
	var p e1ProjRow
	err = db.QueryRow(`SELECT control_status, control_sequence, control_aid FROM governance_subject_projection WHERE subject_id=?`, subject).Scan(&p.Status, &p.Seq, &p.AID)
	if err == nil {
		s.Proj = &p
	} else if err != sql.ErrNoRows {
		t.Fatalf("read projection %s: %v", subject, err)
	}
	return s
}

func e1AssertNoMutation(t *testing.T, before, after e1Snap, what string) {
	t.Helper()
	if !reflect.DeepEqual(before, after) {
		t.Fatalf("%s: rejected event mutated trusted state\nBEFORE=%+v\nAFTER =%+v", what, before, after)
	}
}

func e1Materialize(t *testing.T, db *sql.DB, subject string) {
	t.Helper()
	// PRODUCTION projection path (cmd/projection-worker/main.go MaterializeAll):
	// the read model is a deterministic fold over the canonical state.
	if _, err := projection.NewGovernanceMaterializer(db).MaterializeAll(context.Background()); err != nil {
		t.Fatalf("materialize projection %s: %v", subject, err)
	}
}

// ---------------------------------------------------------------------------
// HTTP wire helper (real production handler surface)
// ---------------------------------------------------------------------------

func e1PostVerify(t *testing.T, baseURL, aid string, raw []byte, sigs []Signature, subject string) (int, map[string]interface{}) {
	t.Helper()
	body := map[string]interface{}{"aid": aid, "event": json.RawMessage(raw)}
	if subject != "" {
		body["subject_id"] = subject
	}
	if len(sigs) > 0 {
		ws := make([]map[string]interface{}, 0, len(sigs))
		for _, s := range sigs {
			ws = append(ws, map[string]interface{}{"raw": hexEncode(s.Raw), "index": s.Index})
		}
		body["signatures"] = ws
	}
	b, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal verify body: %v", err)
	}
	resp, err := http.Post(baseURL+"/v1/events/verify", "application/json", bytes.NewReader(b))
	if err != nil {
		t.Fatalf("POST /v1/events/verify: %v", err)
	}
	defer resp.Body.Close()
	rb, _ := io.ReadAll(resp.Body)
	var out map[string]interface{}
	_ = json.Unmarshal(rb, &out)
	return resp.StatusCode, out
}

func e1Reason(out map[string]interface{}) string {
	if r, ok := out["reason"].(string); ok {
		return r
	}
	return ""
}

// ---------------------------------------------------------------------------
// real event builders (repo real KERI implementation: real SAID, real digests,
// real ed25519; canonical bytes are the signature domain)
// ---------------------------------------------------------------------------

// e1RotWithNext builds a rot pre-committing nextKey (nt=1, kt=1).
func e1RotWithNext(aid string, newKey, nextKey *g8Key, priorRaw []byte, seq int64) []byte {
	rotm := map[string]interface{}{
		"v": "KERI10JSON0000fd_", "t": "rot",
		"d": "E" + string(make([]byte, 43)), "i": aid, "s": strconv.FormatInt(seq, 10), "p": digestOfRaw(priorRaw),
		"kt": "1", "k": []interface{}{newKey.qb64},
		"nt": "1", "n": []interface{}{g8DigestOfKey(nextKey)},
		"bt": "0", "br": []interface{}{}, "ba": []interface{}{}, "a": []interface{}{},
	}
	d, _ := SAIDCompute(rotm)
	rotm["d"] = d
	return g8FixVersion(canonicalJSON(rotm))
}

// e1RotNoNext builds a rot with empty next-commitment (nt=0, n=[]).
func e1RotNoNext(aid string, newKey *g8Key, priorRaw []byte, seq int64) []byte {
	rotm := map[string]interface{}{
		"v": "KERI10JSON0000fd_", "t": "rot",
		"d": "E" + string(make([]byte, 43)), "i": aid, "s": strconv.FormatInt(seq, 10), "p": digestOfRaw(priorRaw),
		"kt": "1", "k": []interface{}{newKey.qb64},
		"nt": "0", "n": []interface{}{},
		"bt": "0", "br": []interface{}{}, "ba": []interface{}{}, "a": []interface{}{},
	}
	d, _ := SAIDCompute(rotm)
	rotm["d"] = d
	return g8FixVersion(canonicalJSON(rotm))
}

// e1IcpForAid builds an inception for a SPECIFIC aid (fork reproduction: same
// aid, different key material -> different SAID -> ErrFork).
func e1IcpForAid(aid string, k0, k1 *g8Key) []byte {
	evm := map[string]interface{}{
		"v": "KERI10JSON0000fd_", "t": "icp",
		"d": "E" + string(make([]byte, 43)), "i": aid, "s": "0", "kt": "1",
		"k": []interface{}{k0.qb64}, "nt": "1", "n": []interface{}{g8DigestOfKey(k1)},
		"bt": "0", "b": []interface{}{}, "c": []interface{}{}, "a": []interface{}{},
	}
	d, _ := SAIDCompute(evm)
	evm["d"] = d
	return g8FixVersion(canonicalJSON(evm))
}

// e1Inception applies a real icp over HTTP and asserts the K1 acceptance
// invariants (kel + current state + control state + projection). Returns the
// chain context (aid, icp raw, current keys).
type e1Chain struct {
	AID    string
	K0     *g8Key
	K1     *g8Key
	IcpRaw []byte
}

func e1DoInception(t *testing.T, db *sql.DB, baseURL, subject string, k0, k1 *g8Key) e1Chain {
	t.Helper()
	icpRaw := g8IcpRawB(k0, k1)
	aid := k0.qb64
	before := e1Snapshot(t, db, aid, subject)
	code, out := e1PostVerify(t, baseURL, aid, icpRaw, []Signature{k0.sign(icpRaw, 0)}, subject)
	if code != http.StatusOK {
		t.Fatalf("K1 icp: HTTP %d reason=%s detail=%v", code, e1Reason(out), out["detail"])
	}
	after := e1Snapshot(t, db, aid, subject)
	if after.KelEvents != before.KelEvents+1 {
		t.Fatalf("K1: kel_events %d -> %d", before.KelEvents, after.KelEvents)
	}
	if after.KelCurrent == nil || after.KelCurrent.Seq != 0 || after.KelCurrent.Ilk != "icp" || after.KelCurrent.Digest != digestOfRaw(icpRaw) {
		t.Fatalf("K1: kel_current_state=%+v", after.KelCurrent)
	}
	if len(after.KelCurrent.Keys) != 1 || after.KelCurrent.Keys[0] != k0.qb64 {
		t.Fatalf("K1: current keys=%v", after.KelCurrent.Keys)
	}
	if len(after.ControlEvents) != 1 || after.ControlEvents[0].Seq != 0 || after.ControlEvents[0].Digest != digestOfRaw(icpRaw) {
		t.Fatalf("K1: control_events=%+v", after.ControlEvents)
	}
	if after.ControlState == nil || after.ControlState.Seq != 0 || after.ControlState.Status != "ACTIVE" ||
		after.ControlState.Digest != digestOfRaw(icpRaw) || after.ControlState.KD != g8DigestOfKey(k0) {
		t.Fatalf("K1: control_states=%+v", after.ControlState)
	}
	e1Materialize(t, db, subject)
	afterP := e1Snapshot(t, db, aid, subject)
	if afterP.Proj == nil || afterP.Proj.Status != "ACTIVE" || afterP.Proj.Seq != 0 || afterP.Proj.AID != aid {
		t.Fatalf("K1: projection=%+v", afterP.Proj)
	}
	return e1Chain{AID: aid, K0: k0, K1: k1, IcpRaw: icpRaw}
}

// ---------------------------------------------------------------------------
// K11 restart+rebuild helper
// ---------------------------------------------------------------------------

func e1RebuildDerived(t *testing.T, db *sql.DB) {
	t.Helper()
	if err := RebuildDerivedControlState(context.Background(), db); err != nil {
		t.Fatalf("RebuildDerivedControlState: %v", err)
	}
}

// ---------------------------------------------------------------------------
// MAIN: 11-matrix
// ---------------------------------------------------------------------------

func TestE1_RealKERIAcceptanceMatrix(t *testing.T) {
	db := kelTestBootstrap(t) // drops kel_*; NewDurableKELStore recreates (production path)
	ctx := context.Background()

	// production wiring: cmd/keri-verifier-go/main.go lines 50-52 (sinkFor)
	api, err := NewVerifierAPIWithSink(db, controlstate.NewSQLControlStateStore(db))
	if err != nil {
		t.Fatalf("NewVerifierAPIWithSink (production wiring): %v", err)
	}
	srv := httptest.NewServer(api.Handler())
	defer srv.Close()
	base := srv.URL
	defer e1EmitManifest(t)

	t.Run("K1-VALID-INCEPTION", func(t *testing.T) {
		k0, k1 := g8NewKey(), g8NewKey()
		e1DoInception(t, db, base, k0.qb64, k0, k1)
		e1Record(e1Fixture{Case: "K1-VALID-INCEPTION", AID: k0.qb64, Seq: 0, Ilk: "icp",
			SAID: digestOfRaw(e1IcpForAid(k0.qb64, k0, k1)), Prior: "", CurrentKeyDigest: g8DigestOfKey(k0),
			NextCommitment: []string{g8DigestOfKey(k1)}, SigIndexes: []int{0}, Threshold: "1", Expected: "ACCEPT 200", ActualHTTP: 200, Accepted: true})
	})

	t.Run("K2-VALID-ROTATION", func(t *testing.T) {
		k0, k1, k2 := g8NewKey(), g8NewKey(), g8NewKey()
		c := e1DoInception(t, db, base, k0.qb64, k0, k1)
		rotRaw := e1RotWithNext(c.AID, k1, k2, c.IcpRaw, 1)
		before := e1Snapshot(t, db, c.AID, c.AID)
		code, out := e1PostVerify(t, base, c.AID, rotRaw, []Signature{k1.sign(rotRaw, 0)}, c.AID)
		if code != http.StatusOK {
			t.Fatalf("K2 rot: HTTP %d reason=%s detail=%v", code, e1Reason(out), out["detail"])
		}
		after := e1Snapshot(t, db, c.AID, c.AID)
		if after.KelEvents != before.KelEvents+1 {
			t.Fatalf("K2: kel_events %d -> %d", before.KelEvents, after.KelEvents)
		}
		if after.KelCurrent == nil || after.KelCurrent.Seq != 1 || after.KelCurrent.Ilk != "rot" ||
			after.KelCurrent.Digest != digestOfRaw(rotRaw) || after.KelCurrent.Keys[0] != k1.qb64 {
			t.Fatalf("K2: kel_current_state=%+v", after.KelCurrent)
		}
		if len(after.ControlEvents) != 2 || after.ControlEvents[1].Seq != 1 || after.ControlEvents[1].Digest != digestOfRaw(rotRaw) {
			t.Fatalf("K2: control_events=%+v", after.ControlEvents)
		}
		if after.ControlState == nil || after.ControlState.Seq != 1 || after.ControlState.Digest != digestOfRaw(rotRaw) ||
			after.ControlState.KD != g8DigestOfKey(k1) || after.ControlState.NCom != g8DigestOfKey(k2) {
			t.Fatalf("K2: control_states=%+v", after.ControlState)
		}
		e1Materialize(t, db, c.AID)
		afterP := e1Snapshot(t, db, c.AID, c.AID)
		if afterP.Proj == nil || afterP.Proj.Seq != 1 || afterP.Proj.Status != "ACTIVE" {
			t.Fatalf("K2: projection=%+v", afterP.Proj)
		}
		e1Record(e1Fixture{Case: "K2-VALID-ROTATION", AID: c.AID, Seq: 1, Ilk: "rot",
			SAID: digestOfRaw(rotRaw), Prior: digestOfRaw(c.IcpRaw), CurrentKeyDigest: g8DigestOfKey(k1),
			NextCommitment: []string{g8DigestOfKey(k2)}, SigIndexes: []int{0}, Threshold: "1",
			Expected: "ACCEPT 200", ActualHTTP: 200, Accepted: true})
	})

	t.Run("K3-DUPLICATE", func(t *testing.T) {
		k0, k1, k2 := g8NewKey(), g8NewKey(), g8NewKey()
		c := e1DoInception(t, db, base, k0.qb64, k0, k1)
		rotRaw := e1RotWithNext(c.AID, k1, k2, c.IcpRaw, 1)
		if code, out := e1PostVerify(t, base, c.AID, rotRaw, []Signature{k1.sign(rotRaw, 0)}, c.AID); code != http.StatusOK {
			t.Fatalf("K3 setup rot: HTTP %d reason=%s detail=%v", code, e1Reason(out), out["detail"])
		}
		before := e1Snapshot(t, db, c.AID, c.AID)

		// (a) EXACT-TIP replay (the current tip rot): must be an idempotent 200 no-op.
		code, out := e1PostVerify(t, base, c.AID, rotRaw, []Signature{k1.sign(rotRaw, 0)}, c.AID)
		if code != http.StatusOK {
			t.Fatalf("K3 tip replay: HTTP %d reason=%s detail=%v (must be idempotent 200)", code, e1Reason(out), out["detail"])
		}
		after := e1Snapshot(t, db, c.AID, c.AID)
		e1AssertNoMutation(t, before, after, "K3-DUPLICATE (tip replay must be a no-op)")

		// (b) HISTORICAL replay (the icp, no longer the tip): the engine rejects
		// fail-closed (400) with ZERO trusted-state mutation. NOTE: keripy would
		// no-op on an already-known event digest; the Go engine rejects non-tip
		// replays (ErrFork/ErrSequenceGap). Fail-closed parity divergence, no
		// trust impact — recorded in matrix-results.md.
		beforeH := e1Snapshot(t, db, c.AID, c.AID)
		codeH, outH := e1PostVerify(t, base, c.AID, c.IcpRaw, []Signature{k0.sign(c.IcpRaw, 0)}, c.AID)
		if codeH == http.StatusOK {
			t.Fatalf("K3 historical icp replay unexpectedly accepted (200)")
		}
		afterH := e1Snapshot(t, db, c.AID, c.AID)
		e1AssertNoMutation(t, beforeH, afterH, "K3-DUPLICATE (historical replay rejected, zero mutation)")
		t.Logf("K3: tip replay idempotent 200; historical replay rejected HTTP %d reason=%s (fail-closed, zero mutation)", codeH, e1Reason(outH))
		e1Record(e1Fixture{Case: "K3-DUPLICATE", AID: c.AID, Seq: 1, Ilk: "rot",
			SAID: digestOfRaw(rotRaw), Prior: digestOfRaw(c.IcpRaw), CurrentKeyDigest: g8DigestOfKey(k1),
			NextCommitment: []string{g8DigestOfKey(k2)}, SigIndexes: []int{0}, Threshold: "1",
			Expected: "TIP REPLAY NO-OP 200; HISTORICAL REPLAY REJECTED ZERO-MUTATION",
			ActualHTTP: code, ActualReason: e1Reason(out), Accepted: true})
	})

	t.Run("K4-STALE", func(t *testing.T) {
		k0, k1, k2 := g8NewKey(), g8NewKey(), g8NewKey()
		c := e1DoInception(t, db, base, k0.qb64, k0, k1)
		// rot at seq=5 while current seq=0 (sequence gap -> CONTROL_STALE)
		staleRaw := e1RotWithNext(c.AID, k1, k2, c.IcpRaw, 5)
		before := e1Snapshot(t, db, c.AID, c.AID)
		code, out := e1PostVerify(t, base, c.AID, staleRaw, []Signature{k1.sign(staleRaw, 0)}, c.AID)
		if code != http.StatusBadRequest || e1Reason(out) != "CONTROL_STALE" {
			t.Fatalf("K4: HTTP %d reason=%s detail=%v (want 400 CONTROL_STALE)", code, e1Reason(out), out["detail"])
		}
		after := e1Snapshot(t, db, c.AID, c.AID)
		e1AssertNoMutation(t, before, after, "K4-STALE")
		e1Record(e1Fixture{Case: "K4-STALE", AID: c.AID, Seq: 5, Ilk: "rot",
			SAID: digestOfRaw(staleRaw), Prior: digestOfRaw(c.IcpRaw), CurrentKeyDigest: g8DigestOfKey(k1),
			NextCommitment: []string{g8DigestOfKey(k2)}, SigIndexes: []int{0}, Threshold: "1",
			Expected: "REJECT 400 CONTROL_STALE", ActualHTTP: code, ActualReason: e1Reason(out), Accepted: false})
	})

	t.Run("K5-INVALID-SIGNATURE", func(t *testing.T) {
		k0, k1, k2, kX := g8NewKey(), g8NewKey(), g8NewKey(), g8NewKey()
		c := e1DoInception(t, db, base, k0.qb64, k0, k1)
		rotRaw := e1RotWithNext(c.AID, k1, k2, c.IcpRaw, 1)
		// signed by kX which is NOT in rot.k -> AUTH_SIGNATURE_INVALID
		before := e1Snapshot(t, db, c.AID, c.AID)
		code, out := e1PostVerify(t, base, c.AID, rotRaw, []Signature{kX.sign(rotRaw, 0)}, c.AID)
		if code != http.StatusBadRequest || e1Reason(out) != "AUTH_SIGNATURE_INVALID" {
			t.Fatalf("K5: HTTP %d reason=%s (want 400 AUTH_SIGNATURE_INVALID)", code, e1Reason(out))
		}
		after := e1Snapshot(t, db, c.AID, c.AID)
		e1AssertNoMutation(t, before, after, "K5-INVALID-SIGNATURE")
		e1Record(e1Fixture{Case: "K5-INVALID-SIGNATURE", AID: c.AID, Seq: 1, Ilk: "rot",
			SAID: digestOfRaw(rotRaw), Prior: digestOfRaw(c.IcpRaw), CurrentKeyDigest: g8DigestOfKey(k1),
			NextCommitment: []string{g8DigestOfKey(k2)}, SigIndexes: []int{0}, Threshold: "1",
			Expected: "REJECT 400 AUTH_SIGNATURE_INVALID", ActualHTTP: code, ActualReason: e1Reason(out), Accepted: false})
	})

	t.Run("K6-PRIOR-DIGEST-MISMATCH", func(t *testing.T) {
		k0, k1 := g8NewKey(), g8NewKey()
		c := e1DoInception(t, db, base, k0.qb64, k0, k1)
		// rot at seq=1 with a WRONG prior digest (valid shape, wrong value)
		rotm := map[string]interface{}{
			"v": "KERI10JSON0000fd_", "t": "rot",
			"d": "E" + string(make([]byte, 43)), "i": c.AID, "s": "1", "p": "E" + string(make([]byte, 43)),
			"kt": "1", "k": []interface{}{k1.qb64},
			"nt": "0", "n": []interface{}{},
			"bt": "0", "br": []interface{}{}, "ba": []interface{}{}, "a": []interface{}{},
		}
		d, _ := SAIDCompute(rotm)
		rotm["d"] = d
		badPrior := g8FixVersion(canonicalJSON(rotm))
		before := e1Snapshot(t, db, c.AID, c.AID)
		code, out := e1PostVerify(t, base, c.AID, badPrior, []Signature{k1.sign(badPrior, 0)}, c.AID)
		if code != http.StatusBadRequest || e1Reason(out) != "CONTROL_FORKED" {
			t.Fatalf("K6: HTTP %d reason=%s (want 400 CONTROL_FORKED)", code, e1Reason(out))
		}
		after := e1Snapshot(t, db, c.AID, c.AID)
		e1AssertNoMutation(t, before, after, "K6-PRIOR-DIGEST-MISMATCH")
		e1Record(e1Fixture{Case: "K6-PRIOR-DIGEST-MISMATCH", AID: c.AID, Seq: 1, Ilk: "rot",
			SAID: digestOfRaw(badPrior), Prior: "E<43x> (wrong)", CurrentKeyDigest: g8DigestOfKey(k1),
			NextCommitment: []string{}, SigIndexes: []int{0}, Threshold: "1",
			Expected: "REJECT 400 CONTROL_FORKED", ActualHTTP: code, ActualReason: e1Reason(out), Accepted: false})
	})

	t.Run("K7-NEXT-COMMITMENT-VIOLATION", func(t *testing.T) {
		k0, k1, kZ, k2 := g8NewKey(), g8NewKey(), g8NewKey(), g8NewKey()
		c := e1DoInception(t, db, base, k0.qb64, k0, k1) // icp pre-commits k1 only
		// rot to kZ which was NOT pre-committed -> next-commitment violation
		violRaw := e1RotWithNext(c.AID, kZ, k2, c.IcpRaw, 1)
		before := e1Snapshot(t, db, c.AID, c.AID)
		code, out := e1PostVerify(t, base, c.AID, violRaw, []Signature{kZ.sign(violRaw, 0)}, c.AID)
		if code != http.StatusBadRequest || e1Reason(out) != "CONTROL_FORKED" {
			t.Fatalf("K7: HTTP %d reason=%s (want 400 CONTROL_FORKED)", code, e1Reason(out))
		}
		after := e1Snapshot(t, db, c.AID, c.AID)
		e1AssertNoMutation(t, before, after, "K7-NEXT-COMMITMENT-VIOLATION")
		e1Record(e1Fixture{Case: "K7-NEXT-COMMITMENT-VIOLATION", AID: c.AID, Seq: 1, Ilk: "rot",
			SAID: digestOfRaw(violRaw), Prior: digestOfRaw(c.IcpRaw), CurrentKeyDigest: g8DigestOfKey(kZ),
			NextCommitment: []string{g8DigestOfKey(k2)}, SigIndexes: []int{0}, Threshold: "1",
			Expected: "REJECT 400 CONTROL_FORKED", ActualHTTP: code, ActualReason: e1Reason(out), Accepted: false})
	})

	t.Run("K8-FORK", func(t *testing.T) {
		k0, k1, k0b, k1b := g8NewKey(), g8NewKey(), g8NewKey(), g8NewKey()
		c := e1DoInception(t, db, base, k0.qb64, k0, k1)
		// conflicting inception for the SAME aid with different key material
		forkRaw := e1IcpForAid(c.AID, k0b, k1b)
		before := e1Snapshot(t, db, c.AID, c.AID)
		code, out := e1PostVerify(t, base, c.AID, forkRaw, []Signature{k0b.sign(forkRaw, 0)}, c.AID)
		if code != http.StatusBadRequest || e1Reason(out) != "CONTROL_FORKED" {
			t.Fatalf("K8: HTTP %d reason=%s (want 400 CONTROL_FORKED)", code, e1Reason(out))
		}
		after := e1Snapshot(t, db, c.AID, c.AID)
		e1AssertNoMutation(t, before, after, "K8-FORK")
		e1Record(e1Fixture{Case: "K8-FORK", AID: c.AID, Seq: 0, Ilk: "icp",
			SAID: digestOfRaw(forkRaw), Prior: "", CurrentKeyDigest: g8DigestOfKey(k0b),
			NextCommitment: []string{g8DigestOfKey(k1b)}, SigIndexes: []int{0}, Threshold: "1",
			Expected: "REJECT 400 CONTROL_FORKED", ActualHTTP: code, ActualReason: e1Reason(out), Accepted: false})
	})

	t.Run("K9-VALID-RECOVERY", func(t *testing.T) {
		k0, k1, k2, k3 := g8NewKey(), g8NewKey(), g8NewKey(), g8NewKey()
		c := e1DoInception(t, db, base, k0.qb64, k0, k1) // icp pre-commits k1
		rotRaw := e1RotWithNext(c.AID, k1, k2, c.IcpRaw, 1) // rot1 to k1, pre-commits k2
		if code, _ := e1PostVerify(t, base, c.AID, rotRaw, []Signature{k1.sign(rotRaw, 0)}, c.AID); code != http.StatusOK {
			t.Fatalf("K9 setup rot1: HTTP %d", code)
		}
		ixnRaw := g8IxnRawB(c.AID, k1, rotRaw, 2) // ixn(2) signed by current key k1
		if code, _ := e1PostVerify(t, base, c.AID, ixnRaw, []Signature{k1.sign(ixnRaw, 0)}, c.AID); code != http.StatusOK {
			t.Fatalf("K9 setup ixn2: HTTP %d", code)
		}
		// recovery rot at seq=2 (<= current), k=[k2] (pre-committed in rot1), p=slot(1).last
		recRaw := e1RotWithNext(c.AID, k2, k3, rotRaw, 2)
		before := e1Snapshot(t, db, c.AID, c.AID)
		code, out := e1PostVerify(t, base, c.AID, recRaw, []Signature{k2.sign(recRaw, 0)}, c.AID)
		if code != http.StatusOK {
			t.Fatalf("K9 recovery: HTTP %d reason=%s detail=%v (want 200)", code, e1Reason(out), out["detail"])
		}
		after := e1Snapshot(t, db, c.AID, c.AID)
		if after.KelEvents != before.KelEvents+1 {
			t.Fatalf("K9: kel_events %d -> %d", before.KelEvents, after.KelEvents)
		}
		if after.KelCurrent == nil || after.KelCurrent.Seq != 2 || after.KelCurrent.Ilk != "rot" ||
			after.KelCurrent.Digest != digestOfRaw(recRaw) || after.KelCurrent.Keys[0] != k2.qb64 {
			t.Fatalf("K9: kel_current_state=%+v", after.KelCurrent)
		}
		// slot 2 preserves BOTH versions (ixn + superseding recovery)
		if len(after.KelSlots[2]) != 2 || after.KelSlots[2][0] != digestOfRaw(ixnRaw) || after.KelSlots[2][1] != digestOfRaw(recRaw) {
			t.Fatalf("K9: slot2 versions=%v", after.KelSlots[2])
		}
		// control_events: 4 distinct rows (icp, rot1, ixn2, rec2)
		if len(after.ControlEvents) != 4 || after.ControlEvents[3].Seq != 2 || after.ControlEvents[3].Digest != digestOfRaw(recRaw) {
			t.Fatalf("K9: control_events=%+v", after.ControlEvents)
		}
		if after.ControlState == nil || after.ControlState.Seq != 2 || after.ControlState.Digest != digestOfRaw(recRaw) ||
			after.ControlState.KD != g8DigestOfKey(k2) || after.ControlState.NCom != g8DigestOfKey(k3) {
			t.Fatalf("K9: control_states=%+v", after.ControlState)
		}
		e1Materialize(t, db, c.AID)
		afterP := e1Snapshot(t, db, c.AID, c.AID)
		if afterP.Proj == nil || afterP.Proj.Seq != 2 || afterP.Proj.Status != "ACTIVE" {
			t.Fatalf("K9: projection=%+v", afterP.Proj)
		}
		e1Record(e1Fixture{Case: "K9-VALID-RECOVERY", AID: c.AID, Seq: 2, Ilk: "rot",
			SAID: digestOfRaw(recRaw), Prior: digestOfRaw(rotRaw), CurrentKeyDigest: g8DigestOfKey(k2),
			NextCommitment: []string{g8DigestOfKey(k3)}, SigIndexes: []int{0}, Threshold: "1",
			Expected: "ACCEPT 200 (supersede ixn2)", ActualHTTP: 200, Accepted: true})
	})

	t.Run("K10-INVALID-RECOVERY", func(t *testing.T) {
		k0, k1, k2, k3 := g8NewKey(), g8NewKey(), g8NewKey(), g8NewKey()
		c := e1DoInception(t, db, base, k0.qb64, k0, k1)
		rotRaw := e1RotWithNext(c.AID, k1, k2, c.IcpRaw, 1)
		if code, _ := e1PostVerify(t, base, c.AID, rotRaw, []Signature{k1.sign(rotRaw, 0)}, c.AID); code != http.StatusOK {
			t.Fatalf("K10 setup rot1: HTTP %d", code)
		}
		// recovery attempt while current ilk==rot (not ixn) -> ILLEGAL_RECOVERY
		badRec := e1RotWithNext(c.AID, k2, k3, c.IcpRaw, 1) // seq=1 <= current seq=1
		before := e1Snapshot(t, db, c.AID, c.AID)
		code, out := e1PostVerify(t, base, c.AID, badRec, []Signature{k2.sign(badRec, 0)}, c.AID)
		if code != http.StatusBadRequest || e1Reason(out) != "RECOVERY_REJECTED" {
			t.Fatalf("K10: HTTP %d reason=%s (want 400 RECOVERY_REJECTED)", code, e1Reason(out))
		}
		after := e1Snapshot(t, db, c.AID, c.AID)
		e1AssertNoMutation(t, before, after, "K10-INVALID-RECOVERY")
		e1Record(e1Fixture{Case: "K10-INVALID-RECOVERY", AID: c.AID, Seq: 1, Ilk: "rot",
			SAID: digestOfRaw(badRec), Prior: digestOfRaw(c.IcpRaw), CurrentKeyDigest: g8DigestOfKey(k2),
			NextCommitment: []string{g8DigestOfKey(k3)}, SigIndexes: []int{0}, Threshold: "1",
			Expected: "REJECT 400 RECOVERY_REJECTED", ActualHTTP: code, ActualReason: e1Reason(out), Accepted: false})
	})

	t.Run("K11-RESTART-REBUILD", func(t *testing.T) {
		k0, k1, k2, k3 := g8NewKey(), g8NewKey(), g8NewKey(), g8NewKey()
		c := e1DoInception(t, db, base, k0.qb64, k0, k1)
		rotRaw := e1RotWithNext(c.AID, k1, k2, c.IcpRaw, 1)
		if code, _ := e1PostVerify(t, base, c.AID, rotRaw, []Signature{k1.sign(rotRaw, 0)}, c.AID); code != http.StatusOK {
			t.Fatalf("K11 setup rot1: HTTP %d", code)
		}
		ixnRaw := g8IxnRawB(c.AID, k1, rotRaw, 2)
		if code, _ := e1PostVerify(t, base, c.AID, ixnRaw, []Signature{k1.sign(ixnRaw, 0)}, c.AID); code != http.StatusOK {
			t.Fatalf("K11 setup ixn2: HTTP %d", code)
		}
		recRaw := e1RotWithNext(c.AID, k2, k3, rotRaw, 2)
		if code, _ := e1PostVerify(t, base, c.AID, recRaw, []Signature{k2.sign(recRaw, 0)}, c.AID); code != http.StatusOK {
			t.Fatalf("K11 setup recovery: HTTP %d", code)
		}
		before := e1Snapshot(t, db, c.AID, c.AID)
		if before.KelEvents != 4 || before.ControlEvents == nil || len(before.ControlEvents) != 4 {
			t.Fatalf("K11 precondition: kel=%d control=%d", before.KelEvents, len(before.ControlEvents))
		}

		// ---- RESTART: fresh connection pool + fresh API over the SAME db ----
		db2, err := sql.Open("mysql", kelTestDSN)
		if err != nil {
			t.Fatalf("K11 reopen db: %v", err)
		}
		if err := db2.Ping(); err != nil {
			t.Fatalf("K11 reopen ping: %v", err)
		}
		api2, err := NewVerifierAPIWithSink(db2, controlstate.NewSQLControlStateStore(db2))
		if err != nil {
			t.Fatalf("K11 reopen api: %v", err)
		}
		srv2 := httptest.NewServer(api2.Handler())
		defer srv2.Close()

		// authoritative state survives restart (HTTP state endpoint = DB truth, not request state)
		code, _ := e1PostVerify(t, srv2.URL, c.AID, []byte(`{}`), nil, c.AID)
		if code == http.StatusOK {
			t.Fatalf("K11: empty event must not be accepted")
		}
		resp, err := http.Get(srv2.URL + "/v1/aids/" + c.AID + "/state")
		if err != nil {
			t.Fatalf("K11 GET state: %v", err)
		}
		var stOut map[string]interface{}
		_ = json.NewDecoder(resp.Body).Decode(&stOut)
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("K11 GET state: HTTP %d body=%v", resp.StatusCode, stOut)
		}
		seqF, _ := stOut["sequence"].(float64)
		if int64(seqF) != 2 || stOut["event_digest"] != digestOfRaw(recRaw) {
			t.Fatalf("K11 restart state: sequence=%v digest=%v (want 2, %s)", stOut["sequence"], stOut["event_digest"], digestOfRaw(recRaw))
		}

		// ---- REBUILD: deterministic re-derivation of the derived control state
		// from the authoritative KEL (production self-heal / migration path) ----
		e1RebuildDerived(t, db2)
		after := e1Snapshot(t, db2, c.AID, c.AID)
		if after.KelEvents != 4 || len(after.ControlEvents) != 4 {
			t.Fatalf("K11 rebuild: kel=%d control=%d (want 4/4)", after.KelEvents, len(after.ControlEvents))
		}
		if after.ControlState == nil || after.ControlState.Seq != 2 || after.ControlState.Digest != digestOfRaw(recRaw) ||
			after.ControlState.KD != g8DigestOfKey(k2) || after.ControlState.NCom != g8DigestOfKey(k3) {
			t.Fatalf("K11 rebuild control_states=%+v", after.ControlState)
		}
		if after.KelSlots[2] == nil || len(after.KelSlots[2]) != 2 {
			t.Fatalf("K11 rebuild: fork/recovery history lost: slot2=%v", after.KelSlots[2])
		}
		if after.KelCurrent == nil || after.KelCurrent.Digest != digestOfRaw(recRaw) {
			t.Fatalf("K11 rebuild: kel_current_state=%+v", after.KelCurrent)
		}
		// rebuild is idempotent
		e1RebuildDerived(t, db2)
		after2 := e1Snapshot(t, db2, c.AID, c.AID)
		if !reflect.DeepEqual(after, after2) {
			t.Fatalf("K11 rebuild not idempotent:\n1st=%+v\n2nd=%+v", after, after2)
		}
		_ = db2.Close()
		e1Record(e1Fixture{Case: "K11-RESTART-REBUILD", AID: c.AID, Seq: 2, Ilk: "rot",
			SAID: digestOfRaw(recRaw), Prior: digestOfRaw(rotRaw), CurrentKeyDigest: g8DigestOfKey(k2),
			NextCommitment: []string{g8DigestOfKey(k3)}, SigIndexes: []int{0}, Threshold: "1",
			Expected: "RESTART STATE + REBUILD CONVERGE + IDEMPOTENT", ActualHTTP: 200, Accepted: true})
	})

	t.Run("RELAY-WIRE-CONTRACT", func(t *testing.T) {
		// REPRODUCTION (PRE-CPDL-KERI-02-E1 finding candidate): the Cloud API
		// relay (cloud-api-go/internal/http/handlers/api_v2_projection.go
		// V2ControlEventIngress) forwards a FLATTENED payload:
		//   {aid, sequence_number, event_digest, previous_event_digest, ilk,
		//    keys, next_commitment, key_digest, subject_id}
		// with NO raw `event` bytes and NO `signatures`. The real verifier's
		// /v1/events/verify contract requires {aid, event, signatures, ...}.
		// POST the exact relay payload to the REAL verifier: it must be
		// rejected (no event to verify) -> the relay can never deliver a real
		// KERI event, so the authenticated-ingress production path fails
		// closed on every request.
		k0, k1 := g8NewKey(), g8NewKey()
		icpRaw := g8IcpRawB(k0, k1)
		aid := k0.qb64

		relayPayload := map[string]interface{}{
			"aid":                   aid,
			"sequence_number":       0,
			"event_digest":          digestOfRaw(icpRaw),
			"previous_event_digest": "",
			"ilk":                   "icp",
			"keys":                  []string{k0.qb64},
			"next_commitment":       []string{g8DigestOfKey(k1)},
			"key_digest":            g8DigestOfKey(k0),
			"subject_id":            aid,
		}
		b, _ := json.Marshal(relayPayload)
		resp, err := http.Post(base+"/v1/events/verify", "application/json", bytes.NewReader(b))
		if err != nil {
			t.Fatalf("relay payload POST: %v", err)
		}
		rb, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		var out map[string]interface{}
		_ = json.Unmarshal(rb, &out)
		t.Logf("RELAY-WIRE-CONTRACT: real verifier response to relay payload: HTTP %d body=%s", resp.StatusCode, string(rb))
		if resp.StatusCode == http.StatusOK {
			t.Fatalf("RELAY-WIRE-CONTRACT: relay payload was ACCEPTED by the real verifier (unexpected)")
		}
		// zero trusted-state mutation from the relay attempt
		if n := e1CountRows(t, db, "kel_events", aid); n != 0 {
			t.Fatalf("RELAY-WIRE-CONTRACT: kel_events=%d want 0", n)
		}
		if n := e1CountRows(t, db, "control_events", aid); n != 0 {
			t.Fatalf("RELAY-WIRE-CONTRACT: control_events=%d want 0", n)
		}
		e1Record(e1Fixture{Case: "RELAY-WIRE-CONTRACT", AID: aid, Seq: 0, Ilk: "icp",
			SAID: digestOfRaw(icpRaw), Prior: "", CurrentKeyDigest: g8DigestOfKey(k0),
			NextCommitment: []string{g8DigestOfKey(k1)}, SigIndexes: nil, Threshold: "1",
			Expected: "REAL VERIFIER MUST REJECT (no event/signatures in relay payload)",
			ActualHTTP: resp.StatusCode, ActualReason: e1Reason(out), Accepted: false})
	})

	_ = ctx
}

func e1CountRows(t *testing.T, db *sql.DB, table, aid string) int {
	t.Helper()
	var n int
	if err := db.QueryRow(fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE aid=?", table), aid).Scan(&n); err != nil {
		t.Fatalf("count %s: %v", table, err)
	}
	return n
}

// ---------------------------------------------------------------------------
// FAILURE INJECTION
// ---------------------------------------------------------------------------

type e1FailingSink struct{}

func (e1FailingSink) RecordVerified(ctx context.Context, events []controlstate.VerifiedControlEvent) error {
	return fmt.Errorf("injected sink failure")
}

func TestE1_FailureInjection(t *testing.T) {
	db := kelTestBootstrap(t)

	t.Run("FI-SINK-FAILURE-AFTER-VALID-KEL", func(t *testing.T) {
		// sink write failure after a valid KEL commit: the KEL keeps the event,
		// the derived state does NOT get written, and the request fails with
		// 500 DERIVED_STATE_WRITE_FAILED (no silent success). Retry/rebuild
		// converges the derived state (idempotent self-heal).
		apiBad, err := NewVerifierAPIWithSink(db, e1FailingSink{})
		if err != nil {
			t.Fatalf("api with failing sink: %v", err)
		}
		srv := httptest.NewServer(apiBad.Handler())
		defer srv.Close()

		k0, k1 := g8NewKey(), g8NewKey()
		icpRaw := g8IcpRawB(k0, k1)
		aid := k0.qb64
		code, out := e1PostVerify(t, srv.URL, aid, icpRaw, []Signature{k0.sign(icpRaw, 0)}, aid)
		if code != http.StatusInternalServerError || e1Reason(out) != "DERIVED_STATE_WRITE_FAILED" {
			t.Fatalf("FI-SINK: HTTP %d reason=%s (want 500 DERIVED_STATE_WRITE_FAILED)", code, e1Reason(out))
		}
		if n := e1CountRows(t, db, "kel_events", aid); n != 1 {
			t.Fatalf("FI-SINK: kel_events=%d want 1 (KEL commit is authoritative)", n)
		}
		if n := e1CountRows(t, db, "control_events", aid); n != 0 {
			t.Fatalf("FI-SINK: control_events=%d want 0 (sink failed)", n)
		}
		var csCount int
		_ = db.QueryRow("SELECT COUNT(*) FROM control_states WHERE subject_id=?", aid).Scan(&csCount)
		if csCount != 0 {
			t.Fatalf("FI-SINK: control_states=%d want 0", csCount)
		}
		// self-heal: rebuild from the authoritative KEL converges the derived state
		if err := RebuildDerivedControlState(context.Background(), db); err != nil {
			t.Fatalf("FI-SINK rebuild: %v", err)
		}
		if n := e1CountRows(t, db, "control_events", aid); n != 1 {
			t.Fatalf("FI-SINK post-rebuild: control_events=%d want 1", n)
		}
		t.Logf("FI-SINK PASS: KEL committed, request failed honestly (500), rebuild converged derived state")
	})

	t.Run("FI-DB-UNAVAILABLE", func(t *testing.T) {
		// DB unavailable: the verifier must fail closed at startup — it cannot
		// serve, and no partial state is created.
		badDSN := "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:1)/aegisdrive_rm2_test?parseTime=true"
		badDB, err := sql.Open("mysql", badDSN)
		if err != nil {
			t.Fatalf("open bad db: %v", err)
		}
		defer badDB.Close()
		if _, err := NewVerifierAPIWithSink(badDB, controlstate.NewSQLControlStateStore(badDB)); err == nil {
			t.Fatalf("FI-DB: NewVerifierAPIWithSink with unreachable DB must fail")
		} else {
			t.Logf("FI-DB PASS: startup fails closed: %v", err)
		}
	})

	t.Run("FI-PROJECTION-FAILURE", func(t *testing.T) {
		// projection failure after control-state persistence: the materializer
		// must surface the error (no silent success), control_states must stay
		// intact, and the projection must be rebuildable once the failure is
		// removed.
		k0, k1 := g8NewKey(), g8NewKey()
		icpRaw := g8IcpRawB(k0, k1)
		aid := k0.qb64
		api, err := NewVerifierAPIWithSink(db, controlstate.NewSQLControlStateStore(db))
		if err != nil {
			t.Fatalf("api: %v", err)
		}
		srv := httptest.NewServer(api.Handler())
		defer srv.Close()
		if code, _ := e1PostVerify(t, srv.URL, aid, icpRaw, []Signature{k0.sign(icpRaw, 0)}, aid); code != http.StatusOK {
			t.Fatalf("FI-PROJ setup icp: HTTP %d", code)
		}
		// make the projection table unavailable (rename; reversible)
		if _, err := db.Exec("RENAME TABLE governance_subject_projection TO governance_subject_projection_e1bak"); err != nil {
			t.Fatalf("FI-PROJ rename: %v", err)
		}
		restored := false
		defer func() {
			if !restored {
				_, _ = db.Exec("RENAME TABLE governance_subject_projection_e1bak TO governance_subject_projection")
			}
		}()
		_, merr := projection.NewGovernanceMaterializer(db).MaterializeAll(context.Background())
		if merr == nil {
			t.Fatalf("FI-PROJ: materialize must fail when projection table is unavailable")
		}
		// control_states (the KERI-derived authority downstream) is NOT affected
		var csSeq int64
		var csStatus string
		if err := db.QueryRow("SELECT sequence_number, status FROM control_states WHERE subject_id=?", aid).Scan(&csSeq, &csStatus); err != nil {
			t.Fatalf("FI-PROJ: read control_states: %v", err)
		}
		if csSeq != 0 || csStatus != "ACTIVE" {
			t.Fatalf("FI-PROJ: control_states damaged: seq=%d status=%s", csSeq, csStatus)
		}
		// restore + rebuild projection
		if _, err := db.Exec("RENAME TABLE governance_subject_projection_e1bak TO governance_subject_projection"); err != nil {
			t.Fatalf("FI-PROJ restore: %v", err)
		}
		restored = true
		if _, err := projection.NewGovernanceMaterializer(db).MaterializeAll(context.Background()); err != nil {
			t.Fatalf("FI-PROJ post-restore materialize: %v", err)
		}
		p := e1Snapshot(t, db, aid, aid)
		if p.Proj == nil || p.Proj.Status != "ACTIVE" || p.Proj.Seq != 0 {
			t.Fatalf("FI-PROJ: projection not rebuilt: %+v", p.Proj)
		}
		t.Logf("FI-PROJECTION PASS: error surfaced, control_states intact, projection rebuilt after restore")
	})
}
