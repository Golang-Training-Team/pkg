package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Golang-Training-Team/pkg/common/logger"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func init() { gin.SetMode(gin.TestMode) }

// ---------------------------------------------------------------------------
// helpers
// ---------------------------------------------------------------------------

// setupTracingRouter builds a single-use Gin engine with Tracing() wired in.
// The handler captures both the Go-context and Gin-context values for
// assertion, and optionally echoes them back via JSON so the caller can also
// inspect the response body.
func setupTracingRouter() (*gin.Engine, *tracingCapture) {
	cap := &tracingCapture{}
	r := gin.New()
	r.Use(Tracing())
	r.GET("/ping", func(c *gin.Context) {
		cap.goCorrelationID, _ = logger.CorrelationIDFromContext(c.Request.Context())
		cap.goRequestSource, _ = logger.RequestSourceFromContext(c.Request.Context())

		if v, ok := c.Get(logger.CorrelationIDAttr); ok {
			cap.ginCorrelationID, _ = v.(string)
		}
		if v, ok := c.Get(logger.RequestSourceAttr); ok {
			cap.ginRequestSource, _ = v.(string)
		}

		c.JSON(http.StatusOK, gin.H{"ok": true})
	})
	return r, cap
}

type tracingCapture struct {
	goCorrelationID  string
	goRequestSource  string
	ginCorrelationID string
	ginRequestSource string
}

// ---------------------------------------------------------------------------
// Table-driven tests
// ---------------------------------------------------------------------------

func TestTracing_ExtractsAndPropagatesExistingHeaders(t *testing.T) {
	tests := []struct {
		name            string
		correlationID   string
		requestSource   string
		wantCorrelation string
		wantSource      string
	}{
		{
			name:            "both headers present",
			correlationID:   "772d6ea8-9bf9-4e9c-afd8-0724414b530b",
			requestSource:   "mobile-app",
			wantCorrelation: "772d6ea8-9bf9-4e9c-afd8-0724414b530b",
			wantSource:      "mobile-app",
		},
		{
			name:            "arbitrary non-UUID correlation value",
			correlationID:   "custom-trace-id-42",
			requestSource:   "internal-scheduler",
			wantCorrelation: "custom-trace-id-42",
			wantSource:      "internal-scheduler",
		},
		{
			name:            "empty string headers treated as missing",
			correlationID:   "",
			requestSource:   "",
			wantCorrelation: "", // will be generated UUID
			wantSource:      logger.RequestSourceUnknown,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r, cap := setupTracingRouter()

			req := httptest.NewRequest(http.MethodGet, "/ping", nil)
			if tc.correlationID != "" {
				req.Header.Set(logger.CorrelationIDHeader, tc.correlationID)
			}
			if tc.requestSource != "" {
				req.Header.Set(logger.RequestSourceHeader, tc.requestSource)
			}

			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200", w.Code)
			}

			// --- Response header must always contain a correlation ID ---
			respCID := w.Header().Get(logger.CorrelationIDHeader)
			if respCID == "" {
				t.Fatal("response X-Correlation-ID header is empty")
			}

			// --- Correlation ID assertions ---
			if tc.wantCorrelation != "" {
				if respCID != tc.wantCorrelation {
					t.Errorf("response header correlation = %q, want %q", respCID, tc.wantCorrelation)
				}
				if cap.goCorrelationID != tc.wantCorrelation {
					t.Errorf("go ctx correlation = %q, want %q", cap.goCorrelationID, tc.wantCorrelation)
				}
				if cap.ginCorrelationID != tc.wantCorrelation {
					t.Errorf("gin ctx correlation = %q, want %q", cap.ginCorrelationID, tc.wantCorrelation)
				}
			} else {
				// Generated: must be valid UUIDv4
				if _, err := uuid.Parse(respCID); err != nil {
					t.Errorf("generated correlation %q is not valid UUID: %v", respCID, err)
				}
				if cap.goCorrelationID != respCID {
					t.Errorf("go ctx correlation = %q, want %q (response header)", cap.goCorrelationID, respCID)
				}
				if cap.ginCorrelationID != respCID {
					t.Errorf("gin ctx correlation = %q, want %q (response header)", cap.ginCorrelationID, respCID)
				}
			}

			// --- Request source assertions ---
			if cap.goRequestSource != tc.wantSource {
				t.Errorf("go ctx source = %q, want %q", cap.goRequestSource, tc.wantSource)
			}
			if cap.ginRequestSource != tc.wantSource {
				t.Errorf("gin ctx source = %q, want %q", cap.ginRequestSource, tc.wantSource)
			}
		})
	}
}

func TestTracing_MissingCorrelationIDGeneratesUUIDv4(t *testing.T) {
	r, cap := setupTracingRouter()

	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	// No X-Correlation-ID header

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}

	respCID := w.Header().Get(logger.CorrelationIDHeader)
	if respCID == "" {
		t.Fatal("expected generated correlation ID in response header")
	}

	parsed, err := uuid.Parse(respCID)
	if err != nil {
		t.Fatalf("correlation ID %q is not a valid UUID: %v", respCID, err)
	}
	if parsed.Version() != 4 {
		t.Errorf("UUID version = %d, want 4", parsed.Version())
	}

	// All three locations must match
	if cap.goCorrelationID != respCID {
		t.Errorf("go ctx = %q, want %q", cap.goCorrelationID, respCID)
	}
	if cap.ginCorrelationID != respCID {
		t.Errorf("gin ctx = %q, want %q", cap.ginCorrelationID, respCID)
	}
}

func TestTracing_MissingRequestSourceDefaultsToUnknown(t *testing.T) {
	r, cap := setupTracingRouter()

	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	// No X-Request-Source header

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}

	if cap.goRequestSource != logger.RequestSourceUnknown {
		t.Errorf("go ctx source = %q, want %q", cap.goRequestSource, logger.RequestSourceUnknown)
	}
	if cap.ginRequestSource != logger.RequestSourceUnknown {
		t.Errorf("gin ctx source = %q, want %q", cap.ginRequestSource, logger.RequestSourceUnknown)
	}
}

func TestTracing_SinglePassContextInjection(t *testing.T) {
	// Verify that context values are set exactly once and are consistent
	// across Go context and Gin context (no double-write, no divergence).
	const (
		cid    = "trace-single-pass-001"
		source = "unit-test"
	)

	r := gin.New()
	r.Use(Tracing())

	type snapshot struct {
		goCID       string
		goSource    string
		ginCID      string
		ginSource   string
		headerCID   string
		handlerRuns int
	}

	var snap snapshot

	r.GET("/sp", func(c *gin.Context) {
		snap.handlerRuns++

		snap.goCID, _ = logger.CorrelationIDFromContext(c.Request.Context())
		snap.goSource, _ = logger.RequestSourceFromContext(c.Request.Context())

		if v, ok := c.Get(logger.CorrelationIDAttr); ok {
			snap.ginCID, _ = v.(string)
		}
		if v, ok := c.Get(logger.RequestSourceAttr); ok {
			snap.ginSource, _ = v.(string)
		}

		snap.headerCID = c.Writer.Header().Get(logger.CorrelationIDHeader)

		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/sp", nil)
	req.Header.Set(logger.CorrelationIDHeader, cid)
	req.Header.Set(logger.RequestSourceHeader, source)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if snap.handlerRuns != 1 {
		t.Fatalf("handler ran %d times, want 1", snap.handlerRuns)
	}

	// All four reads must be identical
	if snap.goCID != cid {
		t.Errorf("go ctx cid = %q, want %q", snap.goCID, cid)
	}
	if snap.ginCID != cid {
		t.Errorf("gin ctx cid = %q, want %q", snap.ginCID, cid)
	}
	if snap.headerCID != cid {
		t.Errorf("response header cid = %q, want %q", snap.headerCID, cid)
	}
	if snap.goSource != source {
		t.Errorf("go ctx source = %q, want %q", snap.goSource, source)
	}
	if snap.ginSource != source {
		t.Errorf("gin ctx source = %q, want %q", snap.ginSource, source)
	}
}

func TestTracing_JSONResponseBodyUnchanged(t *testing.T) {
	// Tracing middleware must not corrupt the downstream handler's response.
	r, _ := setupTracingRouter()

	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	req.Header.Set(logger.CorrelationIDHeader, "abc-123")
	req.Header.Set(logger.RequestSourceHeader, "test")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}

	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response body: %v", err)
	}
	if body["ok"] != true {
		t.Errorf("body[ok] = %v, want true", body["ok"])
	}
}

func TestTracing_MultipleRequestsGetDistinctIDs(t *testing.T) {
	// When no correlation ID is provided, each request must receive a unique
	// generated UUID so that concurrent requests never share a trace.
	r, _ := setupTracingRouter()

	ids := make([]string, 5)
	for i := range ids {
		req := httptest.NewRequest(http.MethodGet, "/ping", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		ids[i] = w.Header().Get(logger.CorrelationIDHeader)
		if ids[i] == "" {
			t.Fatalf("request %d: empty correlation ID", i)
		}
		if _, err := uuid.Parse(ids[i]); err != nil {
			t.Fatalf("request %d: correlation ID %q is not a valid UUID: %v", i, ids[i], err)
		}
	}

	// All IDs must be distinct
	seen := make(map[string]bool, len(ids))
	for _, id := range ids {
		if seen[id] {
			t.Fatalf("duplicate correlation ID generated: %q", id)
		}
		seen[id] = true
	}
}
