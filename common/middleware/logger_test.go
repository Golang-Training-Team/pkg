package middleware

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Golang-Training-Team/pkg/common/logger"
	"github.com/gin-gonic/gin"
)

// ---------------------------------------------------------------------------
// helpers
// ---------------------------------------------------------------------------

// swapDefaultLogger installs a JSON logger writing to buf as the package-wide
// default and returns a cleanup function that restores the original.
func swapDefaultLogger(t *testing.T, buf *bytes.Buffer) func() {
	t.Helper()
	testLog, err := logger.New(logger.Config{Level: slog.LevelDebug, Output: buf})
	if err != nil {
		t.Fatalf("logger.New: %v", err)
	}
	orig := logger.Default()
	logger.SetDefault(testLog)
	return func() { logger.SetDefault(orig) }
}

// parseLogRecords decodes newline-delimited JSON log records from data.
func parseLogRecords(t *testing.T, data []byte) []map[string]any {
	t.Helper()
	dec := json.NewDecoder(bytes.NewReader(data))
	var records []map[string]any
	for dec.More() {
		var r map[string]any
		if err := dec.Decode(&r); err != nil {
			t.Fatalf("decode log record: %v\nraw: %s", err, data)
		}
		records = append(records, r)
	}
	return records
}

// ---------------------------------------------------------------------------
// Table-driven tests
// ---------------------------------------------------------------------------

func TestRequestLogger_EmitsAllFields(t *testing.T) {
	tests := []struct {
		name           string
		method         string
		path           string
		handlerStatus  int
		correlationID  string
		requestSource  string
		userAgent      string
		forwardedFor   string
		wantStatus     int
		wantErrField   bool
	}{
		{
			name:          "GET 200 with full context",
			method:        http.MethodGet,
			path:          "/api/cards",
			handlerStatus: http.StatusOK,
			correlationID: "cid-123",
			requestSource: "mobile",
			userAgent:     "FinCard-iOS/1.0",
			forwardedFor:  "10.0.0.1",
			wantStatus:    http.StatusOK,
		},
		{
			name:          "POST 201 without tracing context",
			method:        http.MethodPost,
			path:          "/api/applications",
			handlerStatus: http.StatusCreated,
			correlationID: "",
			requestSource: "",
			userAgent:     "curl/8.0",
			forwardedFor:  "",
			wantStatus:    http.StatusCreated,
		},
		{
			name:          "GET 404 not found",
			method:        http.MethodGet,
			path:          "/api/missing",
			handlerStatus: http.StatusNotFound,
			correlationID: "cid-404",
			requestSource: "web",
			userAgent:     "Mozilla/5.0",
			forwardedFor:  "192.168.1.1",
			wantStatus:    http.StatusNotFound,
		},
		{
			name:          "GET 500 internal error",
			method:        http.MethodGet,
			path:          "/api/fail",
			handlerStatus: http.StatusInternalServerError,
			correlationID: "cid-500",
			requestSource: "internal",
			userAgent:     "Go-http-client/1.1",
			forwardedFor:  "172.16.0.1",
			wantStatus:    http.StatusInternalServerError,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			cleanup := swapDefaultLogger(t, &buf)
			defer cleanup()

			r := gin.New()
			r.Use(RequestLogger())

			r.Handle(tc.method, tc.path, func(c *gin.Context) {
				c.Status(tc.handlerStatus)
			})

			req := httptest.NewRequest(tc.method, tc.path, nil)
			req.Header.Set("User-Agent", tc.userAgent)
			if tc.forwardedFor != "" {
				req.Header.Set("X-Forwarded-For", tc.forwardedFor)
			}

			// Inject tracing context before the request hits the router
			ctx := req.Context()
			if tc.correlationID != "" {
				ctx = logger.WithCorrelationID(ctx, tc.correlationID)
			}
			if tc.requestSource != "" {
				ctx = logger.WithRequestSource(ctx, tc.requestSource)
			}
			req = req.WithContext(ctx)

			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code != tc.wantStatus {
				t.Fatalf("response status = %d, want %d", w.Code, tc.wantStatus)
			}

			records := parseLogRecords(t, buf.Bytes())
			if len(records) != 1 {
				t.Fatalf("log record count = %d, want 1", len(records))
			}
			rec := records[0]

			// --- msg ---
			if got, _ := rec["msg"].(string); got != "HTTP Request" {
				t.Errorf("msg = %q, want %q", got, "HTTP Request")
			}

			// --- method ---
			if got, _ := rec["method"].(string); got != tc.method {
				t.Errorf("method = %q, want %q", got, tc.method)
			}

			// --- path ---
			if got, _ := rec["path"].(string); got != tc.path {
				t.Errorf("path = %q, want %q", got, tc.path)
			}

			// --- status ---
			if got, ok := rec["status"].(float64); !ok || int(got) != tc.wantStatus {
				t.Errorf("status = %v, want %d", rec["status"], tc.wantStatus)
			}

			// --- duration_ms ---
			if got, ok := rec["duration_ms"].(float64); !ok || got < 0 {
				t.Errorf("duration_ms = %v, want non-negative number", rec["duration_ms"])
			}

			// --- user_agent ---
			if got, _ := rec["user_agent"].(string); got != tc.userAgent {
				t.Errorf("user_agent = %q, want %q", got, tc.userAgent)
			}

			// --- client_ip ---
			if got, _ := rec["client_ip"].(string); got == "" {
				t.Error("client_ip is empty")
			}

			// --- correlation_id (context-injected) ---
			if tc.correlationID != "" {
				if got, _ := rec[logger.CorrelationIDAttr].(string); got != tc.correlationID {
					t.Errorf("correlation_id = %q, want %q", got, tc.correlationID)
				}
			}

			// --- request_source (context-injected) ---
			if tc.requestSource != "" {
				if got, _ := rec[logger.RequestSourceAttr].(string); got != tc.requestSource {
					t.Errorf("request_source = %q, want %q", got, tc.requestSource)
				}
			} else {
				// When not set the contextHandler injects "unknown"
				if got, _ := rec[logger.RequestSourceAttr].(string); got != logger.RequestSourceUnknown {
					t.Errorf("request_source = %q, want %q (default)", got, logger.RequestSourceUnknown)
				}
			}
		})
	}
}

func TestRequestLogger_ErrorFieldWhenHandlerReportsError(t *testing.T) {
	var buf bytes.Buffer
	cleanup := swapDefaultLogger(t, &buf)
	defer cleanup()

	r := gin.New()
	r.Use(RequestLogger())

	r.GET("/err", func(c *gin.Context) {
		_ = c.Error(gin.Error{Err: assertErr("something broke"), Type: gin.ErrorTypePrivate})
		c.Status(http.StatusInternalServerError)
	})

	req := httptest.NewRequest(http.MethodGet, "/err", nil)
	ctx := logger.WithCorrelationID(req.Context(), "err-cid-1")
	req = req.WithContext(ctx)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", w.Code)
	}

	records := parseLogRecords(t, buf.Bytes())
	if len(records) != 1 {
		t.Fatalf("record count = %d, want 1", len(records))
	}

	errVal, ok := records[0]["error"].(string)
	if !ok || errVal == "" {
		t.Errorf("error field missing or empty: %v", records[0]["error"])
	}
	if !containsSubstring(errVal, "something broke") {
		t.Errorf("error = %q, want to contain %q", errVal, "something broke")
	}
}

func TestRequestLogger_MultipleRequestsEmitSeparateRecords(t *testing.T) {
	var buf bytes.Buffer
	cleanup := swapDefaultLogger(t, &buf)
	defer cleanup()

	r := gin.New()
	r.Use(RequestLogger())

	r.GET("/a", func(c *gin.Context) { c.Status(http.StatusOK) })
	r.GET("/b", func(c *gin.Context) { c.Status(http.StatusNoContent) })

	// Request 1
	req1 := httptest.NewRequest(http.MethodGet, "/a", nil)
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, req1)

	// Request 2
	req2 := httptest.NewRequest(http.MethodGet, "/b", nil)
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)

	records := parseLogRecords(t, buf.Bytes())
	if len(records) != 2 {
		t.Fatalf("record count = %d, want 2", len(records))
	}

	if got, _ := records[0]["path"].(string); got != "/a" {
		t.Errorf("record[0].path = %q, want /a", got)
	}
	if got, _ := records[1]["path"].(string); got != "/b" {
		t.Errorf("record[1].path = %q, want /b", got)
	}
}

// ---------------------------------------------------------------------------
// helpers local to this file
// ---------------------------------------------------------------------------

type assertErr string

func (e assertErr) Error() string { return string(e) }

func containsSubstring(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(s) > 0 && containsAt(s, sub))
}

func containsAt(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
