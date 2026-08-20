// Package middleware provides shared Gin middlewares for FinCard services.
package middleware

import (
	"github.com/Golang-Training-Team/pkg/common/logger"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// Tracing returns a Gin middleware that reads (or generates) a correlation ID
// and request source, injects both into the request context in a single pass,
// sets the response header, and stores values in Gin's key-value map for
// backward compatibility.
func Tracing() gin.HandlerFunc {
	return func(c *gin.Context) {
		correlationID := c.GetHeader(logger.CorrelationIDHeader)
		if correlationID == "" {
			correlationID = uuid.NewString()
		}

		requestSource := c.GetHeader(logger.RequestSourceHeader)
		if requestSource == "" {
			requestSource = logger.RequestSourceUnknown
		}

		// Single-pass context injection — one WithContext call, no redundant allocations.
		ctx := logger.WithCorrelationID(c.Request.Context(), correlationID)
		ctx = logger.WithRequestSource(ctx, requestSource)
		c.Request = c.Request.WithContext(ctx)

		// Response header.
		c.Writer.Header().Set(logger.CorrelationIDHeader, correlationID)

		// Gin key-value map for backward compatibility.
		c.Set(logger.CorrelationIDAttr, correlationID)
		c.Set(logger.RequestSourceAttr, requestSource)

		c.Next()
	}
}
