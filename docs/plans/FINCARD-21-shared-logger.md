# FINCARD-21 — Build Shared Logger SDK with Context Support (`log/slog`)

## Status

Approved implementation plan. Implementation must not begin until explicitly authorized with **Proceed with implementation.**

## Proposed Directory Structure

```text
fincard-common-go/
├── .buildkite/
│   └── pipeline.yml
├── scripts/
│   └── ci/
│       ├── lint.sh
│       ├── test.sh
│       └── build.sh
├── logger/
│   ├── config.go
│   ├── context.go
│   ├── handler.go
│   ├── logger.go
│   ├── context_test.go
│   ├── handler_test.go
│   └── logger_test.go
├── .gitignore
├── .golangci.yaml
├── CHANGELOG
├── README.md
├── VERSION
└── go.mod
```

No Dockerfile, executable entrypoint, Gin routing, Swagger, CloudFormation, CDK, or deployment infrastructure is planned.

## Proposed Public Logger API

```go
package logger

type Environment string

const (
	EnvironmentLocal      Environment = "local"
	EnvironmentStaging    Environment = "staging"
	EnvironmentProduction Environment = "production"
)

type Config struct {
	Environment Environment
	Level       slog.Leveler
	Output      io.Writer
}

func New(config Config) (*slog.Logger, error)

func SetDefault(log *slog.Logger)
func Default() *slog.Logger

func DebugContext(ctx context.Context, msg string, args ...any)
func InfoContext(ctx context.Context, msg string, args ...any)
func WarnContext(ctx context.Context, msg string, args ...any)
func ErrorContext(ctx context.Context, msg string, args ...any)

func WithCorrelationID(ctx context.Context, value string) context.Context
func WithRequestSource(ctx context.Context, value string) context.Context
func WithRequestID(ctx context.Context, value string) context.Context
func WithUserID(ctx context.Context, value string) context.Context

func CorrelationIDFromContext(ctx context.Context) (string, bool)
func RequestSourceFromContext(ctx context.Context) (string, bool)
func RequestIDFromContext(ctx context.Context) (string, bool)
func UserIDFromContext(ctx context.Context) (string, bool)
```

Example initialization and use:

```go
log, err := logger.New(logger.Config{
	Environment: logger.EnvironmentProduction,
	Level:       slog.LevelInfo,
})
if err != nil {
	return err
}

logger.SetDefault(log)

ctx = logger.WithCorrelationID(ctx, correlationID)
ctx = logger.WithRequestID(ctx, requestID)

logger.InfoContext(ctx, "registering new customer",
	slog.String("email", email),
)
```

`New` returns a standard `*slog.Logger`, so consumers can also use its native `With`, `WithGroup`, and context-bound methods while retaining automatic context enrichment.

## Implementation Plan

### 1. Repository and Module Initialization

- Initialize `go.mod` with `module github.com/Golang-Training-Team/fincard-common-go`.
- Use Go `1.25.0`, matching the neighboring FinCard service convention.
- Keep the logger in the top-level `logger/` package, never under `internal/`.
- Avoid runtime dependencies outside the Go standard library.

### 2. Logger Package Structure

- `config.go`: environment constants, configuration, validation, and handler construction.
- `context.go`: private typed keys, setters, getters, and context extraction.
- `handler.go`: context-enriching handler plus timestamp and redaction transformations.
- `logger.go`: constructor, default logger management, and package-level context functions.
- Separate test files by responsibility.

### 3. Public API Behavior

- `New` is dependency-injection friendly and does not mutate global state.
- `SetDefault` explicitly installs the logger for package-level functions and synchronizes with `slog.SetDefault` for standard-library interoperability.
- A nil `Output` defaults to `os.Stdout`.
- A nil `Level` defaults to `slog.LevelInfo`.
- Unsupported environments return an error rather than silently selecting a handler.
- Empty metadata values are omitted rather than logged as empty fields.

### 4. Context Metadata Propagation

- Define an unexported context-key type and distinct private key constants.
- Never store or retrieve metadata with plain string keys.
- Extract and attach `correlation_id`, `request_source`, `request_id`, and `user_id`.
- Add attributes at handler time so loggers derived with `With` and `WithGroup` retain enrichment.
- Package-level functions will preserve the actual consumer call site when creating records; otherwise source reporting could incorrectly point to `logger/logger.go`.
- Treat context values as canonical for reserved metadata names.

### 5. Environment-Specific Handlers

| Environment | Handler | Timestamp | Source |
|---|---|---|---|
| Local | `slog.TextHandler` | Standard readable text | Disabled |
| Staging | `slog.JSONHandler` | UTC RFC3339 | Enabled |
| Production | `slog.JSONHandler` | UTC RFC3339 | Enabled |

Production and staging attribute replacement will convert the built-in time attribute to UTC and explicitly format it with `time.RFC3339`.

### 6. Sensitive-Field Redaction

- Use `slog.HandlerOptions.ReplaceAttr`.
- Redact sensitive attributes regardless of value type.
- Apply redaction inside nested slog groups.
- Match normalized, case-insensitive field names for at least `password`, `token`, `authorization`, `card_number`, and `cvv`.
- Replace values with a stable marker such as `[REDACTED]`.
- Use exact normalized field-name matching rather than broad substring matching, avoiding accidental redaction of unrelated names such as `token_count`.

### 7. Unit-Test Strategy

- Use only `testing`, `bytes`, `encoding/json`, and other standard-library packages.
- Exercise the handler through real `slog.Logger` calls.
- Decode JSON output structurally instead of depending on attribute order.
- Validate text output with targeted assertions.
- Run tests with the race detector in CI if supported by the available Buildkite environment.

### 8. README and Documentation

The root README will document:

- Installation and the exact import path.
- Local, staging, and production initialization.
- Package-level and injected `*slog.Logger` usage.
- All context helper functions.
- Emitted metadata field names.
- Log-level configuration.
- Redaction behavior.
- Source and timestamp behavior.
- A consumer-service example.
- A warning that attribute redaction cannot sanitize secrets embedded in free-form log messages.

### 9. Buildkite CI

- Create `.buildkite/pipeline.yml` as requested.
- Enforce sequential `lint → test → build` dependencies.
- Use the existing FinCard agent queue convention if available.
- Include no deployment stages.
- Add the following scripts:
  - `lint.sh`: formatting and static analysis via `golangci-lint`.
  - `test.sh`: `go test` with race detection and coverage where supported.
  - `build.sh`: `go build ./...`.
- Add a library-appropriate `.golangci.yaml`, derived from relevant neighboring conventions without service-only checks.

### 10. VERSION and CHANGELOG

- Start `VERSION` at `0.1.0`, matching the neighboring project's initial-version convention.
- Add a dated `0.1.0` entry to `CHANGELOG` describing the shared logger, context propagation, handler selection, redaction, documentation, and CI.
- Do not create or push a Git tag unless separately requested.

### 11. Consumer Integration Verification

- Create a disposable test module outside consumer repositories.
- Import `github.com/Golang-Training-Team/fincard-common-go/logger`.
- Use a temporary `replace` directive pointing to this checkout.
- Compile a representative service example using all four context helpers and a context-bound log call.
- Confirm external package visibility and the exact import path without modifying an existing consumer service.
- Treat actual consumer-repository integration as a separate change unless explicitly requested.

## Planned Test Cases

1. All four context values are automatically attached.
2. Each context helper stores and retrieves its value.
3. Missing context values produce valid logs without empty metadata attributes.
4. A background context is handled safely.
5. Nil-context handling does not crash package-level logging.
6. Debug, info, warn, and error emit the correct slog levels.
7. The configured minimum level filters lower-level records.
8. Production output is valid JSON.
9. Staging output is valid JSON.
10. Production and staging timestamps are UTC RFC3339.
11. Local output uses readable `TextHandler` formatting.
12. Every required sensitive field is replaced with `[REDACTED]`.
13. Redaction works for structured slog attributes and key/value arguments.
14. Redaction works inside groups.
15. Case-normalized sensitive names are redacted.
16. Non-sensitive fields retain their original value and type.
17. Production and staging error logs include source information.
18. Source points to the consumer call site rather than the SDK wrapper.
19. Local logs omit source information.
20. `With` and `WithGroup` preserve context propagation and redaction.
21. Nil output and nil level receive their documented defaults.
22. Invalid environments return an error.
23. Package-level functions use the configured default logger.
24. A logger returned by `New` works through native `slog.Logger` context methods.
25. Concurrent logging and context use are race-safe.
26. External-module consumer compilation succeeds with the required import path.

## Ambiguities and Assumptions

- The ticket objective includes `request_id`, but its handler bullet and acceptance criteria list only correlation ID, request source, and user ID. The approved plan follows the explicit request and includes all four.
- The ticket PDF asks for a colorized local `TextHandler`. The explicit request requires a human-readable `slog.TextHandler`, and the standard handler has no built-in color support. The plan uses ordinary non-colorized text and adds no color dependency.
- The ticket requests caller information “on errors” while also specifying `AddSource = true`. Standard `HandlerOptions.AddSource` adds source to every emitted record. The plan enables it for staging and production, guaranteeing that errors contain source while other emitted levels will also contain it.
- The neighboring service uses `.buildkite/pipeline.yaml`, while the explicit request specifies `.buildkite/pipeline.yml`. The plan follows the explicit `.yml` filename.
- The neighboring pipeline runs lint and test in parallel before build. The approved plan follows the requested sequential `lint → test → build` ordering.
- Go `1.25.0` is proposed because it is the neighboring service's module version. The locally installed toolchain is Go `1.26.3`.
- `0.1.0` is assumed as the first library version.
- Consumer verification is compile-time integration only and will not modify another repository.

## Acceptance Criteria Mapping

| Acceptance criterion | Planned implementation | Planned verification |
|---|---|---|
| Exportable shared Go module for reuse across services and workers | Initialize the required module path and expose the top-level `logger` package | Build from a disposable external module using the exact consumer import path |
| Context-bound logging APIs | Provide package-level `DebugContext`, `InfoContext`, `WarnContext`, and `ErrorContext`; return a standard context-capable `*slog.Logger` from `New` | Exercise every level through package-level and native slog context methods |
| Automatic tracing metadata | Use a handler wrapper to extract `correlation_id`, `request_source`, `request_id`, and `user_id` from private typed context keys | Assert all, partial, missing, and derived-logger context cases |
| Safe context helpers | Provide typed-key setters and accessors for all four metadata values | Verify round trips, missing values, background context, and nil safety |
| Local human-readable logging | Construct a standard-library `slog.TextHandler` for local configuration | Assert readable text output and absence of production-only source behavior |
| Staging and production structured logging | Construct `slog.JSONHandler` for staging and production | Decode emitted records as JSON for both environments |
| UTC RFC3339 production/staging timestamps | Normalize the built-in time attribute through `ReplaceAttr` | Parse timestamps, assert RFC3339 format and UTC `Z` offset |
| Caller/source information | Enable source for staging and production and preserve consumer call-site program counters in wrapper APIs | Assert source presence and that it identifies the test consumer call site rather than SDK internals |
| Sensitive-field sanitization | Redact required keys using a slog-compatible `ReplaceAttr` hook, including nested groups | Test every required key, case normalization, grouped attributes, and multiple value types |
| Preserve ordinary structured data | Only redact exact normalized sensitive keys | Assert non-sensitive keys, values, and types remain intact |
| Unit tests | Add focused context, handler, configuration, level, source, and default-logger tests | Run `go test` with coverage and race detection where supported |
| Consumer usage documentation | Expand the root README with installation, configuration, context, redaction, and usage examples | Review documented examples and compile the representative external consumer |
| FinCard CI convention | Add Buildkite and CI scripts with sequential lint, test, and build stages | Run each script locally where tooling is available and validate `go build ./...` |
| Release metadata | Add `VERSION` and `CHANGELOG` with initial version `0.1.0` | Verify version consistency across release documentation; no tag creation |
| Standard-library logging requirement | Implement with `log/slog` and other standard-library packages only | Inspect `go.mod` and dependency graph for absence of third-party runtime logging frameworks |

