package handlers

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestEffectiveAuthorityProductionWired verifies P3-04: the EffectiveAuthority
// chain is production-wired — handlers.go constructs the production
// authorityruntime (gates consume it) and the decision store persists the
// snapshot to authority_snapshots (the canonical up83 table), while the up68
// effective_authority_snapshots table has no production writer (LEGACY dead).
func TestEffectiveAuthorityProductionWired(t *testing.T) {
	h, err := os.ReadFile("handlers.go")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(h), "authorityruntime.NewAuthorizationHost(authorityruntime.NewProductionRuntime(db))") {
		t.Fatal("handlers must wire the production authority runtime (P3-04)")
	}

	store, err := os.ReadFile(filepath.Join("..", "..", "authorityruntime", "store.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(store), "INSERT INTO authority_snapshots") {
		t.Fatal("decision store must persist to authority_snapshots (canonical up83 table)")
	}
	if strings.Contains(string(store), "INSERT INTO effective_authority_snapshots") {
		t.Fatal("decision store must NOT write the dead up68 effective_authority_snapshots table")
	}
}

// TestControlStateWritersAreCanonical verifies control_states writers are the
// canonical sink (controlstate/sql_store.go) plus the upstream KERI engine
// rebuild (internal/keri) — never an HTTP handler.
func TestControlStateWritersAreCanonical(t *testing.T) {
	// Scan the cloud-api handlers dir for any direct control_states insert.
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		b, err := os.ReadFile(e.Name())
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(b), "INSERT INTO control_states") {
			t.Fatalf("handler %s must not write control_states (sink is the sole backend writer)", e.Name())
		}
	}
}
