package middleware

import (
	"time"

	"github.com/Golang-Training-Team/pkg/common/logger"
	"github.com/gin-gonic/gin"
)

// RequestLogger returns a Gin middleware that logs every HTTP request as a
// structured JSON entry after the handler chain completes.
func RequestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		startTime := time.Now()

		c.Next()

		ctx := c.Request.Context()

		args := []any{
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", c.Writer.Status(),
			"duration_ms", time.Since(startTime).Milliseconds(),
			"client_ip", c.ClientIP(),
			"user_agent", c.Request.UserAgent(),
		}
		if len(c.Errors) > 0 {
			args = append(args, "error", c.Errors.String())
		}

		logger.InfoContext(ctx, "HTTP Request", args...)
	}
}
