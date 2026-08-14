package controlstate

import (
	"context"
	"database/sql"
	"fmt"
)

// Adapter implements ControlStatePort on top of the keri-verifier HTTP client
// and the MySQL control-state store (migration up80). It is the PRODUCTION
// continuous-control gate consumed by AuthorizeTyped step 2 (RM2-02/04).
//
// Wiring:
//   Gateway/controller -> ControlEvent -> Adapter.VerifyEvent
//        -> VerifierClient.VerifyEvent (REAL keri verification in keripy)
//        -> SQLControlStateStore.UpsertEvents (control_events + control_states)
//   AuthorizeTyped step2 -> Adapter.Resolve(subjectID)
//        -> SQLControlStateStore.GetState (current VERIFIED control state)
//
// Fail-closed contract (RM2-06C DECISION 9 + RM2-D2 §35): 
//   - a missing control_state row (sql.ErrNoRows) -> error (unavailable), never
//     a fabricated ACTIVE;
//   - Status FORKED/DISPUTED/RECOVERY_REQUIRED/REVOKED -> returned as-is so the
//     runtime FREEZEs; a fork is surfaced from a conflicting (aid, seq) digest.
type Adapter struct {
	verifier *VerifierClient
	store    *SQLControlStateStore
}

// NewAdapter assembles the production ControlStatePort.
func NewAdapter(verifier *VerifierClient, store *SQLControlStateStore) *Adapter {
	return &Adapter{verifier: verifier, store: store}
}

// Resolve returns the CURRENT verified control state for a subject. It reads
// the control_states projection (the verified verdict). A row never recorded /
// not yet active (sql.ErrNoRows) is returned as an error so the caller fails
// closed — there is no default-ACTIVE fallback.
func (a *Adapter) Resolve(ctx context.Context, subjectID string) (ControlState, error) {
	if a == nil || a.verifier == nil || a.store == nil {
		return ControlState{}, fmt.Errorf("controlstate: Resolve unavailable (nil adapter)")
	}
	cs, err := a.store.GetState(ctx, subjectID)
	if err == sql.ErrNoRows {
		return ControlState{}, fmt.Errorf("controlstate: no control state for subject %s (fail-closed)", subjectID)
	}
	if err != nil {
		return ControlState{}, fmt.Errorf("controlstate: resolve subject %s: %w", subjectID, err)
	}
	return cs, nil
}

// VerifyEvent verifies a control event through the keri-verifier and persists
// the verified event + control state. A conflicting (aid, seq) digest (fork)
// is returned as an error and control_states is transitioned to FORKED.
func (a *Adapter) VerifyEvent(ctx context.Context, event ControlEvent) (VerifiedControlEvent, error) {
	var zero VerifiedControlEvent
	if a == nil || a.verifier == nil || a.store == nil {
		return zero, fmt.Errorf("controlstate: VerifyEvent unavailable (nil adapter)")
	}

	// 1. REAL verification in the keri-verifier (keripy). trusts valid=true only.
	verdict, err := a.verifier.VerifyEvent(ctx, event)
	if err != nil {
		if rej, ok := err.(*VerifierRejectedError); ok && rej.Reason == "CONTROL_FORKED" {
			_ = a.store.MarkForked(ctx, event.AID)
		}
		return zero, err
	}

	out := VerifiedControlEvent{
		AID:                verdict.AID,
		Ilk:                verdict.Ilk,
		Sequence:           verdict.Seq,
		EventDigest:        verdict.EventDigest,
		Status:             Status(verdict.Status),
		Keys:               verdict.Keys,
		KeyDigest:          verdict.CurrentKeyDigest,
		NextKeyCommitment:  verdict.NextCommitment,
		WitnessStateDigest: verdict.WitnessStateDigest,
		SubjectID:          event.SubjectID,
	}

	// 2. persist the verified event + control-state projection (one tx).
	// RecordVerified is the KERI-authority sink: it records the verifier's
	// verdict verbatim (no re-verification, no KEL apply). Recovery events
	// (same aid/seq, different digest — already accepted by the KEL) are
	// recorded as distinct audit rows and control_states advances to the
	// recovered tip; the fork probe lives in the KERI engine, which never
	// commits a fork.
	if err := a.store.RecordVerified(ctx, []VerifiedControlEvent{out}); err != nil {
		return zero, fmt.Errorf("controlstate: persist verified event: %w", err)
	}
	return out, nil
}
