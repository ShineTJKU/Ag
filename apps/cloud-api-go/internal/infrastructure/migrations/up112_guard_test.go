package migrations

import (
	"os"
	"strings"
	"testing"
)

// TestUp112Registered verifies the OTA campaign status canonicalization
// migration (up112) is registered after up111.
func TestUp112Registered(t *testing.T) {
	if !strings.Contains(migrationsSource, `{Version: 112, Name: "ota_campaign_status_canonical", Up: up112},`) {
		t.Fatal("up112 must be registered in the migration list")
	}
	if !strings.Contains(migrationsSource, `{Version: 111, Name: "vehicles_status_no_success_default", Up: up111},`) {
		t.Fatal("up111 must precede up112")
	}
}

// TestUp112ContextBasedMapping verifies up112 remaps legacy campaign statuses
// context-based (per old value, never a blind batch replace) and enforces the
// frozen CARD-04 enum via CHECK.
func TestUp112ContextBasedMapping(t *testing.T) {
	b, err := os.ReadFile("up112.go")
	if err != nil {
		t.Fatalf("read up112.go: %v", err)
	}
	body := string(b)
	for _, want := range []string{
		`WHEN 'CREATED'              THEN 'DRAFT'`,
		`WHEN 'STARTED'              THEN 'READY'`,
		`WHEN 'STARTED_WITH_ERRORS'  THEN 'FAILED'`,
		`WHEN 'REVOKED'              THEN 'CANCELLED'`,
		`WHEN 'CLOSED'               THEN 'COMPLETED'`,
		`chk_ota_campaigns_status`,
		`'DRAFT','READY','RUNNING','PAUSED','COMPLETED','FAILED','CANCELLED'`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("up112 must contain %q", want)
		}
	}
	if strings.Contains(body, "WHEN 'RUNNING'") || strings.Contains(body, "WHEN 'PAUSED'") {
		t.Fatal("up112 must not rewrite already-canonical values (context-based only)")
	}
}
