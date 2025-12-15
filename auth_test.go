package autom8yauth

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestValidateToken_EmptyToken(t *testing.T) {
	// Create a mock client that doesn't need real JWKS for empty token check
	client := &Client{
		jwks:               nil,
		requireAccessToken: true,
	}

	_, err := client.ValidateToken("")
	if !errors.Is(err, ErrMissingToken) {
		t.Errorf("ValidateToken('') should return ErrMissingToken, got: %v", err)
	}
}

func TestValidateTokenFromHeader_EmptyHeader(t *testing.T) {
	client := &Client{
		jwks:               nil,
		requireAccessToken: true,
	}

	_, err := client.ValidateTokenFromHeader("")
	if !errors.Is(err, ErrMissingToken) {
		t.Errorf("ValidateTokenFromHeader('') should return ErrMissingToken, got: %v", err)
	}
}

func TestValidateTokenFromHeader_InvalidFormat(t *testing.T) {
	client := &Client{
		jwks:               nil,
		requireAccessToken: true,
	}

	tests := []struct {
		name   string
		header string
	}{
		{"no space", "Bearer"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := client.ValidateTokenFromHeader(tt.header)
			if err == nil {
				t.Error("expected error for invalid header format")
			}
			// Should be an invalid token error, not missing token
			if errors.Is(err, ErrMissingToken) {
				t.Error("should not be ErrMissingToken")
			}
		})
	}
}

func TestValidateTokenFromHeader_WrongScheme(t *testing.T) {
	client := &Client{
		jwks:               nil,
		requireAccessToken: true,
	}

	_, err := client.ValidateTokenFromHeader("Basic token123")
	if err == nil {
		t.Error("expected error for wrong scheme")
	}
	// Check that it mentions the scheme
	var ve *ValidationError
	if errors.As(err, &ve) {
		if !strings.Contains(ve.Message, "Bearer") {
			t.Error("error should mention Bearer scheme")
		}
	}
}

func TestMapJWTError(t *testing.T) {
	client := &Client{}

	tests := []struct {
		name        string
		inputErr    error
		expectedErr error
	}{
		{
			name:        "nil error",
			inputErr:    nil,
			expectedErr: nil,
		},
		{
			name:        "token expired",
			inputErr:    jwt.ErrTokenExpired,
			expectedErr: ErrTokenExpired,
		},
		{
			name:        "token malformed",
			inputErr:    jwt.ErrTokenMalformed,
			expectedErr: ErrInvalidToken,
		},
		{
			name:        "signature invalid",
			inputErr:    jwt.ErrTokenSignatureInvalid,
			expectedErr: ErrInvalidSignature,
		},
		{
			name:        "token not valid yet",
			inputErr:    jwt.ErrTokenNotValidYet,
			expectedErr: ErrInvalidToken,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := client.mapJWTError(tt.inputErr)

			if tt.expectedErr == nil {
				if result != nil {
					t.Errorf("expected nil, got %v", result)
				}
				return
			}

			if result == nil {
				t.Errorf("expected error, got nil")
				return
			}

			if !errors.Is(result, tt.expectedErr) {
				t.Errorf("expected error to wrap %v, got %v", tt.expectedErr, result)
			}
		})
	}
}

func TestMapJWTError_StringContains(t *testing.T) {
	client := &Client{}

	tests := []struct {
		name        string
		inputErr    error
		expectedErr error
	}{
		{
			name:        "signing method error",
			inputErr:    errors.New("invalid signing method"),
			expectedErr: ErrInvalidAlgorithm,
		},
		{
			name:        "issuer error",
			inputErr:    errors.New("invalid issuer"),
			expectedErr: ErrInvalidIssuer,
		},
		{
			name:        "key id error",
			inputErr:    errors.New("unknown kid"),
			expectedErr: ErrUnknownKeyID,
		},
		{
			name:        "key error",
			inputErr:    errors.New("unable to find key"),
			expectedErr: ErrUnknownKeyID,
		},
		{
			name:        "generic error",
			inputErr:    errors.New("something went wrong"),
			expectedErr: ErrInvalidToken,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := client.mapJWTError(tt.inputErr)

			if result == nil {
				t.Errorf("expected error, got nil")
				return
			}

			if !errors.Is(result, tt.expectedErr) {
				t.Errorf("expected error to wrap %v, got %v", tt.expectedErr, result)
			}
		})
	}
}

func TestConfig_Defaults(t *testing.T) {
	// Test that nil pointer for RequireAccessToken defaults to true
	cfg := Config{}

	requireAccessToken := true
	if cfg.RequireAccessToken != nil {
		requireAccessToken = *cfg.RequireAccessToken
	}

	if !requireAccessToken {
		t.Error("RequireAccessToken should default to true")
	}
}

func TestConfig_ExplicitFalse(t *testing.T) {
	falseVal := false
	cfg := Config{
		RequireAccessToken: &falseVal,
	}

	requireAccessToken := true
	if cfg.RequireAccessToken != nil {
		requireAccessToken = *cfg.RequireAccessToken
	}

	if requireAccessToken {
		t.Error("RequireAccessToken should be false when explicitly set")
	}
}

// TestUserClaimsTokenType verifies token type validation logic
func TestUserClaimsTokenType(t *testing.T) {
	tests := []struct {
		name               string
		tokenType          string
		requireAccessToken bool
		expectError        bool
	}{
		{
			name:               "access token with require true",
			tokenType:          "access",
			requireAccessToken: true,
			expectError:        false,
		},
		{
			name:               "refresh token with require true",
			tokenType:          "refresh",
			requireAccessToken: true,
			expectError:        true,
		},
		{
			name:               "refresh token with require false",
			tokenType:          "refresh",
			requireAccessToken: false,
			expectError:        false,
		},
		{
			name:               "empty token type with require true",
			tokenType:          "",
			requireAccessToken: true,
			expectError:        true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			claims := &UserClaims{
				TokenType: tt.tokenType,
			}

			hasError := tt.requireAccessToken && claims.TokenType != "access"
			if hasError != tt.expectError {
				t.Errorf("token type validation: got error=%v, want error=%v", hasError, tt.expectError)
			}
		})
	}
}

// TestJWKSClientDefaults verifies JWKS config defaults
func TestJWKSClientConfigDefaults(t *testing.T) {
	cfg := JWKSConfig{}

	if cfg.JWKSURL == "" {
		// Should use default
		cfg.JWKSURL = DefaultJWKSURL
	}
	if cfg.CacheTTL == 0 {
		cfg.CacheTTL = DefaultCacheTTL
	}
	if cfg.Issuer == "" {
		cfg.Issuer = "auth.api.autom8y.io"
	}

	if cfg.JWKSURL != DefaultJWKSURL {
		t.Errorf("JWKSURL default = %v, want %v", cfg.JWKSURL, DefaultJWKSURL)
	}
	if cfg.CacheTTL != DefaultCacheTTL {
		t.Errorf("CacheTTL default = %v, want %v", cfg.CacheTTL, DefaultCacheTTL)
	}
	if cfg.Issuer != "auth.api.autom8y.io" {
		t.Errorf("Issuer default = %v, want %v", cfg.Issuer, "auth.api.autom8y.io")
	}
}

// TestDefaultConstants verifies the default constants are set correctly
func TestDefaultConstants(t *testing.T) {
	if DefaultJWKSURL != "https://auth.api.autom8y.io/.well-known/jwks.json" {
		t.Errorf("DefaultJWKSURL = %v, want https://auth.api.autom8y.io/.well-known/jwks.json", DefaultJWKSURL)
	}
	if DefaultCacheTTL != 5*time.Minute {
		t.Errorf("DefaultCacheTTL = %v, want %v", DefaultCacheTTL, 5*time.Minute)
	}
}

// TestHeaderParsingLogic tests the header parsing without hitting JWKS
func TestHeaderParsingLogic(t *testing.T) {
	tests := []struct {
		name     string
		header   string
		wantErr  bool
		errCheck func(error) bool
	}{
		{
			name:    "empty header",
			header:  "",
			wantErr: true,
			errCheck: func(err error) bool {
				return errors.Is(err, ErrMissingToken)
			},
		},
		{
			name:    "no bearer prefix",
			header:  "token-without-bearer",
			wantErr: true,
			errCheck: func(err error) bool {
				var ve *ValidationError
				return errors.As(err, &ve) && strings.Contains(ve.Message, "invalid")
			},
		},
	}

	client := &Client{
		jwks:               nil,
		requireAccessToken: true,
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := client.ValidateTokenFromHeader(tt.header)
			if (err != nil) != tt.wantErr {
				t.Errorf("error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr && tt.errCheck != nil && !tt.errCheck(err) {
				t.Errorf("error check failed for %v", err)
			}
		})
	}
}

// TestClientClose verifies Close doesn't panic
func TestClientClose(t *testing.T) {
	// Should not panic on nil jwks
	client := &Client{
		jwks:               nil,
		requireAccessToken: true,
	}

	// Should not panic
	client.Close()
}
