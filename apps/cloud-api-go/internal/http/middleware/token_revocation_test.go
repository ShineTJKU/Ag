package middleware

import (
	"testing"
	"time"
)

// TestRevokeTokenMarksJti verifies RevokeToken + IsTokenRevoked close the loop
// for a token carrying a jti (F-010 regression): after logout, a request with
// the same jti is rejected. An EMPTY jti must NEVER be treated as revoked.
func TestRevokeTokenMarksJti(t *testing.T) {
	RevokeToken("jti-accept-1", time.Now().Add(time.Hour))
	if !IsTokenRevoked("jti-accept-1") {
		t.Fatal("revoked jti must be reported as revoked")
	}
	if IsTokenRevoked("jti-accept-never-used") {
		t.Fatal("unused jti must not be reported as revoked")
	}
	if IsTokenRevoked("") {
		t.Fatal("empty jti must not be reported as revoked (tokens without jti are not revocable)")
	}
}
