package migrations

// migrations_verify.go implements the RUNTIME-CONFIG-01 migration ownership
// model (task sections 23-26):
//
//	apply        -> ONLY the dedicated migration-runner job (cmd/migrate)
//	verify-only  -> default for application containers (cloud-api, workers):
//	                verify schema state, NEVER mutate it
//	disabled     -> explicit skip for strictly pre-conditioned environments
//
// Application containers MUST NOT call RunMigrations. They call
// VerifyMigrations, which only reads schema_migrations and fails closed on
// drift (pending migrations, unknown applied versions, missing table).

import (
	"database/sql"
	"fmt"
	"sort"
)

// MigrationState is a read-only snapshot of the schema migration state.
type MigrationState struct {
	AppliedVersions  []string `json:"applied_versions"`
	ExpectedVersions []string `json:"expected_versions"`
	PendingVersions  []string `json:"pending_versions"`
	UnknownVersions  []string `json:"unknown_versions"`
	MaxApplied       int      `json:"max_applied"`
	MaxExpected      int      `json:"max_expected"`
	Complete         bool     `json:"complete"`
	TableExists      bool     `json:"table_exists"`
	Drift            []string `json:"drift,omitempty"`
}

// AllMigrationVersions returns every version the code base knows, ascending.
func AllMigrationVersions() []int {
	versions := make([]int, 0, len(migrations))
	for _, m := range migrations {
		versions = append(versions, m.Version)
	}
	sort.Ints(versions)
	return versions
}

// MaxMigrationVersion returns the highest known migration version.
func MaxMigrationVersion() int {
	versions := AllMigrationVersions()
	if len(versions) == 0 {
		return 0
	}
	return versions[len(versions)-1]
}

// CheckMigrationState reads the current schema_migrations state without
// writing anything. It never creates tables — if schema_migrations does not
// exist (fresh DB before the migration job), TableExists=false is reported
// and the caller decides (verify-only on a fresh DB is a BLOCKED state: the
// migration job must run first).
func CheckMigrationState(db *sql.DB) (*MigrationState, error) {
	state := &MigrationState{
		ExpectedVersions: intSliceToStrings(AllMigrationVersions()),
		MaxExpected:      MaxMigrationVersion(),
	}

	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM information_schema.TABLES WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'schema_migrations'").Scan(&count); err != nil {
		return nil, fmt.Errorf("migrations: check schema_migrations existence: %w", err)
	}
	if count == 0 {
		state.Drift = append(state.Drift, "schema_migrations table does not exist — migration job (MIGRATIONS_MODE=apply) must run before application start")
		return state, nil
	}
	state.TableExists = true

	applied, err := getAppliedVersions(db)
	if err != nil {
		return nil, fmt.Errorf("migrations: read applied versions: %w", err)
	}
	state.AppliedVersions = intSliceToStrings(applied)
	if len(applied) > 0 {
		state.MaxApplied = applied[len(applied)-1]
	}

	appliedSet := make(map[int]bool, len(applied))
	for _, v := range applied {
		appliedSet[v] = true
	}
	expectedSet := make(map[int]bool, len(state.ExpectedVersions))
	for _, v := range AllMigrationVersions() {
		expectedSet[v] = true
	}
	for _, v := range AllMigrationVersions() {
		if !appliedSet[v] {
			state.PendingVersions = append(state.PendingVersions, fmt.Sprintf("%d", v))
		}
	}
	for _, v := range applied {
		if !expectedSet[v] {
			state.UnknownVersions = append(state.UnknownVersions, fmt.Sprintf("%d", v))
		}
	}
	if len(state.PendingVersions) > 0 {
		state.Drift = append(state.Drift, fmt.Sprintf("pending migrations not applied: %v", state.PendingVersions))
	}
	if len(state.UnknownVersions) > 0 {
		state.Drift = append(state.Drift, fmt.Sprintf("schema_migrations contains versions unknown to this binary: %v (code/image drift?)", state.UnknownVersions))
	}
	state.Complete = len(state.PendingVersions) == 0 && len(state.UnknownVersions) == 0 && state.TableExists
	return state, nil
}

// VerifyMigrations fails closed unless the schema is exactly at the expected
// migration set with no unknown versions. It performs NO writes (it does not
// even create schema_migrations — a fresh DB is BLOCKED until the migration
// job runs). This is the ONLY migration path application containers may take.
func VerifyMigrations(db *sql.DB) error {
	state, err := CheckMigrationState(db)
	if err != nil {
		return err
	}
	if !state.Complete {
		return fmt.Errorf("migrations: schema state verification FAILED (MIGRATIONS_MODE=verify-only): %s", joinDrift(state.Drift))
	}
	return nil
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

func intSliceToStrings(in []int) []string {
	out := make([]string, 0, len(in))
	for _, v := range in {
		out = append(out, fmt.Sprintf("%d", v))
	}
	return out
}
