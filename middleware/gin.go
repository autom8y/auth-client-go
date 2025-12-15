package middleware

import (
	"net/http"

	autom8yauth "github.com/autom8y/auth-client-go"
	"github.com/gin-gonic/gin"
)

// Gin context keys for storing claims and user info.
const (
	GinClaimsKey     = "user_claims"
	GinUserIDKey     = "user_id"
	GinBusinessIDKey = "business_id"
)

// GinConfig holds configuration for the Gin middleware.
type GinConfig struct {
	// Client is the auth client for token validation.
	Client *autom8yauth.Client

	// SkipPaths is a list of paths that bypass authentication.
	// Exact match is used.
	SkipPaths []string

	// ErrorHandler is called when authentication fails.
	// If nil, a default JSON error response is returned.
	ErrorHandler func(c *gin.Context, err error)
}

// Gin creates a Gin-compatible middleware for JWT authentication.
func Gin(cfg GinConfig) gin.HandlerFunc {
	// Build skip paths set for O(1) lookup
	skipSet := make(map[string]bool, len(cfg.SkipPaths))
	for _, path := range cfg.SkipPaths {
		skipSet[path] = true
	}

	errorHandler := cfg.ErrorHandler
	if errorHandler == nil {
		errorHandler = defaultGinErrorHandler
	}

	return func(c *gin.Context) {
		// Skip authentication for configured paths
		if skipSet[c.Request.URL.Path] {
			c.Next()
			return
		}

		// Extract and validate token
		authHeader := c.GetHeader("Authorization")
		claims, err := cfg.Client.ValidateTokenFromHeader(authHeader)
		if err != nil {
			errorHandler(c, err)
			c.Abort()
			return
		}

		// Add claims and convenience values to context
		c.Set(GinClaimsKey, claims)
		c.Set(GinUserIDKey, claims.GetUserID())
		c.Set(GinBusinessIDKey, claims.BusinessID)

		c.Next()
	}
}

// RequirePermissionGin creates Gin middleware that checks for a specific permission.
// Must be used after the Gin authentication middleware.
func RequirePermissionGin(permission string) gin.HandlerFunc {
	return func(c *gin.Context) {
		claims := GetUserClaimsGin(c)
		if claims == nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "unauthorized",
			})
			return
		}

		if !claims.HasPermission(permission) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error":   "forbidden",
				"message": "missing permission: " + permission,
			})
			return
		}

		c.Next()
	}
}

// RequireRoleGin creates Gin middleware that checks for a specific role.
// Must be used after the Gin authentication middleware.
func RequireRoleGin(role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		claims := GetUserClaimsGin(c)
		if claims == nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "unauthorized",
			})
			return
		}

		if !claims.HasRole(role) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error":   "forbidden",
				"message": "missing role: " + role,
			})
			return
		}

		c.Next()
	}
}

// RequireAnyPermissionGin creates Gin middleware that checks for any of the given permissions.
// Must be used after the Gin authentication middleware.
func RequireAnyPermissionGin(permissions ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		claims := GetUserClaimsGin(c)
		if claims == nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "unauthorized",
			})
			return
		}

		if !claims.HasAnyPermission(permissions...) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error":   "forbidden",
				"message": "missing required permissions",
			})
			return
		}

		c.Next()
	}
}

// RequireAllPermissionsGin creates Gin middleware that checks for all of the given permissions.
// Must be used after the Gin authentication middleware.
func RequireAllPermissionsGin(permissions ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		claims := GetUserClaimsGin(c)
		if claims == nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "unauthorized",
			})
			return
		}

		if !claims.HasAllPermissions(permissions...) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error":   "forbidden",
				"message": "missing required permissions",
			})
			return
		}

		c.Next()
	}
}

// GetUserClaimsGin extracts UserClaims from the Gin context.
// Returns nil if no claims are present.
func GetUserClaimsGin(c *gin.Context) *autom8yauth.UserClaims {
	value, exists := c.Get(GinClaimsKey)
	if !exists {
		return nil
	}
	claims, _ := value.(*autom8yauth.UserClaims)
	return claims
}

// GetUserIDGin extracts the user ID from the Gin context.
// Returns empty string if not present.
func GetUserIDGin(c *gin.Context) string {
	value, exists := c.Get(GinUserIDKey)
	if !exists {
		return ""
	}
	userID, _ := value.(string)
	return userID
}

// GetBusinessIDGin extracts the business ID from the Gin context.
// Returns empty string if not present.
func GetBusinessIDGin(c *gin.Context) string {
	value, exists := c.Get(GinBusinessIDKey)
	if !exists {
		return ""
	}
	businessID, _ := value.(string)
	return businessID
}

// defaultGinErrorHandler returns a JSON error response.
func defaultGinErrorHandler(c *gin.Context, err error) {
	c.JSON(http.StatusUnauthorized, gin.H{
		"error":   "unauthorized",
		"message": err.Error(),
	})
}
