package middleware

import (
	"fmt"
	"runtime/debug"

	"github.com/Golang-Training-Team/pkg/common/errors"
	"github.com/Golang-Training-Team/pkg/common/logger"
	"github.com/gin-gonic/gin"
)

// Recovery returns a Gin middleware that recovers from panics, logs the error
// with a full stack trace, and returns an HTTP 500 JSON response.
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				stack := debug.Stack()
				ctx := c.Request.Context()

				logger.ErrorContext(ctx, "panic recovered",
					"error", fmt.Sprint(err),
					"stack", string(stack),
				)

				apiErr := errors.InternalServerError()
				c.AbortWithStatusJSON(apiErr.StatusCode(), apiErr)
			}
		}()

		c.Next()
	}
}
