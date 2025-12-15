package autom8yauth

import "github.com/golang-jwt/jwt/v5"

// UserClaims represents the JWT payload from the autom8y auth service.
// It embeds jwt.RegisteredClaims for standard fields (sub, iss, exp, iat, jti).
type UserClaims struct {
	jwt.RegisteredClaims

	// Email is the user's email address.
	Email string `json:"email"`

	// BusinessID is the tenant/organization UUID.
	BusinessID string `json:"business_id"`

	// BusinessName is the human-readable business name (optional).
	BusinessName string `json:"business_name,omitempty"`

	// Roles is the list of roles assigned to the user.
	Roles []string `json:"roles"`

	// Permissions is the list of permissions granted to the user.
	Permissions []string `json:"permissions"`

	// TokenType distinguishes access tokens from refresh tokens.
	TokenType string `json:"token_type"`
}

// GetUserID returns the user's UUID from the subject claim.
func (c *UserClaims) GetUserID() string {
	return c.Subject
}

// GetJTI returns the token's unique identifier.
func (c *UserClaims) GetJTI() string {
	return c.ID
}

// HasPermission checks if the user has a specific permission.
func (c *UserClaims) HasPermission(permission string) bool {
	for _, p := range c.Permissions {
		if p == permission {
			return true
		}
	}
	return false
}

// HasRole checks if the user has a specific role.
func (c *UserClaims) HasRole(role string) bool {
	for _, r := range c.Roles {
		if r == role {
			return true
		}
	}
	return false
}

// HasAnyPermission checks if the user has any of the given permissions.
func (c *UserClaims) HasAnyPermission(permissions ...string) bool {
	for _, permission := range permissions {
		if c.HasPermission(permission) {
			return true
		}
	}
	return false
}

// HasAllPermissions checks if the user has all of the given permissions.
func (c *UserClaims) HasAllPermissions(permissions ...string) bool {
	for _, permission := range permissions {
		if !c.HasPermission(permission) {
			return false
		}
	}
	return true
}

// HasAnyRole checks if the user has any of the given roles.
func (c *UserClaims) HasAnyRole(roles ...string) bool {
	for _, role := range roles {
		if c.HasRole(role) {
			return true
		}
	}
	return false
}

// HasAllRoles checks if the user has all of the given roles.
func (c *UserClaims) HasAllRoles(roles ...string) bool {
	for _, role := range roles {
		if !c.HasRole(role) {
			return false
		}
	}
	return true
}
