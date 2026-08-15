// Package trusteventsvc implements the BINDING CARD-13 canonical Trust/V2X
// domain event log for cloud-api.
//
//	trust_events    = domain truth log (Post is the single semantic writer;
//	                  V2X/Governance decisions call it)
//	evidence_events = evidence integrity log
//	operations      = business operation lifecycle
//	三者不能互相冒充。
//
// CARD-19 (single-source): the INSERT implementation lives in the shared
// packages/trustevents module (aegisdrive/trustevents); this package is a thin
// delegation adapter so cloud-api callers keep the trusteventsvc import path.
// Any direct trust_events row write in cloud-api (outside the shared writer)
// is a CARD-13 violation.
//
// trust_events is NOT the global audit timeline. The write is
// BEST_EFFORT_OBSERVABILITY (CARD-15): a failure must be logged but must not
// determine authoritative state.
package trusteventsvc

import (
	"context"
	"database/sql"

	"aegisdrive/trustevents"
)

// ValidationError is a typed STRICT-validation failure (delegated).
type ValidationError = trustevents.ValidationError

// TrustEvent is the canonical trust_events row (up42) (delegated).
type TrustEvent = trustevents.TrustEvent

// Post is the SINGLE semantic writer of trust_events (CARD-13). V2X/Governance
// decisions call this; direct INSERTs are forbidden. Best-effort: the caller
// must log any returned error and never treat it as the authoritative result.
// Implementation delegated to the shared single-source package (CARD-19).
func Post(ctx context.Context, db *sql.DB, e TrustEvent) error {
	return trustevents.Post(ctx, db, e)
}
