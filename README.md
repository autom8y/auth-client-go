# autom8y-auth-go

Go SDK for autom8y JWT authentication with JWKS-based RS256 validation.

## Installation

```bash
go get github.com/autom8y/auth-client-go
```

## Quick Start

```go
package main

import (
    "log"
    "net/http"
    "time"

    autom8yauth "github.com/autom8y/auth-client-go"
    "github.com/autom8y/auth-client-go/middleware"
    "github.com/go-chi/chi/v5"
)

func main() {
    // Create auth client
    client, err := autom8yauth.NewClient(autom8yauth.Config{
        JWKSURL:  "https://auth.api.autom8y.io/.well-known/jwks.json",
        CacheTTL: 5 * time.Minute,
    })
    if err != nil {
        log.Fatal(err)
    }
    defer client.Close()

    // Create router with auth middleware
    r := chi.NewRouter()
    r.Use(middleware.Chi(middleware.ChiConfig{
        Client:    client,
        SkipPaths: []string{"/health", "/ready"},
    }))

    // Protected endpoint
    r.Get("/me", func(w http.ResponseWriter, r *http.Request) {
        claims := middleware.GetUserClaims(r.Context())
        w.Write([]byte("Hello, " + claims.Email))
    })

    http.ListenAndServe(":8080", r)
}
```

## Configuration

### Client Configuration

```go
type Config struct {
    // JWKSURL is the URL to fetch JWKS from.
    // Defaults to "https://auth.api.autom8y.io/.well-known/jwks.json"
    JWKSURL string

    // CacheTTL is how long to cache the JWKS before refreshing.
    // Defaults to 5 minutes.
    CacheTTL time.Duration

    // Issuer is the expected token issuer (iss claim).
    // Defaults to "auth.api.autom8y.io"
    Issuer string

    // RequireAccessToken if true, validates that token_type is "access".
    // Defaults to true.
    RequireAccessToken *bool
}
```

### Middleware Configuration

Both Chi and Gin middleware accept similar configuration:

```go
// Chi middleware
middleware.Chi(middleware.ChiConfig{
    Client:       client,            // Required: auth client
    SkipPaths:    []string{"/health"}, // Optional: paths to skip auth
    ErrorHandler: customHandler,      // Optional: custom error handler
})

// Gin middleware
middleware.Gin(middleware.GinConfig{
    Client:       client,
    SkipPaths:    []string{"/health"},
    ErrorHandler: customGinHandler,
})
```

## Token Validation

### Direct Validation

```go
client, _ := autom8yauth.NewClient(autom8yauth.Config{})

// Validate a raw token string
claims, err := client.ValidateToken(tokenString)
if err != nil {
    // Handle error
}

// Validate from Authorization header
claims, err := client.ValidateTokenFromHeader("Bearer eyJ...")
```

### Using Claims

```go
// UserClaims contains all token information
type UserClaims struct {
    jwt.RegisteredClaims          // sub, iss, exp, iat, jti
    Email        string           // User's email
    BusinessID   string           // Tenant UUID
    BusinessName string           // Human-readable business name
    Roles        []string         // User roles
    Permissions  []string         // User permissions
    TokenType    string           // "access" or "refresh"
}

// Helper methods
claims.GetUserID()           // Returns subject (user UUID)
claims.GetJTI()              // Returns token ID
claims.HasPermission("read:data")
claims.HasRole("admin")
claims.HasAnyPermission("read:data", "write:data")
claims.HasAllPermissions("read:data", "write:data")
claims.HasAnyRole("admin", "analyst")
claims.HasAllRoles("admin", "analyst")
```

## Chi Middleware

```go
import (
    "github.com/go-chi/chi/v5"
    autom8yauth "github.com/autom8y/auth-client-go"
    "github.com/autom8y/auth-client-go/middleware"
)

func main() {
    client, _ := autom8yauth.NewClient(autom8yauth.Config{})
    defer client.Close()

    r := chi.NewRouter()

    // Public routes (no auth)
    r.Group(func(r chi.Router) {
        r.Get("/health", healthHandler)
        r.Get("/ready", readyHandler)
    })

    // Protected routes
    r.Group(func(r chi.Router) {
        r.Use(middleware.Chi(middleware.ChiConfig{
            Client: client,
        }))

        r.Get("/me", getMeHandler)

        // Admin routes (require permission)
        r.Route("/admin", func(r chi.Router) {
            r.Use(middleware.RequirePermission("admin:users"))
            r.Get("/users", listUsersHandler)
        })
    })
}

func getMeHandler(w http.ResponseWriter, r *http.Request) {
    claims := middleware.GetUserClaims(r.Context())
    userID := middleware.GetUserID(r.Context())
    businessID := middleware.GetBusinessID(r.Context())
    // ...
}
```

## Gin Middleware

```go
import (
    "github.com/gin-gonic/gin"
    autom8yauth "github.com/autom8y/auth-client-go"
    "github.com/autom8y/auth-client-go/middleware"
)

func main() {
    client, _ := autom8yauth.NewClient(autom8yauth.Config{})
    defer client.Close()

    r := gin.Default()

    // Public routes
    r.GET("/health", healthHandler)

    // Protected routes
    protected := r.Group("/")
    protected.Use(middleware.Gin(middleware.GinConfig{
        Client:    client,
        SkipPaths: []string{"/health"},
    }))

    protected.GET("/me", func(c *gin.Context) {
        claims := middleware.GetUserClaimsGin(c)
        c.JSON(200, gin.H{
            "user_id":     claims.GetUserID(),
            "email":       claims.Email,
            "business_id": claims.BusinessID,
        })
    })

    // Admin routes
    admin := protected.Group("/admin")
    admin.Use(middleware.RequirePermissionGin("admin:users"))
    admin.GET("/users", listUsersHandler)
}
```

## Permission and Role Middleware

### Chi

```go
// Single permission
r.Use(middleware.RequirePermission("read:data"))

// Single role
r.Use(middleware.RequireRole("admin"))

// Any of multiple permissions
r.Use(middleware.RequireAnyPermission("read:data", "write:data"))

// All of multiple permissions
r.Use(middleware.RequireAllPermissions("read:data", "write:data"))
```

### Gin

```go
// Single permission
r.Use(middleware.RequirePermissionGin("read:data"))

// Single role
r.Use(middleware.RequireRoleGin("admin"))

// Any of multiple permissions
r.Use(middleware.RequireAnyPermissionGin("read:data", "write:data"))

// All of multiple permissions
r.Use(middleware.RequireAllPermissionsGin("read:data", "write:data"))
```

## Context Helpers

### Chi / Standard http.Handler

```go
// Get full claims
claims := middleware.GetUserClaims(ctx)

// Get user ID (shortcut for claims.Subject)
userID := middleware.GetUserID(ctx)

// Get business ID
businessID := middleware.GetBusinessID(ctx)
```

### Gin

```go
// Get full claims
claims := middleware.GetUserClaimsGin(c)

// Get user ID
userID := middleware.GetUserIDGin(c)

// Get business ID
businessID := middleware.GetBusinessIDGin(c)
```

## Error Handling

The SDK provides sentinel errors for common failure cases:

```go
import (
    "errors"
    autom8yauth "github.com/autom8y/auth-client-go"
)

claims, err := client.ValidateToken(token)
if err != nil {
    switch {
    case errors.Is(err, autom8yauth.ErrMissingToken):
        // No token provided
    case errors.Is(err, autom8yauth.ErrTokenExpired):
        // Token has expired
    case errors.Is(err, autom8yauth.ErrInvalidSignature):
        // Signature verification failed
    case errors.Is(err, autom8yauth.ErrInvalidIssuer):
        // Wrong issuer
    case errors.Is(err, autom8yauth.ErrInvalidAlgorithm):
        // Not RS256
    case errors.Is(err, autom8yauth.ErrInvalidTokenType):
        // Not an access token
    default:
        // Other validation error
    }
}
```

### Available Errors

| Error | Description |
|-------|-------------|
| `ErrMissingToken` | No token was provided |
| `ErrInvalidToken` | Token could not be parsed |
| `ErrTokenExpired` | Token has expired |
| `ErrInvalidSignature` | Signature verification failed |
| `ErrUnknownKeyID` | Token kid not in JWKS |
| `ErrJWKSFetch` | Failed to fetch JWKS |
| `ErrTokenRevoked` | Token has been revoked |
| `ErrInvalidTokenType` | token_type is not "access" |
| `ErrPermissionDenied` | User lacks required permission |
| `ErrInvalidIssuer` | Issuer does not match |
| `ErrInvalidAlgorithm` | Not signed with RS256 |

## Custom Error Handler

### Chi

```go
middleware.Chi(middleware.ChiConfig{
    Client: client,
    ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusUnauthorized)
        json.NewEncoder(w).Encode(map[string]string{
            "error": err.Error(),
        })
    },
})
```

### Gin

```go
middleware.Gin(middleware.GinConfig{
    Client: client,
    ErrorHandler: func(c *gin.Context, err error) {
        c.JSON(http.StatusUnauthorized, gin.H{
            "error": err.Error(),
        })
    },
})
```

## Best Practices

1. **Always call Close()** - Release JWKS client resources when done
   ```go
   client, _ := autom8yauth.NewClient(cfg)
   defer client.Close()
   ```

2. **Skip health endpoints** - Don't require auth for health checks
   ```go
   SkipPaths: []string{"/health", "/ready", "/metrics"}
   ```

3. **Use permission checks** - Prefer `HasPermission()` over role checks
   ```go
   if claims.HasPermission("admin:users") { ... }
   ```

4. **Log JTI for auditing** - Include token ID in request logs
   ```go
   log.Info("request", "jti", claims.GetJTI(), "user", claims.GetUserID())
   ```

5. **Handle errors explicitly** - Use sentinel errors for specific handling
   ```go
   if errors.Is(err, autom8yauth.ErrTokenExpired) {
       // Tell client to refresh
   }
   ```

## Algorithm

This SDK only accepts RS256-signed tokens. HS256 and other algorithms are rejected.

## JWKS Caching

The SDK automatically caches JWKS responses:
- Default TTL: 5 minutes
- Background refresh supported via keyfunc library
- Automatic refresh on unknown key ID (key rotation)

## License

See LICENSE file.
