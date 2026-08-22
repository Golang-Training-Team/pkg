package helper

import (
	"testing"

	"github.com/Golang-Training-Team/pkg/common/constant"
)

func TestParseRoles(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []string
	}{
		{"single role", string(constant.RoleAdmin), []string{string(constant.RoleAdmin)}},
		{"multiple roles", "customer,credit_officer,operations", []string{string(constant.RoleCustomer), string(constant.RoleCreditOfficer), string(constant.RoleOperations)}},
		{"with spaces", " admin , customer ", []string{string(constant.RoleAdmin), string(constant.RoleCustomer)}},
		{"empty string", "", []string{}},
		{"only commas", ",,", []string{}},
		{"duplicate roles", "admin,admin,customer", []string{string(constant.RoleAdmin), string(constant.RoleCustomer)}},
		{"json array", `["admin", "customer"]`, []string{string(constant.RoleAdmin), string(constant.RoleCustomer)}},
		{"json array with spaces & duplicates", `[" admin ", "customer", "admin", ""]`, []string{string(constant.RoleAdmin), string(constant.RoleCustomer)}},
		{"empty json array", `[]`, []string{}},
		{"invalid json array fallback", `[admin, customer]`, []string{string(constant.RoleAdmin), string(constant.RoleCustomer)}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := ParseRoles(tc.input)
			if len(got) != len(tc.want) {
				t.Fatalf("parseRoles(%q): expected %v, got %v", tc.input, tc.want, got)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Errorf("parseRoles(%q)[%d]: expected %q, got %q", tc.input, i, tc.want[i], got[i])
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
		{"match single", []string{string(constant.RoleAdmin)}, []string{string(constant.RoleAdmin)}, true},
		{"match one of many", []string{string(constant.RoleCustomer), string(constant.RoleAdmin)}, []string{string(constant.RoleAdmin), string(constant.RoleCreditOfficer)}, true},
		{"no match", []string{string(constant.RoleCustomer)}, []string{string(constant.RoleAdmin), string(constant.RoleCreditOfficer)}, false},
		{"empty roles", []string{}, []string{string(constant.RoleAdmin)}, false},
		{"empty required", []string{string(constant.RoleAdmin)}, []string{}, false},
		{"both empty", []string{}, []string{}, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := HasAnyRole(tc.roles, tc.required)
			if got != tc.want {
				t.Errorf("hasAnyRole(%v, %v) = %v, want %v", tc.roles, tc.required, got, tc.want)
			}
		})
	}
}
