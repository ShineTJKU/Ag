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

	api, err := keri.NewVerifierAPI(db)
	if err != nil {
		log.Fatalf("init keri api: %v", err)
	}

	log.Printf("keri-verifier-go listening on %s (authority=go)", addr)
	if err := http.ListenAndServe(addr, api.Handler()); err != nil {
		log.Fatalf("serve: %v", err)
	}
}
