package constant

// This file define context keys use for Gin and Request context
type contextKey string

const (
	UserIDContextKey    contextKey = "user_id"
	UserRolesContextKey contextKey = "user_roles"
	UserEmailContextKey contextKey = "user_email"
)
