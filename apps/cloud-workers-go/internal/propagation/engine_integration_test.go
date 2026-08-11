//go:build integration

// RM2-10 Bounded Cross-Domain Propagation engine real-DB integration tests
// against the REAL RM2 test MySQL (aegisdrive_rm2_test @127.0.0.1:33308).
//
// PRECONDITION: migration up93 must have been applied to the test DB (the
// acceptance driver tools/e2e_propagation_test.py runs TestUp93RealDB first,
// which resets + re-runs the full chain up1..up93 and seeds the default
// bounded matrix). These tests then assert the produced authoritative state:
//
//   - Gateway control fork  -> OTA/DK/V2X capability epochs all FROZEN (3
//     generated requirements) and a deterministic idempotency key;
//   - DK device compromise  -> ONLY the DK capability epoch FROZEN; an unrelated
//     OTA epoch stays ACTIVE (bounded blast radius);
//   - V2X malicious         -> ONLY the V2X trust lowers; unrelated OTA/DK
//     epochs stay ACTIVE;
//   - repeat event          -> second feed returns ALREADY_APPLIED and does not
//     re-execute (no second transition row / state unchanged).
//
// The engine itself performs NO direct UPDATE to authoritative domain tables —
// that invariant is locked by the unit test TestEngineSourceContainsNoDirectAuthoritativeUpdate.
package propagation

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"testing"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

const testDSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"

func propOpen(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("mysql", testDSN)
	if err != nil {
		t.Fatalf("open mysql: %v", err)
	}
	if err := db.Ping(); err != nil {
		t.Fatalf("mysql unreachable (ensure aegisdrive-rm2-mysql is up; run migration up93 first): %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

// propReset clears the tables the engine/executor write during this test so each
// case starts from a clean state. It does NOT drop/recreate schema.
func propReset(t *testing.T, db *sql.DB) {
	t.Helper()
	for _, tb := range []string{"domain_capability_epochs", "transition_requirements", "v2x_reputation"} {
		if _, err := db.Exec("DELETE FROM `" + tb + "`"); err != nil {
			t.Fatalf("clear %s: %v", tb, err)
		}
	}
}

// bindDigest mirrors transitionexec.digest64("binding", obj) so the seeded
// capability epoch matches the executor's lookup key.
func bindDigest(obj string) string {
	h := sha256.Sum256([]byte("binding|" + obj))
	return hex.EncodeToString(h[:])
}

// seedActiveCapability inserts an ACTIVE capability epoch for a binding.
func seedActiveCapability(t *testing.T, db *sql.DB, domain, object string, policy uint64) {
	t.Helper()
	now := uint64(time.Now().Unix())
	binding := bindDigest(object)
	id := bindDigest("seed-" + domain + "-" + object)
	if _, err := db.Exec(`INSERT INTO domain_capability_epochs
   (capability_epoch_id, domain_id, subject_id, binding_id, binding_epoch,
    domain_epoch, capability_type, organization_scope_root, vehicle_scope_root,
    ecu_scope_root, object_scope_root, action_scope_bitmap, maximum_operations,
    minimum_trust_tier, minimum_legitimacy_state, governance_projection_root,
    qualification_root, restriction_root, policy_epoch, valid_from, valid_until,
    status, chain_tx_hash)
VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		id, domain, binding, binding, 1, 1, domain+"_INSTALL",
		bindDigest("org-"+object), bindDigest("veh-"+object), bindDigest("ecu-"+object),
		bindDigest("obj-"+object), 0, 10, 1, "CLEAN",
		bindDigest("gov-"+object), bindDigest("qual-"+object), bindDigest("restr-"+object),
		policy, now-1000, now+100000, "ACTIVE", "0x0000000000000000000000000000000000000000000000000000000000000000"); err != nil {
		t.Fatalf("seed active capability %s/%s: %v", domain, object, err)
	}
}

// seedActiveV2X inserts an ACTIVE/trusted v2x_reputation row for an entity.
func seedActiveV2X(t *testing.T, db *sql.DB, entity string, score float64) {
	t.Helper()
	if _, err := db.Exec(`INSERT IGNORE INTO v2x_reputation
	(entity_id, score, level, service_status, event_count, positive_count,
	 negative_count, consecutive_rejected, last_update, identity_status)
VALUES (?, ?, 'HIGH', 'ACTIVE', 0, 0, 0, 0, NOW(), 'ACTIVE')`, entity, score); err != nil {
		t.Fatalf("seed v2x_reputation %s: %v", entity, err)
	}
}

// currentStatus returns the most-recent (non-superseded) epoch status for a binding.
func currentStatus(t *testing.T, db *sql.DB, binding string) string {
	t.Helper()
	var st string
	err := db.QueryRow(`SELECT status FROM domain_capability_epochs WHERE binding_id = ? AND status <> 'SUPERSEDED' ORDER BY valid_from DESC LIMIT 1`, binding).Scan(&st)
	if err != nil {
		t.Fatalf("read current status for binding %s: %v", binding, err)
	}
	return st
}

func v2xScore(t *testing.T, db *sql.DB, entity string) float64 {
	t.Helper()
	var s float64
	if err := db.QueryRow(`SELECT score FROM v2x_reputation WHERE entity_id = ?`, entity).Scan(&s); err != nil {
		t.Fatalf("read v2x_reputation %s: %v", entity, err)
	}
	return s
}

func reqCountForEvent(t *testing.T, db *sql.DB, eventID, targetDomain string) int {
	t.Helper()
	n := 0
	if err := db.QueryRow(`SELECT COUNT(*) FROM transition_requirements WHERE settlement_id = ? AND target_domain = ?`, eventID, targetDomain).Scan(&n); err != nil {
		t.Fatalf("count transition_requirements for %s/%s: %v", eventID, targetDomain, err)
	}
	return n
}

func TestPropagation_RealDB_GatewayFork_ThreeDomainFreeze(t *testing.T) {
	db := propOpen(t)
	propReset(t, db)
	eng := New(db)
	ctx := context.Background()
	subj := "gw-fork-1"
	for _, d := range []string{DomainOTA, DomainDK, DomainV2X} {
		seedActiveCapability(t, db, d, freezeObject(d, subj), 7)
	}
	ev := PropagationEvent{EventID: "ev-gw-fork-1", SourceDomain: DomainGateway, SourceEventType: EventControlFork, AffectedObjectID: subj, PolicyVersion: 7}
	res, err := eng.Propagate(ctx, ev)
	if err != nil {
		t.Fatalf("propagate gateway fork: %v", err)
	}
	if len(res) != 3 {
		t.Fatalf("gateway fork produced %d results, want 3", len(res))
	}
	for _, r := range res {
		if r.Status != "GENERATED" || r.TransitionType != TransitionFreezeDomain {
			t.Errorf("result %+v: want GENERATED/"+TransitionFreezeDomain, r)
		}
		if r.RequirementID == "" {
			t.Errorf("result %+v missing requirement id", r)
		}
	}
	// All three domains FROZEN, and one requirement row per domain.
	want := map[string]string{DomainOTA: "FROZEN", DomainDK: "FROZEN", DomainV2X: "FROZEN"}
	for d, wantSt := range want {
		if got := currentStatus(t, db, bindDigest(freezeObject(d, subj))); got != wantSt {
			t.Errorf("domain %s status = %q, want %q", d, got, wantSt)
		}
		if n := reqCountForEvent(t, db, ev.EventID, d); n != 1 {
			t.Errorf("domain %s requirement rows = %d, want 1", d, n)
		}
	}
}

func TestPropagation_RealDB_DKCompromise_OnlyDK(t *testing.T) {
	db := propOpen(t)
	propReset(t, db)
	eng := New(db)
	ctx := context.Background()
	subj := "dev-comp-1"
	seedActiveCapability(t, db, DomainDK, freezeObject(DomainDK, subj), 7)
	// An unrelated OTA subject must remain untouched by a DK compromise.
	other := "ota-other-1"
	seedActiveCapability(t, db, DomainOTA, freezeObject(DomainOTA, other), 7)
	ev := PropagationEvent{EventID: "ev-dk-comp-1", SourceDomain: DomainDK, SourceEventType: EventDeviceCompromise, AffectedObjectID: subj, PolicyVersion: 7}
	res, err := eng.Propagate(ctx, ev)
	if err != nil {
		t.Fatalf("propagate DK compromise: %v", err)
	}
	if len(res) != 1 {
		t.Fatalf("DK compromise produced %d results, want exactly 1 (bounded: unrelated OTA/V2X unaffected)", len(res))
	}
	if res[0].TargetDomain != DomainDK || res[0].TransitionType != TransitionFreezeDomain {
		t.Fatalf("DK compromise result = %+v, want DK/FREEZE only", res[0])
	}
	if got := currentStatus(t, db, bindDigest(freezeObject(DomainDK, subj))); got != "FROZEN" {
		t.Errorf("DK domain status = %q, want FROZEN", got)
	}
	// Unrelated OTA stays ACTIVE and receives NO requirement.
	if got := currentStatus(t, db, bindDigest(freezeObject(DomainOTA, other))); got != "ACTIVE" {
		t.Errorf("unrelated OTA status = %q, want ACTIVE (blast radius must be bounded)", got)
	}
	if n := reqCountForEvent(t, db, ev.EventID, DomainOTA); n != 0 {
		t.Errorf("unrelated OTA requirement rows = %d, want 0", n)
	}
}

func TestPropagation_RealDB_V2XMalicious_OnlyV2X(t *testing.T) {
	db := propOpen(t)
	propReset(t, db)
	eng := New(db)
	ctx := context.Background()
	mal := "v2x-mal-9"
	seedActiveV2X(t, db, mal, 80)
	// Unrelated OTA and DK epochs must be untouched.
	otaSubj := "ota-supplier-1"
	dkSubj := "dk-owner-1"
	seedActiveCapability(t, db, DomainOTA, freezeObject(DomainOTA, otaSubj), 7)
	seedActiveCapability(t, db, DomainDK, freezeObject(DomainDK, dkSubj), 7)
	ev := PropagationEvent{EventID: "ev-v2x-mal-1", SourceDomain: DomainV2X, SourceEventType: EventV2XMalicious, AffectedObjectID: mal, PolicyVersion: 7}
	res, err := eng.Propagate(ctx, ev)
	if err != nil {
		t.Fatalf("propagate V2X malicious: %v", err)
	}
	if len(res) != 1 {
		t.Fatalf("V2X malicious produced %d results, want exactly 1", len(res))
	}
	if res[0].TargetDomain != DomainV2X || res[0].TransitionType != TransitionLowerTrust {
		t.Fatalf("V2X malicious result = %+v, want V2X/LOWER_TRUST only", res[0])
	}
	if got := v2xScore(t, db, mal); got >= 70 {
		t.Errorf("V2X trust for malicious sender = %.0f, want lowered below the ACTIVE band (70)", got)
	}
	if got := currentStatus(t, db, bindDigest(freezeObject(DomainOTA, otaSubj))); got != "ACTIVE" {
		t.Errorf("unrelated OTA status = %q, want ACTIVE", got)
	}
	if got := currentStatus(t, db, bindDigest(freezeObject(DomainDK, dkSubj))); got != "ACTIVE" {
		t.Errorf("unrelated DK status = %q, want ACTIVE", got)
	}
}

func TestPropagation_RealDB_RepeatEvent_AlreadyApplied(t *testing.T) {
	db := propOpen(t)
	propReset(t, db)
	eng := New(db)
	ctx := context.Background()
	subj := "dev-repeat-1"
	seedActiveCapability(t, db, DomainDK, freezeObject(DomainDK, subj), 7)
	ev := PropagationEvent{EventID: "ev-repeat-dk-1", SourceDomain: DomainDK, SourceEventType: EventDeviceCompromise, AffectedObjectID: subj, PolicyVersion: 7}
	first, err := eng.Propagate(ctx, ev)
	if err != nil {
		t.Fatalf("first propagate: %v", err)
	}
	if len(first) != 1 || first[0].Status != "GENERATED" {
		t.Fatalf("first propagate result = %+v, want 1x GENERATED", first)
	}
	afterFirst := currentStatus(t, db, bindDigest(freezeObject(DomainDK, subj)))
	if afterFirst != "FROZEN" {
		t.Fatalf("after first propagate DK status = %q, want FROZEN", afterFirst)
	}
	// Re-feed the SAME event id -> must NOT re-execute (ALREADY_APPLIED) and the
	// authoritative state / requirement count must not change.
	second, err := eng.Propagate(ctx, ev)
	if err != nil {
		t.Fatalf("second propagate: %v", err)
	}
	if len(second) != 1 || second[0].Status != "ALREADY_APPLIED" {
		t.Fatalf("repeat event result = %+v, want 1x ALREADY_APPLIED", second)
	}
	if n := reqCountForEvent(t, db, ev.EventID, DomainDK); n != 1 {
		t.Fatalf("requirement rows after repeat = %d, want 1 (idempotent)", n)
	}
	if got := currentStatus(t, db, bindDigest(freezeObject(DomainDK, subj))); got != "FROZEN" {
		t.Errorf("DK status after repeat = %q, want FROZEN (must not regress)", got)
	}
}

// TestPropagation_RealDB_UnknownEvent_FailClosed asserts an event with no matrix
// row generates nothing and changes nothing (fail closed — never a universal
// reputation penalty).
func TestPropagation_RealDB_UnknownEvent_FailClosed(t *testing.T) {
	db := propOpen(t)
	propReset(t, db)
	eng := New(db)
	ctx := context.Background()
	ev := PropagationEvent{EventID: "ev-unknown-1", SourceDomain: DomainV2X, SourceEventType: "SOME_OTHER_EVENT", AffectedObjectID: "x", PolicyVersion: 7}
	res, err := eng.Propagate(ctx, ev)
	if err != nil {
		t.Fatalf("propagate unknown event: %v", err)
	}
	if len(res) != 0 {
		t.Fatalf("unknown event produced %d results, want 0 (fail closed)", len(res))
	}
}

func TestMain(m *testing.M) {
	// ensure table exists precondition is checked in each test via LoadRules /
	// explicit failures; this allows `go test -tags=integration ./internal/propagation/`
	// to run standalone after up93 is applied.
	fmt.Println("propagation integration: precondition = migration up93 applied (aegisdrive_rm2_test)")
	_ = context.Background
	m.Run()
}
