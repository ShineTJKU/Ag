package digitalkey

import (
	"strings"
	"testing"
)

// ============================================================================
// AUD-05 / AUD-06 / AUD-07 — Digital Key legacy exit (source-level tests)
// ============================================================================
//
// These tests assert on the worker source (worker.go, embedded via
// workerSourceForTest in worker_source_test.go) that the legacy
// ota_key_grants table no longer drives the digital key worker's main
// path. The main path now operates on digital_key_authorizations. The
// tests are source-level so they run without a live database.
//
// Coverage:
//   1. scanExpiredKeys scans digital_key_authorizations (not ota_key_grants).
//   2. processRevocation UPDATEs digital_key_authorizations (not ota_key_grants).
//   3. ota_key_grants does NOT drive the worker main path.
//   4. processReputationPenalty uses a transaction + SELECT FOR UPDATE (AUD-07 CLOSED).
// The "revoked authorization not in Gateway profile" and "forged client
// authorization rejected" cases live in the cloud-api-go handlers package
// (gateway_profile_digital_key_test.go) since they assert on
// GetGatewayProfile / CreateDigitalKeyAuthorization source.

// extractFuncBody returns the body of the first top-level method whose name
// matches `funcSig`, up to (but not including) the next top-level `func `
// declaration. Fails the test if the function is not found.
func extractFuncBody(t *testing.T, funcSig string) string {
	t.Helper()
	idx := strings.Index(workerSourceForTest, funcSig)
	if idx < 0 {
		t.Fatalf("%q not found in worker source", funcSig)
	}
	body := workerSourceForTest[idx:]
	// Skip the first "\nfunc " boundary to find the end of this function.
	nextFunc := strings.Index(body[1:], "\nfunc ")
	if nextFunc >= 0 {
		body = body[:nextFunc+1]
	}
	return body
}

// extractFuncDocAndBody returns the doc comment block immediately preceding
// the function named by funcSig plus the function body. It walks backwards
// from the func signature to include every contiguous "//" comment line that
// directly precedes the func. Used by tests that assert on the doc comment
// (e.g. absence of a PARTIAL marker) in addition to the code. Fails the test
// if the function is not found.
func extractFuncDocAndBody(t *testing.T, funcSig string) string {
	t.Helper()
	idx := strings.Index(workerSourceForTest, funcSig)
	if idx < 0 {
		t.Fatalf("%q not found in worker source", funcSig)
	}
	// Walk backwards from the func sig to include the contiguous block of
	// "//" comment lines immediately preceding it (the doc comment). A
	// truly blank line or a non-comment line stops the walk.
	start := idx
	for start > 0 {
		prevNL := strings.LastIndex(workerSourceForTest[:start], "\n")
		lineStart := prevNL + 1
		line := workerSourceForTest[lineStart:start]
		if strings.HasPrefix(strings.TrimSpace(line), "//") {
			start = lineStart
			continue
		}
		break
	}
	body := workerSourceForTest[start:]
	nextFunc := strings.Index(body[1:], "\nfunc ")
	if nextFunc >= 0 {
		body = body[:nextFunc+1]
	}
	return body
}

// TestAUD07_ScanExpiredKeys_ReadsDigitalKeyAuthorizations verifies that
// scanExpiredKeys queries digital_key_authorizations (the new main path)
// and emits REVOCATION tasks for ACTIVE authorizations whose valid_until
// has passed. This is the core AUD-05/06/07 migration assertion.
func TestAUD07_ScanExpiredKeys_ReadsDigitalKeyAuthorizations(t *testing.T) {
	body := extractFuncBody(t, "func (w *Worker) scanExpiredKeys(")

	// The function body must reference the scanExpiredKeysQuery constant
	// (so the SQL is sourced from the audited constant, not an inline
	// string that bypasses the migration).
	if !strings.Contains(body, "scanExpiredKeysQuery") {
		t.Error("scanExpiredKeys must use the scanExpiredKeysQuery constant")
	}

	// The scanExpiredKeysQuery constant itself must contain the
	// load-bearing SQL clauses targeting digital_key_authorizations.
	queryMustContain := []string{
		"FROM digital_key_authorizations",
		"status = 'ACTIVE'",
		"revoked = 0",
		"valid_until IS NOT NULL",
		"valid_until < NOW()",
		"authorization_id",
		"valid_until",
	}
	for _, want := range queryMustContain {
		if !strings.Contains(scanExpiredKeysQuery, want) {
			t.Errorf("scanExpiredKeysQuery missing %q", want)
		}
	}

	// The function body must still enqueue REVOCATION tasks so the
	// downstream processRevocation can flip the row to EXPIRED.
	bodyMustContain := []string{
		"INSERT INTO digital_key_tasks",
		"TaskTypeRevocation",
		"authorization_id",
		"valid_until",
	}
	for _, want := range bodyMustContain {
		if !strings.Contains(body, want) {
			t.Errorf("scanExpiredKeys body missing %q", want)
		}
	}

	// AUD-05/06/07: scanExpiredKeys must NOT issue a SELECT against
	// ota_key_grants as its main scan path. The query constant must not
	// reference ota_key_grants.
	if strings.Contains(scanExpiredKeysQuery, "ota_key_grants") {
		t.Error("scanExpiredKeysQuery must not reference ota_key_grants — main path is digital_key_authorizations")
	}
	// The function body (code lines, stripped of comments) must not
	// execute SQL against ota_key_grants either.
	if sqlReferencesOtaKeyGrants(body) {
		t.Error("scanExpiredKeys must not execute SQL against ota_key_grants — main path is digital_key_authorizations")
	}
}

// TestAUD07_ProcessRevocation_UpdatesDigitalKeyAuthorizations verifies that
// processRevocation UPDATEs digital_key_authorizations to status='EXPIRED'
// (and revoked=1) instead of the legacy ota_key_grants table.
func TestAUD07_ProcessRevocation_UpdatesDigitalKeyAuthorizations(t *testing.T) {
	body := extractFuncBody(t, "func (w *Worker) processRevocation(")

	if !strings.Contains(body, "UPDATE digital_key_authorizations") {
		t.Error("processRevocation must UPDATE digital_key_authorizations")
	}
	if !strings.Contains(body, "SET status = 'EXPIRED', revoked = 1") {
		t.Error("processRevocation must SET status='EXPIRED', revoked=1")
	}
	if !strings.Contains(body, "AND revoked = 0") {
		t.Error("processRevocation UPDATE must guard on revoked=0 (idempotent)")
	}
	if !strings.Contains(body, "status NOT IN ('REVOKED', 'EXPIRED')") {
		t.Error("processRevocation UPDATE must skip already-REVOKED/EXPIRED rows (idempotent)")
	}

	// AUD-05/06/07: processRevocation must NOT UPDATE ota_key_grants.
	if sqlReferencesOtaKeyGrants(body) {
		t.Error("processRevocation must not execute SQL against ota_key_grants — main path is digital_key_authorizations")
	}
}

// TestAUD07_ProcessAccessAudit_ReadsValidUntilFromDigitalKeyAuthorizations
// verifies that processAccessAudit looks up the expiry window from
// digital_key_authorizations.valid_until, not ota_key_grants.expires_at.
// This keeps the audit window consistent with the migrated revocation path.
func TestAUD07_ProcessAccessAudit_ReadsValidUntilFromDigitalKeyAuthorizations(t *testing.T) {
	body := extractFuncBody(t, "func (w *Worker) processAccessAudit(")

	if !strings.Contains(body, "FROM digital_key_authorizations") {
		t.Error("processAccessAudit must look up valid_until FROM digital_key_authorizations")
	}
	if !strings.Contains(body, "valid_until") {
		t.Error("processAccessAudit must reference valid_until column")
	}
	if sqlReferencesOtaKeyGrants(body) {
		t.Error("processAccessAudit must not execute SQL against ota_key_grants — main path is digital_key_authorizations")
	}
}

// TestAUD07_OtaKeyGrantsNotMainPath asserts that the worker main path —
// scanExpiredKeys, processRevocation, processAccessAudit — does NOT execute
// SQL against ota_key_grants. Comments mentioning the legacy table for
// LEGACY_COMPAT / MIGRATION_ONLY context are permitted; actual SQL statements
// (FROM / UPDATE / INSERT INTO) targeting ota_key_grants are not.
func TestAUD07_OtaKeyGrantsNotMainPath(t *testing.T) {
	functions := []string{
		"func (w *Worker) scanExpiredKeys(",
		"func (w *Worker) processRevocation(",
		"func (w *Worker) processAccessAudit(",
	}
	for _, sig := range functions {
		body := extractFuncBody(t, sig)
		if sqlReferencesOtaKeyGrants(body) {
			t.Errorf("%s executes SQL against ota_key_grants — legacy table must not drive the main path", sig)
		}
	}

	// The scanExpiredKeys query constant (the load-bearing main-path SQL)
	// must not reference ota_key_grants.
	if strings.Contains(scanExpiredKeysQuery, "ota_key_grants") {
		t.Error("scanExpiredKeysQuery must not reference ota_key_grants")
	}
}

// TestAUD07_LegacyCompatMarkersPresent verifies that the worker source
// retains LEGACY_COMPAT / MIGRATION_ONLY annotations on any residual
// references to ota_key_grants. This enforces the constraint that legacy
// fallback logic is explicitly tagged and never silently presented as the
// final design.
func TestAUD07_LegacyCompatMarkersPresent(t *testing.T) {
	if !strings.Contains(workerSourceForTest, "LEGACY_COMPAT") {
		t.Error("worker source must tag legacy ota_key_grants logic with LEGACY_COMPAT")
	}
	if !strings.Contains(workerSourceForTest, "MIGRATION_ONLY") {
		t.Error("worker source must tag legacy ota_key_grants logic with MIGRATION_ONLY")
	}
}

// TestAUD07_ReputationPenaltyUsesTransactionAndForUpdate verifies that
// processReputationPenalty wraps the UPSERT + SELECT + UPDATE (level/status)
// in a SINGLE transaction with SELECT FOR UPDATE on the v2x_reputation row,
// and that the previous PARTIAL concurrency marker has been removed.
//
// AUD-07 CLOSED: the function must (a) begin an explicit transaction, (b) run
// the score read under SELECT FOR UPDATE inside that transaction, (c) call
// insertEvidenceInTx (the transaction-scoped evidence helper) instead of the
// non-transactional insertEvidence, and (d) carry no PARTIAL annotation in
// its doc comment.
func TestAUD07_ReputationPenaltyUsesTransactionAndForUpdate(t *testing.T) {
	body := extractFuncBody(t, "func (w *Worker) processReputationPenalty(")

	// The function must open an explicit transaction wrapping the UPSERT,
	// SELECT, and level/status UPDATE.
	if !strings.Contains(body, "BeginTx") {
		t.Error("processReputationPenalty must begin an explicit transaction (BeginTx) wrapping the UPSERT/SELECT/UPDATE")
	}

	// The transaction must be committed (not just rolled back on defer).
	if !strings.Contains(body, "tx.Commit()") {
		t.Error("processReputationPenalty must commit the transaction (tx.Commit)")
	}

	// The score read must be a SELECT ... FOR UPDATE executed on the
	// transaction (tx.QueryRowContext), serializing concurrent writers.
	if !strings.Contains(body, "FOR UPDATE") {
		t.Error("processReputationPenalty must SELECT score ... FOR UPDATE inside the transaction")
	}
	if !strings.Contains(body, "tx.QueryRowContext") {
		t.Error("processReputationPenalty must read the score via tx.QueryRowContext (inside the transaction)")
	}

	// The UPSERT must run inside the transaction (tx.ExecContext), not on
	// the shared *sql.DB pool.
	if !strings.Contains(body, "tx.ExecContext") {
		t.Error("processReputationPenalty must execute the UPSERT/UPDATE via tx.ExecContext (inside the transaction)")
	}

	// Evidence must be inserted via the transaction-scoped helper so it is
	// atomic with the reputation update.
	if !strings.Contains(body, "insertEvidenceInTx") {
		t.Error("processReputationPenalty must call insertEvidenceInTx (transaction-scoped evidence insert)")
	}

	// The non-transactional insertEvidence must NOT be called for the
	// reputation path. "w.insertEvidence(ctx," matches the non-tx call but
	// not the tx call (which is "w.insertEvidenceInTx(ctx, tx,").
	if strings.Contains(body, "w.insertEvidence(ctx,") {
		t.Error("processReputationPenalty must not call the non-transactional w.insertEvidence — use insertEvidenceInTx instead")
	}

	// The doc comment preceding the function must no longer carry a PARTIAL
	// marker. extractFuncBody returns from the `func` line onward, so we
	// inspect the wider doc-comment + body region for PARTIAL.
	docAndBody := extractFuncDocAndBody(t, "func (w *Worker) processReputationPenalty(")
	if strings.Contains(docAndBody, "PARTIAL") {
		t.Error("processReputationPenalty doc comment must not carry a PARTIAL marker — AUD-07 is CLOSED")
	}
}

// sqlReferencesOtaKeyGrants reports whether the given source body contains
// an actual SQL statement (FROM / UPDATE / INSERT INTO / DELETE FROM)
// targeting the ota_key_grants table. Comments and string literals that
// merely mention the table name (e.g. "legacy ota_key_grants table") are
// ignored.
func sqlReferencesOtaKeyGrants(body string) bool {
	// Strip // comment lines so LEGACY_COMPAT / MIGRATION_ONLY comments
	// don't trip the detector.
	codeLines := []string{}
	for _, line := range strings.Split(body, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "//") {
			continue
		}
		codeLines = append(codeLines, line)
	}
	code := strings.Join(codeLines, "\n")

	// Detect SQL DML/DQL targeting ota_key_grants. We accept both
	// backtick-quoted SQL blocks and inline strings.
	patterns := []string{
		"FROM ota_key_grants",
		"UPDATE ota_key_grants",
		"INSERT INTO ota_key_grants",
		"DELETE FROM ota_key_grants",
	}
	upper := strings.ToUpper(code)
	for _, p := range patterns {
		if strings.Contains(upper, strings.ToUpper(p)) {
			return true
		}
	}
	return false
}
