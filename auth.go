package autom8yauth

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Config holds configuration for the auth client.
type Config struct {
	// JWKSURL is the URL to fetch JWKS from.
	// Defaults to DefaultJWKSURL if empty.
	JWKSURL string

	// CacheTTL is how long to cache the JWKS before refreshing.
	// Defaults to DefaultCacheTTL (5 minutes) if zero.
	CacheTTL time.Duration

	// Issuer is the expected token issuer (iss claim).
	// Defaults to "auth.api.autom8y.io" if empty.
	Issuer string

	// RequireAccessToken if true, validates that token_type is "access".
	// Defaults to true.
	RequireAccessToken *bool
}

// Client is the main auth client for validating JWTs.
type Client struct {
	jwks               *JWKSClient
	requireAccessToken bool
}

// NewClient creates a new auth client with the given configuration.
func NewClient(cfg Config) (*Client, error) {
	// Set defaults
	requireAccessToken := true
	if cfg.RequireAccessToken != nil {
		requireAccessToken = *cfg.RequireAccessToken
	}

	jwksCfg := JWKSConfig{
		JWKSURL:  cfg.JWKSURL,
		CacheTTL: cfg.CacheTTL,
		Issuer:   cfg.Issuer,
	}

	jwks, err := NewJWKSClient(jwksCfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create JWKS client: %w", err)
	}

	return &Client{
		jwks:               jwks,
		requireAccessToken: requireAccessToken,
	}, nil
}

// ValidateToken validates a JWT string and returns the parsed claims.
// It validates:
// - Token signature (RS256 only)
// - Token expiration
// - Token issuer
// - Token type (access) if RequireAccessToken is true
func (c *Client) ValidateToken(tokenString string) (*UserClaims, error) {
	if tokenString == "" {
		return nil, ErrMissingToken
	}

	claims := &UserClaims{}

	// Parse and validate the token with RS256 algorithm enforcement
	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		c.jwks.Keyfunc(),
		jwt.WithValidMethods([]string{"RS256"}),
		jwt.WithIssuer(c.jwks.GetIssuer()),
		jwt.WithExpirationRequired(),
	)

	if err != nil {
		return nil, c.mapJWTError(err)
	}

	if !token.Valid {
		return nil, ErrInvalidToken
	}

	// Validate token type if required
	if c.requireAccessToken && claims.TokenType != "access" {
		return nil, NewValidationError(ErrInvalidTokenType,
			fmt.Sprintf("expected token_type 'access', got '%s'", claims.TokenType))
	}

	return claims, nil
}

// ValidateTokenFromHeader extracts and validates a token from an Authorization header.
// Expects format: "Bearer <token>"
func (c *Client) ValidateTokenFromHeader(authHeader string) (*UserClaims, error) {
	if authHeader == "" {
		return nil, ErrMissingToken
	}

	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 {
		return nil, NewValidationError(ErrInvalidToken, "invalid authorization header format")
	}

	if !strings.EqualFold(parts[0], "bearer") {
		return nil, NewValidationError(ErrInvalidToken, "authorization scheme must be Bearer")
	}

	return c.ValidateToken(parts[1])
}

// Close releases resources held by the client.
func (c *Client) Close() {
	if c.jwks != nil {
		c.jwks.Close()
	}
}

// mapJWTError maps jwt library errors to our sentinel errors.
func (c *Client) mapJWTError(err error) error {
	if err == nil {
		return nil
	}

	// Check for specific jwt-go v5 errors
	if errors.Is(err, jwt.ErrTokenExpired) {
		return NewValidationError(ErrTokenExpired, "token expiration check failed")
	}

	if errors.Is(err, jwt.ErrTokenMalformed) {
		return NewValidationError(ErrInvalidToken, "token is malformed")
	}

	if errors.Is(err, jwt.ErrTokenSignatureInvalid) {
		return NewValidationError(ErrInvalidSignature, "signature verification failed")
	}

	if errors.Is(err, jwt.ErrTokenNotValidYet) {
		return NewValidationError(ErrInvalidToken, "token is not valid yet")
	}

	// Check error message for additional context
	errMsg := err.Error()

	if strings.Contains(errMsg, "signing method") {
		return NewValidationError(ErrInvalidAlgorithm, "token must be signed with RS256")
	}

	if strings.Contains(errMsg, "issuer") {
		return NewValidationError(ErrInvalidIssuer, "token issuer validation failed")
	}

	if strings.Contains(errMsg, "kid") || strings.Contains(errMsg, "key") {
		return NewValidationError(ErrUnknownKeyID, errMsg)
	}

	// Generic invalid token error
	return NewValidationError(ErrInvalidToken, errMsg)
}
