// recovery.go implements the Evidence / projection recovery staging
// (preview.md §73.4, 07 runbook MySQL损坏 / MinIO对象缺失, 06 V-RESILIENCE
// "MySQL恢复 / MinIO对象丢失 / Indexer重建").
//
// Pipeline (73.4):
//
//	Local Journal -> Transactional Outbox -> Object Storage -> EvidenceRoot
//	             -> Besu Anchor -> Chain Event Inbox -> Projection Rebuild
//
// Any stage can be replayed, but business finality is never regenerated from a
// lesser source. This module models the recovery plan as a deterministic,
// ordered stage list and a progress record. It never overwrites chain
// authority: a restored MySQL projection is only trusted after its
// projection root reconciles with the chain/evidence source of truth.
package resilience

import (
	"fmt"
	"strings"
)

// RecoveryStage is one step in the replay pipeline (73.4).
type RecoveryStage string

const (
	StageLocalJournal      RecoveryStage = "LOCAL_JOURNAL"
	StageOutbox            RecoveryStage = "OUTBOX"
	StageObjectStorage     RecoveryStage = "OBJECT_STORAGE"
	StageEvidenceRoot      RecoveryStage = "EVIDENCE_ROOT"
	StageBesuAnchor        RecoveryStage = "BESU_ANCHOR"
	StageChainEventInbox   RecoveryStage = "CHAIN_EVENT_INBOX"
	StageProjectionRebuild RecoveryStage = "PROJECTION_REBUILD"
)

// recoveryStages is the FROZEN ordered pipeline.
var recoveryStages = []RecoveryStage{
	StageLocalJournal, StageOutbox, StageObjectStorage, StageEvidenceRoot,
	StageBesuAnchor, StageChainEventInbox, StageProjectionRebuild,
}

// RecoveryStatus is the per-object recovery lifecycle.
type RecoveryStatus string

const (
	RecoveryPending RecoveryStatus = "PENDING"
	RecoveryRunning RecoveryStatus = "RUNNING"
	RecoveryDone    RecoveryStatus = "DONE"
	RecoveryFailed  RecoveryStatus = "FAILED"
)

// RecoveryPlan models one object's recovery. It is deterministic: a given
// object must replay the stages in frozen order and may only be marked DONE
// after all stages, ending with the chain-anchor reconciliation.
type RecoveryPlan struct {
	ObjectKind   string // e.g. "MYSQL_PROJECTION" | "MINIO_OBJECT"
	ObjectID     string
	CurrentStage RecoveryStage
	Status       RecoveryStatus
	StagesDone   []RecoveryStage
	// EvidencePreserved is set when the object storage / Journal copy is intact
	// enough to permit replay without fabricating terminal state.
	EvidencePreserved bool
}

// NewRecoveryPlan starts a plan at PENDING / first stage.
func NewRecoveryPlan(kind, id string, evidencePreserved bool) (*RecoveryPlan, error) {
	if kind == "" || id == "" {
		return nil, fmt.Errorf("recovery: object kind and id required")
	}
	return &RecoveryPlan{
		ObjectKind: kind, ObjectID: id,
		CurrentStage:      recoveryStages[0],
		Status:            RecoveryPending,
		StagesDone:        []RecoveryStage{},
		EvidencePreserved: evidencePreserved,
	}, nil
}

// Advance steps the plan to the next stage, returning the new current stage.
// It returns an error when Evidence is not preserved (cannot continue replay)
// or when the plan is already DONE.
func (r *RecoveryPlan) Advance() (RecoveryStage, error) {
	if !r.EvidencePreserved {
		r.Status = RecoveryFailed
		return r.CurrentStage, fmt.Errorf("recovery: evidence not preserved for %s/%s; replay cannot proceed without fabricating terminal state", r.ObjectKind, r.ObjectID)
	}
	if r.Status == RecoveryDone {
		return r.CurrentStage, fmt.Errorf("recovery: plan already DONE")
	}
	// Mark current done.
	r.StagesDone = append(r.StagesDone, r.CurrentStage)
	for i, s := range recoveryStages {
		if s == r.CurrentStage {
			if i+1 < len(recoveryStages) {
				r.CurrentStage = recoveryStages[i+1]
				r.Status = RecoveryRunning
				return r.CurrentStage, nil
			}
			// last stage completed -> DONE
			r.Status = RecoveryDone
			return StageProjectionRebuild, nil
		}
	}
	r.Status = RecoveryFailed
	return r.CurrentStage, fmt.Errorf("recovery: unknown stage %q", r.CurrentStage)
}

// IsDone reports whether all stages have been replayed.
func (r *RecoveryPlan) IsDone() bool { return r.Status == RecoveryDone }

// ProjectionRootVerification compares a restored projection root against the
// authoritative chain/evidence root. This is the "MySQL不能覆盖链上权威" gate:
// a restored projection is only accepted when the roots match.
func ProjectionRootVerification(restoredRoot, authoritativeRoot string) (matched bool) {
	return strings.EqualFold(restoredRoot, authoritativeRoot)
}
