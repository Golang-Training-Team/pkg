package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Golang-Training-Team/pkg/common/errors"
	"github.com/Golang-Training-Team/pkg/common/logger"
	"github.com/gin-gonic/gin"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func newRouter(handlers ...gin.HandlerFunc) *gin.Engine {
	r := gin.New()
	r.GET("/test", handlers...)
	return r
}

func TestRequireRoles(t *testing.T) {
	t.Run("injects trimmed optional X-User-Email into request and Gin contexts", func(t *testing.T) {
		var requestEmail string
		var ginEmail string

		router := newRouter(RequireRoles(), func(c *gin.Context) {
			requestEmail, _ = UserEmailFromContext(c.Request.Context())
			if value, ok := c.Get(UserEmailContextKey); ok {
				ginEmail, _ = value.(string)
			}
			c.Status(http.StatusOK)
		})

		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.Header.Set(UserIDHeader, "user-42")
		req.Header.Set(UserEmailHeader, "  user@example.com  ")

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("expected 200, got %d", w.Code)
		}
		if requestEmail != "user@example.com" {
			t.Errorf("expected request-context email %q, got %q", "user@example.com", requestEmail)
		}
		if ginEmail != "user@example.com" {
			t.Errorf("expected Gin-context email %q, got %q", "user@example.com", ginEmail)
		}
	})

	t.Run("allows missing or empty X-User-Email without injecting context", func(t *testing.T) {
		for _, email := range []string{"", "   "} {
			var requestHasEmail bool
			var ginHasEmail bool
			router := newRouter(RequireRoles(), func(c *gin.Context) {
				_, requestHasEmail = UserEmailFromContext(c.Request.Context())
				_, ginHasEmail = c.Get(UserEmailContextKey)
				c.Status(http.StatusOK)
			})

			req := httptest.NewRequest(http.MethodGet, "/test", nil)
			req.Header.Set(UserIDHeader, "user-42")
			req.Header.Set(UserEmailHeader, email)

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			if w.Code != http.StatusOK {
				t.Errorf("email %q: expected 200, got %d", email, w.Code)
			}
			if requestHasEmail || ginHasEmail {
				t.Errorf("email %q: expected no email context values", email)
			}
		}
	})

	t.Run("passes with valid X-User-Id and X-User-Roles when no roles specified", func(t *testing.T) {
		var capturedUserID string
		var capturedRoles []string

		router := newRouter(RequireRoles(), func(c *gin.Context) {
			capturedUserID, _ = logger.UserIDFromContext(c.Request.Context())
			capturedRoles, _ = logger.UserRolesFromContext(c.Request.Context())
			c.Status(http.StatusOK)
		})

		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.Header.Set(UserIDHeader, "user-42")
		req.Header.Set(UserRolesHeader, RoleAdmin+","+RoleCustomer)

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("expected 200, got %d", w.Code)
		}
		if capturedUserID != "user-42" {
			t.Errorf("expected user ID %q in context, got %q", "user-42", capturedUserID)
		}
		if len(capturedRoles) != 2 || capturedRoles[0] != RoleAdmin || capturedRoles[1] != RoleCustomer {
			t.Errorf("unexpected roles in context: %v", capturedRoles)
		}
	})

	t.Run("stores identity in Gin context keys", func(t *testing.T) {
		var ginUserID string
		var ginRoles []string

		router := newRouter(RequireRoles(), func(c *gin.Context) {
			if v, ok := c.Get(UserIDContextKey); ok {
				ginUserID = v.(string)
			}
			if v, ok := c.Get(UserRolesContextKey); ok {
				ginRoles = v.([]string)
			}
			c.Status(http.StatusOK)
		})

		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.Header.Set(UserIDHeader, "user-7")
		req.Header.Set(UserRolesHeader, RoleCreditOfficer)

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("expected 200, got %d", w.Code)
		}
		if ginUserID != "user-7" {
			t.Errorf("expected Gin context user ID %q, got %q", "user-7", ginUserID)
		}
		if len(ginRoles) != 1 || ginRoles[0] != RoleCreditOfficer {
			t.Errorf("unexpected Gin context roles: %v", ginRoles)
		}
	})

	t.Run("aborts with 401 when X-User-Id is missing", func(t *testing.T) {
		called := false
		router := newRouter(RequireRoles(), func(c *gin.Context) {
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
		if errResp.Code != string(errors.ErrUnauthorized) {
			t.Errorf("expected code Unauthorized, got %q", errResp.Code)
		}
	})

	t.Run("aborts with 401 when X-User-Id is empty string", func(t *testing.T) {
		called := false
		router := newRouter(RequireRoles(RoleAdmin), func(c *gin.Context) {
			called = true
			c.Status(http.StatusOK)
		})

		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.Header.Set(UserIDHeader, "")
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
		if errResp.Code != string(errors.ErrUnauthorized) {
			t.Errorf("expected code Unauthorized, got %q", errResp.Code)
		}
	})

	t.Run("passes when user has a required role", func(t *testing.T) {
		called := false
		router := newRouter(RequireRoles(RoleAdmin, RoleCreditOfficer), func(c *gin.Context) {
			called = true
			c.Status(http.StatusOK)
		})

		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.Header.Set(UserIDHeader, "user-1")
		req.Header.Set(UserRolesHeader, RoleCustomer+","+RoleAdmin)

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("expected 200, got %d", w.Code)
		}
		if !called {
			t.Error("downstream handler should have been called")
		}
	})

	t.Run("aborts with 403 when user lacks required roles", func(t *testing.T) {
		called := false
		router := newRouter(RequireRoles(RoleAdmin), func(c *gin.Context) {
			called = true
			c.Status(http.StatusOK)
		})

		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.Header.Set(UserIDHeader, "user-2")
		req.Header.Set(UserRolesHeader, RoleCustomer)

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusForbidden {
			t.Errorf("expected 403, got %d", w.Code)
		}
		if called {
			t.Error("downstream handler must not be called when roles do not match")
		}

		var errResp errors.ErrorResponse
		if err := json.Unmarshal(w.Body.Bytes(), &errResp); err != nil {
			t.Fatalf("failed to decode response JSON: %v", err)
		}
		if errResp.Code != string(errors.ErrForbidden) {
			t.Errorf("expected code Forbidden, got %q", errResp.Code)
		}
	})

	t.Run("aborts with 403 when user has no roles at all", func(t *testing.T) {
		called := false
		router := newRouter(RequireRoles(RoleAdmin), func(c *gin.Context) {
			called = true
			c.Status(http.StatusOK)
		})

		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.Header.Set(UserIDHeader, "user-3")

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusForbidden {
			t.Errorf("expected 403, got %d", w.Code)
		}
		if called {
			t.Error("downstream handler must not be called when roles do not match")
		}

		var errResp errors.ErrorResponse
		if err := json.Unmarshal(w.Body.Bytes(), &errResp); err != nil {
			t.Fatalf("failed to decode response JSON: %v", err)
		}
		if errResp.Code != string(errors.ErrForbidden) {
			t.Errorf("expected code Forbidden, got %q", errResp.Code)
		}
	})
}
