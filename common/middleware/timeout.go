package middleware

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// Pre-serialized 504 JSON body allocated once at package level to avoid allocations.
var timeoutJSON = []byte(`{"error":"Gateway Timeout","message":"request deadline exceeded"}`)

// Timeout returns a Gin middleware that enforces a request deadline.
// Downstream handlers run in a separate goroutine. If the deadline is exceeded,
// it aborts execution and writes a 504 Gateway Timeout JSON response.
func Timeout(duration time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), duration)
		defer cancel()

		c.Request = c.Request.WithContext(ctx)

		tw := &timeoutWriter{ResponseWriter: c.Writer}
		c.Writer = tw

		done := make(chan struct{})
		go func() {
			defer close(done)
			c.Next()
		}()

		select {
		case <-done:
			tw.mu.Lock()
			defer tw.mu.Unlock()
			if !tw.timedOut {
				tw.flush()
			}
		case <-ctx.Done():
			tw.mu.Lock()
			tw.timedOut = true
			tw.mu.Unlock()

			c.Abort()

			// Write directly to underlying ResponseWriter to bypass tw's discard filter.
			dst := tw.ResponseWriter
			dst.Header().Set("Content-Type", "application/json; charset=utf-8")
			dst.WriteHeader(http.StatusGatewayTimeout)
			_, _ = dst.Write(timeoutJSON)
		}
	}
}

// timeoutWriter buffers writes to serialize access and prevent data races
// between late-finishing handler goroutines and the 504 response.
type timeoutWriter struct {
	gin.ResponseWriter

	mu        sync.Mutex
	timedOut  bool
	code      int
	header    http.Header
	body      []byte
	wroteHead bool
}

func (tw *timeoutWriter) Header() http.Header {
	tw.mu.Lock()
	defer tw.mu.Unlock()
	if tw.header == nil {
		tw.header = make(http.Header)
	}
	return tw.header
}

func (tw *timeoutWriter) Write(b []byte) (int, error) {
	tw.mu.Lock()
	defer tw.mu.Unlock()
	if tw.timedOut {
		return 0, http.ErrHandlerTimeout
	}
	tw.body = append(tw.body, b...)
	return len(b), nil
}

func (tw *timeoutWriter) WriteHeader(code int) {
	tw.mu.Lock()
	defer tw.mu.Unlock()
	if tw.timedOut {
		return
	}
	tw.code = code
	tw.wroteHead = true
}

func (tw *timeoutWriter) flush() {
	dst := tw.ResponseWriter
	for k, vs := range tw.header {
		for _, v := range vs {
			dst.Header().Add(k, v)
		}
	}
	if tw.wroteHead {
		dst.WriteHeader(tw.code)
	}
	if len(tw.body) > 0 {
		dst.Write(tw.body)
	}
}
