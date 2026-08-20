package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Golang-Training-Team/pkg/common/constant"
	"github.com/Golang-Training-Team/pkg/common/errors"
	"github.com/gin-gonic/gin"
)

func TestRequireRoles(t *testing.T) {
	t.Run("passes when user has a required role", func(t *testing.T) {
		called := false
		router := newRouter(RequireIdentity(), RequireRoles(string(constant.RoleAdmin), string(constant.RoleCreditOfficer)), func(c *gin.Context) {
			called = true
			c.Status(http.StatusOK)
		})

		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.Header.Set(constant.UserIDHeader, "user-1")
		req.Header.Set(constant.UserRolesHeader, string(constant.RoleCustomer)+","+string(constant.RoleAdmin))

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
		router := newRouter(RequireIdentity(), RequireRoles(string(constant.RoleAdmin)), func(c *gin.Context) {
			called = true
			c.Status(http.StatusOK)
		})

		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.Header.Set(constant.UserIDHeader, "user-2")
		req.Header.Set(constant.UserRolesHeader, string(constant.RoleCustomer))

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
		if errResp.Code != string(constant.Forbidden) {
			t.Errorf("expected code Forbidden, got %q", errResp.Code)
		}
	})

	t.Run("aborts with 403 when user has no roles at all", func(t *testing.T) {
		called := false
		router := newRouter(RequireIdentity(), RequireRoles(string(constant.RoleAdmin)), func(c *gin.Context) {
			called = true
			c.Status(http.StatusOK)
		})

		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.Header.Set(constant.UserIDHeader, "user-3")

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
		if errResp.Code != string(constant.Forbidden) {
			t.Errorf("expected code Forbidden, got %q", errResp.Code)
		}
	})

	t.Run("passes when user has the exact required role", func(t *testing.T) {
		router := newRouter(RequireIdentity(), RequireRoles(string(constant.RoleOperations)), func(c *gin.Context) {
			c.Status(http.StatusOK)
		})

		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.Header.Set(constant.UserIDHeader, "user-4")
		req.Header.Set(constant.UserRolesHeader, string(constant.RoleOperations))

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("expected 200, got %d", w.Code)
		}
	})
}
