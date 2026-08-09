package transitionexec

import (
	"strings"
)

// emptyToNil returns nil for an empty string so a NULL is stored instead of ''.
func emptyToNil(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// isDupKey reports whether err is a MySQL duplicate-key error (1062).
func isDupKey(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "Error 1062") ||
		strings.Contains(msg, "Duplicate entry") ||
		strings.Contains(msg, "Duplicate key")
}
