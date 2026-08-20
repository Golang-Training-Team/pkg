package middleware

import (
	"github.com/Golang-Training-Team/pkg/common/constant"
	"github.com/Golang-Training-Team/pkg/common/errors"
	"github.com/Golang-Training-Team/pkg/common/helper"
	"github.com/gin-gonic/gin"
)

func RequireIdentity() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.GetHeader(constant.UserIDHeader)
		if userID == "" {
			err := errors.Unauthorized("User is not authenticated")
			c.AbortWithStatusJSON(err.StatusCode(), err)
			return
		}
		roles := helper.ParseRoles(c.GetHeader(constant.UserRolesHeader))

		c.Set(string(constant.UserIDContextKey), userID)
		c.Set(string(constant.UserRolesContextKey), roles)

		ctx := helper.WithUserID(c.Request.Context(), userID)
		ctx = helper.WithUserRoles(ctx, roles)
		c.Request = c.Request.WithContext(ctx)

		c.Next()
	}
}
