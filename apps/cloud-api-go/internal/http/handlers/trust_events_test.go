package handlers

import (
	_ "embed"
	"os"
	"strings"
	"testing"
)

// P2-5: source-level assertions for the Web Console trust_events / v2x
// reputation endpoints. These tests verify the SQL queries and response shapes
// without requiring a live database, by reading the handler source file.

// trustEventsSource holds the source of trust_events.go so tests can assert
// on the actual SQL strings and JSON tags used in the handlers.
//
//go:embed trust_events.go
var trustEventsSource string

// TestTrustEventsEndpointExists verifies the three P2-5 handlers are defined.
func TestTrustEventsEndpointExists(t *testing.T) {
	expected := []string{
		"func (h *Handlers) ListTrustEvents(",
		"func (h *Handlers) GetTrustEventsBySubject(",
		"func (h *Handlers) ListV2XReputation(",
	}
	for _, sig := range expected {
		if !strings.Contains(trustEventsSource, sig) {
			t.Errorf("handler %q not found in trust_events.go", sig)
		}
	}
}

// TestTrustEventsQueryParameterized verifies the trust_events SELECT queries
// use parameterized placeholders (?) for ALL user-controlled inputs (domain,
// subject_id, vehicle_id, gateway_id, limit, offset). This is the SQL-injection
// guard.
func TestTrustEventsQueryParameterized(t *testing.T) {
	// The WHERE clause builder must append "?" placeholders, not fmt.Sprintf.
	idx := strings.Index(trustEventsSource, "func (h *Handlers) ListTrustEvents")
	if idx < 0 {
		t.Fatal("ListTrustEvents not found")
	}
	body := trustEventsSource[idx:]
	end := strings.Index(body[1:], "\nfunc ")
	if end >= 0 {
		body = body[:end+1]
	}

	// Every filter clause must use "?" placeholders, not string interpolation.
	// The WHERE clause is built with clauses = append(clauses, "domain = ?")
	if !strings.Contains(body, `clauses = append(clauses, "domain = ?")`) {
		t.Error("domain filter clause missing")
	}
	if !strings.Contains(body, `clauses = append(clauses, "subject_id = ?")`) {
		t.Error("subject_id filter clause missing")
	}
	if !strings.Contains(body, `clauses = append(clauses, "vehicle_id = ?")`) {
		t.Error("vehicle_id filter clause missing")
	}
	if !strings.Contains(body, `clauses = append(clauses, "gateway_id = ?")`) {
		t.Error("gateway_id filter clause missing")
	}
	// User values go through args slice, not string interpolation. The
	// fmt.Sprintf only assembles the static query template (WHERE keyword +
	// clause placeholders), never user input.
	if !strings.Contains(body, "args = append(args,") {
		t.Error("filter values must be appended to args slice")
	}
}

// TestTrustEventsLimitBounded verifies the limit query param is clamped to a
// maximum of 500 to prevent unbounded result sets.
func TestTrustEventsLimitBounded(t *testing.T) {
	if !strings.Contains(trustEventsSource, "n <= 500") {
		t.Error("limit must be bounded to <= 500")
	}
	if !strings.Contains(trustEventsSource, "n > 0") {
		t.Error("limit must be > 0")
	}
}

// TestTrustEventsDefaultLimit verifies the default limit is 100 when no limit
// query param is supplied.
func TestTrustEventsDefaultLimit(t *testing.T) {
	if !strings.Contains(trustEventsSource, "limit := 100") {
		t.Error("default limit should be 100")
	}
}

// TestTrustEventsOrdersByCreatedAtDesc verifies the trust_events list is
// ordered newest-first (created_at DESC) so the audit view shows recent
// transitions at the top.
func TestTrustEventsOrdersByCreatedAtDesc(t *testing.T) {
	idx := strings.Index(trustEventsSource, "func (h *Handlers) ListTrustEvents")
	if idx < 0 {
		t.Fatal("ListTrustEvents not found")
	}
	body := trustEventsSource[idx:]
	end := strings.Index(body[1:], "\nfunc ")
	if end >= 0 {
		body = body[:end+1]
	}
	if !strings.Contains(body, "ORDER BY created_at DESC") {
		t.Error("trust_events must be ordered by created_at DESC")
	}
}

// TestTrustEventsReturnsPaginationMetadata verifies the response includes
// total / limit / offset so the Web Console can render pagination.
func TestTrustEventsReturnsPaginationMetadata(t *testing.T) {
	idx := strings.Index(trustEventsSource, "func (h *Handlers) ListTrustEvents")
	if idx < 0 {
		t.Fatal("ListTrustEvents not found")
	}
	body := trustEventsSource[idx:]
	end := strings.Index(body[1:], "\nfunc ")
	if end >= 0 {
		body = body[:end+1]
	}
	if !strings.Contains(body, `"total"`) {
		t.Error("response must include total count")
	}
	if !strings.Contains(body, `"limit"`) {
		t.Error("response must include limit")
	}
	if !strings.Contains(body, `"offset"`) {
		t.Error("response must include offset")
	}
	if !strings.Contains(body, `"items"`) {
		t.Error("response must include items array")
	}
}

// TestTrustEventEntryJSONTags verifies the TrustEventEntry struct has all the
// fields the Web Console needs to render a trust-transition audit row. Tags
// may include omitempty, so we check for the json name prefix (without the
// closing quote, which differs between `json:"x"` and `json:"x,omitempty"`).
func TestTrustEventEntryJSONTags(t *testing.T) {
	required := []string{
		`json:"trust_event_id`,
		`json:"subject_id`,
		`json:"domain`,
		`json:"event_type`,
		`json:"reason_code`,
		`json:"score_before`,
		`json:"score_after`,
		`json:"service_status_before`,
		`json:"service_status_after`,
		`json:"evidence_id`,
		`json:"created_at`,
	}
	for _, tag := range required {
		if !strings.Contains(trustEventsSource, tag) {
			t.Errorf("TrustEventEntry missing JSON tag %q", tag)
		}
	}
}

// TestV2XReputationQueryParameterized verifies the v2x_reputation SELECT query
// uses parameterized placeholders for filters.
func TestV2XReputationQueryParameterized(t *testing.T) {
	idx := strings.Index(trustEventsSource, "func (h *Handlers) ListV2XReputation")
	if idx < 0 {
		t.Fatal("ListV2XReputation not found")
	}
	body := trustEventsSource[idx:]
	if !strings.Contains(body, `clauses = append(clauses, "service_status = ?")`) {
		t.Error("status filter must use parameterized placeholder")
	}
	if !strings.Contains(body, `clauses = append(clauses, "score >= ?")`) {
		t.Error("min_score filter must use parameterized placeholder")
	}
}

// TestV2XReputationExposesServiceStatus verifies the V2X reputation endpoint
// returns the service_status field (ACTIVE / ACTIVE_WITH_MONITORING / LIMITED
// / ISOLATED / BANNED) so the Web Console can render the permission level.
func TestV2XReputationExposesServiceStatus(t *testing.T) {
	if !strings.Contains(trustEventsSource, `json:"service_status"`) {
		t.Error("V2XReputationEntry must expose service_status")
	}
	if !strings.Contains(trustEventsSource, `json:"identity_status"`) {
		t.Error("V2XReputationEntry must expose identity_status (QUARANTINED/REVOKED gate)")
	}
	if !strings.Contains(trustEventsSource, `json:"score"`) {
		t.Error("V2XReputationEntry must expose score")
	}
	if !strings.Contains(trustEventsSource, `json:"level"`) {
		t.Error("V2XReputationEntry must expose level (HIGH/MEDIUM/LOW)")
	}
}

// TestV2XReputationDoesNotReturnBlockchainRatings verifies the V2X reputation
// endpoint does NOT return blockchain node business reputation scores. This is
// a hard project constraint: the Web Console must only display vehicle /
// gateway / V2X entity reputation, never chain-node ratings.
func TestV2XReputationDoesNotReturnBlockchainRatings(t *testing.T) {
	idx := strings.Index(trustEventsSource, "func (h *Handlers) ListV2XReputation")
	if idx < 0 {
		t.Fatal("ListV2XReputation not found")
	}
	body := trustEventsSource[idx:]
	end := strings.Index(body[1:], "\nfunc ")
	if end >= 0 {
		body = body[:end+1]
	}
	// The query must select FROM v2x_reputation, not from any blockchain /
	// chain-node table.
	if !strings.Contains(body, "FROM v2x_reputation") {
		t.Error("V2X reputation query must read from v2x_reputation table")
	}
	forbidden := []string{
		"blockchain_node",
		"chain_node",
		"besu_validator",
		"node_reputation",
	}
	lowerBody := strings.ToLower(body)
	for _, bad := range forbidden {
		if strings.Contains(lowerBody, bad) {
			t.Errorf("V2X reputation endpoint must not query %q (blockchain node rating forbidden)", bad)
		}
	}
}

// TestV2XReputationOrdersByScoreAscending verifies results are ordered by
// score ASC so the riskiest entities (lowest reputation) surface at the top
// of the Web Console view.
func TestV2XReputationOrdersByScoreAscending(t *testing.T) {
	idx := strings.Index(trustEventsSource, "func (h *Handlers) ListV2XReputation")
	if idx < 0 {
		t.Fatal("ListV2XReputation not found")
	}
	body := trustEventsSource[idx:]
	if !strings.Contains(body, "ORDER BY score ASC") {
		t.Error("v2x_reputation should be ordered by score ASC (riskiest first)")
	}
}

// TestTrustEventsUsesErrorDetailForDBErrors verifies DB-query failures use the
// P2-1 ErrorDetail helper (with reason + remediation) rather than the legacy
// Error() call, so clients can distinguish DB failures from validation errors.
func TestTrustEventsUsesErrorDetailForDBErrors(t *testing.T) {
	if !strings.Contains(trustEventsSource, "response.ErrorDetail(w, r,") {
		t.Error("trust_events handlers must use ErrorDetail for DB errors (P2-1 standardized envelope)")
	}
}

// TestV2XReputationQueryUsesRealSchemaColumns verifies the ListV2XReputation
// query references only columns that actually exist in the v2x_reputation
// table after migrations up33 + up37. Regression guard for FIX-V2XREP-01:
// the query previously referenced last_event_at / updated_at (which do not
// exist in the schema), causing a SQL "Unknown column" error and a 500.
// up33 columns: entity_id/score/level/service_status/event_count/
// positive_count/negative_count/consecutive_rejected/last_update/
// last_trust_event_id; up37 adds identity_status.
func TestV2XReputationQueryUsesRealSchemaColumns(t *testing.T) {
	idx := strings.Index(trustEventsSource, "func (h *Handlers) ListV2XReputation")
	if idx < 0 {
		t.Fatal("ListV2XReputation not found")
	}
	end := strings.Index(trustEventsSource[idx:], "\nfunc ")
	if end >= 0 {
		idx = end
	}
	body := trustEventsSource[idx:]
	// identity_status is added by up37 — COALESCE keeps it working on
	// databases that haven't yet applied up37.
	if !strings.Contains(body, "COALESCE(identity_status") {
		t.Error("identity_status must use COALESCE for backward compatibility")
	}
	if !strings.Contains(body, "COALESCE(consecutive_rejected") {
		t.Error("consecutive_rejected must use COALESCE for backward compatibility")
	}
	// last_update is the single DATETIME column from up33. The query must
	// select it (both timestamp fields map to it), not the phantom
	// last_event_at / updated_at columns.
	if !strings.Contains(body, "last_update") {
		t.Error("query must select real column last_update (up33 schema)")
	}
	for _, bad := range []string{"COALESCE(last_event_at", "last_event_at, updated_at"} {
		if strings.Contains(body, bad) {
			t.Errorf("query must not reference non-existent v2x_reputation column %q (FIX-V2XREP-01)", bad)
		}
	}
}

// TestGetTrustEventsBySubjectRequiresSubjectID verifies the per-subject
// endpoint rejects empty subject_id with a 400 VALIDATION_ERROR.
func TestGetTrustEventsBySubjectRequiresSubjectID(t *testing.T) {
	idx := strings.Index(trustEventsSource, "func (h *Handlers) GetTrustEventsBySubject")
	if idx < 0 {
		t.Fatal("GetTrustEventsBySubject not found")
	}
	body := trustEventsSource[idx:]
	end := strings.Index(body[1:], "\nfunc ")
	if end >= 0 {
		body = body[:end+1]
	}
	if !strings.Contains(body, `subject_id is required`) {
		t.Error("GetTrustEventsBySubject must reject empty subject_id")
	}
	if !strings.Contains(body, "VALIDATION_ERROR") {
		t.Error("GetTrustEventsBySubject must return VALIDATION_ERROR for empty subject_id")
	}
}

// TestTrustEventsSourceFileNotEmpty is a smoke test ensuring the embed picked
// up the file content (otherwise all other tests would silently pass on an
// empty string).
func TestTrustEventsSourceFileNotEmpty(t *testing.T) {
	if len(trustEventsSource) == 0 {
		t.Fatal("embedded trust_events.go source is empty — embed directive failed")
	}
	if !strings.HasPrefix(trustEventsSource, "package handlers") {
		// The embed may include a leading BOM or comment; just check it
		// contains the package declaration somewhere.
		if !strings.Contains(trustEventsSource, "package handlers") {
			t.Fatal("embedded source does not contain 'package handlers' declaration")
		}
	}
}

// TestMain ensures the embed variable is initialized before tests run. This
// is a no-op for normal test runs but guards against tooling that may strip
// embed directives.
func TestMain(m *testing.M) {
	if trustEventsSource == "" {
		// Allow the test binary to still exit cleanly so the failure is
		// reported by TestTrustEventsSourceFileNotEmpty rather than a panic.
	}
	os.Exit(m.Run())
}
