package controlstate

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"aegisdrive/canonical"
)

// KeyStateCheckpoint mirrors RM2-D2 §11 key_state_checkpoints row: a VERIFIED
// KERI continuous-control event checkpointed for business authorization, whose
// state_digest is independently recomputed (canonical SHA256, §12) and anchored
// on chain by KeyStateCheckpointRegistry (§13). The full KEL is never carried
// or persisted here.
//
// Status machine (§11): PROPOSED -> VERIFIED -> FINALIZED; DISPUTED / SUPERSEDED
// are terminal conflict/supersede states. FINALIZED is reached only after the
// on-chain CheckpointFinalized event is observed on a QBFT-finalized block.
type KeyStateCheckpoint struct {
	CheckpointID               []byte // BINARY(32)
	SubjectID                  string
	AID                        string
	SequenceNumber             int64
	EventDigest                string
	PreviousEventDigest        string
	CurrentControlKeyHash      string
	NextControlKeyCommitment   string
	IdentityEpoch              int64
	ApprovalEvidenceRoot       string
	PolicyVersion              string
	StateDigest                string
	ProtocolVersion            string
	Status                     string // PROPOSED/VERIFIED/FINALIZED/DISPUTED/SUPERSEDED
	ChainID                    int64
	TxHash                     string
	BlockNumber                int64
}

// CheckpointStatus constants (RM2-D2 §11 frozen set).
const (
	CpStatusProposed   = "PROPOSED"
	CpStatusVerified   = "VERIFIED"
	CpStatusFinalized  = "FINALIZED"
	CpStatusDisputed   = "DISPUTED"
	CpStatusSuperseded = "SUPERSEDED"
)

// ProtocolVersion is the canonical protocol_version tag used in the
// state_digest computation (RM2-D2 §12). It is fixed and must match the
// emitters (Python deploy/E2E) exactly.
const ProtocolVersion = "RM2-CKPT-V1"

// SourceCheckpointSource is a descriptive name for the checkpoint origin used in
// evidence; it is NOT a security boundary (the chain only anchors the digest).
type SourceCheckpointSource uint8

const (
	SourceKERI SourceCheckpointSource = 1
	SourceManual SourceCheckpointSource = 2
)

// EnsureCheckpointID deterministically derives the 32-byte checkpoint_id:
// keccak(bytes32 subjectHash || uint64(sequence)) is NOT used (we have no keccak
// here); instead we use the application-layer stable id = SHA256(canonical map
// {subject, aid, seq}) which is independent and reproducible across the Go
// store and the Python E2E. This matches the DB UNIQUE(checkpoint_id) contract.
//
// NOTE: the on-chain propose() takes checkpointId as bytes32; the E2E passes
// exactly this value (the same content-address), so DB row and chain anchor are
// keyed identically.
func EnsureCheckpointID(subjectID, aid string, seq int64) []byte {
	m := map[string][]byte{
		"subject": canonical.EncodeText(subjectID),
		"aid":     canonical.EncodeText(aid),
		"seq":     canonical.EncodeUint(uint64(seq)),
	}
	sum := sha256.Sum256(canonical.Object(m))
	return sum[:]
}

// ComputeStateDigest computes the RM2-D2 §12 canonical SHA256 state_digest:
//
//	SHA256(protocol_version || subject_id || aid || sequence_number ||
//	      event_digest || current_control_key_hash || next_control_key_commitment ||
//	      identity_epoch || approval_evidence_root || policy_version)
//
// The concatentation is a canonical CBOR array of the ten fields in the FIXED
// order above (this is the "统一 canonical encoding" — packages/canonical).
// Any call which produces a non-32-byte output fails closed.
func ComputeStateDigest(c KeyStateCheckpoint) (string, error) {
	fields := [][]byte{
		canonical.EncodeText(c.ProtocolVersion),
		canonical.EncodeText(c.SubjectID),
		canonical.EncodeText(c.AID),
		canonical.EncodeUint(uint64(c.SequenceNumber)),
		canonical.EncodeText(c.EventDigest),
		canonical.EncodeText(c.CurrentControlKeyHash),
		canonical.EncodeText(c.NextControlKeyCommitment),
		canonical.EncodeUint(uint64(c.IdentityEpoch)),
		canonical.EncodeText(c.ApprovalEvidenceRoot),
		canonical.EncodeText(c.PolicyVersion),
	}
	preimage := append([]byte{}, canonical.EncodeArray(len(fields))...)
	for _, f := range fields {
		preimage = append(preimage, f...)
	}
	sum := sha256.Sum256(preimage)
	return hex.EncodeToString(sum[:]), nil
}

// ValidateStateDigest verifies a stored/claimed state_digest against an
// independent recomputation (RM2-FINAL audit step "state_digest 独立重算").
func ValidateStateDigest(c KeyStateCheckpoint) error {
	got, err := ComputeStateDigest(c)
	if err != nil {
		return err
	}
	if got != c.StateDigest {
		return fmt.Errorf("controlstate: state_digest mismatch (got %s want %s)", got, c.StateDigest)
	}
	return nil
}