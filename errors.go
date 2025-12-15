// Package autom8yauth provides JWT validation for autom8y services.
package autom8yauth

import "errors"

// Sentinel errors for JWT validation failures.
var (
	// ErrMissingToken indicates no token was provided in the request.
	ErrMissingToken = errors.New("missing authorization token")

	// ErrInvalidToken indicates the token could not be parsed or is malformed.
	ErrInvalidToken = errors.New("invalid token")

	// ErrTokenExpired indicates the token's exp claim has passed.
	ErrTokenExpired = errors.New("token has expired")

	// ErrInvalidSignature indicates the token signature verification failed.
	ErrInvalidSignature = errors.New("invalid token signature")

	// ErrUnknownKeyID indicates the token's kid header does not match any known key.
	ErrUnknownKeyID = errors.New("unknown key ID in token")

	// ErrJWKSFetch indicates a failure to fetch or parse the JWKS document.
	ErrJWKSFetch = errors.New("failed to fetch JWKS")

	// ErrTokenRevoked indicates the token has been revoked.
	ErrTokenRevoked = errors.New("token has been revoked")

	// ErrInvalidTokenType indicates the token_type claim is not "access".
	ErrInvalidTokenType = errors.New("invalid token type")

	// ErrPermissionDenied indicates the user lacks required permissions.
	ErrPermissionDenied = errors.New("permission denied")

	// ErrInvalidIssuer indicates the token issuer does not match expected value.
	ErrInvalidIssuer = errors.New("invalid token issuer")

	// ErrInvalidAlgorithm indicates the token was not signed with RS256.
	ErrInvalidAlgorithm = errors.New("invalid signing algorithm")
)

// ValidationError wraps an underlying error with additional context.
type ValidationError struct {
	Err     error
	Message string
}

// Error returns the error message.
func (e *ValidationError) Error() string {
	if e.Message != "" {
		return e.Message + ": " + e.Err.Error()
	}
	return e.Err.Error()
}

// Unwrap returns the underlying error.
func (e *ValidationError) Unwrap() error {
	return e.Err
}

// NewValidationError creates a new ValidationError.
func NewValidationError(err error, message string) *ValidationError {
	return &ValidationError{
		Err:     err,
		Message: message,
	}
}
