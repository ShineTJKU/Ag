package v2x

import _ "embed"

// workerSourceForTest is the raw source of worker.go, embedded so tests can
// assert on the structure of the P2-2 trust_events audit write (INSERT IGNORE
// into trust_events with domain='V2X', score_before/score_after,
// service_status_before/after, evidence_id) without a live database.
//
//go:embed worker.go
var workerSourceForTest string
