package middleware

import (
	"github.com/Golang-Training-Team/pkg/common/logger"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// Tracing returns a Gin middleware that extracts or generates a correlation ID
// and request source from inbound headers, injects them into both the request
// context and Gin context, and sets the correlation ID on the response header.
func Tracing() gin.HandlerFunc {
	return func(c *gin.Context) {
		// --- Correlation ID ---
		correlationID := c.GetHeader(logger.CorrelationIDHeader)
		if correlationID == "" {
			correlationID = uuid.NewString()
		}

		// --- Request Source ---
		requestSource := c.GetHeader(logger.RequestSourceHeader)
		if requestSource == "" {
			requestSource = logger.RequestSourceUnknown
		}

		// --- Single-pass context injection ---
		ctx := logger.WithCorrelationID(c.Request.Context(), correlationID)
		ctx = logger.WithRequestSource(ctx, requestSource)
		c.Request = c.Request.WithContext(ctx)

		// --- Response header ---
		c.Writer.Header().Set(logger.CorrelationIDHeader, correlationID)

		// --- Gin context backward compatibility ---
		c.Set(string(logger.CorrelationIDAttr), correlationID)
		c.Set(string(logger.RequestSourceAttr), requestSource)

		c.Next()
	}
}
