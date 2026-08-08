//go:build integration

package transitionexec

import (
	"context"
	"testing"
	"time"

	"aegisdrive/evidencev29"
)

// TestTransitionExecutor_V2X_RotateUseKey proves the V2X use-key rotation path
// persists a new ACTIVE domain_use_key_epochs row and retires the old one
// (reputation/pseudonym rotation leg of the three-domain closed loop).
func TestTransitionExecutor_V2X_RotateUseKey(t *testing.T) {
	ctx := context.Background()
	db := txOpen(t)
	if _, err := db.Exec("DELETE FROM domain_use_key_epochs"); err != nil {
		t.Fatalf("clear domain_use_key_epochs: %v", err)
	}
	sender := digest64("v2xsender", "sender-p03-c")
	bindKey := digest64("usekey", sender) // the executor's stored binding key for the sender
	capEpoch := digest64("cap", "cap-p03-c")
	oldEpoch := digest64("seed-usekey", sender)
	now := uint64(time.Now().Unix())
	if _, err := db.Exec(`INSERT INTO domain_use_key_epochs
   (use_key_epoch_id, domain_id, binding_id, capability_epoch_id, key_purpose,
    public_key_hash, algorithm_id, next_epoch_commitment, valid_from, valid_until,
    status, chain_tx_hash)
VALUES (?,?,?,?,?,?,?,?,?,?,?,?)`,
		oldEpoch, "v2x", bindKey, capEpoch, "SIGNING",
		digest64("pk", "old"), 1, digest64("next", "old"), now-1000, now+100000,
		"ACTIVE", "0x0000000000000000000000000000000000000000000000000000000000000000"); err != nil {
		t.Fatalf("seed use-key epoch: %v", err)
	}
	exec := New(db)
	res, err := exec.RotateUseKey(ctx, evidencev29.UseKeyRotationPlan{
		AffectedDomain:    "V2X",
		AffectedObjectID:  sender,
		CapabilityEpochID: capEpoch,
		OldUseKeyEpochID:  oldEpoch,
		PolicyVersion:     7,
	})
	if err != nil {
		t.Fatalf("RotateUseKey: %v", err)
	}
	if res.NewUseKeyEpochID == "" {
		t.Fatalf("expected a new use-key epoch id")
	}
	if res.NewUseKeyEpochStatus != "ACTIVE" {
		t.Fatalf("expected new epoch ACTIVE, got %q", res.NewUseKeyEpochStatus)
	}
	// old epoch retired
	var oldStatus string
	if err := db.QueryRowContext(ctx, `SELECT status FROM domain_use_key_epochs WHERE use_key_epoch_id=?`, oldEpoch).Scan(&oldStatus); err != nil {
		t.Fatalf("re-read old epoch: %v", err)
	}
	if oldStatus != "RETIRED" {
		t.Fatalf("old use-key epoch must be RETIRED, got %q", oldStatus)
	}
	// exactly one ACTIVE remains for the sender
	var n int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM domain_use_key_epochs WHERE binding_id=? AND status='ACTIVE'`, bindKey).Scan(&n); err != nil {
		t.Fatalf("count active: %v", err)
	}
	if n != 1 {
		t.Fatalf("expected exactly 1 ACTIVE use-key epoch for sender, got %d", n)
	}
}
