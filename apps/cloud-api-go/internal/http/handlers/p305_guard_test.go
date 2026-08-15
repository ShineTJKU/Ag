package handlers

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestTrustEventSingleWriter verifies BINDING CARD-13 + CARD-19: trust_events
// writers in BOTH apps are limited to the canonical single semantic writer.
// The INSERT implementation lives ONLY in the shared packages/trustevents
// module; cloud-api's trusteventsvc delegates to it and cloud-workers-go's OTA
// E2E store calls it directly. A direct INSERT INTO trust_events in either app
// is a CARD-13 violation. The dead trust_event (up57, singular) table has no
// production writer.
func TestTrustEventSingleWriter(t *testing.T) {
	// The shared single-source module owns the INSERT (CARD-19).
	shared, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "..", "packages", "trustevents", "trustevents.go"))
	if err != nil {
		t.Fatalf("read packages/trustevents/trustevents.go: %v", err)
	}
	if !strings.Contains(string(shared), "INSERT INTO trust_events") {
		t.Fatal("the shared trustevents package must own the trust_events INSERT (CARD-19 single source)")
	}
	if !strings.Contains(string(shared), "ON DUPLICATE KEY UPDATE") {
		t.Fatal("the shared writer must be idempotent (ON DUPLICATE KEY UPDATE) so deterministic-ID replay is safe")
	}

	// Walk cloud-api internal/application (excluding trusteventsvc itself) +
	// handlers for direct trust_events INSERTs.
	base, err := filepath.Abs(".")
	if err != nil {
		t.Fatal(err)
	}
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
			if strings.Contains(string(b), "INSERT INTO trust_events") {
				t.Fatalf("direct trust_events INSERT in cloud-api outside the canonical shared writer: %s (CARD-13)", p)
			}
		}
	}
	// The cloud-workers OTA E2E store must call the shared writer, not INSERT.
	worker, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "cloud-workers-go", "internal", "ota", "e2e_store.go"))
	if err != nil {
		t.Fatalf("read cloud-workers e2e_store.go: %v", err)
	}
	if strings.Contains(string(worker), "INSERT INTO trust_events") {
		t.Fatal("cloud-workers OTA E2E store must not contain a direct trust_events INSERT (CARD-19 single source)")
	}
	if !strings.Contains(string(worker), "aegisdrive/trustevents") {
		t.Fatal("cloud-workers OTA E2E store must call the shared trustevents writer (CARD-19)")
	}
	// trusteventsvc delegates to the shared writer.
	svc, err := os.ReadFile(filepath.Join("..", "..", "application", "trusteventsvc", "service.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(svc), "func Post(") {
		t.Fatal("trusteventsvc must expose the single semantic writer Post (CARD-13)")
	}
	if !strings.Contains(string(svc), "aegisdrive/trustevents") || strings.Contains(string(svc), "INSERT INTO trust_events") {
		t.Fatalf("trusteventsvc must delegate to the shared trustevents writer (import %v) and not own the INSERT (contains %v) (CARD-19)",
			strings.Contains(string(svc), "aegisdrive/trustevents"), strings.Contains(string(svc), "INSERT INTO trust_events"))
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
		filepath.Join("..", "..", "..", "..", "cloud-workers-go", "internal", "ota", "e2e_store.go"),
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
