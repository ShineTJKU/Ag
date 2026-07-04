package middleware

import (
	"sync"
	"time"
)

// tokenRevocationStore is an in-memory store for revoked JWT tokens.
// Entries auto-expire after the token's original expiry time.
var (
	revokedTokens   = make(map[string]time.Time)
	revokedTokensMu sync.RWMutex
)

// RevokeToken adds a token's JTI to the revocation list with its expiry time.
// After the expiry time passes, the entry is eligible for cleanup.
func RevokeToken(jti string, expiresAt time.Time) {
	if jti == "" {
		return
	}
	revokedTokensMu.Lock()
	defer revokedTokensMu.Unlock()
	revokedTokens[jti] = expiresAt
	cleanupRevoked()
}

// IsTokenRevoked checks if a token's JTI has been revoked and is still within
// its validity period.
func IsTokenRevoked(jti string) bool {
	if jti == "" {
		return false
	}
	revokedTokensMu.RLock()
	expiry, exists := revokedTokens[jti]
	revokedTokensMu.RUnlock()
	if !exists {
		return false
	}
	// If the token has already expired naturally, it doesn't need to be in
	// the revocation list anymore — the JWT validation will reject it.
	return time.Now().Before(expiry)
}

// cleanupRevoked removes expired entries from the revocation list.
// Must be called with the write lock held.
func cleanupRevoked() {
	now := time.Now()
	for jti, expiry := range revokedTokens {
		if now.After(expiry) {
			delete(revokedTokens, jti)
		}
	}
}
