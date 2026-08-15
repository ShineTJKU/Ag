package middleware

import (
	"database/sql"
	"log/slog"
	"sync"
	"time"
)

// tokenRevocationStore is the package-level JWT revocation store.
//
// BACKEND-BUGFIX-WAVE-A A06 (GOV-AUTHZ-03): revocation is now DURABLE.
// The production entrypoint calls InitTokenRevocationStore(db) AFTER
// migrations.RunMigrations (revoked_tokens table, migration 109) so a revoked
// token stays revoked across process restarts. Without InitTokenRevocationStore
// the store degrades to the previous in-memory map (unit tests / misconfigured
// processes) — that mode is explicitly NON-durable.
//
// The in-memory map is retained as a write-through cache in front of the DB so
// the hot path never blocks on a query for already-seen jtis; a "restarted"
// process has an empty cache and falls through to the durable DB read.
var (
	revokedTokensMu sync.RWMutex
	revokedTokens   = make(map[string]time.Time) // write-through cache + fallback
	revocationDB    *sql.DB
)

// InitTokenRevocationStore wires the durable DB-backed revocation store.
// It must be called with the same *sql.DB used for migrations (the
// revoked_tokens table must exist). Passing nil disables the DB leg.
func InitTokenRevocationStore(db *sql.DB) {
	revokedTokensMu.Lock()
	defer revokedTokensMu.Unlock()
	revocationDB = db
	if db == nil {
		slog.Warn("token revocation: durable store not configured — revocations will NOT survive restart")
	}
}

// RevokeToken adds a token's JTI to the revocation list with its expiry time.
// After the expiry time passes, the entry is eligible for cleanup.
func RevokeToken(jti string, expiresAt time.Time) {
	if jti == "" {
		return
	}
	revokedTokensMu.Lock()
	revokedTokens[jti] = expiresAt
	db := revocationDB
	revokedTokensMu.Unlock()

	if db != nil {
		if _, err := db.Exec(`
			INSERT INTO revoked_tokens (jti, expires_at, created_at)
			VALUES (?, ?, NOW())
			ON DUPLICATE KEY UPDATE expires_at = VALUES(expires_at)`, jti, expiresAt); err != nil {
			// The in-memory cache still holds the revocation for this process,
			// but durability is lost — surface it loudly.
			slog.Warn("token revocation: durable insert failed (revocation not persisted across restart)", "jti", jti, "error", err.Error())
		}
	}
	cleanupRevoked()
}

// IsTokenRevoked checks if a token's JTI has been revoked and is still within
// its validity period. When the durable store is configured it falls through to
// the DB for jtis not in the local cache (restart-safe).
func IsTokenRevoked(jti string) bool {
	if jti == "" {
		return false
	}
	revokedTokensMu.RLock()
	expiry, exists := revokedTokens[jti]
	db := revocationDB
	revokedTokensMu.RUnlock()

	if exists {
		// If the token has already expired naturally, it doesn't need to be in
		// the revocation list anymore — the JWT validation will reject it.
		return time.Now().Before(expiry)
	}
	if db == nil {
		return false
	}
	var expiresAt time.Time
	err := db.QueryRow(`SELECT expires_at FROM revoked_tokens WHERE jti = ?`, jti).Scan(&expiresAt)
	if err == nil {
		revokedTokensMu.Lock()
		revokedTokens[jti] = expiresAt // write-through cache
		revokedTokensMu.Unlock()
		return time.Now().Before(expiresAt)
	}
	if err != sql.ErrNoRows {
		slog.Warn("token revocation: durable read failed", "jti", jti, "error", err.Error())
	}
	return false
}

// cleanupRevoked removes expired entries from the local cache.
// Must be called with the write lock held (or after releasing it — entries are
// idempotent to re-remove).
func cleanupRevoked() {
	now := time.Now()
	revokedTokensMu.Lock()
	defer revokedTokensMu.Unlock()
	for jti, expiry := range revokedTokens {
		if now.After(expiry) {
			delete(revokedTokens, jti)
		}
	}
}
