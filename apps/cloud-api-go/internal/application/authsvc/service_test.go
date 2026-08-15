package authsvc

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"aegisdrive/cloud-api-go/internal/domain/auth"
)

// TestGenerateTokenCarriesJti verifies every generated token carries a unique
// jti claim so Logout revocation (revoked_tokens / IsTokenRevoked) can take
// effect. Regression for AEGISDRIVE-API-FULL-CONTRACT-ACCEPTANCE-V1 F-010:
// tokens without jti made logout a no-op (claims.ID == "" never matched).
func TestGenerateTokenCarriesJti(t *testing.T) {
	s := NewAuthService("test-secret-for-jti")
	u := &auth.User{ID: 1, Username: "u", Status: "ACTIVE"}

	seen := map[string]bool{}
	for i := 0; i < 5; i++ {
		tok, err := s.generateToken(u, []string{"read"})
		if err != nil {
			t.Fatalf("generateToken: %v", err)
		}
		claims := &jwt.MapClaims{}
		p := jwt.NewParser()
		if _, _, err := p.ParseUnverified(tok, claims); err != nil {
			t.Fatalf("parse token: %v", err)
		}
		jti, _ := (*claims)["jti"].(string)
		if jti == "" {
			t.Fatal("token must carry a non-empty jti claim")
		}
		if seen[jti] {
			t.Fatalf("jti must be unique across tokens, got duplicate %q", jti)
		}
		seen[jti] = true
	}
}

// TestTokenExpiry verifies the generated token carries a 24h expiry.
func TestTokenExpiry(t *testing.T) {
	s := NewAuthService("test-secret-for-exp")
	u := &auth.User{ID: 2, Username: "u2", Status: "ACTIVE"}
	tok, err := s.generateToken(u, nil)
	if err != nil {
		t.Fatal(err)
	}
	claims := &jwt.MapClaims{}
	p := jwt.NewParser()
	if _, _, err := p.ParseUnverified(tok, claims); err != nil {
		t.Fatal(err)
	}
	exp, ok := (*claims)["exp"].(float64)
	if !ok {
		t.Fatal("token must carry exp")
	}
	if time.Until(time.Unix(int64(exp), 0)) < 23*time.Hour {
		t.Fatalf("token expiry must be ~24h, got %v", time.Until(time.Unix(int64(exp), 0)))
	}
}
