// Command migrate runs the Go schema migrations against the configured MySQL
// database. It is the real, current migration entry point that the
// aegis-db-migrate.ps1 operator script invokes (GAP-R3): the script previously
// called a removed Python init_db; now it delegates to this binary, which runs
// migrations.RunMigrations (the authoritative Go migration chain).
//
// Usage:
//
//	SET DATABASE_URL=mysql+pymysql://user:password@127.0.0.1:3306/aegisdrive
//	go run ./cmd/migrate
package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/go-sql-driver/mysql"

	"aegisdrive/cloud-api-go/internal/config"
	"aegisdrive/cloud-api-go/internal/infrastructure/migrations"
)

func main() {
	cfg := config.Load()
	db, err := sql.Open("mysql", cfg.DSN)
	if err != nil {
		log.Fatalf("migrate: open mysql: %v", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		log.Fatalf("migrate: ping mysql: %v", err)
	}
	if err := migrations.RunMigrations(db); err != nil {
		log.Fatalf("migrate: %v", err)
	}
	fmt.Println("AegisDrive MySQL schema migration complete (Go RunMigrations)")
	os.Exit(0)
}
