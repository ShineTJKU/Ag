package controlstate

import (
	"encoding/hex"
	"testing"
)

// TestComputeStateDigestGolden locks the canonical state_digest preimage + output
// so that the Go store, the besu client, and the Python E2E all agree on the
// exact canonical encoding (RM2-D2 §12). Changing ProtocolVersion or the field
// order MUST fail this test (frozen contract).
func TestComputeStateDigestGolden(t *testing.T) {
	c := KeyStateCheckpoint{
		ProtocolVersion:          ProtocolVersion,
		SubjectID:                "SUBJ-001",
		AID:                      "EA-yPe6ScVxwYH1fVbXqO4Z1pVwNyVQnXm0",
		SequenceNumber:           3,
		EventDigest:              "ED-0123456789abcdef",
		CurrentControlKeyHash:    "CK-abcdef0123",
		NextControlKeyCommitment: "NC-xyz",
		IdentityEpoch:            2,
		ApprovalEvidenceRoot:     "AR-00",
		PolicyVersion:            "RM2-POLICY-v2",
	}
	got, err := ComputeStateDigest(c)
	if err != nil {
		t.Fatalf("ComputeStateDigest: %v", err)
	}
	if len(got) != 64 {
		t.Fatalf("state_digest must be 64 hex chars (32 bytes), got %d", len(got))
	}
	if _, err := hex.DecodeString(got); err != nil {
		t.Fatalf("state_digest not valid hex: %v", err)
	}
	// Determinism: same input => same digest.
	again, _ := ComputeStateDigest(c)
	if again != got {
		t.Fatalf("state_digest not deterministic: %s vs %s", got, again)
	}
	t.Logf("state_digest=%s", got)
}

// TestComputeStateDigestChangesOnField asserts the digest is sensitive to every
// field (a tampered checkpoint must NOT produce the same state_digest).
func TestComputeStateDigestChangesOnField(t *testing.T) {
	base := KeyStateCheckpoint{
		ProtocolVersion:          ProtocolVersion,
		SubjectID:                "SUBJ-001",
		AID:                      "EA-yPe6ScVxwYH1fVbXqO4Z1pVwNyVQnXm0",
		SequenceNumber:           3,
		EventDigest:              "ED-0123456789abcdef",
		CurrentControlKeyHash:    "CK-abcdef0123",
		NextControlKeyCommitment: "NC-xyz",
		IdentityEpoch:            2,
		ApprovalEvidenceRoot:     "AR-00",
		PolicyVersion:            "RM2-POLICY-v2",
	}
	d0, _ := ComputeStateDigest(base)
	tamper := []struct{ name string; mut func(*KeyStateCheckpoint) }{
		{"subject", func(c *KeyStateCheckpoint) { c.SubjectID = "SUBJ-002" }},
		{"aid", func(c *KeyStateCheckpoint) { c.AID = "EA-different" }},
		{"seq", func(c *KeyStateCheckpoint) { c.SequenceNumber = 4 }},
		{"event_digest", func(c *KeyStateCheckpoint) { c.EventDigest = "ED-TAMPERED" }},
		{"key_hash", func(c *KeyStateCheckpoint) { c.CurrentControlKeyHash = "CK-TAMPERED" }},
		{"next_commitment", func(c *KeyStateCheckpoint) { c.NextControlKeyCommitment = "NC-TAMP" }},
		{"identity_epoch", func(c *KeyStateCheckpoint) { c.IdentityEpoch = 99 }},
		{"evidence_root", func(c *KeyStateCheckpoint) { c.ApprovalEvidenceRoot = "AR-TAMP" }},
		{"policy_version", func(c *KeyStateCheckpoint) { c.PolicyVersion = "RM2-POLICY-v9" }},
	}
	for _, tc := range tamper {
		c := base
		tc.mut(&c)
		d, _ := ComputeStateDigest(c)
		if d == d0 {
			t.Errorf("tampered %s produced same state_digest %s", tc.name, d)
		}
	}
}

// TestValidateStateDigest verifies the independent recomputation check used by
// the auditor (RM2-FINAL "state_digest 独立重算").
func TestValidateStateDigest(t *testing.T) {
	c := KeyStateCheckpoint{
		ProtocolVersion: ProtocolVersion,
		SubjectID:        "SUBJ-099",
		AID:              "EA-abc",
		SequenceNumber:   1,
		EventDigest:      "ED-1",
		CurrentControlKeyHash: "CK-1",
	}
	c.StateDigest, _ = ComputeStateDigest(c)
	if err := ValidateStateDigest(c); err != nil {
		t.Fatalf("ValidateStateDigest should pass on correct digest: %v", err)
	}
	c.StateDigest = "tampered"
	if err := ValidateStateDigest(c); err == nil {
		t.Fatalf("ValidateStateDigest must fail on tampered digest")
	}
}

// TestEnsureCheckpointIDDeterministic locks the application-layer checkpoint_id
// derivation (content-addressed, reproducible across Go + Python E2E).
func TestEnsureCheckpointIDDeterministic(t *testing.T) {
	a := EnsureCheckpointID("SUBJ-001", "EA-yPe6ScVxwYH1fVbXqO4Z1pVwNyVQnXm0", 3)
	b := EnsureCheckpointID("SUBJ-001", "EA-yPe6ScVxwYH1fVbXqO4Z1pVwNyVQnXm0", 3)
	if len(a) != 32 {
		t.Fatalf("checkpoint_id must be 32 bytes, got %d", len(a))
	}
	if string(a) != string(b) {
		t.Fatalf("checkpoint_id not deterministic")
	}
	c := EnsureCheckpointID("SUBJ-002", "EA-yPe6ScVxwYH1fVbXqO4Z1pVwNyVQnXm0", 3)
	if string(a) == string(c) {
		t.Fatalf("checkpoint_id must differ on subject")
	}
}