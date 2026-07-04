package digitalkey

import _ "embed"

// workerSourceForTest is the raw source of worker.go, embedded so tests can
// assert on the structure of the sweepExpiredAuthorizations method (UPDATE
// guards, Run loop call, evidence payload shape) without a live database.
//
//go:embed worker.go
var workerSourceForTest string
