package errors

import "net/http"

// ErrorCode represents a machine-readable error code for API responses.
type ErrorCode string

// Application-level error codes.
const (
	ErrInternal            ErrorCode = "INTERNAL_ERROR"
	ErrNotFound            ErrorCode = "NOT_FOUND"
	ErrUnauthorized        ErrorCode = "UNAUTHORIZED"
	ErrForbidden           ErrorCode = "FORBIDDEN"
	ErrBadRequest          ErrorCode = "BAD_REQUEST"
	ErrValidation          ErrorCode = "VALIDATION_ERROR"
	ErrConflict            ErrorCode = "CONFLICT"
	ErrUnprocessableEntity ErrorCode = "UNPROCESSABLE_ENTITY"
	ErrTooManyReqs         ErrorCode = "TOO_MANY_REQUESTS"
	ErrGatewayTimeout      ErrorCode = "GATEWAY_TIMEOUT"
)

// errorCodeToHTTPStatus maps each ErrorCode to its corresponding HTTP status code.
var errorCodeToHTTPStatus = map[ErrorCode]int{
	ErrInternal:            http.StatusInternalServerError,
	ErrNotFound:            http.StatusNotFound,
	ErrUnauthorized:        http.StatusUnauthorized,
	ErrForbidden:           http.StatusForbidden,
	ErrBadRequest:          http.StatusBadRequest,
	ErrValidation:          http.StatusBadRequest,
	ErrConflict:            http.StatusConflict,
	ErrUnprocessableEntity: http.StatusUnprocessableEntity,
	ErrTooManyReqs:         http.StatusTooManyRequests,
	ErrGatewayTimeout:      http.StatusGatewayTimeout,
}

// HTTPStatus returns the HTTP status code for the given ErrorCode.
// The second return value is true if the code is known, false otherwise.
func HTTPStatus(code ErrorCode) (int, bool) {
	status, ok := errorCodeToHTTPStatus[code]
	return status, ok
}
