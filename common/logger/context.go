package logger

import (
	"context"
	"log/slog"
)

const (
	CorrelationIDAttr    = "correlation_id"
	RequestSourceAttr    = "request_source"
	RequestIDAttr        = "request_id"
	UserIDAttr           = "user_id"
	UserRolesAttr        = "user_roles"
	CorrelationIDHeader  = "X-Correlation-ID"
	RequestSourceHeader  = "X-Request-Source"
	RequestSourceUnknown = "unknown"
)

var reservedMetadataNames = [...]string{
	CorrelationIDAttr,
	RequestSourceAttr,
	RequestIDAttr,
	UserIDAttr,
	UserRolesAttr,
}

type contextKey uint8

const (
	correlationIDContextKey contextKey = iota
	requestSourceContextKey
	requestIDContextKey
	userIDContextKey
	userRolesContextKey
)

// WithCorrelationID returns a context containing the correlation ID.
func WithCorrelationID(ctx context.Context, value string) context.Context {
	return context.WithValue(nonNilContext(ctx), correlationIDContextKey, value)
}

// WithRequestSource returns a context containing the request source.
func WithRequestSource(ctx context.Context, value string) context.Context {
	return context.WithValue(nonNilContext(ctx), requestSourceContextKey, value)
}

// WithRequestID returns a context containing the request ID.
func WithRequestID(ctx context.Context, value string) context.Context {
	return context.WithValue(nonNilContext(ctx), requestIDContextKey, value)
}

// WithUserID returns a context containing the user ID.
func WithUserID(ctx context.Context, value string) context.Context {
	return context.WithValue(nonNilContext(ctx), userIDContextKey, value)
}

// CorrelationIDFromContext returns the correlation ID stored in ctx.
func CorrelationIDFromContext(ctx context.Context) (string, bool) {
	return metadataFromContext(ctx, correlationIDContextKey)
}

// RequestSourceFromContext returns the request source stored in ctx.
func RequestSourceFromContext(ctx context.Context) (string, bool) {
	return metadataFromContext(ctx, requestSourceContextKey)
}

// RequestIDFromContext returns the request ID stored in ctx.
func RequestIDFromContext(ctx context.Context) (string, bool) {
	return metadataFromContext(ctx, requestIDContextKey)
}

// UserIDFromContext returns the user ID stored in ctx.
func UserIDFromContext(ctx context.Context) (string, bool) {
	return metadataFromContext(ctx, userIDContextKey)
}

// WithUserRoles returns a context containing the user roles.
func WithUserRoles(ctx context.Context, roles []string) context.Context {
	return context.WithValue(nonNilContext(ctx), userRolesContextKey, roles)
}

// UserRolesFromContext returns the user roles stored in ctx.
func UserRolesFromContext(ctx context.Context) ([]string, bool) {
	if ctx == nil {
		return nil, false
	}
	v, ok := ctx.Value(userRolesContextKey).([]string)
	return v, ok
}

func metadataFromContext(ctx context.Context, key contextKey) (string, bool) {
	if ctx == nil {
		return "", false
	}
	value, ok := ctx.Value(key).(string)
	return value, ok
}

func nonNilContext(ctx context.Context) context.Context {
	if ctx == nil {
		return context.Background()
	}
	return ctx
}

type handlerOperation struct {
	attrs []slog.Attr
	group string
}

type contextHandler struct {
	base       slog.Handler
	operations []handlerOperation
}

func newContextHandler(base slog.Handler) slog.Handler {
	return &contextHandler{base: base}
}

func (handler *contextHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return handler.base.Enabled(nonNilContext(ctx), level)
}

func (handler *contextHandler) Handle(ctx context.Context, record slog.Record) error {
	ctx = nonNilContext(ctx)
	resolved := handler.base
	if attrs := contextMetadataAttrs(ctx); len(attrs) > 0 {
		resolved = resolved.WithAttrs(attrs)
	}
	for _, operation := range handler.operations {
		if operation.group != "" {
			resolved = resolved.WithGroup(operation.group)
			continue
		}
		resolved = resolved.WithAttrs(operation.attrs)
	}
	return resolved.Handle(ctx, recordWithoutReservedMetadata(record))
}

func (handler *contextHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	filtered := filterReservedMetadata(attrs)
	if len(filtered) == 0 {
		return handler
	}
	return handler.withOperation(handlerOperation{attrs: filtered})
}

func (handler *contextHandler) WithGroup(name string) slog.Handler {
	if name == "" {
		return handler
	}
	return handler.withOperation(handlerOperation{group: name})
}

func (handler *contextHandler) withOperation(operation handlerOperation) slog.Handler {
	operations := make([]handlerOperation, len(handler.operations), len(handler.operations)+1)
	copy(operations, handler.operations)
	operations = append(operations, operation)
	return &contextHandler{base: handler.base, operations: operations}
}

func contextMetadataAttrs(ctx context.Context) []slog.Attr {
	attrs := make([]slog.Attr, 0, len(reservedMetadataNames))
	appendValue := func(name string, get func(context.Context) (string, bool)) {
		if value, ok := get(ctx); ok && value != "" {
			attrs = append(attrs, slog.String(name, value))
		}
	}
	appendValue(CorrelationIDAttr, CorrelationIDFromContext)
	requestSource := RequestSourceUnknown
	if value, ok := RequestSourceFromContext(ctx); ok && value != "" {
		requestSource = value
	}
	attrs = append(attrs, slog.String(RequestSourceAttr, requestSource))
	appendValue(RequestIDAttr, RequestIDFromContext)
	appendValue(UserIDAttr, UserIDFromContext)
	if roles, ok := UserRolesFromContext(ctx); ok && len(roles) > 0 {
		attrs = append(attrs, slog.Any(UserRolesAttr, roles))
	}
	return attrs
}

func recordWithoutReservedMetadata(record slog.Record) slog.Record {
	filtered := slog.NewRecord(record.Time, record.Level, record.Message, record.PC)
	record.Attrs(func(attr slog.Attr) bool {
		if attr, ok := filterReservedMetadataAttr(attr); ok {
			filtered.AddAttrs(attr)
		}
		return true
	})
	return filtered
}

func filterReservedMetadata(attrs []slog.Attr) []slog.Attr {
	filtered := make([]slog.Attr, 0, len(attrs))
	for _, attr := range attrs {
		if attr, ok := filterReservedMetadataAttr(attr); ok {
			filtered = append(filtered, attr)
		}
	}
	return filtered
}

func filterReservedMetadataAttr(attr slog.Attr) (slog.Attr, bool) {
	if isReservedMetadataName(attr.Key) {
		return slog.Attr{}, false
	}
	if attr.Value.Kind() != slog.KindGroup {
		return attr, true
	}
	attrs := filterReservedMetadata(attr.Value.Group())
	if len(attrs) == 0 {
		return slog.Attr{}, false
	}
	return slog.Group(attr.Key, attrsToAny(attrs)...), true
}

func attrsToAny(attrs []slog.Attr) []any {
	values := make([]any, len(attrs))
	for index, attr := range attrs {
		values[index] = attr
	}
	return values
}

func isReservedMetadataName(name string) bool {
	for _, reserved := range reservedMetadataNames {
		if name == reserved {
			return true
		}
	}
	return false
}
