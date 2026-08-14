// Command keri-verifier-go is the G9 Go KERI HTTP authority service.
//
// It serves the same HTTP surface as the Python keri-verifier (falcon):
//
//	POST /v1/events/verify      — verify + apply a control event
//	GET  /v1/aids/{aid}/state   — authoritative current state
//	POST /v1/aids/{aid}/recover — recovery transition
//
// Backed by DurableKELStore (MySQL) — the G9 authoritative state for the Go
// authority. Routing is controlled externally via AEGIS_KERI_VERIFIER_URL
// (G9 cutover gate C6: env is the single routing control point).
//
// Env:
//
//	KERI_GO_DSN   MySQL DSN (required)
//	LISTEN_ADDR   listen address (default ":8600" — CONTAINER_PORT, matches
//	              Python keri-verifier; G10-B B0 port normalization)
//	KERI_GO_DSN   MySQL DSN (required)
package main

import (
	"log"
	"net/http"
	"os"

	"database/sql"

	_ "github.com/go-sql-driver/mysql"

	"aegisdrive/cloud-workers-go/internal/controlstate"
	"aegisdrive/cloud-workers-go/internal/keri"
)

func main() {
	dsn := os.Getenv("KERI_GO_DSN")
	if dsn == "" {
		log.Fatal("KERI_GO_DSN required")
	}
	addr := os.Getenv("LISTEN_ADDR")
	if addr == "" {
		addr = ":8600" // CONTAINER_PORT (G10-B B0: normalized to 8600)
	}

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("open mysql: %v", err)
	}
	defer db.Close()

	api, err := keri.NewVerifierAPIWithSink(db, sinkFor(db))
	if err != nil {
		log.Fatalf("init keri api: %v", err)
	}

	log.Printf("keri-verifier-go listening on %s (authority=go, verified-control-state sink wired)", addr)
	if err := http.ListenAndServe(addr, api.Handler()); err != nil {
		log.Fatalf("serve: %v", err)
	}
}

// sinkFor returns the production VerifiedControlStateSink that projects a
// verified KEL commit into the derived control read state
// (control_events + control_states, migration up80). PRE-CPDL-KERI-02:
// kel_* is the single KERI authority; control state is derived ONLY after a
// valid KEL commit, and ONLY through this sink. The sink never re-verifies
// and never applies KEL state.
func sinkFor(db *sql.DB) controlstate.VerifiedControlStateSink {
	return controlstate.NewSQLControlStateStore(db)
}
