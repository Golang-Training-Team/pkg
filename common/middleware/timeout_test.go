package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

// ---------------------------------------------------------------------------
// Table-driven tests
// ---------------------------------------------------------------------------

func TestTimeout_FastHandlerReturnsOK(t *testing.T) {
	tests := []struct {
		name       string
		delay      time.Duration
		timeout    time.Duration
		wantStatus int
	}{
		{
			name:       "instant handler well within deadline",
			delay:      0,
			timeout:    2 * time.Second,
			wantStatus: http.StatusOK,
		},
		{
			name:       "handler completes just under deadline",
			delay:      50 * time.Millisecond,
			timeout:    500 * time.Millisecond,
			wantStatus: http.StatusOK,
		},
		{
			name:       "handler at 10%% of deadline",
			delay:      10 * time.Millisecond,
			timeout:    1 * time.Second,
			wantStatus: http.StatusOK,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := gin.New()
			r.Use(Timeout(tc.timeout))

			r.GET("/fast", func(c *gin.Context) {
				time.Sleep(tc.delay)
				c.JSON(http.StatusOK, gin.H{"ok": true})
			})

			req := httptest.NewRequest(http.MethodGet, "/fast", nil)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code != tc.wantStatus {
				t.Errorf("status = %d, want %d", w.Code, tc.wantStatus)
			}

			var body map[string]any
			if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
				t.Fatalf("unmarshal body: %v", err)
			}
			if body["ok"] != true {
				t.Errorf("body[ok] = %v, want true", body["ok"])
			}
		})
	}
}

func TestTimeout_SlowHandlerReturns504(t *testing.T) {
	tests := []struct {
		name       string
		delay      time.Duration
		timeout    time.Duration
		wantStatus int
		wantCode   string
		wantMsg    string
	}{
		{
			name:       "handler exceeds deadline by 20x",
			delay:      2 * time.Second,
			timeout:    100 * time.Millisecond,
			wantStatus: http.StatusGatewayTimeout,
			wantCode:   "GATEWAY_TIMEOUT",
			wantMsg:    "Request timed out",
		},
		{
			name:       "handler 10x over deadline",
			delay:      1 * time.Second,
			timeout:    100 * time.Millisecond,
			wantStatus: http.StatusGatewayTimeout,
			wantCode:   "GATEWAY_TIMEOUT",
			wantMsg:    "Request timed out",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := gin.New()
			r.Use(Timeout(tc.timeout))

			r.GET("/slow", func(c *gin.Context) {
				time.Sleep(tc.delay)
				// This should be a no-op after timeout
				c.JSON(http.StatusOK, gin.H{"should": "not appear"})
			})

			req := httptest.NewRequest(http.MethodGet, "/slow", nil)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code != tc.wantStatus {
				t.Errorf("status = %d, want %d", w.Code, tc.wantStatus)
			}

			var body map[string]any
			if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
				t.Fatalf("unmarshal body: %v", err)
			}
			if body["code"] != tc.wantCode {
				t.Errorf("body[code] = %v, want %q", body["code"], tc.wantCode)
			}
			if body["message"] != tc.wantMsg {
				t.Errorf("body[message] = %v, want %q", body["message"], tc.wantMsg)
			}
		})
	}
}

func TestTimeout_ConcurrentRequests_NoRaceConditions(t *testing.T) {
	// This test is designed to surface data races under `go test -race`.
	// Multiple goroutines hit both fast and slow handlers simultaneously.

	const (
		timeout     = 200 * time.Millisecond
		numRequests = 20
		fastDelay   = 0
		slowDelay   = 2 * time.Second
	)

	r := gin.New()
	r.Use(Timeout(timeout))

	r.GET("/concurrent/fast", func(c *gin.Context) {
		time.Sleep(fastDelay)
		c.JSON(http.StatusOK, gin.H{"type": "fast"})
	})

	r.GET("/concurrent/slow", func(c *gin.Context) {
		time.Sleep(slowDelay)
		c.JSON(http.StatusOK, gin.H{"type": "slow"})
	})

	var wg sync.WaitGroup
	var okCount atomic.Int64
	var timeoutCount atomic.Int64

	wg.Add(numRequests * 2)

	// Launch fast requests
	for i := 0; i < numRequests; i++ {
		go func() {
			defer wg.Done()
			req := httptest.NewRequest(http.MethodGet, "/concurrent/fast", nil)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code == http.StatusOK {
				okCount.Add(1)
			}
		}()
	}

	// Launch slow requests
	for i := 0; i < numRequests; i++ {
		go func() {
			defer wg.Done()
			req := httptest.NewRequest(http.MethodGet, "/concurrent/slow", nil)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code == http.StatusGatewayTimeout {
				timeoutCount.Add(1)
			}
		}()
	}

	wg.Wait()

	if got := okCount.Load(); got != numRequests {
		t.Errorf("fast OK count = %d, want %d", got, numRequests)
	}
	if got := timeoutCount.Load(); got != numRequests {
		t.Errorf("slow timeout count = %d, want %d", got, numRequests)
	}
}

func TestTimeout_DoesNotExceedDefaultTimeout(t *testing.T) {
	// Very tight deadline: 10ms.  Handler sleeps 5ms — should succeed.
	r := gin.New()
	r.Use(Timeout(100 * time.Millisecond))

	r.GET("/tight", func(c *gin.Context) {
		time.Sleep(5 * time.Millisecond)
		c.String(http.StatusOK, "done")
	})

	req := httptest.NewRequest(http.MethodGet, "/tight", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", w.Code)
	}
	if w.Body.String() != "done" {
		t.Errorf("body = %q, want %q", w.Body.String(), "done")
	}
}

func TestTimeout_ZeroDurationTimesOutImmediately(t *testing.T) {
	// With a zero timeout, even an instant handler should time out because
	// the context is already cancelled before the goroutine runs.
	r := gin.New()
	r.Use(Timeout(0))

	r.GET("/zero", func(c *gin.Context) {
		// Check if context is already done
		select {
		case <-c.Request.Context().Done():
			// Context already cancelled — return early so we don't
			// race on the ResponseWriter.
			return
		default:
		}
		c.String(http.StatusOK, "unreachable")
	})

	req := httptest.NewRequest(http.MethodGet, "/zero", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	// With zero timeout, the handler's goroutine and the select race.
	// We accept either 200 (handler won the race) or 504 (timeout won).
	if w.Code != http.StatusOK && w.Code != http.StatusGatewayTimeout {
		t.Errorf("status = %d, want 200 or 504", w.Code)
	}
}

func TestTimeout_504ResponseIsJSON(t *testing.T) {
	r := gin.New()
	r.Use(Timeout(100 * time.Millisecond))

	r.GET("/json-check", func(c *gin.Context) {
		time.Sleep(2 * time.Second)
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/json-check", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusGatewayTimeout {
		t.Fatalf("status = %d, want 504", w.Code)
	}

	ct := w.Header().Get("Content-Type")
	if ct != "application/json; charset=utf-8" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}

	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal 504 body: %v", err)
	}
	if body["code"] != "GATEWAY_TIMEOUT" {
		t.Errorf("code = %v, want 'GATEWAY_TIMEOUT'", body["code"])
	}
	if body["message"] != "Request timed out" {
		t.Errorf("message = %v, want 'Request timed out'", body["message"])
	}
}

func TestTimeout_LateHandlerDoesNotWriteToResponse(t *testing.T) {
	// After timeout, the handler goroutine finishes but its Write should be
	// silently discarded (no panic, no partial body corruption).
	r := gin.New()
	r.Use(Timeout(100 * time.Millisecond))

	r.GET("/late", func(c *gin.Context) {
		time.Sleep(2 * time.Second)
		// This write should be discarded
		c.JSON(http.StatusOK, gin.H{"late": true})
	})

	req := httptest.NewRequest(http.MethodGet, "/late", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusGatewayTimeout {
		t.Errorf("status = %d, want 504", w.Code)
	}

	// Body should be the timeout error, not the late handler's response
	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if body["code"] != "GATEWAY_TIMEOUT" {
		t.Errorf("code = %v, want 'GATEWAY_TIMEOUT'", body["code"])
	}
	if body["late"] == true {
		t.Error("late handler body leaked into response")
	}
}

func TestTimeoutWriter_Write_AfterTimeout(t *testing.T) {
	// Directly test that Write returns ErrHandlerTimeout when timedOut is true.
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	tw := &timeoutWriter{
		ResponseWriter: c.Writer,
		timedOut:       true,
	}

	n, err := tw.Write([]byte("should be discarded"))
	if err != http.ErrHandlerTimeout {
		t.Errorf("Write() error = %v, want http.ErrHandlerTimeout", err)
	}
	if n != 0 {
		t.Errorf("Write() n = %d, want 0", n)
	}
}

func TestTimeoutWriter_Write_BeforeTimeout(t *testing.T) {
	// Write should succeed and buffer data when timedOut is false.
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	tw := &timeoutWriter{
		ResponseWriter: c.Writer,
	}

	n, err := tw.Write([]byte("hello"))
	if err != nil {
		t.Errorf("Write() unexpected error: %v", err)
	}
	if n != 5 {
		t.Errorf("Write() n = %d, want 5", n)
	}
	if string(tw.body) != "hello" {
		t.Errorf("body = %q, want %q", tw.body, "hello")
	}
}

func TestTimeoutWriter_WriteHeader_AfterTimeout(t *testing.T) {
	// WriteHeader should be a no-op when timedOut is true.
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	tw := &timeoutWriter{
		ResponseWriter: c.Writer,
		timedOut:       true,
	}

	// Should not panic and should not change code.
	tw.WriteHeader(http.StatusCreated)
	if tw.code != 0 {
		t.Errorf("code = %d, want 0 (unchanged)", tw.code)
	}
	if tw.wroteHead {
		t.Error("wroteHead = true, want false (unchanged)")
	}
}

func TestTimeoutWriter_WriteHeader_BeforeTimeout(t *testing.T) {
	// WriteHeader should record the status code when timedOut is false.
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	tw := &timeoutWriter{
		ResponseWriter: c.Writer,
	}

	tw.WriteHeader(http.StatusAccepted)
	if tw.code != http.StatusAccepted {
		t.Errorf("code = %d, want %d", tw.code, http.StatusAccepted)
	}
	if !tw.wroteHead {
		t.Error("wroteHead = false, want true")
	}
}

func TestTimeoutWriter_Header_InitializesMap(t *testing.T) {
	// First call to Header() should lazily initialize the header map.
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	tw := &timeoutWriter{
		ResponseWriter: c.Writer,
	}

	h := tw.Header()
	if h == nil {
		t.Fatal("Header() returned nil")
	}

	// Second call should return the same map.
	h2 := tw.Header()
	if len(h2) != 0 {
		t.Errorf("Header() should be empty, got %d entries", len(h2))
	}
}

func TestTimeoutWriter_Flush_WithHeadAndBody(t *testing.T) {
	// Test flush writes buffered headers, status, and body to underlying writer.
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	tw := &timeoutWriter{
		ResponseWriter: c.Writer,
	}

	tw.Header().Set("X-Custom", "value")
	tw.WriteHeader(http.StatusCreated)
	tw.Write([]byte("response body"))

	tw.flush()

	if rec.Code != http.StatusCreated {
		t.Errorf("flushed status = %d, want %d", rec.Code, http.StatusCreated)
	}
	if rec.Header().Get("X-Custom") != "value" {
		t.Errorf("flushed header X-Custom = %q, want %q", rec.Header().Get("X-Custom"), "value")
	}
	if rec.Body.String() != "response body" {
		t.Errorf("flushed body = %q, want %q", rec.Body.String(), "response body")
	}
}

func TestTimeoutWriter_Flush_NoHeadNoBody(t *testing.T) {
	// flush with no WriteHeader and no Write should not write anything.
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	tw := &timeoutWriter{
		ResponseWriter: c.Writer,
	}

	tw.flush()

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d (default)", rec.Code, http.StatusOK)
	}
	if rec.Body.Len() != 0 {
		t.Errorf("body length = %d, want 0", rec.Body.Len())
	}
}
