package middleware

import (
	"fmt"
	"net/http"
	"runtime/debug"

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

				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
					"error": "Internal Server Error",
				})
			}
		}()

		c.Next()
	}
}
