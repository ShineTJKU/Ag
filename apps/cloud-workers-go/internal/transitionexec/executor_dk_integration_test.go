//go:build integration

// DigitalKey / V2X executor SQL-validity integration tests. These back the
// P0-3 detailed three-domain design (DK lease freeze -> next unlock DENY;
// use-key rotation) so a latent SQL bug cannot surface later in P0-9/P0-10.
package transitionexec

import (
	"context"
	"testing"
	"time"

	"aegisdrive/evidencev29"
)

// TestTransitionExecutor_DigitalKey_LeaseFrozen proves ReplaceBinding persists
// the adverse digital-key change: an ACTIVE lease for the device becomes FROZEN
// so the next unlock Authorization reads the frozen lease (P0-4).
func TestTransitionExecutor_DigitalKey_LeaseFrozen(t *testing.T) {
	ctx := context.Background()
	db := txOpen(t)
	if _, err := db.Exec("DELETE FROM digital_key_lease"); err != nil {
		t.Fatalf("clear digital_key_lease: %v", err)
	}
	if _, err := db.Exec("DELETE FROM digital_key_grant"); err != nil {
		t.Fatalf("clear digital_key_grant: %v", err)
	}

	device := digest64("dkdev", "device-p03-b")
	bindKey := digest64("binding", device) // the executor's derived device-binding key
	grant := digest64("grant-1")
	nowT := time.Now()
	now := uint64(nowT.Unix())
	// seed an ACTIVE lease for the device (all NOT NULL columns supplied).
	if _, err := db.Exec(`INSERT INTO digital_key_lease
   (lease_id, grant_id, checkpoint_id, device_binding_id, vehicle_id,
    gateway_binding_id, profile, allowed_action_bitmap, slot_start, slot_end,
    valid_from, valid_until, settlement_deadline, trust_decision_snapshot_id,
    decision_decision, status, created_at)
VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,NOW())`,
		digest64("lease-id", device), grant, "", bindKey, digest64("vehicle", device), "",
		"SOFTWARE_BOUNDED", "", 0, 0, uint64(now), uint64(now)+1000, 0,
		digest64("tdsnap", "1"), "ALLOW", "ACTIVE"); err != nil {
		t.Fatalf("seed lease: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO digital_key_grant
   (grant_id, vehicle_id, owner_id, grantee_device_id, profile,
    allowed_action_bitmap, valid_from, valid_until, status, created_at)
VALUES (?,?,?,?,?,?,?,?,?,NOW())`,
		grant, digest64("vehicle", device), "owner-1", bindKey, "SOFTWARE_BOUNDED",
		"", nowT, nowT.Add(1000*time.Second), "ACTIVE"); err != nil {
		t.Fatalf("seed grant: %v", err)
	}

	exec := New(db)
	res, err := exec.ReplaceBinding(ctx, evidencev29.BindingReplacementPlan{
		AffectedDomain:   "DIGITAL_KEY",
		AffectedObjectID: device,
		OldBindingID:     "old-binding",
		PolicyVersion:    7,
	})
	if err != nil {
		t.Fatalf("ReplaceBinding: %v", err)
	}
	if res.NewBindingStatus != "FROZEN" {
		t.Fatalf("expected FROZEN binding result, got %q", res.NewBindingStatus)
	}
	var leaseStatus string
	if err := db.QueryRowContext(ctx, `SELECT status FROM digital_key_lease WHERE device_binding_id=?`, bindKey).Scan(&leaseStatus); err != nil {
		t.Fatalf("re-read lease: %v", err)
	}
	if leaseStatus != "FROZEN" {
		t.Fatalf("lease must be FROZEN after adverse digital-key settlement, got %q", leaseStatus)
	}
}
