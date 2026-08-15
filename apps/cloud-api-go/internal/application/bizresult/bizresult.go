// Package bizresult defines the BINDING CARD-15 unified business-result model
// and side-effect classes (owner adjudication 2026-08-15).
//
//	Result model:  APPLIED / PENDING / BLOCKED / FAILED
//	Side effects:  ATOMIC_MANDATORY / DURABLE_EXTERNAL / BEST_EFFORT_OBSERVABILITY
//
// Rules:
//   - ATOMIC_MANDATORY: required local effects in the SAME transaction; any
//     failure = rollback / non-2xx. HTTP 200 must never mean "applied" when it
//     did not.
//   - DURABLE_EXTERNAL: durable intent/outbox committed first; HTTP 202 +
//     PENDING; finality arrives later.
//   - BEST_EFFORT_OBSERVABILITY: may fail without rollback; MUST log/metric;
//     MUST NOT determine authoritative state.
//   - RowsAffected == 0 must never be a silent success (NOT_FOUND /
//     STATE_CONFLICT classification).
package bizresult

// Business results (CARD-15 unified model).
const (
	Applied = "APPLIED"
	Pending = "PENDING"
	Blocked = "BLOCKED"
	Failed  = "FAILED"
)

// Side-effect classes (CARD-15).
const (
	AtomicMandatory         = "ATOMIC_MANDATORY"
	DurableExternal         = "DURABLE_EXTERNAL"
	BestEffortObservability = "BEST_EFFORT_OBSERVABILITY"
)

// MutationKind classifies a mutation's required failure semantics.
type MutationKind string

const (
	KindAtomic   MutationKind = MutationKind(AtomicMandatory)
	KindDurable  MutationKind = MutationKind(DurableExternal)
	KindBestEffort MutationKind = MutationKind(BestEffortObservability)
)
