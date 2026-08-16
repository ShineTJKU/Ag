// Command migrate is the DEDICATED migration-runner job
// (RUNTIME-CONFIG-01 §23-26). It is the ONLY process that may apply schema
// migrations (MIGRATIONS_MODE=apply). Application containers (cloud-api,
// workers) run MIGRATIONS_MODE=verify-only and never mutate the schema.
//
// Usage:
//
//	# apply (default — the migration job; runs every pending migration then
//	# verifies the resulting state; also reconciles the bootstrap admin)
//	go run ./cmd/migrate
//
//	# verify only (no writes at all — schema_migrations is not even created)
//	go run ./cmd/migrate -verify
//
// Exit code 0 = state at expected max, 1 = any failure (deployment BLOCKED).
package main

import (
	"database/sql"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	_ "github.com/go-sql-driver/mysql"

	"aegisdrive/cloud-api-go/internal/buildinfo"
	"aegisdrive/cloud-api-go/internal/config"
	"aegisdrive/cloud-api-go/internal/infrastructure/migrations"
)

func main() {
	verifyOnly := flag.Bool("verify", false, "verify-only: check schema state, apply nothing")
	flag.Parse()

	cfg := config.Load()
	db, err := sql.Open("mysql", cfg.DSN)
	if err != nil {
		log.Fatalf("migrate: open mysql: %v", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		log.Fatalf("migrate: ping mysql: %v", err)
	}

	// Materialize the bootstrap admin password from the mounted secret file
	// (AEGIS_BOOTSTRAP_ADMIN_PASSWORD_FILE, docker-secret pattern) into the env
	// variable the migration chain expects (up22 / EnsureBootstrapAdmin).
	if f := os.Getenv("AEGIS_BOOTSTRAP_ADMIN_PASSWORD_FILE"); f != "" {
		if b, err := os.ReadFile(f); err == nil {
			if pw := strings.TrimSpace(string(b)); pw != "" {
				os.Setenv("AEGIS_BOOTSTRAP_ADMIN_PASSWORD", pw)
			}
		}
	}

	log.Printf("migrate job identity: git_commit=%s version=%s build_time=%s profile=%s",
		buildinfo.GitCommit, buildinfo.Version, buildinfo.BuildTime, cfg.ConfigProfile)

	if *verifyOnly {
		state, err := migrations.CheckMigrationState(db)
		if err != nil {
			log.Fatalf("migrate -verify: %v", err)
		}
		if !state.Complete {
			fmt.Printf("AegisDrive migration VERIFY FAILED: %s\n", joinDrift(state.Drift))
			os.Exit(1)
		}
		fmt.Printf("AegisDrive migration VERIFY PASS (max_applied=%d max_expected=%d)\n", state.MaxApplied, state.MaxExpected)
		os.Exit(0)
	}

	// apply mode — the migration job. Writes are expected and exclusive to this
	// job; a concurrent runner is prevented by the schema_migrations unique
	// version key (recordMigration fails on duplicate) plus the operator's
	// one-shot job topology.
	if err := migrations.RunMigrations(db); err != nil {
		log.Fatalf("migrate: %v", err)
	}
	// Bootstrap admin reconciliation belongs to the migration job, not to
	// application startup (which is verify-only and must not write).
	if err := migrations.EnsureBootstrapAdmin(db); err != nil {
		log.Fatalf("migrate bootstrap admin: %v", err)
	}
	state, err := migrations.CheckMigrationState(db)
	if err != nil {
		log.Fatalf("migrate: verify after apply: %v", err)
	}
	if !state.Complete {
		fmt.Printf("AegisDrive migration apply produced INCOMPLETE state: %s\n", joinDrift(state.Drift))
		os.Exit(1)
	}
	fmt.Printf("AegisDrive MySQL schema migration complete (max_applied=%d max_expected=%d)\n", state.MaxApplied, state.MaxExpected)
	os.Exit(0)
}

func joinDrift(drift []string) string {
	out := ""
	for i, d := range drift {
		if i > 0 {
			out += "; "
		}
		out += d
	}
	if out == "" {
		out = "unknown"
	}
	return out
}
