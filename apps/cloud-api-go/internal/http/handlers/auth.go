package handlers

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"golang.org/x/crypto/bcrypt"

	"aegisdrive/cloud-api-go/internal/application/authsvc"
	"aegisdrive/cloud-api-go/internal/domain/auth"
	"aegisdrive/cloud-api-go/internal/http/middleware"
	"aegisdrive/cloud-api-go/internal/http/response"
)

type auditLogExecer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

// LoginPayload is the request body for POST /api/v1/auth/login.
type LoginPayload struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// Login authenticates a user and returns a JWT token.
func (h *Handlers) Login(w http.ResponseWriter, r *http.Request) {
	var payload LoginPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid request body")
		return
	}

	if payload.Username == "" || payload.Password == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "username and password are required")
		return
	}

	token, user, err := h.AuthService.Login(r.Context(), h.DB, payload.Username, payload.Password)
	if err != nil {
		// F-011: a correct-password login for a non-ACTIVE account is a
		// distinct contract result (403 ACCOUNT_DISABLED), not a generic 401.
		if errors.Is(err, authsvc.ErrAccountDisabled) {
			response.Error(w, r, http.StatusForbidden, "ACCOUNT_DISABLED", "account is disabled")
			return
		}
		response.Error(w, r, http.StatusUnauthorized, "UNAUTHORIZED", err.Error())
		return
	}

	now := time.Now().UTC()
	if _, err := h.DB.ExecContext(r.Context(), `UPDATE users SET last_login_at = ? WHERE id = ?`, now, user.ID); err == nil {
		user.LastLoginAt = &now
	}
	_ = insertOperatorAuditLog(r.Context(), h.DB, r, &user.ID, user.Username, "login", "SUCCESS", "USER", strconv.FormatInt(user.ID, 10), "")

	permissions, err := h.AuthService.GetPermissions(r.Context(), h.DB, user.ID)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to query permissions: "+err.Error())
		return
	}

	response.Success(w, r, map[string]interface{}{
		"access_token": token,
		"token_type":   "bearer",
		"user": map[string]interface{}{
			"id":            user.ID,
			"username":      user.Username,
			"display_name":  user.DisplayName,
			"email":         user.Email,
			"phone":         user.Phone,
			"status":        user.Status,
			"last_login_at": user.LastLoginAt,
			"permissions":   permissions,
		},
	})
}

// Me returns the currently authenticated user from the JWT context,
// enriched with full user details from the database.
func (h *Handlers) Me(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetClaims(r.Context())
	if claims == nil {
		response.Error(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
		return
	}

	var user auth.User
	err := h.DB.QueryRowContext(r.Context(), `
		SELECT id, username, password_hash, display_name, email, phone, status, last_login_at, created_at
		FROM users WHERE username = ?
	`, claims.Username).Scan(
		&user.ID, &user.Username, &user.PasswordHash, &user.DisplayName,
		&user.Email, &user.Phone, &user.Status, &user.LastLoginAt, &user.CreatedAt,
	)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to query user: "+err.Error())
		return
	}

	response.Success(w, r, map[string]interface{}{
		"id":           user.ID,
		"username":     user.Username,
		"display_name": user.DisplayName,
		"email":        user.Email,
		"phone":        user.Phone,
		"status":       user.Status,
		"permissions":  claims.Permissions,
	})
}

// ListRoles returns all roles from the database.
func (h *Handlers) ListRoles(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.QueryContext(r.Context(), `
		SELECT id, role_code, role_name, status FROM roles ORDER BY id ASC
	`)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to query roles")
		return
	}
	defer rows.Close()

	var roles []auth.Role
	for rows.Next() {
		var role auth.Role
		if err := rows.Scan(&role.ID, &role.RoleCode, &role.RoleName, &role.Status); err != nil {
			response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to scan role")
			return
		}
		roles = append(roles, role)
	}

	if err := rows.Err(); err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to iterate roles")
		return
	}

	response.Success(w, r, roles)
}

// UpdateUserStatus updates the status of a user by ID.
func (h *Handlers) UpdateUserStatus(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	userID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid user id")
		return
	}

	var payload struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid request body")
		return
	}

	if payload.Status == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "status is required")
		return
	}
	if payload.Status != "ACTIVE" && payload.Status != "DISABLED" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "status must be ACTIVE or DISABLED")
		return
	}

	target, err := h.loadUserByID(r.Context(), userID)
	if err != nil {
		response.Error(w, r, http.StatusNotFound, "NOT_FOUND", "user not found")
		return
	}

	tx, err := h.DB.BeginTx(r.Context(), nil)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to start transaction")
		return
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(r.Context(), `UPDATE users SET status = ? WHERE id = ?`, payload.Status, userID)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to update user status")
		return
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		response.Error(w, r, http.StatusNotFound, "NOT_FOUND", "user not found")
		return
	}

	claims := middleware.GetClaims(r.Context())
	actorID, actorUsername := actorFromClaims(claims)
	if err := insertOperatorAuditLog(
		r.Context(),
		tx,
		r,
		actorID,
		actorUsername,
		userStatusAuditAction(payload.Status),
		"SUCCESS",
		"USER",
		strconv.FormatInt(userID, 10),
		target.Status+" -> "+payload.Status,
	); err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to write user audit log")
		return
	}
	if err := tx.Commit(); err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to commit user status update")
		return
	}

	updated, err := h.loadUserByID(r.Context(), userID)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to load updated user")
		return
	}

	response.Success(w, r, updated)
}

// Logout invalidates the current JWT token by adding its JTI to the revocation list.
// The auth middleware checks this list on every subsequent request.
func (h *Handlers) Logout(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetClaims(r.Context())
	if claims != nil {
		// Revoke the token by its JTI (JWT ID) if available, or by the raw token string hash.
		jti := claims.ID
		if jti == "" {
			// Fall back to using the username + expiry as a composite key
			jti = claims.Username + ":" + claims.ExpiresAt.Format("20060102150405")
		}
		middleware.RevokeToken(jti, claims.ExpiresAt.Time)
	}

	response.Success(w, r, map[string]interface{}{
		"message": "logged out",
		"revoked": true,
	})
}

// ListUsers returns all users from the database.
func (h *Handlers) ListUsers(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.QueryContext(r.Context(), `
		SELECT id, username, display_name, email, phone, status, last_login_at, created_at
		FROM users ORDER BY id ASC
	`)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to query users")
		return
	}
	defer rows.Close()

	var users []auth.User
	for rows.Next() {
		var u auth.User
		if err := rows.Scan(&u.ID, &u.Username, &u.DisplayName, &u.Email, &u.Phone,
			&u.Status, &u.LastLoginAt, &u.CreatedAt); err != nil {
			response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to scan user")
			return
		}
		users = append(users, u)
	}

	if err := rows.Err(); err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to iterate users")
		return
	}

	response.Success(w, r, users)
}

// CreateUserPayload is the request body for POST /auth/users.
type CreateUserPayload struct {
	Username    string  `json:"username"`
	Password    string  `json:"password"`
	DisplayName *string `json:"display_name,omitempty"`
	Email       *string `json:"email,omitempty"`
}

// CreateUser creates a new user with a bcrypt-hashed password.
func (h *Handlers) CreateUser(w http.ResponseWriter, r *http.Request) {
	var payload CreateUserPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid request body")
		return
	}

	if payload.Username == "" || payload.Password == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "username and password are required")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(payload.Password), bcrypt.DefaultCost)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to hash password")
		return
	}

	tx, err := h.DB.BeginTx(r.Context(), nil)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to start transaction")
		return
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(r.Context(), `
		INSERT INTO users (username, password_hash, display_name, email, status, failed_login_count)
		VALUES (?, ?, ?, ?, 'ACTIVE', 0)
	`, payload.Username, string(hash), payload.DisplayName, payload.Email)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to create user: "+err.Error())
		return
	}

	id, _ := result.LastInsertId()

	claims := middleware.GetClaims(r.Context())
	actorID, actorUsername := actorFromClaims(claims)
	if err := insertOperatorAuditLog(
		r.Context(),
		tx,
		r,
		actorID,
		actorUsername,
		"create_user",
		"SUCCESS",
		"USER",
		strconv.FormatInt(id, 10),
		"",
	); err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to write user audit log")
		return
	}
	if err := tx.Commit(); err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to commit user creation")
		return
	}

	created, err := h.loadUserByID(r.Context(), id)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to load created user")
		return
	}

	response.Success(w, r, created)
}

// DeleteUser permanently deletes a user and its role assignments.
func (h *Handlers) DeleteUser(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	userID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid user id")
		return
	}

	target, err := h.loadUserByID(r.Context(), userID)
	if err != nil {
		response.Error(w, r, http.StatusNotFound, "NOT_FOUND", "user not found")
		return
	}

	claims := middleware.GetClaims(r.Context())
	actorID, actorUsername := actorFromClaims(claims)
	if claims != nil && claims.Username == target.Username {
		response.Error(w, r, http.StatusConflict, "CONFLICT", "cannot delete the current authenticated user")
		return
	}

	tx, err := h.DB.BeginTx(r.Context(), nil)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to start transaction")
		return
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(r.Context(), `DELETE FROM user_roles WHERE user_id = ?`, userID); err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to delete user roles")
		return
	}

	result, err := tx.ExecContext(r.Context(), `DELETE FROM users WHERE id = ?`, userID)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to delete user")
		return
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		response.Error(w, r, http.StatusNotFound, "NOT_FOUND", "user not found")
		return
	}

	if err := insertOperatorAuditLog(
		r.Context(),
		tx,
		r,
		actorID,
		actorUsername,
		"delete_user",
		"SUCCESS",
		"USER",
		strconv.FormatInt(userID, 10),
		target.Username,
	); err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to write user audit log")
		return
	}
	if err := tx.Commit(); err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to commit user deletion")
		return
	}

	response.Success(w, r, map[string]interface{}{
		"message": "user deleted",
		"user_id": userID,
	})
}

// permResult is the API response shape for a single permission.
type permResult struct {
	ID             int64  `json:"id"`
	PermissionCode string `json:"permission_code"`
	Description    string `json:"description"`
}

// ListPermissions returns all permissions from the database.
func (h *Handlers) ListPermissions(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.QueryContext(r.Context(), `
		SELECT id, permission_code, COALESCE(scope, '') FROM permissions ORDER BY id ASC
	`)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to query permissions")
		return
	}
	defer rows.Close()

	var perms []permResult
	for rows.Next() {
		var p permResult
		if err := rows.Scan(&p.ID, &p.PermissionCode, &p.Description); err != nil {
			response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to scan permission")
			return
		}
		perms = append(perms, p)
	}

	if err := rows.Err(); err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to iterate permissions")
		return
	}

	response.Success(w, r, perms)
}

func (h *Handlers) loadUserByID(ctx context.Context, userID int64) (*auth.User, error) {
	var user auth.User
	err := h.DB.QueryRowContext(ctx, `
		SELECT id, username, password_hash, display_name, email, phone, status, last_login_at, created_at
		FROM users WHERE id = ?
	`, userID).Scan(
		&user.ID, &user.Username, &user.PasswordHash, &user.DisplayName,
		&user.Email, &user.Phone, &user.Status, &user.LastLoginAt, &user.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func actorFromClaims(claims *middleware.AuthClaims) (*int64, string) {
	if claims == nil {
		return nil, ""
	}
	if claims.Subject == "" {
		return nil, claims.Username
	}
	actorID, err := strconv.ParseInt(claims.Subject, 10, 64)
	if err != nil {
		return nil, claims.Username
	}
	return &actorID, claims.Username
}

func userStatusAuditAction(status string) string {
	if status == "DISABLED" {
		return "disable_user"
	}
	return "enable_user"
}

func insertOperatorAuditLog(
	ctx context.Context,
	execer auditLogExecer,
	r *http.Request,
	actorID *int64,
	actorUsername string,
	action string,
	status string,
	targetType string,
	targetID string,
	reason string,
) error {
	var actorValue any
	if actorID != nil {
		actorValue = *actorID
	}
	var reasonValue any
	if reason != "" {
		reasonValue = reason
	}
	_, err := execer.ExecContext(ctx, `
		INSERT INTO operator_audit_logs
			(action, status, actor_id, actor_username, target_type, target_id, reason, request_ip, request_method, request_path, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, action, status, actorValue, actorUsername, targetType, targetID, reasonValue, r.RemoteAddr, r.Method, r.URL.Path, time.Now().UTC())
	return err
}
