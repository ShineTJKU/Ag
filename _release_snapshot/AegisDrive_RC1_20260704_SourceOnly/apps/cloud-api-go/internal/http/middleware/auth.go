package middleware

import (
	"context"
	"net/http"
	"slices"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

type contextKey string

const (
	// ClaimsKey stores the parsed JWT claims in the request context.
	ClaimsKey contextKey = "claims"
)

// AuthClaims carries the custom fields we embed in every JWT.
type AuthClaims struct {
	jwt.RegisteredClaims
	Username    string   `json:"username"`
	Permissions []string `json:"permissions"`
}

// Auth is an HTTP middleware that extracts and validates a JWT from the
// Authorization: Bearer <token> header.
func Auth(jwtSecret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			if header == "" {
				http.Error(w, `{"success":false,"code":"UNAUTHORIZED","message":"missing authorization header"}`, http.StatusUnauthorized)
				return
			}

			parts := strings.SplitN(header, " ", 2)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
				http.Error(w, `{"success":false,"code":"UNAUTHORIZED","message":"invalid authorization header format"}`, http.StatusUnauthorized)
				return
			}

			claims := &AuthClaims{}
			token, err := jwt.ParseWithClaims(parts[1], claims, func(t *jwt.Token) (interface{}, error) {
				if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, jwt.ErrSignatureInvalid
				}
				return []byte(jwtSecret), nil
			})
		if err != nil || !token.Valid {
			http.Error(w, `{"success":false,"code":"UNAUTHORIZED","message":"invalid or expired token"}`, http.StatusUnauthorized)
			return
		}

		// Check if the token has been revoked (e.g., user logged out)
		if IsTokenRevoked(claims.ID) {
			http.Error(w, `{"success":false,"code":"UNAUTHORIZED","message":"token has been revoked"}`, http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), ClaimsKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// GetClaims extracts AuthClaims from the request context. Returns nil when
// the middleware was not applied.
func GetClaims(ctx context.Context) *AuthClaims {
	claims, _ := ctx.Value(ClaimsKey).(*AuthClaims)
	return claims
}

// RequirePermission returns middleware that only allows the request to proceed
// when the authenticated user holds at least one of the specified permissions.
func RequirePermission(permissions ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims := GetClaims(r.Context())
			if claims == nil {
				http.Error(w, `{"success":false,"code":"UNAUTHORIZED","message":"authentication required"}`, http.StatusUnauthorized)
				return
			}

			for _, required := range permissions {
				if slices.Contains(claims.Permissions, required) {
					next.ServeHTTP(w, r)
					return
				}
			}

			http.Error(w, `{"success":false,"code":"FORBIDDEN","message":"insufficient permissions"}`, http.StatusForbidden)
		})
	}
}
