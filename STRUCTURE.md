# `pkg/` — Shared Go Packages

Reusable Go packages consumed by every FinCard micro-service and worker.
Module path: `github.com/Golang-Training-Team/pkg` (Go 1.23).

## Directory Layout

```
pkg/
├── .git/                          # Independent repository
├── .gitignore                     # Ignores /dist/, *.out, *.test, *.prof, .env*
├── CHANGELOG                      # Release notes (SemVer)
├── VERSION                        # Current version: 0.1.0
├── go.mod                         # Module: github.com/Golang-Training-Team/pkg
├── README.md                      # Usage docs & examples
├── STRUCTURE.md                   # ← this file
└── common/
    └── logger/
        ├── context.go             # Context metadata helpers & context-bound handler
        ├── context_test.go        # Tests for context propagation & metadata injection
        ├── logger.go              # Logger constructor, global helpers, redaction
        └── logger_test.go         # Tests for JSON output, levels, timestamps, source
```

## Package: `common/logger`

A thin wrapper around `log/slog` that enforces **structured JSON output** with
context-carried metadata and automatic sensitive-data redaction.

### Key Exports

| Symbol                     | Kind   | Description                                                                 |
| -------------------------- | ------ | --------------------------------------------------------------------------- |
| `Config`                   | struct | `Level slog.Leveler` + `Output io.Writer`; defaults to `Info` / `os.Stdout` |
| `New(Config)`              | func   | Returns a `*slog.Logger` without mutating the global default                |
| `SetDefault(*slog.Logger)` | func   | Installs the logger as both the package and `slog` default                  |
| `Default()`                | func   | Returns the current process-wide `*slog.Logger`                             |
| `DebugContext`             | func   | Package-level debug log using the default logger                            |
| `InfoContext`              | func   | Package-level info log using the default logger                             |
| `WarnContext`              | func   | Package-level warn log using the default logger                             |
| `ErrorContext`             | func   | Package-level error log using the default logger                            |
| `WithCorrelationID`        | func   | Stores a correlation ID in `context.Context`                                |
| `WithRequestSource`        | func   | Stores the request source (e.g. `"mobile"`, `"api"`) in context             |
| `WithRequestID`            | func   | Stores a request ID in context                                              |
| `WithUserID`               | func   | Stores a user ID in context                                                 |
| `CorrelationIDFromContext` | func   | Retrieves the correlation ID from context                                   |
| `RequestSourceFromContext` | func   | Retrieves the request source from context                                   |
| `RequestIDFromContext`     | func   | Retrieves the request ID from context                                       |
| `UserIDFromContext`        | func   | Retrieves the user ID from context                                          |

### Exported Constants

| Constant               | Value                | Use                                                  |
| ---------------------- | -------------------- | ---------------------------------------------------- |
| `CorrelationIDAttr`    | `"correlation_id"`   | JSON field name                                      |
| `RequestSourceAttr`    | `"request_source"`   | JSON field name; defaults to `"unknown"` when absent |
| `RequestIDAttr`        | `"request_id"`       | JSON field name                                      |
| `UserIDAttr`           | `"user_id"`          | JSON field name                                      |
| `CorrelationIDHeader`  | `"X-Correlation-ID"` | HTTP header name                                     |
| `RequestSourceHeader`  | `"X-Request-Source"` | HTTP header name                                     |
| `RequestSourceUnknown` | `"unknown"`          | Fallback value for missing request source            |

### Behaviour

- **JSON only** — every log record is a single JSON line (`slog.NewJSONHandler`).
- **UTC RFC3339** — timestamps use `time.RFC3339` with a `Z` suffix.
- **Source info** — `AddSource: true` adds `file`, `line`, and `function`.
- **Context injection** — `correlation_id`, `request_source`, `request_id`, and
  `user_id` are pulled from the context and emitted as root-level JSON fields.
  Empty values are omitted; `request_source` defaults to `"unknown"`.
- **Reserved metadata protection** — attributes whose keys match the reserved
  metadata names are silently filtered from explicit log args to prevent
  overwriting context-injected values.
- **Sensitive redaction** — attribute keys `authorization`, `card_number`, `cvv`,
  `password`, and `token` (case-insensitive) are replaced with `[REDACTED]`.
  Redaction also applies inside nested groups.
- **Nil-safe context** — all `With*` and `*FromContext` helpers accept a `nil`
  context (falls back to `context.Background()`).
