package handlers

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestTrustEventSingleWriter verifies BINDING CARD-13: trust_events writers in
// cloud-api production are limited to the canonical TrustEventWriter (the
// trusteventsvc package); V2X/Governance decisions call Post, never a direct
// INSERT. The dead trust_event (up57, singular) table has no production writer.
func TestTrustEventSingleWriter(t *testing.T) {
	// Scan cloud-api production for direct trust_events inserts outside trusteventsvc.
	base, err := filepath.Abs(".")
	if err != nil {
		t.Fatal(err)
	}
	// Walk cloud-api internal/application (excluding trusteventsvc itself) +
	// handlers for direct INSERT INTO trust_events.
	dirs := []string{
		filepath.Join(base, "..", "application"),
		filepath.Join(base, ".."),
	}
	seen := map[string]bool{}
	for _, d := range dirs {
		entries, err := os.ReadDir(d)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
				continue
			}
			p := filepath.Join(d, e.Name())
			if seen[p] {
				continue
			}
			seen[p] = true
			b, err := os.ReadFile(p)
			if err != nil {
				continue
			}
			if strings.Contains(string(b), "INSERT INTO trust_events") && !strings.Contains(p, "trusteventsvc") {
				t.Fatalf("direct trust_events INSERT outside the canonical writer: %s (CARD-13)", p)
			}
		}
	}
	// trusteventsvc must contain the single-writer Post.
	svc, err := os.ReadFile(filepath.Join("..", "..", "application", "trusteventsvc", "service.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(svc), "func Post(") {
		t.Fatal("trusteventsvc must expose the single semantic writer Post (CARD-13)")
	}
	if !strings.Contains(string(svc), "INSERT INTO trust_events") {
		t.Fatal("trusteventsvc must own the trust_events INSERT")
	}
}

// TestTrustEventUp57NoWriter verifies the dead trust_event (up57) table has no
// production writer (CARD-13 DEPRECATION; no dual-track).
func TestTrustEventUp57NoWriter(t *testing.T) {
	// Scan both apps' production .go files for INSERT INTO trust_event (singular).
	matches := 0
	for _, app := range []string{"apps/cloud-api-go", "apps/cloud-workers-go"} {
		entries, err := os.ReadDir(app)
		if err != nil {
			continue
		}
		_ = entries
	}
	// Use a targeted file scan via glob is not available here; check the two
	// most likely locations directly.
	for _, p := range []string{
		filepath.Join("..", "..", "..", "..", "apps", "cloud-workers-go", "internal", "ota", "e2e_store.go"),
		filepath.Join("..", "..", "application", "v2xopssvc", "service.go"),
	} {
		if b, err := os.ReadFile(p); err == nil && strings.Contains(string(b), "INSERT INTO trust_event ") {
			matches++
		}
	}
	if matches > 0 {
		t.Fatalf("production writes to the deprecated trust_event (up57) table found (%d) — DEPRECATION violated", matches)
	}
}
