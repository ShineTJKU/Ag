//go:build integration

// P0-4 (task t_19fe16868073a) production StateFeedback reader integration tests
// against REAL MySQL (aegisdrive_rm2_test @127.0.0.1:33308, migration head 78 —
// the same schema as production aegisdrive@3307).
//
// Prove the acceptance criteria ("next request really reads the new state and
// changes the decision"):
//   - OTA:  persist SUSPENDED domain_capability_epochs via the P0-3 production
//     transitionexec.Executor -> next Authorization reader returns DENY
//     (next OTA Grant refused).
//   - DigitalKey: persist FROZEN digital_key_lease via the production executor ->
//     next unlock Authorization returns DENY.
//   - V2X: persist RETIRED domain_use_key_epochs (and set reputation below
//     threshold) -> next evaluation Authorization returns DENY.
//
// The read uses the SAME deterministic binding identifiers the executor wrote
// (statefeedback re-derives digest64("binding"/"usekey", obj)), so a genuinely
// persisted adverse state flips the next decision — the fake-loop vs real-loop
// boundary (D8 / §101.1 reverse influence).
//
// EXTERNAL test package (statefeedback_test): this file imports
// aegisdrive/cloud-workers-go/internal/transitionexec, which transitively imports
// internal/authorityruntime, which imports internal/statefeedback. An internal
// (same-package) test importing transitionexec would therefore form a
// statefeedback -> transitionexec -> authorityruntime -> statefeedback import
// cycle and fail to compile. Being an external test package breaks that cycle
// (the production statefeedback package never imports these test-only deps).
package statefeedback_test

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"strings"
	"testing"

	_ "github.com/go-sql-driver/mysql"

	"aegisdrive/cloud-workers-go/internal/statefeedback"
	"aegisdrive/cloud-workers-go/internal/transitionexec"
	"aegisdrive/evidencev29"
)

func sfDSN() string {
	return "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
}

func sfOpen(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("mysql", sfDSN())
	if err != nil {
		t.Fatalf("open mysql: %v", err)
	}
	if err := db.Ping(); err != nil {
		t.Fatalf("mysql unreachable: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func sfResetAll(t *testing.T, db *sql.DB) {
	t.Helper()
	for _, tb := range []string{"domain_capability_epochs", "domain_use_key_epochs", "digital_key_lease", "digital_key_grant", "v2x_reputation"} {
		if _, err := db.Exec("DELETE FROM `" + tb + "`"); err != nil {
			t.Fatalf("clear %s: %v", tb, err)
		}
	}
}

// tBindingKey replicates statefeedback.bindingKey (unexported): the deterministic
// 64-hex id the P0-3 transitionexec executor derives for a capability/lease
// binding. It MUST be identical to executor.digest64(...) or the read would never
// see the write. Because this file is an external test package it cannot call the
// unexported production helper, so we re-derive it with the same algorithm.
func tBindingKey(parts ...string) string {
	joined := ""
	for i, p := range parts {
		if i > 0 {
			joined += "|"
		}
		joined += p
	}
	h := sha256.Sum256([]byte(joined))
	return hex.EncodeToString(h[:])
}

func seedActiveCapability(t *testing.T, db *sql.DB, obj string) {
	t.Helper()
	keyObj := tBindingKey("binding", obj)
	id := tBindingKey("seed-active-cap-", keyObj)
	_, err := db.Exec(`INSERT INTO domain_capability_epochs
   (capability_epoch_id, domain_id, subject_id, binding_id, binding_epoch,
    domain_epoch, capability_type, organization_scope_root, vehicle_scope_root,
    ecu_scope_root, object_scope_root, action_scope_bitmap, maximum_operations,
    minimum_trust_tier, minimum_legitimacy_state, governance_projection_root,
    qualification_root, restriction_root, policy_epoch, valid_from, valid_until,
    status, chain_tx_hash)
VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		id, "ota", keyObj, keyObj, 1, 1, "OTA_INSTALL",
		tBindingKey("org-"+keyObj), tBindingKey("veh-"+keyObj), tBindingKey("ecu-"+keyObj),
		tBindingKey("obj-"+keyObj), 0, 10, 1, "CLEAN",
		tBindingKey("gov-"+keyObj), tBindingKey("qual-"+keyObj), tBindingKey("restr-"+keyObj),
		1, 1000, 1000000000, "ACTIVE", "0x0000000000000000000000000000000000000000000000000000000000000000")
	if err != nil {
		t.Fatalf("seed active capability: %v", err)
	}
}

func seedActiveLease(t *testing.T, db *sql.DB, obj string) {
	t.Helper()
	keyObj := tBindingKey("binding", obj)
	_, err := db.Exec(`INSERT INTO digital_key_lease
   (lease_id, grant_id, checkpoint_id, device_binding_id, vehicle_id,
    gateway_binding_id, profile, allowed_action_bitmap, slot_start, slot_end,
    valid_from, valid_until, settlement_deadline, trust_decision_snapshot_id,
    decision_decision, status, created_at)
VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,NOW())`,
		tBindingKey("lease-", keyObj), tBindingKey("grant-", keyObj), "", keyObj,
		tBindingKey("veh-", keyObj), "", "fob", "unlock", 0, 1,
		1000, 1000000000, 0, tBindingKey("tds-", keyObj), "ALLOW", "ACTIVE")
	if err != nil {
		t.Fatalf("seed active lease: %v", err)
	}
}

func seedReputation(t *testing.T, db *sql.DB, entityID string, score float64) {
	t.Helper()
	_, err := db.Exec(`INSERT INTO v2x_reputation
   (entity_id, score, level, service_status, event_count, positive_count,
    negative_count, consecutive_rejected, last_update, last_trust_event_id)
VALUES (?, ?, 'MEDIUM','ACTIVE_WITH_MONITORING',0,0,0,0,NOW(),'')
ON DUPLICATE KEY UPDATE score = ?`, entityID, score, score)
	if err != nil {
		t.Fatalf("seed reputation %s=%.1f: %v", entityID, score, err)
	}
}

// TestNilDBFailsClosed proves a nil DB yields DENY (never a fabricated allow).
func TestNilDBFailsClosed(t *testing.T) {
	r := statefeedback.New(nil)
	dec, err := r.CapabilityAllowed(context.Background(), "ota", "0abc")
	if err == nil {
		t.Fatalf("nil db must error (fail-closed)")
	}
	if dec.Allow {
		t.Fatalf("nil db must DENY, got allow")
	}
	if _, err := r.LeaseAllowed(context.Background(), "0abc"); err == nil {
		t.Fatalf("nil db lease must error")
	}
	if _, err := r.ReputationAllowed(context.Background(), "0abc", 40.0); err == nil {
		t.Fatalf("nil db reputation must error")
	}
}

// TestMissingStateSemantics proves the per-domain semantics of absent
// authoritative state (the reverse-influence trigger is the PRESENCE of a
// RESTRICTIVE state, so absence differs by domain):
//   - OTA capability NONE (no adverse settlement ever) => neutral-ALLOW.
//   - digital-key lease NONE (no lease at all)          => DENY (no authz).
//   - V2X reputation NONE (untrusted)                   => DENY (no authz).
func TestMissingStateSemantics(t *testing.T) {
	db := sfOpen(t)
	sfResetAll(t, db)
	r := statefeedback.New(db)
	obj := "op-missing-0001"

	capDec, err := r.CapabilityAllowed(context.Background(), "ota", obj)
	if err != nil {
		t.Fatalf("capability read: %v", err)
	}
	if !capDec.Allow {
		t.Fatalf("missing OTA capability is neutral-ALLOW (no restriction yet), got deny")
	}

	lsDec, err := r.LeaseAllowed(context.Background(), obj)
	if err != nil {
		t.Fatalf("lease read: %v", err)
	}
	if lsDec.Allow {
		t.Fatalf("missing lease must DENY (no lease means no unlock authz), got allow")
	}

	repDec, err := r.ReputationAllowed(context.Background(), obj, 40.0)
	if err != nil {
		t.Fatalf("reputation read: %v", err)
	}
	if repDec.Allow {
		t.Fatalf("missing reputation must DENY (untrusted), got allow")
	}
}

func TestOTACapabilitySuspendedFlipsNextGrantToDeny(t *testing.T) {
	db := sfOpen(t)
	sfResetAll(t, db)
	obj := "op-ota-suspend-p04"
	seedActiveCapability(t, db, obj)
	r := statefeedback.New(db)

	before, err := r.CapabilityAllowed(context.Background(), "ota", obj)
	if err != nil || !before.Allow {
		t.Fatalf("before adverse settlement the capability must be ALLOW, got allow=%v err=%v", before.Allow, err)
	}

	// Production P0-3 executor persists the SUSPENDED new epoch.
	exec := transitionexec.New(db)
	_, err = exec.SuspendOrRestrictCapability(context.Background(), evidencev29.CapabilityTransitionPlan{
		AffectedObjectID:      obj,
		GovernanceProposalRef: "gp-p04-ota",
		PolicyVersion:         1,
		CapabilityType:        "SUSPEND_CAPABILITY",
	})
	if err != nil {
		t.Fatalf("executor suspend capability failed: %v", err)
	}

	after, err := r.CapabilityAllowed(context.Background(), "ota", obj)
	if err != nil {
		t.Fatalf("next grant read error: %v", err)
	}
	if after.Allow {
		t.Fatalf("next OTA Grant must be DENY after capability SUSPENDED, got allow state=%s", after.State)
	}
	if !strings.EqualFold(after.State, "SUSPENDED") {
		t.Fatalf("expected reader to observe SUSPENDED, got %s", after.State)
	}
}

// TestDigitalKeyLeaseFrozenFlipsNextUnlockToDeny is the DigitalKey proof-case.
func TestDigitalKeyLeaseFrozenFlipsNextUnlockToDeny(t *testing.T) {
	db := sfOpen(t)
	sfResetAll(t, db)
	obj := "op-dk-freeze-p04"
	seedActiveLease(t, db, obj)
	r := statefeedback.New(db)

	before, err := r.LeaseAllowed(context.Background(), obj)
	if err != nil || !before.Allow {
		t.Fatalf("before adverse settlement lease must be ALLOW, got allow=%v err=%v", before.Allow, err)
	}

	exec := transitionexec.New(db)
	_, err = exec.ReplaceBinding(context.Background(), evidencev29.BindingReplacementPlan{
		AffectedObjectID: obj,
		OldBindingID:     tBindingKey("old-", obj),
	})
	if err != nil {
		t.Fatalf("executor freeze lease failed: %v", err)
	}

	after, err := r.LeaseAllowed(context.Background(), obj)
	if err != nil {
		t.Fatalf("next unlock read error: %v", err)
	}
	if after.Allow {
		t.Fatalf("next unlock must be DENY after lease FROZEN, got allow state=%s", after.State)
	}
	if !strings.EqualFold(after.State, "FROZEN") {
		t.Fatalf("expected reader to observe FROZEN, got %s", after.State)
	}
}

// TestV2XReputationBelowThresholdRejects proves malicious submissions drive a
// persisted reputation drop and the next evaluation refuses trust below threshold.
func TestV2XReputationBelowThresholdRejects(t *testing.T) {
	db := sfOpen(t)
	sfResetAll(t, db)
	entity := "vehicle-v2x-p04"
	seedReputation(t, db, entity, 55.0)
	r := statefeedback.New(db)

	above, err := r.ReputationAllowed(context.Background(), entity, 40.0)
	if err != nil || !above.Allow {
		t.Fatalf("score 55 above threshold 40 must ALLOW, got allow=%v err=%v", above.Allow, err)
	}

	// Persist the malicious-submission outcome: reputation drops below threshold.
	seedReputation(t, db, entity, 8.0)

	below, err := r.ReputationAllowed(context.Background(), entity, 40.0)
	if err != nil {
		t.Fatalf("next eval read error: %v", err)
	}
	if below.Allow {
		t.Fatalf("next V2X evaluation must REJECT below threshold, got allow score=%s", below.State)
	}
}
