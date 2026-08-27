package errors

import (
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/go-playground/validator/v10"
)

type sampleRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6"`
	Age      int    `json:"age" validate:"gte=18"`
}

func TestErrorConstructors(t *testing.T) {
	t.Run("NotFound", func(t *testing.T) {
		err := NotFound("User not found")
		if err.HTTPStatus != http.StatusNotFound {
			t.Errorf("expected status %d, got %d", http.StatusNotFound, err.HTTPStatus)
		}
		if err.StatusCode() != http.StatusNotFound {
			t.Errorf("expected StatusCode() %d, got %d", http.StatusNotFound, err.StatusCode())
		}
		if err.Code != string(ErrNotFound) {
			t.Errorf("expected code %s, got %s", ErrNotFound, err.Code)
		}
		if err.Message != "User not found" {
			t.Errorf("expected message 'User not found', got '%s'", err.Message)
		}
		if err.Error() != "User not found" {
			t.Errorf("expected Error() 'User not found', got '%s'", err.Error())
		}

		// Default message
		defaultErr := NotFound("")
		if defaultErr.Message != "Requested resource was not found" {
			t.Errorf("expected default message, got '%s'", defaultErr.Message)
		}
	})

	t.Run("BadRequest", func(t *testing.T) {
		err := BadRequest("Invalid payload format")
		if err.HTTPStatus != http.StatusBadRequest {
			t.Errorf("expected status %d, got %d", http.StatusBadRequest, err.HTTPStatus)
		}
		if err.Code != string(ErrBadRequest) {
			t.Errorf("expected code %s, got %s", ErrBadRequest, err.Code)
		}
		if err.Message != "Invalid payload format" {
			t.Errorf("expected message 'Invalid payload format', got '%s'", err.Message)
		}

		// Default message
		defaultErr := BadRequest("")
		if defaultErr.Message != "Invalid request format" {
			t.Errorf("expected default message, got '%s'", defaultErr.Message)
		}
	})

	t.Run("Unauthorized", func(t *testing.T) {
		err := Unauthorized("Invalid email or password")
		if err.HTTPStatus != http.StatusUnauthorized {
			t.Errorf("expected status %d, got %d", http.StatusUnauthorized, err.HTTPStatus)
		}
		if err.Code != string(ErrUnauthorized) {
			t.Errorf("expected code %s, got %s", ErrUnauthorized, err.Code)
		}
		if err.Message != "Invalid email or password" {
			t.Errorf("expected message 'Invalid email or password', got '%s'", err.Message)
		}

		// JSON serialization check
		jsonBytes, jsonErr := json.Marshal(err)
		if jsonErr != nil {
			t.Fatalf("failed to marshal JSON: %v", jsonErr)
		}
		expectedJSON := `{"code":"UNAUTHORIZED","message":"Invalid email or password"}`
		if string(jsonBytes) != expectedJSON {
			t.Errorf("expected JSON %s, got %s", expectedJSON, string(jsonBytes))
		}

		// Default message
		defaultErr := Unauthorized("")
		if defaultErr.Message != "Authentication is required or failed" {
			t.Errorf("expected default message, got '%s'", defaultErr.Message)
		}
	})

	t.Run("Forbidden", func(t *testing.T) {
		err := Forbidden("Access denied to admin resources")
		if err.HTTPStatus != http.StatusForbidden {
			t.Errorf("expected status %d, got %d", http.StatusForbidden, err.HTTPStatus)
		}
		if err.Code != string(ErrForbidden) {
			t.Errorf("expected code %s, got %s", ErrForbidden, err.Code)
		}
		if err.Message != "Access denied to admin resources" {
			t.Errorf("expected message 'Access denied to admin resources', got '%s'", err.Message)
		}

		// Default message
		defaultErr := Forbidden("")
		if defaultErr.Message != "User lacks permission to access resource" {
			t.Errorf("expected default message, got '%s'", defaultErr.Message)
		}
	})

	t.Run("Conflict", func(t *testing.T) {
		err := Conflict("Email already registered")
		if err.HTTPStatus != http.StatusConflict {
			t.Errorf("expected status %d, got %d", http.StatusConflict, err.HTTPStatus)
		}
		if err.Code != string(ErrConflict) {
			t.Errorf("expected code %s, got %s", ErrConflict, err.Code)
		}
		if err.Message != "Email already registered" {
			t.Errorf("expected message 'Email already registered', got '%s'", err.Message)
		}

		// Default message
		defaultErr := Conflict("")
		if defaultErr.Message != "Resource conflict" {
			t.Errorf("expected default message, got '%s'", defaultErr.Message)
		}
	})

	t.Run("InternalServerError", func(t *testing.T) {
		err := InternalServerError()
		if err.HTTPStatus != http.StatusInternalServerError {
			t.Errorf("expected status %d, got %d", http.StatusInternalServerError, err.HTTPStatus)
		}
		if err.Code != string(ErrInternal) {
			t.Errorf("expected code %s, got %s", ErrInternal, err.Code)
		}
		if err.Message != "Internal server error occurred" {
			t.Errorf("expected message 'Internal server error occurred', got '%s'", err.Message)
		}
	})

	t.Run("ValidationError", func(t *testing.T) {
		details := map[string]string{"email": "Email is required"}
		err := ValidationError(details)
		if err.HTTPStatus != http.StatusBadRequest {
			t.Errorf("expected status %d, got %d", http.StatusBadRequest, err.HTTPStatus)
		}
		if err.Code != string(ErrValidation) {
			t.Errorf("expected code %s, got %s", ErrValidation, err.Code)
		}
		if err.Message != "Validation failed" {
			t.Errorf("expected message 'Validation failed', got '%s'", err.Message)
		}
		if err.Details == nil {
			t.Error("expected non-nil details")
		}
	})

	t.Run("FromGinValidation", func(t *testing.T) {
		validate := validator.New()
		validate.RegisterTagNameFunc(func(fld reflect.StructField) string {
			name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
			if name == "-" {
				return ""
			}
			return name
		})
		req := sampleRequest{Email: "invalid-email", Password: "123", Age: 15}
		valErr := validate.Struct(req)

		err := FromGinValidation(valErr)
		if err.HTTPStatus != http.StatusBadRequest {
			t.Errorf("expected status %d, got %d", http.StatusBadRequest, err.HTTPStatus)
		}
		if err.Code != string(ErrValidation) {
			t.Errorf("expected code %s, got %s", ErrValidation, err.Code)
		}
		if err.Message != "Validation failed" {
			t.Errorf("expected message 'Validation failed', got '%s'", err.Message)
		}

		fieldErrors, ok := err.Details.(map[string]string)
		if !ok {
			t.Fatalf("expected map[string]string details, got %T", err.Details)
		}
		if fieldErrors["email"] != "email must be a valid email address" {
			t.Errorf("unexpected email message: %q", fieldErrors["email"])
		}
		if fieldErrors["password"] != "password must be at least 6 characters long" {
			t.Errorf("unexpected password message: %q", fieldErrors["password"])
		}
		if fieldErrors["age"] != "age must be greater than or equal to 18" {
			t.Errorf("unexpected age message: %q", fieldErrors["age"])
		}

		// Test non-validator error
		genericErr := errors.New("malformed JSON body")
		err2 := FromGinValidation(genericErr)
		if err2.Details != "malformed JSON body" {
			t.Errorf("expected details 'malformed JSON body', got '%v'", err2.Details)
		}

		// Test nil error
		err3 := FromGinValidation(nil)
		if err3.Details != nil {
			t.Errorf("expected nil details for nil error, got '%v'", err3.Details)
		}
	})

	t.Run("TooManyRequests", func(t *testing.T) {
		err := TooManyRequests(60)
		if err.HTTPStatus != http.StatusTooManyRequests {
			t.Errorf("expected status %d, got %d", http.StatusTooManyRequests, err.HTTPStatus)
		}
		if err.Code != string(ErrTooManyReqs) {
			t.Errorf("expected code %s, got %s", ErrTooManyReqs, err.Code)
		}
		if err.Message != "Rate limit exceeded" {
			t.Errorf("expected message 'Rate limit exceeded', got '%s'", err.Message)
		}

		details, ok := err.Details.(map[string]interface{})
		if !ok {
			t.Fatalf("expected map[string]interface{} details, got %T", err.Details)
		}
		if details["retry_after"] != 60 {
			t.Errorf("expected retry_after=60, got %v", details["retry_after"])
		}

		// Test with 0 seconds
		errZero := TooManyRequests(0)
		if errZero.Details != nil {
			t.Errorf("expected nil details for 0 seconds, got %v", errZero.Details)
		}
	})

	t.Run("GatewayTimeout", func(t *testing.T) {
		err := GatewayTimeout()
		if err.HTTPStatus != http.StatusGatewayTimeout {
			t.Errorf("expected status %d, got %d", http.StatusGatewayTimeout, err.HTTPStatus)
		}
		if err.StatusCode() != http.StatusGatewayTimeout {
			t.Errorf("expected StatusCode() %d, got %d", http.StatusGatewayTimeout, err.StatusCode())
		}
		if err.Code != string(ErrGatewayTimeout) {
			t.Errorf("expected code %s, got %s", ErrGatewayTimeout, err.Code)
		}
		if err.Message != "Request timed out" {
			t.Errorf("expected message 'Request timed out', got '%s'", err.Message)
		}
		if err.Error() != "Request timed out" {
			t.Errorf("expected Error() 'Request timed out', got '%s'", err.Error())
		}

		// JSON serialization check
		jsonBytes, jsonErr := json.Marshal(err)
		if jsonErr != nil {
			t.Fatalf("failed to marshal JSON: %v", jsonErr)
		}
		expectedJSON := `{"code":"GATEWAY_TIMEOUT","message":"Request timed out"}`
		if string(jsonBytes) != expectedJSON {
			t.Errorf("expected JSON %s, got %s", expectedJSON, string(jsonBytes))
		}
	})
}

func TestFormatFieldError(t *testing.T) {
	validate := validator.New()
	validate.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		return name
	})

	type fullRequest struct {
		Name     string `json:"name" validate:"required"`
		Email    string `json:"email" validate:"email"`
		Password string `json:"password" validate:"min=8"`
		Age      int    `json:"age" validate:"gte=18,lte=120"`
		Role     string `json:"role" validate:"oneof=admin customer"`
		Bio      string `json:"bio" validate:"max=500"`
		Custom   string `json:"custom" validate:"len=5"`
		Username string `json:"username" validate:"alpha"`
	}

	tests := []struct {
		name      string
		field     string
		wantMatch string
	}{
		{"required", "name", "name is required"},
		{"email", "email", "email must be a valid email address"},
		{"min", "password", "password must be at least 8 characters long"},
		{"gte", "age", "age must be greater than or equal to 18"},
		{"max", "bio", "bio must be at most 500 characters long"},
		{"oneof", "role", "role must be one of [admin customer]"},
		{"default with param", "custom", "custom failed validation on len (5)"},
		{"default without param", "username", "username failed validation on alpha"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := fullRequest{
				Name:     "",
				Email:    "bad",
				Password: "short",
				Age:      10,
				Role:     "invalid",
				Bio:      strings.Repeat("x", 501),
				Custom:   "ab",
				Username: "123",
			}
			valErr := validate.Struct(req)
			var valErrs validator.ValidationErrors
			if !errors.As(valErr, &valErrs) {
				t.Fatalf("expected ValidationErrors, got %T", valErr)
			}

			var fe validator.FieldError
			for _, e := range valErrs {
				if e.Field() == tc.field {
					fe = e
					break
				}
			}
			if fe == nil {
				t.Fatalf("no validation error for field %q", tc.field)
			}

			got := formatFieldError(fe)
			if got != tc.wantMatch {
				t.Errorf("formatFieldError(%q) = %q, want %q", tc.field, got, tc.wantMatch)
			}
		})
	}
}

func TestHTTPStatus(t *testing.T) {
	tests := []struct {
		code       ErrorCode
		wantStatus int
		wantOK     bool
	}{
		{ErrInternal, http.StatusInternalServerError, true},
		{ErrNotFound, http.StatusNotFound, true},
		{ErrUnauthorized, http.StatusUnauthorized, true},
		{ErrForbidden, http.StatusForbidden, true},
		{ErrBadRequest, http.StatusBadRequest, true},
		{ErrValidation, http.StatusBadRequest, true},
		{ErrConflict, http.StatusConflict, true},
		{ErrTooManyReqs, http.StatusTooManyRequests, true},
		{ErrGatewayTimeout, http.StatusGatewayTimeout, true},
		{ErrorCode("UNKNOWN_CODE"), 0, false},
	}
	for _, tc := range tests {
		t.Run(string(tc.code), func(t *testing.T) {
			gotStatus, gotOK := HTTPStatus(tc.code)
			if gotOK != tc.wantOK {
				t.Errorf("HTTPStatus(%q): expected ok=%v, got %v", tc.code, tc.wantOK, gotOK)
			}
			if gotStatus != tc.wantStatus {
				t.Errorf("HTTPStatus(%q): expected status %d, got %d", tc.code, tc.wantStatus, gotStatus)
			}
		})
	}
}
