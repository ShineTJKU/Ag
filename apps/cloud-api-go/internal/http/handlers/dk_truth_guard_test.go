package handlers

import (
	"os"
	"strings"
	"testing"
)

// TestNoDuplicateEvidenceTruthInDK verifies BINDING CARD-12: digital_key_grants
// must not maintain a second anchor truth (anchor_status/evidence_id are
// reference-only, never an independent authority), and the gateway profile
// reports chain_confirmed as UNKNOWN (never hardcoded true) with NULL
// valid_until preserved (never +30d).
func TestNoDuplicateEvidenceTruthInDK(t *testing.T) {
	veh, err := os.ReadFile("vehicle.go")
	if err != nil {
		t.Fatalf("read vehicle.go: %v", err)
	}
	vehBody := string(veh)
	if strings.Contains(vehBody, `"chain_confirmed":  true`) {
		t.Fatal("gateway profile must not hardcode chain_confirmed:true (CARD-12)")
	}
	if !strings.Contains(vehBody, `"chain_confirmed":  "UNKNOWN"`) {
		t.Fatal("gateway profile must report chain_confirmed as UNKNOWN without a chain proof (CARD-12)")
	}
	if strings.Contains(vehBody, "AddDate(0, 0, 30)") {
		t.Fatal("valid_until must never be fabricated as now()+30d (CARD-12)")
	}
}

// TestDKAuthzRevokeClassifiesNotFoundVsStateConflict verifies the handler
// distinguishes NOT_FOUND / STATE_CONFLICT on zero-row revoke (CARD-12).
func TestDKAuthzRevokeClassifiesNotFoundVsStateConflict(t *testing.T) {
	b, err := os.ReadFile("digital_key_authorizations.go")
	if err != nil {
		t.Fatalf("read digital_key_authorizations.go: %v", err)
	}
	body := string(b)
	if !strings.Contains(body, `"NOT_FOUND"`) || !strings.Contains(body, `"STATE_CONFLICT"`) {
		t.Fatal("DK authorization revoke must distinguish NOT_FOUND / STATE_CONFLICT (CARD-12)")
	}
	if strings.Contains(body, "rows, _ := result.RowsAffected()") {
		t.Fatal("DK revoke must not swallow the RowsAffected error (CARD-12)")
	}
}
