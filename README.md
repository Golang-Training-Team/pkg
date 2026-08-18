# FinCard shared Go packages

Reusable Go packages for FinCard services and workers.

## Installation and import

```bash
go get github.com/Golang-Training-Team/pkg/common/logger
```

```go
import "github.com/Golang-Training-Team/pkg/common/logger"
```

## Initialize the logger

`New` returns a standard `*slog.Logger` and does not change global state. Call
`SetDefault` only when package-level logging functions should use it.

```go
log, err := logger.New(logger.Config{
	Level:  slog.LevelDebug,
	Output: os.Stdout,
})
if err != nil {
	return err
}
logger.SetDefault(log)
```

## Log with context

```go
ctx := context.Background()
ctx = logger.WithCorrelationID(ctx, "correlation-123")
ctx = logger.WithRequestSource(ctx, "mobile")
ctx = logger.WithRequestID(ctx, "request-456")
ctx = logger.WithUserID(ctx, "user-789")

logger.InfoContext(ctx, "payment requested", "amount", 2500)
logger.WarnContext(ctx, "payment retry scheduled")
logger.ErrorContext(ctx, "payment failed")
logger.DebugContext(ctx, "payment details loaded")
```

The logger automatically adds `correlation_id`, `request_source`, `request_id`,
and `user_id` from the context as root-level JSON fields. Empty metadata is
omitted, and caller attributes cannot override these reserved fields.

Sensitive attribute keys including `token`, `password`, `authorization`,
`card_number`, and `cvv` are replaced with `[REDACTED]`. Matching is
case-insensitive and applies inside nested groups. Secrets embedded directly in
free-form messages cannot be sanitized, so keep sensitive values in attributes.

All records use structured JSON, UTC RFC3339 timestamps with a `Z` suffix, and
source file/line information.
