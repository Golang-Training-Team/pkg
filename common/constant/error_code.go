package constant

type ErrorCode string

const (
	// INTERNAL_ERROR (500) - Internal server error occurred.
	INTERNAL_ERROR ErrorCode = "INTERNAL_ERROR"

	// NOT_FOUND (404) - Requested resource was not found.
	NOT_FOUND ErrorCode = "NOT_FOUND"

	// UNAUTHORIZED (401) - Authentication is required or failed.
	UNAUTHORIZED ErrorCode = "UNAUTHORIZED"

	// FORBIDDEN (403) - User lacks permission to access resource.
	FORBIDDEN ErrorCode = "FORBIDDEN"

	// BAD_REQUEST (400) - Invalid request format.
	BAD_REQUEST ErrorCode = "BAD_REQUEST"

	// VALIDATION_ERROR (400) - Request validation failed.
	VALIDATION_ERROR ErrorCode = "VALIDATION_ERROR"

	// CONFLICT (409) - Resource conflict (e.g., duplicate email).
	CONFLICT ErrorCode = "CONFLICT"

	// TOO_MANY_REQUESTS (429) - Rate limit exceeded.
	TOO_MANY_REQUESTS ErrorCode = "TOO_MANY_REQUESTS"
)

// ErrorCodeToHTTPStatus maps each ErrorCode to its corresponding HTTP status code.
var ErrorCodeToHTTPStatus = map[ErrorCode]int{
	INTERNAL_ERROR:    500,
	NOT_FOUND:         404,
	UNAUTHORIZED:      401,
	FORBIDDEN:         403,
	BAD_REQUEST:       400,
	VALIDATION_ERROR:  400,
	CONFLICT:          409,
	TOO_MANY_REQUESTS: 429,
}
