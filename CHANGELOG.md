# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.0.0] - 2025-12-14

### Added

- Initial release of the Go auth client SDK
- JWKS-based RS256 token validation with automatic caching
- Chi middleware for HTTP handler authentication
- Gin middleware for Gin framework integration
- `UserClaims` type with helper methods for roles and permissions
- Sentinel errors for all validation failure cases
- Permission and role-based middleware for authorization
- Context helpers for extracting user information

### Features

- **RS256 Only**: Only accepts RS256-signed tokens (HS256 rejected)
- **JWKS Caching**: Automatic 5-minute cache with background refresh
- **Key Rotation**: Automatic refresh on unknown key ID
- **Issuer Validation**: Validates token issuer claim
- **Token Type Validation**: Validates access vs refresh tokens

### Security

- Enforces RS256 algorithm for all token validation
- Validates token expiration with required exp claim
- Validates token issuer against expected value
- No shared secrets required (uses public key from JWKS)

[1.0.0]: https://github.com/autom8y/auth-client-go/releases/tag/v1.0.0
