# FinCard shared Go packages

Reusable Go packages for FinCard services and workers.

## Package structure

```
common/
├── errors/      # Error codes, ErrorResponse, validation formatters
├── logger/      # JSON slog, tracing context, sensitive-data redaction
└── middleware/  # HTTP headers, roles, auth, tracing, logging, recovery, timeout
```

**Dependency rule:** `middleware` → `logger` + `errors`. Both `errors` and `logger` have zero internal dependencies.

## Installation and import

```bash
go get github.com/Golang-Training-Team/pkg/common/logger
```

```go
import "github.com/Golang-Training-Team/pkg/common/logger"
```

## Logger (`common/logger`)

### Initialize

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

### Log with context

```go
ctx := context.Background()
ctx = logger.WithCorrelationID(ctx, "correlation-123")
ctx = logger.WithRequestSource(ctx, "mobile")
ctx = logger.WithRequestID(ctx, "request-456")
ctx = logger.WithUserID(ctx, "user-789")
ctx = logger.WithUserRoles(ctx, []string{"admin", "customer"})

logger.InfoContext(ctx, "payment requested", "amount", 2500)
logger.WarnContext(ctx, "payment retry scheduled")
logger.ErrorContext(ctx, "payment failed")
logger.DebugContext(ctx, "payment details loaded")
```

The logger automatically adds `correlation_id`, `request_source`, `request_id`,
`user_id`, and `user_roles` from the context as root-level JSON fields. Empty
metadata is omitted, and caller attributes cannot override these reserved fields.

Sensitive attribute keys including `token`, `password`, `authorization`,
`card_number`, and `cvv` are replaced with `[REDACTED]`. Matching is
case-insensitive and applies inside nested groups. Secrets embedded directly in
free-form messages cannot be sanitized, so keep sensitive values in attributes.

All records use structured JSON, UTC RFC3339 timestamps with a `Z` suffix, and
source file/line information.

## Errors (`common/errors`)

### Error codes

| Constant                   | Code                | HTTP Status | Description                               |
| :------------------------- | :------------------ | :---------- | :---------------------------------------- |
| `errors.ErrInternal`       | `INTERNAL_ERROR`    | `500`       | Internal server error occurred            |
| `errors.ErrNotFound`       | `NOT_FOUND`         | `404`       | Requested resource was not found          |
| `errors.ErrUnauthorized`   | `UNAUTHORIZED`      | `401`       | Authentication is required or failed      |
| `errors.ErrForbidden`      | `FORBIDDEN`         | `403`       | User lacks permission to access resource  |
| `errors.ErrBadRequest`     | `BAD_REQUEST`       | `400`       | Invalid request format                    |
| `errors.ErrValidation`     | `VALIDATION_ERROR`  | `400`       | Request validation failed                 |
| `errors.ErrConflict`       | `CONFLICT`          | `409`       | Resource conflict (e.g., duplicate email) |
| `errors.ErrTooManyReqs`    | `TOO_MANY_REQUESTS` | `429`       | Rate limit exceeded                       |
| `errors.ErrGatewayTimeout` | `GATEWAY_TIMEOUT`   | `504`       | Request timed out                         |

### Error response structure

All error constructors return `*errors.ErrorResponse`:

```go
type ErrorResponse struct {
	HTTPStatus int         `json:"-"`
	Code       string      `json:"code"`
	Message    string      `json:"message"`
	Details    interface{} `json:"details,omitempty"`
}
```

### Error constructors

```go
// 400 Bad Request
err := errors.BadRequest("Invalid query parameters")

// 400 Validation Error (custom details)
err := errors.ValidationError(map[string]string{"username": "Username is taken"})

// 400 From Gin/Validator binding error
if err := c.ShouldBindJSON(&req); err != nil {
	errResp := errors.FromGinValidation(err)
	c.JSON(errResp.StatusCode(), errResp)
	return
}

// 401 Unauthorized
err := errors.Unauthorized("Invalid email or password")

// 403 Forbidden
err := errors.Forbidden("User lacks required permissions")

// 404 Not Found
err := errors.NotFound("Resource not found")

// 409 Conflict
err := errors.Conflict("Email is already in use")

// 429 Too Many Requests (with retry-after in seconds)
err := errors.TooManyRequests(60)

// 500 Internal Server Error
err := errors.InternalServerError()

// 504 Gateway Timeout
err := errors.GatewayTimeout()
```

Sending an error in a Gin handler:

```go
c.JSON(err.StatusCode(), err)
```

Example JSON response:

```json
{
  "code": "VALIDATION_ERROR",
  "message": "Validation failed",
  "details": {
    "email": "email must be a valid email address",
    "password": "password must be at least 6 characters long"
  }
}
```

## Middleware (`common/middleware`)

### Constants

```go
// HTTP headers
middleware.UserIDHeader    // "X-User-Id"
middleware.UserRolesHeader // "X-User-Roles"
middleware.UserEmailHeader // "X-User-Email"

// Roles
middleware.RoleCustomer      // "customer"
middleware.RoleCreditOfficer // "credit_officer"
middleware.RoleOperations    // "operations"
middleware.RoleAdmin         // "admin"
```

### `RequireRoles(roles ...string)`

Combined middleware that handles identity validation, role parsing, context injection, and role authorization:

- Checks for `X-User-Id` header. If missing or empty, aborts with **HTTP 401 Unauthorized**.
- Parses `X-User-Roles` header and sets user ID and roles in both Gin context and request context.
- Trims the optional trusted `X-User-Email` header and, when non-empty, sets it in both Gin and request contexts. Its absence does not change generic authentication or authorization behavior.
- If required roles are provided and the user lacks all specified roles, aborts with **HTTP 403 Forbidden**.

```go
r := gin.Default()

// Identity validation only (no role restriction)
protected := r.Group("/api", middleware.RequireRoles())
{
	protected.GET("/profile", func(c *gin.Context) {
		userID, _ := logger.UserIDFromContext(c.Request.Context())
		userEmail, _ := middleware.UserEmailFromContext(c.Request.Context())
		roles, _ := logger.UserRolesFromContext(c.Request.Context())
		c.JSON(http.StatusOK, gin.H{"user_id": userID, "user_email": userEmail, "roles": roles})
	})
}

// Identity validation + Admin role authorization
adminGroup := r.Group("/admin", middleware.RequireRoles(middleware.RoleAdmin))
{
	adminGroup.GET("/metrics", handleMetrics)
}

// Identity validation + Multiple allowed roles authorization
opsGroup := r.Group("/ops", middleware.RequireRoles(middleware.RoleAdmin, middleware.RoleOperations))
{
	opsGroup.POST("/review", handleReview)
}
```

### Role helpers

```go
// Parse a raw header value into a deduplicated role slice
roles := middleware.ParseRoles(c.GetHeader(middleware.UserRolesHeader))

// Check if the user holds at least one required role
if middleware.HasAnyRole(roles, []string{middleware.RoleAdmin, middleware.RoleOperations}) {
	// authorized
}
```

### Authenticated email context

`RequireRoles` makes a non-empty trusted email available without adding it to logger metadata:

```go
email, ok := middleware.UserEmailFromContext(ctx)
```

### Other middlewares

```go
r.Use(middleware.Recovery())       // panic recovery → 500 JSON
r.Use(middleware.Tracing())        // correlation ID + request source
r.Use(middleware.RequestLogger())  // structured access logs
r.Use(middleware.Timeout(30 * time.Second)) // deadline → 504 JSON
```

## Development & CI

This repository uses Buildkite for CI and `golangci-lint` for static code analysis.

```bash
make help          # Show available make targets
make lint          # Run linter in Docker CI container
make test          # Run unit tests with coverage in Docker CI container
make build         # Verify build in Docker CI container

# Local execution (without Docker)
make lint-local    # Run linter locally
make test-local    # Run unit tests locally
make build-local   # Verify build locally
```

