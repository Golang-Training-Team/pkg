package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Golang-Training-Team/pkg/common/constant"
	"github.com/Golang-Training-Team/pkg/common/errors"
	"github.com/Golang-Training-Team/pkg/common/helper"
	"github.com/gin-gonic/gin"
)

func init() {
	gin.SetMode(gin.TestMode)
}

// newRouter builds a minimal Gin router wiring the provided handlers to GET /test.
func newRouter(handlers ...gin.HandlerFunc) *gin.Engine {
	r := gin.New()
	r.GET("/test", handlers...)
	return r
}

func TestRequireIdentity(t *testing.T) {
	t.Run("passes with valid X-User-Id and X-User-Roles", func(t *testing.T) {
		var capturedUserID string
		var capturedRoles []string

		router := newRouter(RequireIdentity(), func(c *gin.Context) {
			capturedUserID, _ = helper.UserIDFromContext(c.Request.Context())
			capturedRoles, _ = helper.UserRolesFromContext(c.Request.Context())
			c.Status(http.StatusOK)
		})

		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.Header.Set(constant.UserIDHeader, "user-42")
		req.Header.Set(constant.UserRolesHeader, string(constant.RoleAdmin)+","+string(constant.RoleCustomer))

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("expected 200, got %d", w.Code)
		}
		if capturedUserID != "user-42" {
			t.Errorf("expected user ID %q in context, got %q", "user-42", capturedUserID)
		}
		if len(capturedRoles) != 2 || capturedRoles[0] != string(constant.RoleAdmin) || capturedRoles[1] != string(constant.RoleCustomer) {
			t.Errorf("unexpected roles in context: %v", capturedRoles)
		}
	})

	t.Run("stores identity in Gin context keys", func(t *testing.T) {
		var ginUserID string
		var ginRoles []string

		router := newRouter(RequireIdentity(), func(c *gin.Context) {
			if v, ok := c.Get(string(constant.UserIDContextKey)); ok {
				ginUserID = v.(string)
			}
			if v, ok := c.Get(string(constant.UserRolesContextKey)); ok {
				ginRoles = v.([]string)
			}
			c.Status(http.StatusOK)
		})

		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.Header.Set(constant.UserIDHeader, "user-7")
		req.Header.Set(constant.UserRolesHeader, string(constant.RoleCreditOfficer))

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("expected 200, got %d", w.Code)
		}
		if ginUserID != "user-7" {
			t.Errorf("expected Gin context user ID %q, got %q", "user-7", ginUserID)
		}
		if len(ginRoles) != 1 || ginRoles[0] != string(constant.RoleCreditOfficer) {
			t.Errorf("unexpected Gin context roles: %v", ginRoles)
		}
	})

	t.Run("aborts with 401 when X-User-Id is missing", func(t *testing.T) {
		called := false
		router := newRouter(RequireIdentity(), func(c *gin.Context) {
			called = true
			c.Status(http.StatusOK)
		})

		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusUnauthorized {
			t.Errorf("expected 401, got %d", w.Code)
		}
		if called {
			t.Error("downstream handler must not be called when X-User-Id is missing")
		}

		var errResp errors.ErrorResponse
		if err := json.Unmarshal(w.Body.Bytes(), &errResp); err != nil {
			t.Fatalf("failed to decode response JSON: %v", err)
		}
		if errResp.Code != string(constant.UNAUTHORIZED) {
			t.Errorf("expected code UNAUTHORIZED, got %q", errResp.Code)
		}
	})

	t.Run("aborts with 401 when X-User-Id is empty string", func(t *testing.T) {
		called := false
		router := newRouter(RequireIdentity(), func(c *gin.Context) {
			called = true
			c.Status(http.StatusOK)
		})

		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.Header.Set(constant.UserIDHeader, "")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusUnauthorized {
			t.Errorf("expected 401, got %d", w.Code)
		}
		if called {
			t.Error("downstream handler must not be called when X-User-Id is empty")
		}

		var errResp errors.ErrorResponse
		if err := json.Unmarshal(w.Body.Bytes(), &errResp); err != nil {
			t.Fatalf("failed to decode response JSON: %v", err)
		}
		if errResp.Code != string(constant.UNAUTHORIZED) {
			t.Errorf("expected code UNAUTHORIZED, got %q", errResp.Code)
		}
	})

	t.Run("passes with no X-User-Roles header (empty roles)", func(t *testing.T) {
		var capturedRoles []string

		router := newRouter(RequireIdentity(), func(c *gin.Context) {
			capturedRoles, _ = helper.UserRolesFromContext(c.Request.Context())
			c.Status(http.StatusOK)
		})

		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.Header.Set(constant.UserIDHeader, "user-1")

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("expected 200, got %d", w.Code)
		}
		if len(capturedRoles) != 0 {
			t.Errorf("expected empty roles, got %v", capturedRoles)
		}
	})
}
