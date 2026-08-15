package authsvc

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"aegisdrive/cloud-api-go/internal/domain/auth"
)

// ErrAccountDisabled is returned by Login when the account exists and the
// password is correct but the user status is not ACTIVE. The HTTP layer maps
// it to 403 FORBIDDEN / ACCOUNT_DISABLED (AEGISDRIVE-API-FULL-CONTRACT-
// ACCEPTANCE-V1 F-011: previously a DISABLED account could still obtain a
// valid token).
var ErrAccountDisabled = errors.New("authsvc: account is disabled")

// AuthService provides authentication and authorisation operations.
type AuthService struct {
	jwtSecret string
}

// NewAuthService creates an AuthService with the configured JWT secret.
func NewAuthService(jwtSecret string) *AuthService {
	return &AuthService{jwtSecret: jwtSecret}
}

// Login verifies the user's password and returns a signed JWT token together
// with the user object.
func (s *AuthService) Login(ctx context.Context, db *sql.DB, username, password string) (string, *auth.User, error) {
	user, err := s.findUserByUsername(ctx, db, username)
	if err != nil {
		return "", nil, fmt.Errorf("authsvc: login: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return "", nil, errors.New("authsvc: invalid username or password")
	}

	// F-011: DISABLED / non-ACTIVE accounts must never receive a token.
	if user.Status != "ACTIVE" {
		return "", nil, ErrAccountDisabled
	}

	permissions, err := s.GetPermissions(ctx, db, user.ID)
	if err != nil {
		return "", nil, fmt.Errorf("authsvc: get permissions: %w", err)
	}

	token, err := s.generateToken(user, permissions)
	if err != nil {
		return "", nil, fmt.Errorf("authsvc: generate token: %w", err)
	}

	return token, user, nil
}

// GetPermissions returns the list of permission codes assigned to the user.
func (s *AuthService) GetPermissions(ctx context.Context, db *sql.DB, userID int64) ([]string, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT p.permission_code
		FROM permissions p
		INNER JOIN role_permissions rp ON p.id = rp.permission_id
		INNER JOIN user_roles ur ON rp.role_id = ur.role_id
		WHERE ur.user_id = ?
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("authsvc: query permissions: %w", err)
	}
	defer rows.Close()

	var permissions []string
	for rows.Next() {
		var code string
		if err := rows.Scan(&code); err != nil {
			return nil, fmt.Errorf("authsvc: scan permission: %w", err)
		}
		permissions = append(permissions, code)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("authsvc: rows iteration: %w", err)
	}

	return permissions, nil
}

func (s *AuthService) findUserByUsername(ctx context.Context, db *sql.DB, username string) (*auth.User, error) {
	user := &auth.User{}
	err := db.QueryRowContext(ctx, `
		SELECT id, username, password_hash, display_name, email, phone, status, last_login_at, created_at
		FROM users
		WHERE username = ?
	`, username).Scan(
		&user.ID, &user.Username, &user.PasswordHash, &user.DisplayName,
		&user.Email, &user.Phone, &user.Status, &user.LastLoginAt, &user.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, errors.New("authsvc: invalid username or password")
	}
	if err != nil {
		return nil, fmt.Errorf("authsvc: query user: %w", err)
	}
	return user, nil
}

func (s *AuthService) generateToken(user *auth.User, permissions []string) (string, error) {
	now := time.Now()
	// F-010: every token MUST carry a unique jti so Logout's revocation
	// (revoked_tokens + IsTokenRevoked) actually takes effect. Tokens without
	// jti had claims.ID == "" and the revocation check never matched, making
	// logout a no-op.
	jtiBytes := make([]byte, 16)
	if _, err := rand.Read(jtiBytes); err != nil {
		return "", fmt.Errorf("authsvc: generate jti: %w", err)
	}
	claims := &jwt.MapClaims{
		"sub":         fmt.Sprintf("%d", user.ID),
		"username":    user.Username,
		"permissions": permissions,
		"jti":         hex.EncodeToString(jtiBytes),
		"iat":         now.Unix(),
		"exp":         now.Add(24 * time.Hour).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(s.jwtSecret))
	if err != nil {
		return "", err
	}
	return signed, nil
}
