package middleware

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Golang-Training-Team/pkg/common/logger"
	"github.com/gin-gonic/gin"
)

// ---------------------------------------------------------------------------
// Table-driven panic-recovery tests
// ---------------------------------------------------------------------------

func TestRecovery_HandlesPanics(t *testing.T) {
	tests := []struct {
		name      string
		panicVal  any
		wantBody  map[string]any
	}{
		{
			name:     "panic with string",
			panicVal: "something went wrong",
			wantBody: map[string]any{"code": "INTERNAL_ERROR", "message": "Internal server error occurred"},
		},
		{
			name:     "panic with error value",
			panicVal: errors.New("nil pointer dereference"),
			wantBody: map[string]any{"code": "INTERNAL_ERROR", "message": "Internal server error occurred"},
		},
		{
			name:     "panic with integer",
			panicVal: 42,
			wantBody: map[string]any{"code": "INTERNAL_ERROR", "message": "Internal server error occurred"},
		},
		{
			name:     "panic with nil",
			panicVal: nil,
			wantBody: map[string]any{"code": "INTERNAL_ERROR", "message": "Internal server error occurred"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var logBuf bytes.Buffer
			testLog, err := logger.New(logger.Config{Level: slog.LevelDebug, Output: &logBuf})
			if err != nil {
				t.Fatalf("logger.New: %v", err)
			}
			orig := logger.Default()
			logger.SetDefault(testLog)
			defer logger.SetDefault(orig)

			r := gin.New()
			r.Use(Recovery())

			r.GET("/panic", func(c *gin.Context) {
				panic(tc.panicVal)
			})

			req := httptest.NewRequest(http.MethodGet, "/panic", nil)
			w := httptest.NewRecorder()

			// ServeHTTP must NOT panic — Recovery swallows it.
			r.ServeHTTP(w, req)

			// --- HTTP 500 ---
			if w.Code != http.StatusInternalServerError {
				t.Errorf("status = %d, want %d", w.Code, http.StatusInternalServerError)
			}

			// --- JSON body ---
			var body map[string]any
			if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
				t.Fatalf("unmarshal response body: %v", err)
			}
			for k, want := range tc.wantBody {
				if got := body[k]; got != want {
					t.Errorf("body[%q] = %v, want %v", k, got, want)
				}
			}

			// --- Structured log contains error and stack ---
			logOutput := logBuf.String()
			if logOutput == "" {
				t.Fatal("expected recovery log output, got empty")
			}

			// Parse the log record to check fields
			dec := json.NewDecoder(bytes.NewReader(logBuf.Bytes()))
			var rec map[string]any
			if err := dec.Decode(&rec); err != nil {
				t.Fatalf("decode recovery log: %v", err)
			}

			if rec["msg"] != "panic recovered" {
				t.Errorf("log msg = %q, want %q", rec["msg"], "panic recovered")
			}

			errField, _ := rec["error"].(string)
			if errField == "" {
				t.Error("log error field is empty")
			}

			stackField, _ := rec["stack"].(string)
			if stackField == "" {
				t.Error("log stack field is empty — stack trace not captured")
			}
			// Stack should at least contain "goroutine"
			if !containsSubstring(stackField, "goroutine") {
				t.Errorf("stack trace missing 'goroutine' keyword: %s", stackField[:min(len(stackField), 200)])
			}
		})
	}
}

func TestRecovery_NonPanickingHandlerPassesThrough(t *testing.T) {
	var logBuf bytes.Buffer
	testLog, err := logger.New(logger.Config{Level: slog.LevelDebug, Output: &logBuf})
	if err != nil {
		t.Fatalf("logger.New: %v", err)
	}
	orig := logger.Default()
	logger.SetDefault(testLog)
	defer logger.SetDefault(orig)

	r := gin.New()
	r.Use(Recovery())

	r.GET("/ok", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy"})
	})

	req := httptest.NewRequest(http.MethodGet, "/ok", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", w.Code)
	}

	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal body: %v", err)
	}
	if body["status"] != "healthy" {
		t.Errorf("body[status] = %v, want 'healthy'", body["status"])
	}

	// No panic log should be emitted
	if logBuf.Len() > 0 {
		t.Errorf("unexpected log output for non-panicking handler: %s", logBuf.String())
	}
}

func TestRecovery_ProcessDoesNotCrash(t *testing.T) {
	// Run multiple panic-inducing requests sequentially to prove the process
	// survives repeated panics.
	r := gin.New()
	r.Use(Recovery())

	r.GET("/boom", func(c *gin.Context) {
		panic("kaboom")
	})

	for i := 0; i < 10; i++ {
		req := httptest.NewRequest(http.MethodGet, "/boom", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusInternalServerError {
			t.Fatalf("iteration %d: status = %d, want 500", i, w.Code)
		}
	}
	// If we reach here the process survived all panics.
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
