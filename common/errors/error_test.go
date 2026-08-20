package errors

import (
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"github.com/Golang-Training-Team/pkg/common/constant"
	"github.com/go-playground/validator/v10"
)

type sampleRequest struct {
	Email    string `validate:"required,email"`
	Password string `validate:"required,min=6"`
	Age      int    `validate:"gte=18"`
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
		if err.Code != string(constant.NOT_FOUND) {
			t.Errorf("expected code %s, got %s", constant.NOT_FOUND, err.Code)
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
		if err.Code != string(constant.BAD_REQUEST) {
			t.Errorf("expected code %s, got %s", constant.BAD_REQUEST, err.Code)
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
		if err.Code != string(constant.UNAUTHORIZED) {
			t.Errorf("expected code %s, got %s", constant.UNAUTHORIZED, err.Code)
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
		if err.Code != string(constant.FORBIDDEN) {
			t.Errorf("expected code %s, got %s", constant.FORBIDDEN, err.Code)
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
		if err.Code != string(constant.CONFLICT) {
			t.Errorf("expected code %s, got %s", constant.CONFLICT, err.Code)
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
		originalErr := errors.New("db connection lost")
		err := InternalServerError(originalErr)
		if err.HTTPStatus != http.StatusInternalServerError {
			t.Errorf("expected status %d, got %d", http.StatusInternalServerError, err.HTTPStatus)
		}
		if err.Code != string(constant.INTERNAL_ERROR) {
			t.Errorf("expected code %s, got %s", constant.INTERNAL_ERROR, err.Code)
		}
		if err.Message != "Internal server error occurred" {
			t.Errorf("expected message 'Internal server error occurred', got '%s'", err.Message)
		}
		if err.Details != "db connection lost" {
			t.Errorf("expected details 'db connection lost', got '%v'", err.Details)
		}

		nilErr := InternalServerError(nil)
		if nilErr.Details != nil {
			t.Errorf("expected nil details, got '%v'", nilErr.Details)
		}
	})

	t.Run("ValidationError", func(t *testing.T) {
		details := map[string]string{"email": "Email is required"}
		err := ValidationError(details)
		if err.HTTPStatus != http.StatusBadRequest {
			t.Errorf("expected status %d, got %d", http.StatusBadRequest, err.HTTPStatus)
		}
		if err.Code != string(constant.VALIDATION_ERROR) {
			t.Errorf("expected code %s, got %s", constant.VALIDATION_ERROR, err.Code)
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
		req := sampleRequest{Email: "invalid-email", Password: "123", Age: 15}
		valErr := validate.Struct(req)

		err := FromGinValidation(valErr)
		if err.HTTPStatus != http.StatusBadRequest {
			t.Errorf("expected status %d, got %d", http.StatusBadRequest, err.HTTPStatus)
		}
		if err.Code != string(constant.VALIDATION_ERROR) {
			t.Errorf("expected code %s, got %s", constant.VALIDATION_ERROR, err.Code)
		}
		if err.Message != "Validation failed" {
			t.Errorf("expected message 'Validation failed', got '%s'", err.Message)
		}

		fieldErrors, ok := err.Details.(map[string]string)
		if !ok {
			t.Fatalf("expected map[string]string details, got %T", err.Details)
		}
		if fieldErrors["Email"] != "Email must be a valid email address" {
			t.Errorf("unexpected Email message: %q", fieldErrors["Email"])
		}
		if fieldErrors["Password"] != "Password must be at least 6 characters long" {
			t.Errorf("unexpected Password message: %q", fieldErrors["Password"])
		}
		if fieldErrors["Age"] != "Age must be greater than or equal to 18" {
			t.Errorf("unexpected Age message: %q", fieldErrors["Age"])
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
		if err.Code != string(constant.TOO_MANY_REQUESTS) {
			t.Errorf("expected code %s, got %s", constant.TOO_MANY_REQUESTS, err.Code)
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
}
