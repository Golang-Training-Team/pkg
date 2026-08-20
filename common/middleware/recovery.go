package middleware

import (
	"fmt"
	"net/http"
	"runtime/debug"

	"github.com/Golang-Training-Team/pkg/common/logger"
	"github.com/gin-gonic/gin"
)

// Recovery returns a Gin middleware that catches panics, logs the stack trace
// via the shared structured logger, and responds with HTTP 500 instead of
// crashing the host process.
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

				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
					"error": "Internal Server Error",
				})
			}
		}()

		c.Next()
	}
}
