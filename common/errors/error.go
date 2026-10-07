package errors

import (
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

func init() {
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		v.RegisterTagNameFunc(func(fld reflect.StructField) string {
			name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
			if name == "-" {
				return ""
			}
			return name
		})
	}
}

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
		Code:       string(ErrNotFound),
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
		Code:       string(ErrBadRequest),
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
		Code:       string(ErrUnauthorized),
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
		Code:       string(ErrForbidden),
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
		Code:       string(ErrConflict),
		Message:    message,
	}
}

// UnprocessableEntity (422) creates an error response for invalid state transitions or semantic errors.
func UnprocessableEntity(message string) *ErrorResponse {
	if message == "" {
		message = "Unprocessable entity"
	}
	return &ErrorResponse{
		HTTPStatus: http.StatusUnprocessableEntity,
		Code:       string(ErrUnprocessableEntity),
		Message:    message,
	}
}

// InternalServerError (500) creates an error response for unexpected server errors.
func InternalServerError() *ErrorResponse {
	return &ErrorResponse{
		HTTPStatus: http.StatusInternalServerError,
		Code:       string(ErrInternal),
		Message:    "Internal server error occurred",
	}
}

// GatewayTimeout (504) creates an error response when the server did not respond in time.
func GatewayTimeout() *ErrorResponse {
	return &ErrorResponse{
		HTTPStatus: http.StatusGatewayTimeout,
		Code:       string(ErrGatewayTimeout),
		Message:    "Request timed out",
	}
}

// ValidationError (400) creates an error response with custom validation details.
func ValidationError(details interface{}) *ErrorResponse {
	return &ErrorResponse{
		HTTPStatus: http.StatusBadRequest,
		Code:       string(ErrValidation),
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
			Code:       string(ErrValidation),
			Message:    "Validation failed",
			Details:    details,
		}
	}

	return &ErrorResponse{
		HTTPStatus: http.StatusBadRequest,
		Code:       string(ErrValidation),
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
		Code:       string(ErrTooManyReqs),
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
