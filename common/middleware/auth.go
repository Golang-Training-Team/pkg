package middleware

import (
	"strings"

	"github.com/Golang-Training-Team/pkg/common/errors"
	"github.com/Golang-Training-Team/pkg/common/logger"
	"github.com/gin-gonic/gin"
)

/*
RequireRoles returns a Gin middleware combining identity authentication and role authorization.

  - Checks `X-User-Id` header (aborts with 401 if missing).
  - Parses `X-User-Roles` header and populates user ID and roles in request context.
  - Aborts with 403 if required roles are specified and user lacks permissions.
  - Call `RequireRoles()` without arguments for identity validation only.
*/
func RequireRoles(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := strings.TrimSpace(c.GetHeader(UserIDHeader))
		if userID == "" {
			err := errors.Unauthorized("User is not authenticated")
			c.AbortWithStatusJSON(err.StatusCode(), err)
			return
		}

		userRoles := ParseRoles(c.GetHeader(UserRolesHeader))

		c.Set(UserIDContextKey, userID)
		c.Set(UserRolesContextKey, userRoles)

		ctx := logger.WithUserID(c.Request.Context(), userID)
		ctx = logger.WithUserRoles(ctx, userRoles)
		c.Request = c.Request.WithContext(ctx)

		if len(roles) > 0 && !HasAnyRole(userRoles, roles) {
			err := errors.Forbidden("User does not have required permission")
			c.AbortWithStatusJSON(err.StatusCode(), err)
			return
		}

		c.Next()
	}
}
