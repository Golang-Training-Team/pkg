package logger

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"
)

func contextWithAllMetadata() context.Context {
	ctx := WithCorrelationID(context.Background(), "correlation-1")
	ctx = WithRequestSource(ctx, "mobile")
	ctx = WithRequestID(ctx, "request-1")
	ctx = WithUserID(ctx, "user-1")
	return WithUserRoles(ctx, []string{"admin", "customer"})
}

func TestContextMetadataHelpers(t *testing.T) {
	tests := []struct {
		name string
		with func(context.Context, string) context.Context
		get  func(context.Context) (string, bool)
	}{
		{name: "correlation ID", with: WithCorrelationID, get: CorrelationIDFromContext},
		{name: "request source", with: WithRequestSource, get: RequestSourceFromContext},
		{name: "request ID", with: WithRequestID, get: RequestIDFromContext},
		{name: "user ID", with: WithUserID, get: UserIDFromContext},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctx := test.with(context.Background(), "value")
			if got, ok := test.get(ctx); !ok || got != "value" {
				t.Fatalf("getter = %q, %v, want value, true", got, ok)
			}
		})
	}

	t.Run("user roles", func(t *testing.T) {
		ctx := WithUserRoles(context.Background(), []string{"admin", "customer"})
		roles, ok := UserRolesFromContext(ctx)
		if !ok {
			t.Fatal("expected UserRolesFromContext to return true")
		}
		if len(roles) != 2 || roles[0] != "admin" || roles[1] != "customer" {
			t.Errorf("unexpected roles: %v", roles)
		}
	})

	t.Run("user roles not set", func(t *testing.T) {
		if _, ok := UserRolesFromContext(context.Background()); ok {
			t.Error("expected UserRolesFromContext to return false for empty context")
		}
	})

	t.Run("user roles nil context", func(t *testing.T) {
		if _, ok := UserRolesFromContext(nil); ok {
			t.Error("expected UserRolesFromContext to return false for nil context")
		}
	})
}

func TestContextMetadataHelpersUsePrivateKeys(t *testing.T) {
	ctx := context.WithValue(context.Background(), "correlation_id", "string-key-value") //nolint:staticcheck
	ctx = WithCorrelationID(ctx, "typed-key-value")
	if got, ok := CorrelationIDFromContext(ctx); !ok || got != "typed-key-value" {
		t.Fatalf("CorrelationIDFromContext() = %q, %v, want typed-key-value, true", got, ok)
	}
}

func TestContextMetadataHelpersHandleNilAndMissingContexts(t *testing.T) {
	getters := []func(context.Context) (string, bool){
		CorrelationIDFromContext,
		RequestSourceFromContext,
		RequestIDFromContext,
		UserIDFromContext,
	}
	for _, get := range getters {
		if got, ok := get(context.Background()); ok || got != "" {
			t.Errorf("getter(background) = %q, %v, want empty, false", got, ok)
		}
		if got, ok := get(nil); ok || got != "" {
			t.Errorf("getter(nil) = %q, %v, want empty, false", got, ok)
		}
	}

	ctx := WithCorrelationID(nil, "correlation")
	ctx = WithRequestSource(ctx, "source")
	ctx = WithRequestID(ctx, "request")
	ctx = WithUserID(ctx, "user")
	ctx = WithUserRoles(ctx, []string{"admin"})
	if got, ok := CorrelationIDFromContext(ctx); !ok || got != "correlation" {
		t.Fatalf("CorrelationIDFromContext() = %q, %v", got, ok)
	}
	if roles, ok := UserRolesFromContext(ctx); !ok || len(roles) != 1 || roles[0] != "admin" {
		t.Fatalf("UserRolesFromContext() = %v, %v", roles, ok)
	}
}

func TestHandlerAddsSupportedContextMetadataAtJSONRoot(t *testing.T) {
	var output bytes.Buffer
	log := newTestLogger(t, &output, nil)
	log.InfoContext(contextWithAllMetadata(), "message")

	record := decodeJSONRecords(t, output.Bytes())[0]
	for key, want := range map[string]string{
		CorrelationIDAttr: "correlation-1",
		RequestSourceAttr: "mobile",
		RequestIDAttr:     "request-1",
		UserIDAttr:        "user-1",
	} {
		if got := record[key]; got != want {
			t.Errorf("%s = %#v, want %q", key, got, want)
		}
	}
	// user_roles should be an array
	if roles, ok := record[UserRolesAttr].([]any); !ok || len(roles) != 2 {
		t.Errorf("user_roles = %#v, want array of 2 elements", record[UserRolesAttr])
	}
}

func TestHandlerAddsPartialMetadataAndOmitsEmptyValues(t *testing.T) {
	var output bytes.Buffer
	ctx := WithCorrelationID(context.Background(), "")
	ctx = WithRequestSource(ctx, "api")
	ctx = WithUserID(ctx, "")
	newTestLogger(t, &output, nil).InfoContext(ctx, "message")

	record := decodeJSONRecords(t, output.Bytes())[0]
	if got := record[RequestSourceAttr]; got != "api" {
		t.Errorf("request_source = %#v, want api", got)
	}
	for _, key := range []string{CorrelationIDAttr, RequestIDAttr, UserIDAttr, UserRolesAttr} {
		if _, exists := record[key]; exists {
			t.Errorf("record unexpectedly contains %s: %#v", key, record)
		}
	}
}

func TestHandlerUsesUnknownRequestSourceFallback(t *testing.T) {
	for _, ctx := range []context.Context{
		context.Background(),
		WithRequestSource(context.Background(), ""),
	} {
		var output bytes.Buffer
		newTestLogger(t, &output, nil).InfoContext(ctx, "message")

		record := decodeJSONRecords(t, output.Bytes())[0]
		if got := record[RequestSourceAttr]; got != RequestSourceUnknown {
			t.Errorf("request_source = %#v, want %q", got, RequestSourceUnknown)
		}
	}
}

func TestHandlerWithPreservesAttributesAndContextEnrichment(t *testing.T) {
	var output bytes.Buffer
	log := newTestLogger(t, &output, nil).With("component", "payments")
	log.InfoContext(contextWithAllMetadata(), "message")

	record := decodeJSONRecords(t, output.Bytes())[0]
	if record["component"] != "payments" || record[CorrelationIDAttr] != "correlation-1" {
		t.Errorf("With logger lost attributes or enrichment: %#v", record)
	}
}

func TestHandlerWithGroupKeepsContextMetadataAtRoot(t *testing.T) {
	var output bytes.Buffer
	log := newTestLogger(t, &output, nil).WithGroup("request")
	log.InfoContext(contextWithAllMetadata(), "message", "method", "GET", "token", "secret")

	record := decodeJSONRecords(t, output.Bytes())[0]
	request, ok := record["request"].(map[string]any)
	if !ok {
		t.Fatalf("request = %#v, want JSON object", record["request"])
	}
	if request["method"] != "GET" || request["token"] != redactedValue {
		t.Errorf("request = %#v, want method and redacted token", request)
	}
	if record[CorrelationIDAttr] != "correlation-1" {
		t.Errorf("root correlation_id = %#v, want correlation-1", record[CorrelationIDAttr])
	}
	if _, exists := request[CorrelationIDAttr]; exists {
		t.Errorf("context metadata was nested under request: %#v", request)
	}
}

func TestHandlerProtectsReservedMetadataWithoutDuplicates(t *testing.T) {
	var output bytes.Buffer
	log := newTestLogger(t, &output, nil).
		With("correlation_id", "bound-wrong").
		WithGroup("group").
		With("request_id", "grouped-wrong", "component", "checkout")
	ctx := WithCorrelationID(context.Background(), "context-correlation")
	ctx = WithRequestID(ctx, "context-request")
	log.InfoContext(ctx, "message",
		"correlation_id", "record-wrong",
		slog.Group("nested", slog.String("request_id", "nested-wrong"), slog.String("method", "POST")),
	)

	record := decodeJSONRecords(t, output.Bytes())[0]
	if record[CorrelationIDAttr] != "context-correlation" || record[RequestIDAttr] != "context-request" {
		t.Errorf("context metadata is not canonical: %#v", record)
	}
	if got := strings.Count(output.String(), `"correlation_id"`); got != 1 {
		t.Errorf("correlation_id occurrence count = %d, want 1: %s", got, output.String())
	}
	if got := strings.Count(output.String(), `"request_id"`); got != 1 {
		t.Errorf("request_id occurrence count = %d, want 1: %s", got, output.String())
	}
	group := record["group"].(map[string]any)
	if group["component"] != "checkout" {
		t.Errorf("non-reserved grouped attribute was lost: %#v", group)
	}
	nested := group["nested"].(map[string]any)
	if nested["method"] != "POST" {
		t.Errorf("non-reserved nested attribute was lost: %#v", nested)
	}
}

func TestHandlerEnabledUsesConfiguredLevelAndAcceptsNilContext(t *testing.T) {
	var output bytes.Buffer
	handler := newTestLogger(t, &output, slog.LevelWarn).Handler()
	if handler.Enabled(nil, slog.LevelInfo) {
		t.Error("Enabled(nil, INFO) = true, want false")
	}
	if !handler.Enabled(nil, slog.LevelWarn) {
		t.Error("Enabled(nil, WARN) = false, want true")
	}
}
