package middleware

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/Golang-Training-Team/pkg/common/logger"
	"github.com/gin-gonic/gin"
)

// HTTP headers used for identity propagation.
const (
	UserIDHeader    = "X-User-Id"
	UserRolesHeader = "X-User-Roles"
	UserEmailHeader = "X-User-Email"
)

// Gin context keys for storing identity data.
const (
	UserIDContextKey    = "user_id"
	UserRolesContextKey = "user_roles"
	UserEmailContextKey = "user_email"
)

type requestContextKey uint8

const userEmailRequestContextKey requestContextKey = iota

// Application roles.
const (
	RoleCustomer      = "customer"
	RoleCreditOfficer = "credit_officer"
	RoleOperations    = "operations"
	RoleAdmin         = "admin"
)

// ParseRoles parses raw role strings into a unique, trimmed slice of role names.
//
//   - Supports JSON arrays (e.g. `["admin", "customer"]`) and comma-separated values (e.g. `"admin, customer"`).
//   - Trims whitespace, ignores empty values, and removes duplicates.
//   - Falls back to comma splitting if JSON unmarshaling fails.
func ParseRoles(raw string) []string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return []string{}
	}

	if strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]") {
		var jsonRoles []string
		if err := json.Unmarshal([]byte(trimmed), &jsonRoles); err == nil {
			return sanitizeRoles(jsonRoles)
		}
		trimmed = trimmed[1 : len(trimmed)-1]
	}

	parts := strings.Split(trimmed, ",")
	return sanitizeRoles(parts)
}

func sanitizeRoles(parts []string) []string {
	seen := make(map[string]struct{}, len(parts))
	roles := make([]string, 0, len(parts))
	for _, p := range parts {
		r := strings.TrimSpace(p)
		if r == "" {
			continue
		}
		if _, exists := seen[r]; !exists {
			seen[r] = struct{}{}
			roles = append(roles, r)
		}
	}
	return roles
}

// HasAnyRole checks if at least one of the required roles exists in the user's role slice.
// Returns true if a match is found, or false if no match is found or if required is empty.
func HasAnyRole(roles []string, required []string) bool {
	roleSet := make(map[string]struct{}, len(roles))
	for _, r := range roles {
		roleSet[r] = struct{}{}
	}
	for _, req := range required {
		if _, ok := roleSet[req]; ok {
			return true
		}
	}
	return false
}

// GetUserID extracts the user ID from a Gin context.
// Returns the user ID and true if present, or empty string and false if missing.
func GetUserID(c *gin.Context) (string, bool) {
	v, ok := c.Get(UserIDContextKey)
	if !ok {
		return "", false
	}
	id, ok := v.(string)
	return id, ok
}

// GetUserRoles extracts the user roles from a Gin context.
// Returns the roles slice and true if present, or nil and false if missing.
func GetUserRoles(c *gin.Context) ([]string, bool) {
	v, ok := c.Get(UserRolesContextKey)
	if !ok {
		return nil, false
	}
	roles, ok := v.([]string)
	return roles, ok
}

// GetUserEmail extracts the authenticated user email from a Gin context.
// Returns the email and true if present, or an empty string and false if missing.
func GetUserEmail(c *gin.Context) (string, bool) {
	v, ok := c.Get(UserEmailContextKey)
	if !ok {
		return "", false
	}
	email, ok := v.(string)
	if !ok || email == "" {
		return "", false
	}
	return email, true
}

// GetIdentity extracts both user ID and roles from a Gin context in a single call.
// Returns empty values and false if the identity is not present.
func GetIdentity(c *gin.Context) (userID string, roles []string, ok bool) {
	userID, ok = GetUserID(c)
	if !ok {
		return "", nil, false
	}
	roles, _ = GetUserRoles(c)
	return userID, roles, true
}

// UserIDFromContext extracts the user ID from a standard context.Context.
// Delegates to logger.UserIDFromContext so callers don't need to import common/logger.
func UserIDFromContext(ctx context.Context) (string, bool) {
	return logger.UserIDFromContext(ctx)
}

// UserRolesFromContext extracts the user roles from a standard context.Context.
// Delegates to logger.UserRolesFromContext so callers don't need to import common/logger.
func UserRolesFromContext(ctx context.Context) ([]string, bool) {
	return logger.UserRolesFromContext(ctx)
}

// WithUserEmail returns a context containing the authenticated user email.
// Email uses a middleware-private key and is not included in logger metadata.
func WithUserEmail(ctx context.Context, email string) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, userEmailRequestContextKey, email)
}

// UserEmailFromContext extracts the authenticated user email from a standard context.Context.
func UserEmailFromContext(ctx context.Context) (string, bool) {
	if ctx == nil {
		return "", false
	}
	email, ok := ctx.Value(userEmailRequestContextKey).(string)
	if !ok || email == "" {
		return "", false
	}
	return email, true
}
