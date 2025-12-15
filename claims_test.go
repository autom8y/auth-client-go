package autom8yauth

import (
	"testing"

	"github.com/golang-jwt/jwt/v5"
)

func TestUserClaims_GetUserID(t *testing.T) {
	claims := &UserClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject: "user-123",
		},
	}

	if got := claims.GetUserID(); got != "user-123" {
		t.Errorf("GetUserID() = %v, want %v", got, "user-123")
	}
}

func TestUserClaims_GetJTI(t *testing.T) {
	claims := &UserClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			ID: "jti-456",
		},
	}

	if got := claims.GetJTI(); got != "jti-456" {
		t.Errorf("GetJTI() = %v, want %v", got, "jti-456")
	}
}

func TestUserClaims_HasPermission(t *testing.T) {
	claims := &UserClaims{
		Permissions: []string{"read:data", "write:data", "admin:users"},
	}

	tests := []struct {
		name       string
		permission string
		want       bool
	}{
		{"has permission", "read:data", true},
		{"has another permission", "admin:users", true},
		{"missing permission", "delete:data", false},
		{"empty permission", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := claims.HasPermission(tt.permission); got != tt.want {
				t.Errorf("HasPermission(%q) = %v, want %v", tt.permission, got, tt.want)
			}
		})
	}
}

func TestUserClaims_HasRole(t *testing.T) {
	claims := &UserClaims{
		Roles: []string{"admin", "analyst"},
	}

	tests := []struct {
		name string
		role string
		want bool
	}{
		{"has role", "admin", true},
		{"has another role", "analyst", true},
		{"missing role", "superuser", false},
		{"empty role", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := claims.HasRole(tt.role); got != tt.want {
				t.Errorf("HasRole(%q) = %v, want %v", tt.role, got, tt.want)
			}
		})
	}
}

func TestUserClaims_HasAnyPermission(t *testing.T) {
	claims := &UserClaims{
		Permissions: []string{"read:data", "write:data"},
	}

	tests := []struct {
		name        string
		permissions []string
		want        bool
	}{
		{"has first permission", []string{"read:data", "admin:users"}, true},
		{"has second permission", []string{"admin:users", "write:data"}, true},
		{"has neither", []string{"admin:users", "delete:data"}, false},
		{"empty list", []string{}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := claims.HasAnyPermission(tt.permissions...); got != tt.want {
				t.Errorf("HasAnyPermission(%v) = %v, want %v", tt.permissions, got, tt.want)
			}
		})
	}
}

func TestUserClaims_HasAllPermissions(t *testing.T) {
	claims := &UserClaims{
		Permissions: []string{"read:data", "write:data", "admin:users"},
	}

	tests := []struct {
		name        string
		permissions []string
		want        bool
	}{
		{"has all", []string{"read:data", "write:data"}, true},
		{"has all three", []string{"read:data", "write:data", "admin:users"}, true},
		{"missing one", []string{"read:data", "delete:data"}, false},
		{"empty list", []string{}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := claims.HasAllPermissions(tt.permissions...); got != tt.want {
				t.Errorf("HasAllPermissions(%v) = %v, want %v", tt.permissions, got, tt.want)
			}
		})
	}
}

func TestUserClaims_HasAnyRole(t *testing.T) {
	claims := &UserClaims{
		Roles: []string{"admin", "analyst"},
	}

	tests := []struct {
		name  string
		roles []string
		want  bool
	}{
		{"has first role", []string{"admin", "superuser"}, true},
		{"has second role", []string{"superuser", "analyst"}, true},
		{"has neither", []string{"superuser", "viewer"}, false},
		{"empty list", []string{}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := claims.HasAnyRole(tt.roles...); got != tt.want {
				t.Errorf("HasAnyRole(%v) = %v, want %v", tt.roles, got, tt.want)
			}
		})
	}
}

func TestUserClaims_HasAllRoles(t *testing.T) {
	claims := &UserClaims{
		Roles: []string{"admin", "analyst", "viewer"},
	}

	tests := []struct {
		name  string
		roles []string
		want  bool
	}{
		{"has all", []string{"admin", "analyst"}, true},
		{"has all three", []string{"admin", "analyst", "viewer"}, true},
		{"missing one", []string{"admin", "superuser"}, false},
		{"empty list", []string{}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := claims.HasAllRoles(tt.roles...); got != tt.want {
				t.Errorf("HasAllRoles(%v) = %v, want %v", tt.roles, got, tt.want)
			}
		})
	}
}

func TestUserClaims_EmptyPermissionsAndRoles(t *testing.T) {
	claims := &UserClaims{
		Permissions: []string{},
		Roles:       []string{},
	}

	if claims.HasPermission("any") {
		t.Error("HasPermission should return false for empty permissions")
	}

	if claims.HasRole("any") {
		t.Error("HasRole should return false for empty roles")
	}

	if claims.HasAnyPermission("any") {
		t.Error("HasAnyPermission should return false for empty permissions")
	}

	if claims.HasAnyRole("any") {
		t.Error("HasAnyRole should return false for empty roles")
	}

	// Empty checks should return true for HasAll*
	if !claims.HasAllPermissions() {
		t.Error("HasAllPermissions with empty args should return true")
	}

	if !claims.HasAllRoles() {
		t.Error("HasAllRoles with empty args should return true")
	}
}

func TestUserClaims_NilSlices(t *testing.T) {
	claims := &UserClaims{
		Permissions: nil,
		Roles:       nil,
	}

	// Should not panic with nil slices
	if claims.HasPermission("any") {
		t.Error("HasPermission should return false for nil permissions")
	}

	if claims.HasRole("any") {
		t.Error("HasRole should return false for nil roles")
	}
}
