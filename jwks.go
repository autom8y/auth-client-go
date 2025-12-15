package autom8yauth

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/MicahParks/keyfunc/v3"
	"github.com/golang-jwt/jwt/v5"
)

// DefaultJWKSURL is the standard JWKS endpoint for autom8y auth.
const DefaultJWKSURL = "https://auth.api.autom8y.io/.well-known/jwks.json"

// DefaultCacheTTL is the default duration for JWKS cache.
const DefaultCacheTTL = 5 * time.Minute

// JWKSClient manages fetching and caching of JWKS keys.
type JWKSClient struct {
	mu       sync.RWMutex
	keyfunc  keyfunc.Keyfunc
	jwksURL  string
	cacheTTL time.Duration
	issuer   string
}

// JWKSConfig holds configuration for the JWKS client.
type JWKSConfig struct {
	// JWKSURL is the URL to fetch JWKS from.
	// Defaults to DefaultJWKSURL if empty.
	JWKSURL string

	// CacheTTL is how long to cache the JWKS before refreshing.
	// Defaults to DefaultCacheTTL (5 minutes) if zero.
	CacheTTL time.Duration

	// Issuer is the expected token issuer (iss claim).
	// Defaults to "auth.api.autom8y.io" if empty.
	Issuer string
}

// NewJWKSClient creates a new JWKS client with the given configuration.
// The client automatically handles caching and background refresh.
func NewJWKSClient(cfg JWKSConfig) (*JWKSClient, error) {
	if cfg.JWKSURL == "" {
		cfg.JWKSURL = DefaultJWKSURL
	}
	if cfg.CacheTTL == 0 {
		cfg.CacheTTL = DefaultCacheTTL
	}
	if cfg.Issuer == "" {
		cfg.Issuer = "auth.api.autom8y.io"
	}

	ctx := context.Background()

	// Create keyfunc with the JWKS URL
	// keyfunc v3 handles caching and background refresh internally
	kf, err := keyfunc.NewDefaultCtx(ctx, []string{cfg.JWKSURL})
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrJWKSFetch, err)
	}

	return &JWKSClient{
		keyfunc:  kf,
		jwksURL:  cfg.JWKSURL,
		cacheTTL: cfg.CacheTTL,
		issuer:   cfg.Issuer,
	}, nil
}

// Keyfunc returns the jwt.Keyfunc for use with jwt.Parse.
func (c *JWKSClient) Keyfunc() jwt.Keyfunc {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.keyfunc.Keyfunc
}

// GetIssuer returns the expected token issuer.
func (c *JWKSClient) GetIssuer() string {
	return c.issuer
}

// Close releases resources held by the JWKS client.
// This should be called when the client is no longer needed.
func (c *JWKSClient) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()
	// keyfunc v3 handles cleanup automatically
}

// Refresh forces a refresh of the JWKS cache.
// This is useful when a token has an unknown kid and may indicate key rotation.
func (c *JWKSClient) Refresh(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Recreate the keyfunc to force a refresh
	kf, err := keyfunc.NewDefaultCtx(ctx, []string{c.jwksURL})
	if err != nil {
		return fmt.Errorf("%w: %v", ErrJWKSFetch, err)
	}

	c.keyfunc = kf
	return nil
}
