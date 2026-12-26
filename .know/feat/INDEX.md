---
domain: feat/index
generated_at: "2026-12-26T12:35:35Z"
expires_after: "30d"
source_scope:
  - "./*.go"
  - "./middleware/*.go"
  - "./go.mod"
  - "./README.md"
  - "./CHANGELOG.md"
  - "./.github/workflows/test.yml"
  - "./.know/architecture.md"
  - "./.know/design-constraints.md"
generator: theoros
source_hash: "gitidx-v1:d4d73c28eae0f9fea9da949c3e113ab40811f0d17fec9a0b80693a25057fa3c4"
source_commit: "0b0d87f0d0b90963622cdf15c611fb2b031b6ec4"
evidence_hash: "gitidx-v1:4a97d5afaa2a80c026e2f7fe06117a098435daca25c4841ba138d450d5089241"
anchor_source: "stamp-pin"
stamp: {pin_id: "c25a1b8fe5795926", pin_commit: "0b0d87f0d0b90963622cdf15c611fb2b031b6ec4", body_sha256: "425794af0d6382833fecf730aabbc1abd4e504b59b83ca15622d05db1064ba85"}
confidence: 0.9
format_version: "1.0"
---

# Feature Index

This repo is a Go library that validates auth-service JWTs and makes the caller's identity and rights available to HTTP handlers. It has no command and no server of its own; its features are the capabilities an importing service uses. Package structure is described in `.know/architecture.md`.

## Features

All five features have a knowledge file in `.know/feat/`. None is pending.

| Feature | Category | What it does | Code | Complexity |
|---|---|---|---|---|
| [`token-validation`](token-validation.md) | Core validation | Turns a raw token or `Authorization` header into typed claims or an error | `auth.go` | Medium |
| [`jwks-key-management`](jwks-key-management.md) | Core validation | Fetches, caches and refreshes the public keys that check signatures | `jwks.go` | Medium |
| [`error-contract`](error-contract.md) | Core validation | Sentinel errors, `ValidationError` and translation of JWT library errors | `errors.go`, `auth.go:128-168` | Medium |
| [`http-auth-middleware`](http-auth-middleware.md) | HTTP integration | Authenticates requests for `net/http` (Chi) and Gin, and exposes the context getters | `middleware/chi.go`, `middleware/gin.go` | Medium |
| [`rbac-claims-and-guards`](rbac-claims-and-guards.md) | Authorization | Role and permission checks on claims, and `Require*` route guards | `claims.go`, `middleware/chi.go`, `middleware/gin.go` | Low |

## Categories

- **Core validation**: deciding whether a token is acceptable, with which keys, and how a failure is reported. Root package.
- **HTTP integration**: putting that decision in front of routes. `middleware` package.
- **Authorization**: what an authenticated caller may do. Claims in the root package, guards in `middleware`.

## Boundaries

- Authentication and authorization are separate features although they share the adapter files. The authentication middleware validates the token and stores the claims (`middleware/chi.go:52-76`, `middleware/gin.go:44-66`); the `Require*` guards only read stored claims (`middleware/chi.go:84`, `middleware/gin.go:73`).
- Chi and Gin are two adapters of the same capabilities, not two features. A change to one normally needs the same change in the other.
- The context getters belong with the authentication middleware, which stores the values they read (`middleware/chi.go:171-190`, `middleware/gin.go:165-196`).
- Translation of JWT library errors sits in `auth.go:128-168` but belongs to the error contract, not to token validation.

## Not features

- Test, lint and build automation (`.github/workflows/test.yml`) supports the library and is not a capability of it.
- Token revocation: `ErrTokenRevoked` is declared (`errors.go:27`), but `ValidateToken` makes no revocation check (`auth.go:68-100`).
- Token issuing, login and refresh: the public API validates tokens and does not create them.

## Sources read

All non-test Go files, the test function names, `README.md`, `CHANGELOG.md`, `go.mod`, the CI workflow, `.know/architecture.md` and `.know/design-constraints.md`. The tracked files include no decision records and no `.know/scar-tissue.md`.
