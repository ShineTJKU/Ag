package telemetry

import _ "embed"

// workerSourceForTest is the raw source of worker.go, embedded so tests can
// assert on the structure of the P1-3 additions (verifyBindingActive call,
// cleanupExpiredSummaries call, heartbeat dedup check, evidence category
// fields) without a live database.
//
//go:embed worker.go
var workerSourceForTest string
