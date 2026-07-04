package anchor

import _ "embed"

// workerSourceForTest is the raw source of worker.go, embedded so tests can
// assert on the structure of the P1-5 concurrency / receipt guarantees
// (atomic claim guard, isReceiptSuccess gate, no-mock-success path,
// PENDING_RECEIPT not promoted without real block_number) without a live
// database or Besu node.
//
//go:embed worker.go
var workerSourceForTest string
