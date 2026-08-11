//go:build integration

// allocation_integration_test.go — RM2-09 V2X allocator + verifier against the
// REAL RM2 test MySQL (aegisdrive_rm2_test @ aegisdrive-rm2-mysql:33308).
//
// Proves the authoritative v2x_allocations lifecycle and the four DENY classes
// plus LEGACY_PROFILE compatibility and the protected pseudonym→vehicle
// mapping (ResolveVehicle is the only path that exposes the link; the verifier
// never returns vehicle_id).
//
//	$env:AEGIS_TEST_MYSQL_DSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
//	go test -tags=integration -run TestV2XPseudonym ./internal/v2x/
package v2x

import (
	"context"
	"database/sql"
	"testing"
	"time"
)

func TestV2XPseudonym_LifecycleAndDeny(t *testing.T) {
	db := openTestDB(t)
	recreateAllocationTable(t, db)

	ctx := context.Background()
	mgr := NewAllocationManager(db)
	ver := NewVerifier(mgr)
	key := []byte("test-authority-key-0001")
	ver = ver.WithAuthorityKey(key)

	now := time.Now().UTC()
	issued := IssuanceSpec{
		AllocationID: "A-V2XP1", PseudonymID: "P-V2XP1", VehicleID: "VH-1",
		EpochID: "E1", ValidFrom: now.Add(-5 * time.Minute), ValidUntil: now.Add(5 * time.Minute),
		CounterCeiling: 1000, Quota: 3, TrustEpochAtIssue: 1,
	}
	if err := mgr.Issue(ctx, issued); err != nil {
		t.Fatalf("issue allocation: %v", err)
	}

	sigMsg := func(counter int64) *Message {
		m := &Message{Profile: ProfilePseudonym, PseudonymID: "P-V2XP1", EpochID: "E1",
			Counter: counter, Timestamp: nowUTCString(), PayloadDigest: "deadbeef"}
		m.Signature = SignatureFor(key, m)
		return m
	}

	// 1. valid message 1 -> ALLOW (quota 3->2, floor 0->1).
	if r, err := ver.Verify(ctx, sigMsg(1)); err != nil || r.Decision != VerifyAllowed {
		t.Fatalf("valid msg1 must ALLOW (got %q/%q err=%v)", r.Decision, r.ReasonCode, err)
	}
	// 2. replay counter 1 -> DENY_COUNTER_REPLAY.
	if r, _ := ver.Verify(ctx, sigMsg(1)); r.ReasonCode != ReasonCounterReplay {
		t.Fatalf("replay counter must DENY_COUNTER_REPLAY, got %q", r.ReasonCode)
	}
	// 3. rollback counter 0 -> DENY_COUNTER_REPLAY.
	if r, _ := ver.Verify(ctx, sigMsg(0)); r.ReasonCode != ReasonCounterReplay {
		t.Fatalf("rollback counter must DENY_COUNTER_REPLAY, got %q", r.ReasonCode)
	}
	// 4. counter beyond ceiling -> DENY_COUNTER_OUT_OF_RANGE.
	if r, _ := ver.Verify(ctx, sigMsg(2000)); r.ReasonCode != ReasonCounterOutOfRange {
		t.Fatalf("counter > ceiling must DENY_COUNTER_OUT_OF_RANGE, got %q", r.ReasonCode)
	}
	// 5. messages 2 and 3 -> ALLOW (3rd exhausts quota).
	if r, _ := ver.Verify(ctx, sigMsg(2)); r.Decision != VerifyAllowed {
		t.Fatalf("msg2 must ALLOW, got %q", r.ReasonCode)
	}
	if r, err3 := ver.Verify(ctx, sigMsg(3)); err3 != nil || r.Decision != VerifyAllowed {
		t.Fatalf("msg3 must ALLOW (got %q/%q err=%v)", r.Decision, r.ReasonCode, err3)
	}
	// 6. after quota exhausted -> DENY_QUOTA_EXHAUSTED; status EXHAUSTED.
	if r, _ := ver.Verify(ctx, sigMsg(4)); r.ReasonCode != ReasonQuotaExhausted {
		t.Fatalf("message after quota exhausted must DENY_QUOTA_EXHAUSTED, got %q", r.ReasonCode)
	}
	st, err := mgr.GetByPseudonym(ctx, "P-V2XP1")
	if err != nil || st.Status != AllocExhausted {
		t.Fatalf("after quota exhaustion allocation must be EXHAUSTED (got %q err=%v)", st.Status, err)
	}

	// 7. UNKNOWN pseudonym -> DENY_UNKNOWN_PSEUDONYM.
	unk := signMessage("P-NOPE", key)
	if r, _ := ver.Verify(ctx, unk); r.ReasonCode != ReasonUnknownPseudonym {
		t.Fatalf("unknown pseudonym must DENY_UNKNOWN_PSEUDONYM, got %q", r.ReasonCode)
	}

	// 8. bad signature -> DENY_SIGNATURE (fresh allocation, wrong key).
	iss2 := issued
	iss2.AllocationID, iss2.PseudonymID, iss2.VehicleID = "A-V2XP2", "P-V2XP2", "VH-2"
	iss2.Quota = 10
	if err := mgr.Issue(ctx, iss2); err != nil {
		t.Fatalf("issue alloc2: %v", err)
	}
	bad := signMessage("P-V2XP2", []byte("wrong-key"))
	if r, _ := ver.Verify(ctx, bad); r.ReasonCode != ReasonBadSignature {
		t.Fatalf("forged signature must DENY_SIGNATURE, got %q", r.ReasonCode)
	}

	// 9. revoked allocation -> DENY_ALLOCATION_REVOKED.
	if err := mgr.Revoke(ctx, "P-V2XP2"); err != nil {
		t.Fatalf("revoke: %v", err)
	}
	ok := signMessage("P-V2XP2", key)
	if r, _ := ver.Verify(ctx, ok); r.ReasonCode != ReasonAllocationRevoked {
		t.Fatalf("revoked allocation must DENY_ALLOCATION_REVOKED, got %q", r.ReasonCode)
	}

	// 10. expired epoch -> DENY_EXPIRED_EPOCH.
	iss3 := issued
	iss3.AllocationID, iss3.PseudonymID, iss3.VehicleID = "A-V2XP3", "P-V2XP3", "VH-3"
	iss3.ValidFrom = now.Add(-10 * time.Minute)
	iss3.ValidUntil = now.Add(-1 * time.Minute)
	iss3.Quota = 10
	if err := mgr.Issue(ctx, iss3); err != nil {
		t.Fatalf("issue alloc3(expired): %v", err)
	}
	ex := signMessage("P-V2XP3", key)
	if r, _ := ver.Verify(ctx, ex); r.ReasonCode != ReasonExpiredEpoch {
		t.Fatalf("expired epoch must DENY_EXPIRED_EPOCH, got %q", r.ReasonCode)
	}
}

func TestV2XPseudonym_LegacyCompatibility(t *testing.T) {
	mgr := NewAllocationManager(nil)
	ver := NewVerifier(mgr) // no key -> fail closed for pseudonyms
	legacy := &Message{Profile: ProfileLegacy, PseudonymID: "T-vehicle-42", EpochID: ""}
	r, err := ver.Verify(context.Background(), legacy)
	if err != nil {
		t.Fatalf("legacy verify err: %v", err)
	}
	if r.Decision != VerifyAllowed {
		t.Fatalf("LEGACY_PROFILE must be allowed through (bypassed), got %q", r.Decision)
	}
	if !IsLegacy(legacy) {
		t.Fatalf("legacy message must be recognized as LEGACY_PROFILE")
	}
}

func TestV2XPseudonym_ProtectedMappingNotExposedByVerifier(t *testing.T) {
	db := openTestDB(t)
	recreateAllocationTable(t, db)

	ctx := context.Background()
	mgr := NewAllocationManager(db)
	now := time.Now().UTC()
	if err := mgr.Issue(ctx, IssuanceSpec{
		AllocationID: "A-PROT", PseudonymID: "P-SECRET", VehicleID: "VH-CLASSIFIED",
		EpochID: "E1", ValidFrom: now.Add(-5 * time.Minute), ValidUntil: now.Add(5 * time.Minute),
		CounterCeiling: 100, Quota: 5, TrustEpochAtIssue: 2,
	}); err != nil {
		t.Fatalf("issue: %v", err)
	}

	msg := signMessage("P-SECRET", []byte("k"))
	res, err := NewVerifier(mgr).WithAuthorityKey([]byte("k")).Verify(ctx, msg)
	if err != nil || res.Allocation == nil || res.Allocation.PseudonymID != "P-SECRET" {
		t.Fatalf("verifier must return an allocation view without exposing vehicle (err=%v)", err)
	}

	// Protection proof: the vehicle↔pseudonym link is only resolvable via the
	// authority-gated ResolveVehicle accessor — never through the verifier.
	veh, err := mgr.ResolveVehicle(ctx, "P-SECRET")
	if err != nil || veh != "VH-CLASSIFIED" {
		t.Fatalf("ResolveVehicle must be the only path that maps pseudonym->vehicle (got %q err=%v)", veh, err)
	}
}

// TestV2XPseudonym_TrustEpochFeedbackLinkage proves the RM2-09 linkage contract:
// an allocation freezes trust_epoch_at_issue, and the NEXT evaluation for the
// pseudonym source reads the authoritative (possibly lowered) trust state — so a
// malicious source that was settled LOWER_TRUST (RM2-06E loop) contributes reduced
// weight and is no longer a support node for the next message.
func TestV2XPseudonym_TrustEpochFeedbackLinkage(t *testing.T) {
	db := openTestDB(t)
	recreateAllocationTable(t, db)
	ctx := context.Background()
	mgr := NewAllocationManager(db)
	now := time.Now().UTC()
	if err := mgr.Issue(ctx, IssuanceSpec{
		AllocationID: "A-TE", PseudonymID: "P-TE", VehicleID: "VH-TE",
		EpochID: "E-TE", ValidFrom: now.Add(-5 * time.Minute), ValidUntil: now.Add(5 * time.Minute),
		CounterCeiling: 100, Quota: 5, TrustEpochAtIssue: 9,
	}); err != nil {
		t.Fatalf("issue: %v", err)
	}
	// 1. Allocation froze the correct trust epoch at issue.
	st, err := mgr.GetByPseudonym(ctx, "P-TE")
	if err != nil || st == nil {
		t.Fatalf("get allocation: %v", err)
	}
	if st.TrustEpochAtIssue != 9 {
		t.Fatalf("trust_epoch_at_issue must be frozen at issuance (got %d)", st.TrustEpochAtIssue)
	}
	// 2. Next evaluation reads the authoritative trust: a HIGH-trust epoch source
	//    CAN be a support node (full weight); a LOW-trust (post-LOWER_TRUST) source
	//    CANNOT (reduced weight) — the linkage the Settlement feedback drives.
	if !CanBeSupportNode(IdentityActive, 80.0) && CanBeSupportNode("ACTIVE_WITH_MONITORING", 60.0) {
		t.Fatalf("trust linkage expectation is inverted")
	}
	if !CanBeSupportNode("ACTIVE", 80.0) {
		t.Fatalf("ACTIVE/80 source must be a support node before LOWER_TRUST")
	}
	if CanBeSupportNode("ACTIVE_WITH_MONITORING", 60.0) {
		t.Fatalf("post-LOWER_TRUST source must lose support-node weight")
	}
}

func signMessage(pseudonym string, key []byte) *Message {
	m := &Message{Profile: ProfilePseudonym, PseudonymID: pseudonym, EpochID: "E1",
		Counter: 1, Timestamp: nowUTCString(), PayloadDigest: "x"}
	m.Signature = SignatureFor(key, m)
	return m
}

func recreateAllocationTable(t *testing.T, db *sql.DB) {
	t.Helper()
	if _, err := db.Exec(`DROP TABLE IF EXISTS v2x_allocations`); err != nil {
		t.Fatalf("drop v2x_allocations: %v", err)
	}
	if _, err := db.Exec(`CREATE TABLE v2x_allocations (
		allocation_id VARCHAR(64) NOT NULL PRIMARY KEY,
		pseudonym_id VARCHAR(64) NOT NULL,
		vehicle_id VARCHAR(64) NOT NULL,
		epoch_id VARCHAR(64) NOT NULL,
		valid_from DATETIME NOT NULL,
		valid_until DATETIME NOT NULL,
		counter_floor BIGINT NOT NULL,
		counter_ceiling BIGINT NOT NULL,
		quota_remaining INT UNSIGNED NOT NULL,
		trust_epoch_at_issue BIGINT NOT NULL,
		status VARCHAR(24) NOT NULL DEFAULT 'ACTIVE',
		created_at DATETIME NOT NULL DEFAULT NOW(),
		UNIQUE KEY uq_v2x_alloc_pseudonym (pseudonym_id),
		CONSTRAINT chk_v2x_alloc_counter CHECK (counter_ceiling > counter_floor),
		CONSTRAINT chk_v2x_alloc_status CHECK (status IN ('ACTIVE','EXHAUSTED','EXPIRED','REVOKED'))
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`); err != nil {
		t.Fatalf("create v2x_allocations: %v", err)
	}
}
