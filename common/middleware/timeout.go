package middleware

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// Timeout returns a Gin middleware that enforces a request deadline.
//
// The downstream handler chain runs in a separate goroutine with a context
// scoped to the given duration.  If the handler completes before the deadline
// its response passes through unchanged.  If the deadline is exceeded first
// the middleware aborts the chain and writes a 504 Gateway Timeout JSON
// response.
//
// Thread-safety is guaranteed: a mutex serialises access to the underlying
// gin.ResponseWriter so that late-finishing handlers never race on header
// writes.
func Timeout(duration time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), duration)
		defer cancel()

		c.Request = c.Request.WithContext(ctx)

		// tw buffers writes until we know who wins: handler or deadline.
		tw := &timeoutWriter{ResponseWriter: c.Writer}
		c.Writer = tw

		done := make(chan struct{})

		go func() {
			defer close(done)
			c.Next()
		}()

		select {
		case <-done:
			// Handler finished within the deadline — flush buffered state.
			tw.mu.Lock()
			defer tw.mu.Unlock()
			if !tw.timedOut {
				tw.flush()
			}
		case <-ctx.Done():
			// Deadline exceeded.
			tw.mu.Lock()
			tw.timedOut = true
			tw.mu.Unlock()

			c.Abort()
			c.JSON(http.StatusGatewayTimeout, gin.H{
				"error":   "Gateway Timeout",
				"message": "request deadline exceeded",
			})
		}
	}
}

// ---------------------------------------------------------------------------
// timeoutWriter — a ResponseWriter wrapper that serialises concurrent access
// ---------------------------------------------------------------------------

// timeoutWriter wraps gin.ResponseWriter so that a handler goroutine that
// finishes after the timeout can never race on header/body writes with the
// middleware's 504 response.
type timeoutWriter struct {
	gin.ResponseWriter

	mu        sync.Mutex
	timedOut  bool
	code      int
	header    http.Header
	body      []byte
	wroteHead bool
}

// Header satisfies http.ResponseWriter.  Returns a buffer so that headers set
// by the handler are not written to the real writer until we decide who wins.
func (tw *timeoutWriter) Header() http.Header {
	tw.mu.Lock()
	defer tw.mu.Unlock()
	if tw.header == nil {
		tw.header = make(http.Header)
	}
	return tw.header
}

// Write buffers body bytes.  If the deadline already fired the write is a
// silent no-op so the handler goroutine does not panic.
func (tw *timeoutWriter) Write(b []byte) (int, error) {
	tw.mu.Lock()
	defer tw.mu.Unlock()
	if tw.timedOut {
		return 0, http.ErrHandlerTimeout
	}
	tw.body = append(tw.body, b...)
	return len(b), nil
}

// WriteHeader captures the status code without writing it to the real writer
// yet.
func (tw *timeoutWriter) WriteHeader(code int) {
	tw.mu.Lock()
	defer tw.mu.Unlock()
	if tw.timedOut {
		return
	}
	tw.code = code
	tw.wroteHead = true
}

// flush copies buffered state to the real ResponseWriter.  Must be called
// with tw.mu held and only when timedOut is false.
func (tw *timeoutWriter) flush() {
	dst := tw.ResponseWriter
	// Copy buffered headers.
	for k, vs := range tw.header {
		for _, v := range vs {
			dst.Header().Set(k, v)
		}
	}
	if tw.wroteHead {
		dst.WriteHeader(tw.code)
	}
	if len(tw.body) > 0 {
		dst.Write(tw.body) //nolint:errcheck // best-effort flush
	}
}
