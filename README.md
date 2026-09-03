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

## Error Codes and Constants

`common/constant` defines standard application error codes, context keys, HTTP headers, and roles.

### Error Codes

| Error Code                   | HTTP Status | Description                               |
| :--------------------------- | :---------- | :---------------------------------------- |
| `constant.INTERNAL_ERROR`    | `500`       | Internal server error occurred            |
| `constant.NOT_FOUND`         | `404`       | Requested resource was not found          |
| `constant.UNAUTHORIZED`      | `401`       | Authentication is required or failed      |
| `constant.FORBIDDEN`         | `403`       | User lacks permission to access resource  |
| `constant.BAD_REQUEST`       | `400`       | Invalid request format                    |
| `constant.VALIDATION_ERROR`  | `400`       | Request validation failed                 |
| `constant.CONFLICT`          | `409`       | Resource conflict (e.g., duplicate email) |
| `constant.TOO_MANY_REQUESTS` | `429`       | Rate limit exceeded                       |

### Common Constants

- **HTTP Headers**: `constant.UserIDHeader` (`"X-User-Id"`), `constant.UserRolesHeader` (`"X-User-Roles"`), `constant.UserEmailHeader` (`"X-User-Email"`)
- **Context Keys**: `constant.UserIDContextKey` (`"user_id"`), `constant.UserRolesContextKey` (`"user_roles"`), `constant.UserEmailContextKey` (`"user_email"`)
- **Roles**: `constant.RoleCustomer` (`"customer"`), `constant.RoleCreditOfficer` (`"credit_officer"`), `constant.RoleOperations` (`"operations"`), `constant.RoleAdmin` (`"admin"`)

## Standardized Error Handling

`common/errors` provides standardized API error structures and constructors.

### Error Response Structure

All error constructors return `*errors.ErrorResponse`:

```go
type ErrorResponse struct {
	HTTPStatus int         `json:"-"`
	Code       string      `json:"code"`
	Message    string      `json:"message"`
	Details    interface{} `json:"details,omitempty"`
}
```

### Error Constructors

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
```

Sending an error in a Gin handler:

```go
c.JSON(err.StatusCode(), err)
```

Example JSON Response:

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

## Authentication & Authorization Middleware

`common/middleware` provides Gin middleware for identity validation and role-based access control in `auth.go`.

### `RequireRoles(roles ...string)`

Combined middleware that handles identity validation, role parsing, context injection, and role authorization:

- Checks for `X-User-Id` header. If missing or empty, aborts with **HTTP 401 Unauthorized** (`errors.Unauthorized("User is not authenticated")`).
- Parses `X-User-Roles` header and sets user ID and roles in both Gin context (`c.Set`) and request context (`c.Request.Context()`).
- Trims the optional trusted `X-User-Email` header and, when non-empty, sets it in both Gin and request contexts. Its absence does not change generic authentication or authorization behavior.
- If required roles are provided (`roles ...string`) and the user lacks all specified roles, aborts with **HTTP 403 Forbidden** (`errors.Forbidden("User does not have required permission")`).

```go
r := gin.Default()

// Identity validation only (no role restriction)
protected := r.Group("/api", middleware.RequireRoles())
{
	protected.GET("/profile", func(c *gin.Context) {
		userID, _ := helper.UserIDFromContext(c.Request.Context())
		userEmail, _ := helper.UserEmailFromContext(c.Request.Context())
		roles, _ := helper.UserRolesFromContext(c.Request.Context())
		c.JSON(http.StatusOK, gin.H{"user_id": userID, "user_email": userEmail, "roles": roles})
	})
}

// Identity validation + Admin role authorization
adminGroup := r.Group("/admin", middleware.RequireRoles(constant.RoleAdmin))
{
	adminGroup.GET("/metrics", handleMetrics)
}

// Identity validation + Multiple allowed roles authorization
opsGroup := r.Group("/ops", middleware.RequireRoles(constant.RoleAdmin, constant.RoleOperations))
{
	opsGroup.POST("/review", handleReview)
}
```

### Context and Role Helpers

`common/helper` offers utilities to work with user identity and roles in handlers and services:

```go
// Extract user identity from context
userID, ok := helper.UserIDFromContext(ctx)
userEmail, ok := helper.UserEmailFromContext(ctx)
roles, ok := helper.UserRolesFromContext(ctx)

// Role validation helpers
hasAdmin := helper.HasAnyRole(roles, []string{constant.RoleAdmin, constant.RoleOperations})
```
