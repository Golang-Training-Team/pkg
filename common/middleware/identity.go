package middleware

import (
	"encoding/json"
	"strings"
)

// HTTP headers used for identity propagation.
const (
	UserIDHeader    = "X-User-Id"
	UserRolesHeader = "X-User-Roles"
)

// Gin context keys for storing identity data.
const (
	userIDContextKey    = "user_id"
	userRolesContextKey = "user_roles"
)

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
