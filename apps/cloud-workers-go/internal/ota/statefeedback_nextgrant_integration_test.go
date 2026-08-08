//go:build integration

// P0-4 (task t_19fe16868073a) production OTA next-grant State feedback test.
//
// Drives the SAME production orchestrator (internal/ota.E2EOrchestrator) with
// the REAL TransitionExecutor (internal/transitionexec) bound, against the
// isolated real MySQL (aegisdrive_rm2_test @127.0.0.1:33308).
//
// Proves "下一次 OTA Grant 请求 → AuthorityRuntime 读新状态 → DENY" (D8 ⑩):
//  1. An ACTIVE OTA capability for a vehicle => next authorize() ALLOWS.
//  2. A prior settlement (through the production executor) persists a SUSPENDED
//     new capability epoch for the same binding.
//  3. The NEXT authorize() for that vehicle re-reads the persisted state and
//     DENIES (fail-closed) — the reverse-influence loop is real, not cosmetic.
package ota

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"testing"

	"aegisdrive/cloud-workers-go/internal/transitionexec"
	"aegisdrive/evidencev29"
)

// TestOTAStateFeedbackNextGrantDeny is the P0-4 OTA proof-case at the production
// authorize call-site with the REAL executor + REAL MySQL.
func TestOTAStateFeedbackNextGrantDeny(t *testing.T) {
	db := openE2EDB(t)
	resetAuthoritativeTables(t, db)
	ctx := context.Background()

	vehicle := hexID("p04-vehicle", "v1")
	binding := hexID("p04-binding", "gw1")
	// bindingKey reproduces the executor's deterministic binding digest so the
	// ACTIVE seed and SUSPENDED transition share the same binding key.
	keyObj := sha256Hex("binding", binding)

	// Seed an ACTIVE capability for the vehicle, keyed so the production
	// executor's SUSPEND transition (which retires by binding_id) supersedes it.
	seedCapability(t, db, "ota", vehicle, keyObj, "ACTIVE", 1000)

	orch := NewE2EOrchestrator(transitionexec.New(db), db)

	cfg := E2EConfig{
		OperationID:      hexID("p04-op", "first"),
		ReleaseID:        hexID("p04-release", "r1"),
		CampaignID:       hexID("p04-campaign", "c1"),
		VehicleID:        vehicle,
		GatewayBindingID: binding,
		ManifestHash:     hexID("p04-manifest", "m1"),
		PackageSHA256:    hexID("p04-manifest", "m1"),
		ExpectedPostState: hexID("p04-post", "ok"),
		IssueTime:        1_900_000_500,
		PolicyVersion:    7,
	}

	// 1) While the capability is ACTIVE, the NEXT authorize() is permitted.
	if _, err := orch.authorize(ctx, cfg); err != nil {
		t.Fatalf("next authorize() should ALLOW with an ACTIVE capability, got error: %v", err)
	}

	// 2) A prior adverse settlement drives the production executor to persist a
	//    SUSPENDED capability for the same binding (write side).
	exec := transitionexec.New(db)
	plan := evidencev29.CapabilityTransitionPlan{
		AffectedDomain:        "ota",
		AffectedObjectID:      binding,
		CapabilityType:        "SUSPEND_CAPABILITY",
		PolicyVersion:         1,
		GovernanceProposalRef: "gp-p04-ota",
	}
	if _, err := exec.SuspendOrRestrictCapability(ctx, plan); err != nil {
		t.Fatalf("production executor suspend capability: %v", err)
	}

	// 3) The NEXT authorize() for the same vehicle MUST now read the persisted
	//    SUSPENDED state and DENY (fail-closed). No permit is issued.
	if _, err := orch.authorize(ctx, cfg); err == nil {
		t.Fatalf("next authorize() must DENY after OTA capability SUSPENDED (P0-4), got no error")
	}
}


// sha256Hex is the deterministic 64-hex digest over parts (EXACTLY the same
// algorithm as the production transitionexec.digest64 / statefeedback.bindingKey),
// separated by '|'. It lets the test seed an authoritative binding_id that the
// production SUSPEND transition retires and the reader resolves.
func sha256Hex(parts ...string) string {
	joined := ""
	for i, pk := range parts {
		if i > 0 {
			joined += "|"
		}
		joined += pk
	}
	h := sha256.Sum256([]byte(joined))
	return hex.EncodeToString(h[:])
}

// resetAuthoritativeTables clears the P0-3 authoritative state tables so a test
// starts from a deterministic empty namespace.
func resetAuthoritativeTables(t *testing.T, db *sql.DB) {
	t.Helper()
	for _, tb := range []string{"domain_capability_epochs", "domain_use_key_epochs", "digital_key_lease", "digital_key_grant"} {
		if _, err := db.Exec("DELETE FROM `" + tb + "`"); err != nil {
			t.Fatalf("clear %s: %v", tb, err)
		}
	}
}

// seedCapability inserts one capability epoch row for the binding (subject_id =
// raw subject, binding_id = binding-derived digest as the executor writes it).
func seedCapability(t *testing.T, db *sql.DB, domain, subject, bindingKey, status string, validFrom uint64) {
	t.Helper()
	epochID := sha256Hex("seed-cap-", bindingKey, status)
	if _, err := db.Exec(`INSERT INTO domain_capability_epochs
   (capability_epoch_id, domain_id, subject_id, binding_id, binding_epoch,
    domain_epoch, capability_type, organization_scope_root, vehicle_scope_root,
    ecu_scope_root, object_scope_root, action_scope_bitmap, maximum_operations,
    minimum_trust_tier, minimum_legitimacy_state, governance_projection_root,
    qualification_root, restriction_root, policy_epoch, valid_from, valid_until,
    status, chain_tx_hash)
VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		epochID, domain, subject, bindingKey, 1, 1, "OTA_INSTALL",
		sha256Hex("org-"+bindingKey), sha256Hex("veh-"+bindingKey), sha256Hex("ecu-"+bindingKey),
		sha256Hex("obj-"+bindingKey), 0, 10, 1, "CLEAN",
		sha256Hex("gov-"+bindingKey), sha256Hex("qual-"+bindingKey), sha256Hex("restr-"+bindingKey),
		7, validFrom, validFrom+1000000000, status, "0x0000000000000000000000000000000000000000000000000000000000000000"); err != nil {
		t.Fatalf("seedCapability(%s): %v", status, err)
	}
}
