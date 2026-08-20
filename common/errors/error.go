package errors

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/Golang-Training-Team/pkg/common/constant"
	"github.com/go-playground/validator/v10"
)

// ErrorResponse represents a standardized API error structure.
type ErrorResponse struct {
	HTTPStatus int         `json:"-"`
	Code       string      `json:"code"`
	Message    string      `json:"message"`
	Details    interface{} `json:"details,omitempty"`
}

// Error implements the standard error interface.
func (e *ErrorResponse) Error() string {
	return e.Message
}

// StatusCode returns the HTTP status code associated with the error.
func (e *ErrorResponse) StatusCode() int {
	return e.HTTPStatus
}

// NotFound (404) creates an error response for missing resources.
func NotFound(message string) *ErrorResponse {
	if message == "" {
		message = "Requested resource was not found"
	}
	return &ErrorResponse{
		HTTPStatus: http.StatusNotFound,
		Code:       string(constant.NOT_FOUND),
		Message:    message,
	}
}

// BadRequest (400) creates an error response for malformed or invalid requests.
func BadRequest(message string) *ErrorResponse {
	if message == "" {
		message = "Invalid request format"
	}
	return &ErrorResponse{
		HTTPStatus: http.StatusBadRequest,
		Code:       string(constant.BAD_REQUEST),
		Message:    message,
	}
}

// Unauthorized (401) creates an error response when authentication is required or fails.
func Unauthorized(message string) *ErrorResponse {
	if message == "" {
		message = "Authentication is required or failed"
	}
	return &ErrorResponse{
		HTTPStatus: http.StatusUnauthorized,
		Code:       string(constant.UNAUTHORIZED),
		Message:    message,
	}
}

// Forbidden (403) creates an error response when the user lacks required permissions.
func Forbidden(message string) *ErrorResponse {
	if message == "" {
		message = "User lacks permission to access resource"
	}
	return &ErrorResponse{
		HTTPStatus: http.StatusForbidden,
		Code:       string(constant.FORBIDDEN),
		Message:    message,
	}
}

// Conflict (409) creates an error response for state conflicts (e.g. duplicate resources).
func Conflict(message string) *ErrorResponse {
	if message == "" {
		message = "Resource conflict"
	}
	return &ErrorResponse{
		HTTPStatus: http.StatusConflict,
		Code:       string(constant.CONFLICT),
		Message:    message,
	}
}

// InternalServerError (500) creates an error response for unexpected server errors.
func InternalServerError(err error) *ErrorResponse {
	var details interface{}
	if err != nil {
		details = err.Error()
	}
	return &ErrorResponse{
		HTTPStatus: http.StatusInternalServerError,
		Code:       string(constant.INTERNAL_ERROR),
		Message:    "Internal server error occurred",
		Details:    details,
	}
}

// ValidationError (400) creates an error response with custom validation details.
func ValidationError(details interface{}) *ErrorResponse {
	return &ErrorResponse{
		HTTPStatus: http.StatusBadRequest,
		Code:       string(constant.VALIDATION_ERROR),
		Message:    "Validation failed",
		Details:    details,
	}
}

// FromGinValidation (400) converts validator.ValidationErrors into a structured error response.
func FromGinValidation(err error) *ErrorResponse {
	if err == nil {
		return ValidationError(nil)
	}

	var valErrs validator.ValidationErrors
	if errors.As(err, &valErrs) {
		details := make(map[string]string, len(valErrs))
		for _, fe := range valErrs {
			details[fe.Field()] = formatFieldError(fe)
		}
		return &ErrorResponse{
			HTTPStatus: http.StatusBadRequest,
			Code:       string(constant.VALIDATION_ERROR),
			Message:    "Validation failed",
			Details:    details,
		}
	}

	return &ErrorResponse{
		HTTPStatus: http.StatusBadRequest,
		Code:       string(constant.VALIDATION_ERROR),
		Message:    "Validation failed",
		Details:    err.Error(),
	}
}

// TooManyRequests (429) creates an error response when rate limit is exceeded.
func TooManyRequests(seconds int) *ErrorResponse {
	var details interface{}
	if seconds > 0 {
		details = map[string]interface{}{
			"retry_after": seconds,
		}
	}
	return &ErrorResponse{
		HTTPStatus: http.StatusTooManyRequests,
		Code:       string(constant.TOO_MANY_REQUESTS),
		Message:    "Rate limit exceeded",
		Details:    details,
	}
}

func formatFieldError(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return fmt.Sprintf("%s is required", fe.Field())
	case "email":
		return fmt.Sprintf("%s must be a valid email address", fe.Field())
	case "min":
		return fmt.Sprintf("%s must be at least %s characters long", fe.Field(), fe.Param())
	case "max":
		return fmt.Sprintf("%s must be at most %s characters long", fe.Field(), fe.Param())
	case "gte":
		return fmt.Sprintf("%s must be greater than or equal to %s", fe.Field(), fe.Param())
	case "lte":
		return fmt.Sprintf("%s must be less than or equal to %s", fe.Field(), fe.Param())
	case "oneof":
		return fmt.Sprintf("%s must be one of [%s]", fe.Field(), fe.Param())
	default:
		if fe.Param() != "" {
			return fmt.Sprintf("%s failed validation on %s (%s)", fe.Field(), fe.Tag(), fe.Param())
		}
		return fmt.Sprintf("%s failed validation on %s", fe.Field(), fe.Tag())
	}
}
