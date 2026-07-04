package auth

import "time"

// User represents an operator account in the system.
type User struct {
	ID           int64      `json:"id"`
	Username     string     `json:"username"`
	PasswordHash string     `json:"-"`
	DisplayName  *string    `json:"display_name,omitempty"`
	Email        *string    `json:"email,omitempty"`
	Phone        *string    `json:"phone,omitempty"`
	Status       string     `json:"status"`
	LastLoginAt  *time.Time `json:"last_login_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
}

// Role defines a named set of permissions.
type Role struct {
	ID       int64  `json:"id"`
	RoleCode string `json:"role_code"`
	RoleName string `json:"role_name"`
	Status   string `json:"status"`
}

// Permission represents a single permission grant.
type Permission struct {
	ID             int64  `json:"id"`
	PermissionCode string `json:"permission_code"`
	Scope          string `json:"scope"`
}

// UserRole links a user to a role.
type UserRole struct {
	UserID int64 `json:"user_id"`
	RoleID int64 `json:"role_id"`
}

// RolePermission links a role to a permission.
type RolePermission struct {
	RoleID       int64 `json:"role_id"`
	PermissionID int64 `json:"permission_id"`
}
