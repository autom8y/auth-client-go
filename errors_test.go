package autom8yauth

import (
	"errors"
	"testing"
)

func TestValidationError_Error(t *testing.T) {
	tests := []struct {
		name    string
		err     error
		message string
		want    string
	}{
		{
			name:    "with message",
			err:     ErrInvalidToken,
			message: "token parsing failed",
			want:    "token parsing failed: invalid token",
		},
		{
			name:    "without message",
			err:     ErrInvalidToken,
			message: "",
			want:    "invalid token",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ve := NewValidationError(tt.err, tt.message)
			if got := ve.Error(); got != tt.want {
				t.Errorf("Error() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestValidationError_Unwrap(t *testing.T) {
	ve := NewValidationError(ErrTokenExpired, "token validation failed")

	if !errors.Is(ve, ErrTokenExpired) {
		t.Error("errors.Is should return true for wrapped error")
	}

	unwrapped := errors.Unwrap(ve)
	if unwrapped != ErrTokenExpired {
		t.Errorf("Unwrap() = %v, want %v", unwrapped, ErrTokenExpired)
	}
}

func TestSentinelErrors(t *testing.T) {
	// Ensure all sentinel errors are distinct
	errs := []error{
		ErrMissingToken,
		ErrInvalidToken,
		ErrTokenExpired,
		ErrInvalidSignature,
		ErrUnknownKeyID,
		ErrJWKSFetch,
		ErrTokenRevoked,
		ErrInvalidTokenType,
		ErrPermissionDenied,
		ErrInvalidIssuer,
		ErrInvalidAlgorithm,
	}

	seen := make(map[string]bool)
	for _, err := range errs {
		msg := err.Error()
		if seen[msg] {
			t.Errorf("duplicate error message: %s", msg)
		}
		seen[msg] = true
	}
}

func TestValidationError_ChainedUnwrap(t *testing.T) {
	// Test that wrapped errors can be checked with errors.Is
	ve := NewValidationError(ErrInvalidSignature, "signature check failed")

	if !errors.Is(ve, ErrInvalidSignature) {
		t.Error("errors.Is(ve, ErrInvalidSignature) should be true")
	}

	if errors.Is(ve, ErrTokenExpired) {
		t.Error("errors.Is(ve, ErrTokenExpired) should be false")
	}
}
