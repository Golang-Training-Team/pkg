package middleware

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/Golang-Training-Team/pkg/common/logger"
	"github.com/gin-gonic/gin"
)

func TestParseRoles(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []string
	}{
		{"single role", RoleAdmin, []string{RoleAdmin}},
		{"multiple roles", "customer,credit_officer,operations", []string{RoleCustomer, RoleCreditOfficer, RoleOperations}},
		{"with spaces", " admin , customer ", []string{RoleAdmin, RoleCustomer}},
		{"empty string", "", []string{}},
		{"only commas", ",,", []string{}},
		{"duplicate roles", "admin,admin,customer", []string{RoleAdmin, RoleCustomer}},
		{"json array", `["admin", "customer"]`, []string{RoleAdmin, RoleCustomer}},
		{"json array with spaces & duplicates", `[" admin ", "customer", "admin", ""]`, []string{RoleAdmin, RoleCustomer}},
		{"empty json array", `[]`, []string{}},
		{"invalid json array fallback", `[admin, customer]`, []string{RoleAdmin, RoleCustomer}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := ParseRoles(tc.input)
			if len(got) != len(tc.want) {
				t.Fatalf("ParseRoles(%q): expected %v, got %v", tc.input, tc.want, got)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Errorf("ParseRoles(%q)[%d]: expected %q, got %q", tc.input, i, tc.want[i], got[i])
				}
			}
		})
	}
}

func TestHasAnyRole(t *testing.T) {
	tests := []struct {
		name     string
		roles    []string
		required []string
		want     bool
	}{
		{"match single", []string{RoleAdmin}, []string{RoleAdmin}, true},
		{"match one of many", []string{RoleCustomer, RoleAdmin}, []string{RoleAdmin, RoleCreditOfficer}, true},
		{"no match", []string{RoleCustomer}, []string{RoleAdmin, RoleCreditOfficer}, false},
		{"empty roles", []string{}, []string{RoleAdmin}, false},
		{"empty required", []string{RoleAdmin}, []string{}, false},
		{"both empty", []string{}, []string{}, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := HasAnyRole(tc.roles, tc.required)
			if got != tc.want {
				t.Errorf("HasAnyRole(%v, %v) = %v, want %v", tc.roles, tc.required, got, tc.want)
			}
		})
	}
}

func TestGetUserID(t *testing.T) {
	tests := []struct {
		name   string
		setup  func(c *gin.Context)
		wantID string
		wantOK bool
	}{
		{
			name: "user ID present",
			setup: func(c *gin.Context) {
				c.Set(UserIDContextKey, "user-123")
			},
			wantID: "user-123",
			wantOK: true,
		},
		{
			name:   "user ID missing",
			setup:  func(c *gin.Context) {},
			wantID: "",
			wantOK: false,
		},
		{
			name: "user ID wrong type",
			setup: func(c *gin.Context) {
				c.Set(UserIDContextKey, 42)
			},
			wantID: "",
			wantOK: false,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			tc.setup(c)

			gotID, gotOK := GetUserID(c)
			if gotID != tc.wantID || gotOK != tc.wantOK {
				t.Errorf("GetUserID() = (%q, %v), want (%q, %v)", gotID, gotOK, tc.wantID, tc.wantOK)
			}
		})
	}
}

func TestGetUserRoles(t *testing.T) {
	tests := []struct {
		name      string
		setup     func(c *gin.Context)
		wantRoles []string
		wantOK    bool
	}{
		{
			name: "roles present",
			setup: func(c *gin.Context) {
				c.Set(UserRolesContextKey, []string{RoleAdmin, RoleCustomer})
			},
			wantRoles: []string{RoleAdmin, RoleCustomer},
			wantOK:    true,
		},
		{
			name:      "roles missing",
			setup:     func(c *gin.Context) {},
			wantRoles: nil,
			wantOK:    false,
		},
		{
			name: "roles wrong type",
			setup: func(c *gin.Context) {
				c.Set(UserRolesContextKey, "not-a-slice")
			},
			wantRoles: nil,
			wantOK:    false,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			tc.setup(c)

			gotRoles, gotOK := GetUserRoles(c)
			if gotOK != tc.wantOK {
				t.Errorf("GetUserRoles() ok = %v, want %v", gotOK, tc.wantOK)
			}
			if gotOK && len(gotRoles) != len(tc.wantRoles) {
				t.Errorf("GetUserRoles() roles = %v, want %v", gotRoles, tc.wantRoles)
			}
		})
	}
}

func TestGetUserEmail(t *testing.T) {
	tests := []struct {
		name      string
		setup     func(c *gin.Context)
		wantEmail string
		wantOK    bool
	}{
		{
			name: "email present",
			setup: func(c *gin.Context) {
				c.Set(UserEmailContextKey, "user@example.com")
			},
			wantEmail: "user@example.com",
			wantOK:    true,
		},
		{name: "email missing", setup: func(c *gin.Context) {}},
		{
			name: "email wrong type",
			setup: func(c *gin.Context) {
				c.Set(UserEmailContextKey, 42)
			},
		},
		{
			name: "email empty",
			setup: func(c *gin.Context) {
				c.Set(UserEmailContextKey, "")
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			tc.setup(c)

			gotEmail, gotOK := GetUserEmail(c)
			if gotEmail != tc.wantEmail || gotOK != tc.wantOK {
				t.Errorf("GetUserEmail() = (%q, %v), want (%q, %v)",
					gotEmail, gotOK, tc.wantEmail, tc.wantOK)
			}
		})
	}
}

func TestGetIdentity(t *testing.T) {
	tests := []struct {
		name   string
		setup  func(c *gin.Context)
		wantID string
		wantOK bool
	}{
		{
			name: "full identity present",
			setup: func(c *gin.Context) {
				c.Set(UserIDContextKey, "user-456")
				c.Set(UserRolesContextKey, []string{RoleCreditOfficer})
			},
			wantID: "user-456",
			wantOK: true,
		},
		{
			name: "user ID missing",
			setup: func(c *gin.Context) {
				c.Set(UserRolesContextKey, []string{RoleAdmin})
			},
			wantID: "",
			wantOK: false,
		},
		{
			name: "user ID present but roles missing",
			setup: func(c *gin.Context) {
				c.Set(UserIDContextKey, "user-789")
			},
			wantID: "user-789",
			wantOK: true,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			tc.setup(c)

			userID, _, ok := GetIdentity(c)
			if ok != tc.wantOK {
				t.Errorf("GetIdentity() ok = %v, want %v", ok, tc.wantOK)
			}
			if userID != tc.wantID {
				t.Errorf("GetIdentity() userID = %q, want %q", userID, tc.wantID)
			}
		})
	}
}

func TestUserIDFromContext(t *testing.T) {
	tests := []struct {
		name   string
		ctx    context.Context
		wantID string
		wantOK bool
	}{
		{
			name:   "user ID in context",
			ctx:    logger.WithUserID(context.Background(), "ctx-user-1"),
			wantID: "ctx-user-1",
			wantOK: true,
		},
		{
			name:   "user ID missing from context",
			ctx:    context.Background(),
			wantID: "",
			wantOK: false,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotID, gotOK := UserIDFromContext(tc.ctx)
			if gotID != tc.wantID || gotOK != tc.wantOK {
				t.Errorf("UserIDFromContext() = (%q, %v), want (%q, %v)", gotID, gotOK, tc.wantID, tc.wantOK)
			}
		})
	}
}

func TestUserRolesFromContext(t *testing.T) {
	tests := []struct {
		name      string
		ctx       context.Context
		wantRoles []string
		wantOK    bool
	}{
		{
			name:      "roles in context",
			ctx:       logger.WithUserRoles(context.Background(), []string{RoleAdmin, RoleCustomer}),
			wantRoles: []string{RoleAdmin, RoleCustomer},
			wantOK:    true,
		},
		{
			name:      "roles missing from context",
			ctx:       context.Background(),
			wantRoles: nil,
			wantOK:    false,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotRoles, gotOK := UserRolesFromContext(tc.ctx)
			if gotOK != tc.wantOK {
				t.Errorf("UserRolesFromContext() ok = %v, want %v", gotOK, tc.wantOK)
			}
			if gotOK && len(gotRoles) != len(tc.wantRoles) {
				t.Errorf("UserRolesFromContext() roles = %v, want %v", gotRoles, tc.wantRoles)
			}
		})
	}
}

func TestUserEmailContext(t *testing.T) {
	t.Run("stores and retrieves user email", func(t *testing.T) {
		ctx := WithUserEmail(context.Background(), "user@example.com")
		got, ok := UserEmailFromContext(ctx)
		if !ok || got != "user@example.com" {
			t.Fatalf("UserEmailFromContext() = (%q, %v), want (%q, true)", got, ok, "user@example.com")
		}
	})

	t.Run("returns false when user email is missing or empty", func(t *testing.T) {
		contexts := []context.Context{
			context.Background(),
			WithUserEmail(context.Background(), ""),
		}
		for _, ctx := range contexts {
			if _, ok := UserEmailFromContext(ctx); ok {
				t.Error("expected UserEmailFromContext to return false")
			}
		}
	})
}
