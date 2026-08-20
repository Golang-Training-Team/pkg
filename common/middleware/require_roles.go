package middleware

import (
	"github.com/Golang-Training-Team/pkg/common/errors"
	"github.com/Golang-Training-Team/pkg/common/helper"
	"github.com/gin-gonic/gin"
)

// Aborts with HTTP 403 if none of the required roles match.
func RequireRoles(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRoles, ok := helper.UserRolesFromContext(c.Request.Context())

		if !ok {
			err := errors.Forbidden("User roles are missing")
			c.AbortWithStatusJSON(err.StatusCode(), err)
			return
		}

		if !helper.HasAnyRole(userRoles, roles) {
			err := errors.Forbidden("User does not have required permission")
			c.AbortWithStatusJSON(err.StatusCode(), err)
			return
		}
		c.Next()
	}
}
