package config

import (
	"os"
	"testing"
)

// TestParseDatabaseURL_EnablesMultiStatements verifies the migration chain can
// run through production entrypoints: the go-sql-driver DSN produced by
// parseDatabaseURL MUST carry multiStatements=true because the historical
// migration up96 (immutable per registry iron rule #1) issues two CREATE TABLE
// statements in a single db.Exec. Without it a Fresh DB migration from zero
// fails (P4 REAL acceptance gate: Fresh DB PASS).
func TestParseDatabaseURL_EnablesMultiStatements(t *testing.T) {
	dsn := parseDatabaseURL("mysql+pymysql://aegis_rm2_test:rm2_test_pw_2026@127.0.0.1:33308/aegisdrive_p4_fresh?charset=utf8mb4")
	want := "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_p4_fresh?charset=utf8mb4&parseTime=True&loc=Local&multiStatements=true"
	if dsn != want {
		t.Fatalf("parseDatabaseURL DSN mismatch:\n got: %s\nwant: %s", dsn, want)
	}
}

// TestValidateSecrets_RejectsKnownInsecureDefaults verifies RM2-00A fail-closed:
// each known insecure default secret must be rejected.
func TestValidateSecrets_RejectsKnownInsecureDefaults(t *testing.T) {
	cases := []struct {
		name  string
		value string
	}{
		{"JWT_SECRET", "change-me-local-demo"},
		{"OTA_KEY_WRAP_SECRET", "aegisdrive-kek-32-bytes-dev-key!!"},
		{"AEGIS_BOOTSTRAP_ADMIN_PASSWORD", "AegisDrive@123456"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			os.Setenv(tc.name, tc.value)
			defer os.Unsetenv(tc.name)
			if err := ValidateSecrets(); err == nil {
				t.Fatalf("ValidateSecrets() accepted known insecure default %q for %s (RM2-00A fail-closed violated)", tc.value, tc.name)
			}
		})
	}
}

// TestValidateSecrets_AllowsSafeValues verifies that non-default (random)
// secrets pass the guard.
func TestValidateSecrets_AllowsSafeValues(t *testing.T) {
	safe := map[string]string{
		"JWT_SECRET":                    "9f8e7d6c5b4a39281706f5e4d3c2b1a0-random-rm2",
		"OTA_KEY_WRAP_SECRET":           "rm2-random-kek-64-char-string-0123456789abcdef0123456789abcdef",
		"AEGIS_BOOTSTRAP_ADMIN_PASSWORD": "Rm2!Secure#Admin$2026@Passw0rd",
	}
	for k, v := range safe {
		os.Setenv(k, v)
		defer os.Unsetenv(k)
	}
	if err := ValidateSecrets(); err != nil {
		t.Fatalf("ValidateSecrets() rejected safe values: %v", err)
	}
}
