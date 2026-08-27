package middleware

import "testing"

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
