// Package middleware provides HTTP middleware for JWT authentication.
package middleware

import (
	"context"
	"net/http"

	autom8yauth "github.com/autom8y/auth-client-go"
)

// Context keys for storing claims and user info.
type contextKey string

const (
	// ClaimsKey is the context key for UserClaims.
	ClaimsKey contextKey = "user_claims"

	// UserIDKey is the context key for user ID.
	UserIDKey contextKey = "user_id"

	// BusinessIDKey is the context key for business ID.
	BusinessIDKey contextKey = "business_id"
)

// ChiConfig holds configuration for the Chi middleware.
type ChiConfig struct {
	// Client is the auth client for token validation.
	Client *autom8yauth.Client

	// SkipPaths is a list of paths that bypass authentication.
	// Exact match is used.
	SkipPaths []string

	// ErrorHandler is called when authentication fails.
	// If nil, a default JSON error response is returned.
	ErrorHandler func(w http.ResponseWriter, r *http.Request, err error)
}

// Chi creates a Chi-compatible middleware for JWT authentication.
func Chi(cfg ChiConfig) func(next http.Handler) http.Handler {
	// Build skip paths set for O(1) lookup
	skipSet := make(map[string]bool, len(cfg.SkipPaths))
	for _, path := range cfg.SkipPaths {
		skipSet[path] = true
	}

	errorHandler := cfg.ErrorHandler
	if errorHandler == nil {
		errorHandler = defaultErrorHandler
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Skip authentication for configured paths
			if skipSet[r.URL.Path] {
				next.ServeHTTP(w, r)
				return
			}

			// Extract and validate token
			authHeader := r.Header.Get("Authorization")
			claims, err := cfg.Client.ValidateTokenFromHeader(authHeader)
			if err != nil {
				errorHandler(w, r, err)
				return
			}

			// Add claims and convenience values to context
			ctx := r.Context()
			ctx = context.WithValue(ctx, ClaimsKey, claims)
			ctx = context.WithValue(ctx, UserIDKey, claims.GetUserID())
			ctx = context.WithValue(ctx, BusinessIDKey, claims.BusinessID)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequirePermission creates middleware that checks for a specific permission.
// Must be used after the Chi authentication middleware.
func RequirePermission(permission string) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims := GetUserClaims(r.Context())
			if claims == nil {
				http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
				return
			}

			if !claims.HasPermission(permission) {
				http.Error(w,
					`{"error":"forbidden","message":"missing permission: `+permission+`"}`,
					http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// RequireRole creates middleware that checks for a specific role.
// Must be used after the Chi authentication middleware.
func RequireRole(role string) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims := GetUserClaims(r.Context())
			if claims == nil {
				http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
				return
			}

			if !claims.HasRole(role) {
				http.Error(w,
					`{"error":"forbidden","message":"missing role: `+role+`"}`,
					http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// RequireAnyPermission creates middleware that checks for any of the given permissions.
// Must be used after the Chi authentication middleware.
func RequireAnyPermission(permissions ...string) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims := GetUserClaims(r.Context())
			if claims == nil {
				http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
				return
			}

			if !claims.HasAnyPermission(permissions...) {
				http.Error(w,
					`{"error":"forbidden","message":"missing required permissions"}`,
					http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// RequireAllPermissions creates middleware that checks for all of the given permissions.
// Must be used after the Chi authentication middleware.
func RequireAllPermissions(permissions ...string) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims := GetUserClaims(r.Context())
			if claims == nil {
				http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
				return
			}

			if !claims.HasAllPermissions(permissions...) {
				http.Error(w,
					`{"error":"forbidden","message":"missing required permissions"}`,
					http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// GetUserClaims extracts UserClaims from the context.
// Returns nil if no claims are present.
func GetUserClaims(ctx context.Context) *autom8yauth.UserClaims {
	claims, _ := ctx.Value(ClaimsKey).(*autom8yauth.UserClaims)
	return claims
}

// GetUserID extracts the user ID from the context.
// Returns empty string if not present.
func GetUserID(ctx context.Context) string {
	userID, _ := ctx.Value(UserIDKey).(string)
	return userID
}

// GetBusinessID extracts the business ID from the context.
// Returns empty string if not present.
func GetBusinessID(ctx context.Context) string {
	businessID, _ := ctx.Value(BusinessIDKey).(string)
	return businessID
}

// defaultErrorHandler returns a JSON error response.
func defaultErrorHandler(w http.ResponseWriter, r *http.Request, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	_, _ = w.Write([]byte(`{"error":"unauthorized","message":"` + err.Error() + `"}`))
}
