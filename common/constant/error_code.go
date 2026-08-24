package constant

import "net/http"

type ErrorCode string

const (
	InternalServerError ErrorCode = "INTERNAL_ERROR"

	NotFound ErrorCode = "NOT_FOUND"

	Unauthorized ErrorCode = "UNAUTHORIZED"

	Forbidden ErrorCode = "FORBIDDEN"

	BadRequest ErrorCode = "BAD_REQUEST"

	ValidationError ErrorCode = "VALIDATION_ERROR"

	Conflict ErrorCode = "CONFLICT"

	TooManyRequests ErrorCode = "TOO_MANY_REQUESTS"

	GatewayTimeout ErrorCode = "GATEWAY_TIMEOUT"
)

// ErrorCodeToHTTPStatus maps each ErrorCode to its corresponding HTTP status code.
var ErrorCodeToHTTPStatus = map[ErrorCode]int{
	InternalServerError: http.StatusInternalServerError,
	NotFound:            http.StatusNotFound,
	Unauthorized:        http.StatusUnauthorized,
	Forbidden:           http.StatusForbidden,
	BadRequest:          http.StatusBadRequest,
	ValidationError:     http.StatusBadRequest,
	Conflict:            http.StatusConflict,
	TooManyRequests:     http.StatusTooManyRequests,
	GatewayTimeout:      http.StatusGatewayTimeout,
}
