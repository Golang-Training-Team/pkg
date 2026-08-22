package helper

import (
	"context"
	"testing"

	"github.com/Golang-Training-Team/pkg/common/constant"
)

func TestWithUserIDAndUserIDFromContext(t *testing.T) {
	t.Run("stores and retrieves user ID", func(t *testing.T) {
		ctx := WithUserID(context.Background(), "user-123")
		got, ok := UserIDFromContext(ctx)
		if !ok {
			t.Fatal("expected UserIDFromContext to return true")
		}
		if got != "user-123" {
			t.Errorf("expected user ID %q, got %q", "user-123", got)
		}
	})

	t.Run("returns false when user ID not set", func(t *testing.T) {
		if _, ok := UserIDFromContext(context.Background()); ok {
			t.Error("expected UserIDFromContext to return false for empty context")
		}
	})

	t.Run("returns false for empty user ID value", func(t *testing.T) {
		ctx := WithUserID(context.Background(), "")
		if _, ok := UserIDFromContext(ctx); ok {
			t.Error("expected UserIDFromContext to return false for empty string")
		}
	})
}

func TestWithUserRolesAndUserRolesFromContext(t *testing.T) {
	t.Run("stores and retrieves roles", func(t *testing.T) {
		ctx := WithUserRoles(context.Background(), []string{string(constant.RoleAdmin), string(constant.RoleCustomer)})
		roles, ok := UserRolesFromContext(ctx)
		if !ok {
			t.Fatal("expected UserRolesFromContext to return true")
		}
		if len(roles) != 2 || roles[0] != string(constant.RoleAdmin) || roles[1] != string(constant.RoleCustomer) {
			t.Errorf("unexpected roles: %v", roles)
		}
	})

	t.Run("returns false when roles not set", func(t *testing.T) {
		if _, ok := UserRolesFromContext(context.Background()); ok {
			t.Error("expected UserRolesFromContext to return false for empty context")
		}
	})
}
