package handlers

import (
	"database/sql"
	"testing"
	"time"
)

// TestBuildControlStateProjection verifies BINDING CARD-05:
//   - control_states projection is DERIVED (never AUTHORITATIVE)
//   - freshness is CURRENT/STALE/UNKNOWN from verified_at
//   - effective_authority is never derived from control_states (UNKNOWN)
func TestBuildControlStateProjection(t *testing.T) {
	now := time.Now()
	cases := []struct {
		name        string
		verifiedAt  sql.NullTime
		wantFresh   string
	}{
		{"current", sql.NullTime{Time: now, Valid: true}, "CURRENT"},
		{"stale", sql.NullTime{Time: now.Add(-48 * time.Hour), Valid: true}, "STALE"},
		{"unknown", sql.NullTime{}, "UNKNOWN"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := buildControlStateProjection(7, "digest", "ACTIVE", "keri-verifier", tc.verifiedAt)
			if p["authority"] != "DERIVED" {
				t.Fatalf("authority=%v want DERIVED", p["authority"])
			}
			if p["freshness"] != tc.wantFresh {
				t.Fatalf("freshness=%v want %s", p["freshness"], tc.wantFresh)
			}
			if p["effective_authority"] != "UNKNOWN" {
				t.Fatalf("effective_authority=%v want UNKNOWN (must not be derived from control_states)", p["effective_authority"])
			}
			if p["status"] != "ACTIVE" {
				t.Fatalf("status=%v want ACTIVE carried through", p["status"])
			}
			if p["verification_source"] != "keri-verifier" {
				t.Fatalf("verification_source=%v", p["verification_source"])
			}
		})
	}
}
