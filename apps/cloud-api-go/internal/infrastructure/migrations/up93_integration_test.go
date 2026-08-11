//go:build integration

// up93 real-DB migration verification (RM2-10 Bounded Cross-Domain Propagation,
// decision L). Resets the schema, runs the full chain up1..up93 against the
// REAL RM2 test MySQL, then asserts:
//
//   - risk_propagation_rules exists with the exact task-card columns
//     (rule_id/source_domain/source_event_type/target_domain/target_effect/
//     scope_selector/created_at);
//   - the default bounded propagation matrix is seeded (Gateway fork -> 3x FREEZE;
//     DK compromise -> DK only; V2X malicious -> V2X LOWER_TRUST only);
//   - target_effect CHECK rejects an out-of-set value;
//   - uq_propagation_rule rejects a duplicate (source,event,target,effect,scope)
//     rule;
//   - a second RunMigrations is a no-op (idempotent).
package migrations

import (
	"database/sql"
	"fmt"
	"testing"

	_ "github.com/go-sql-driver/mysql"
)

func TestUp93RealDB(t *testing.T) {
	db, err := sql.Open("mysql", testMigrationDSN())
	if err != nil {
		t.Fatalf("open mysql: %v", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		t.Fatalf("mysql unreachable (ensure aegisdrive-rm2-mysql is up): %v", err)
	}

	resetSchema(t, db)
	t.Setenv("AEGIS_BOOTSTRAP_ADMIN_PASSWORD", "integration-admin-test-pw")
	if err := RunMigrations(db); err != nil {
		t.Fatalf("RunMigrations: %v", err)
	}

	// 1. table exists with the exact task-card columns.
	assertUp93Columns(t, db, "risk_propagation_rules",
		"rule_id", "source_domain", "source_event_type", "target_domain",
		"target_effect", "scope_selector", "created_at")

	// 2. default bounded matrix is seeded verbatim.
	type wantRule struct{ ruleID, src, evt, tgt, eff, scope string }
	want := []wantRule{
		{"prop-gw-fork-ota", "GATEWAY", "CONTROL_FORK", "OTA", "FREEZE", "*"},
		{"prop-gw-fork-dk", "GATEWAY", "CONTROL_FORK", "DK", "FREEZE", "*"},
		{"prop-gw-fork-v2x", "GATEWAY", "CONTROL_FORK", "V2X", "FREEZE", "*"},
		{"prop-dk-comp-dk", "DK", "DEVICE_COMPROMISE", "DK", "FREEZE", "*"},
		{"prop-v2x-mal-v2x", "V2X", "V2X_MALICIOUS", "V2X", "LOWER_TRUST", "*"},
	}
	for _, wr := range want {
		if err := assertPropagationRule(t, db, wr.ruleID, wr.src, wr.evt, wr.tgt, wr.eff, wr.scope); err != nil {
			t.Fatalf("seeded rule %s: %v", wr.ruleID, err)
		}
	}

	// 3. bounded matrix invariant: unrelated domains have NO rule row (blast radius).
	//    A DK compromise must NOT seed any OTA/V2X row; a V2X malicious event must
	//    NOT seed any OTA/DK row. Query all rows and assert no forbidden pair.
	forbidden := [][2]string{
		{"DK", "OTA"}, {"DK", "V2X"},
		{"V2X", "OTA"}, {"V2X", "DK"},
	}
	for _, fp := range forbidden {
		if err := assertNoPropagationPair(t, db, fp[0], fp[1]); err != nil {
			t.Fatalf("bounded matrix violation (src=%s tgt=%s): %v", fp[0], fp[1], err)
		}
	}

	// 4. target_effect CHECK rejects an out-of-set value.
	if _, err := db.Exec(
		`INSERT INTO risk_propagation_rules
		   (rule_id, source_domain, source_event_type, target_domain, target_effect, scope_selector)
		 VALUES ('prop-bad', 'GATEWAY', 'CONTROL_FORK', 'OTA', 'BLAST', '*')`); err == nil {
		t.Fatalf("risk_propagation_rules target_effect CHECK must reject an out-of-set value")
	}

	// 5. uq_propagation_rule rejects a duplicate (source,event,target,effect,scope).
	if _, err := db.Exec(
		`INSERT INTO risk_propagation_rules
		   (rule_id, source_domain, source_event_type, target_domain, target_effect, scope_selector)
		 VALUES ('prop-gw-fork-ota-dup', 'GATEWAY', 'CONTROL_FORK', 'OTA', 'FREEZE', '*')`); err == nil {
		t.Fatalf("uq_propagation_rule must reject a duplicate propagation rule")
	}

	// 6. idempotent re-run is a no-op.
	if err := RunMigrations(db); err != nil {
		t.Fatalf("second RunMigrations: %v", err)
	}
	assertUp93Columns(t, db, "risk_propagation_rules", "rule_id")
}

func assertPropagationRule(t *testing.T, db *sql.DB, ruleID, src, evt, tgt, eff, scope string) error {
	t.Helper()
	var gotSrc, gotEvt, gotTgt, gotEff, gotScope string
	err := db.QueryRow(
		`SELECT source_domain, source_event_type, target_domain, target_effect, scope_selector
		 FROM risk_propagation_rules WHERE rule_id = ?`, ruleID).
		Scan(&gotSrc, &gotEvt, &gotTgt, &gotEff, &gotScope)
	if err != nil {
		return err
	}
	if gotSrc != src || gotEvt != evt || gotTgt != tgt || gotEff != eff || gotScope != scope {
		return fmt.Errorf("rule %s = (%s,%s,%s,%s,%s), want (%s,%s,%s,%s,%s)",
			ruleID, gotSrc, gotEvt, gotTgt, gotEff, gotScope, src, evt, tgt, eff, scope)
	}
	return nil
}

func assertNoPropagationPair(t *testing.T, db *sql.DB, src, tgt string) error {
	t.Helper()
	var n int
	if err := db.QueryRow(
		`SELECT COUNT(*) FROM risk_propagation_rules WHERE source_domain = ? AND target_domain = ?`,
		src, tgt).Scan(&n); err != nil {
		return err
	}
	if n != 0 {
		return fmt.Errorf("unexpected rule row(s) for forbidden unbounded pair %s->%s (count=%d); bounded matrix requires 0",
			src, tgt, n)
	}
	return nil
}

func assertUp93Columns(t *testing.T, db *sql.DB, table string, want ...string) {
	t.Helper()
	rows, err := db.Query(
		`SELECT COLUMN_NAME FROM information_schema.columns
		 WHERE table_schema = DATABASE() AND table_name = ?`, table)
	if err != nil {
		t.Fatalf("list columns of %s: %v", table, err)
	}
	defer rows.Close()
	have := map[string]bool{}
	for rows.Next() {
		var c string
		if err := rows.Scan(&c); err != nil {
			t.Fatalf("scan column of %s: %v", table, err)
		}
		have[c] = true
	}
	for _, c := range want {
		if !have[c] {
			t.Fatalf("table %s missing column %q", table, c)
		}
	}
}
