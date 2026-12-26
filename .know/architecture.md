---
domain: architecture
generated_at: "2026-12-26T12:32:00Z"
expires_after: "7d"
source_scope:
  - "./**/*.go"
  - "./go.mod"
generator: theoros
source_hash: "gitidx-v1:0de6867d0ee8200ee6783dffa9bd5a994913096b9d2ddfc9dc591116e9b63537"
source_commit: "702fc61759b47cf1cb9aca779f06cbf489c477af"
evidence_hash: "gitidx-v1:092f2237d9256474333ed0ed2f3ca99f92d10fc26c3ad72cb323feb546da21ca"
anchor_source: "stamp-pin"
stamp: {pin_id: "6b49682466e5f7c2", pin_commit: "702fc61759b47cf1cb9aca779f06cbf489c477af", body_sha256: "44cba67464139b6a11b7a7c5ddcc6b338e78dcd6df28d8de5fdedae90a5b0aaf"}
confidence: 0.5
format_version: "1.0"
update_mode: "full"
incremental_cycle: 0
max_incremental_cycles: 3
---

# Architecture

Go library (no `main`, no CLI) that validates auth-service JWTs against a remote JWKS and exposes the claims to HTTP handlers. UNVERIFIED marks points that depend on third-party code that was not read.

## Packages and import direction

Two packages, one direction: `middleware` imports the root package, never the reverse (`middleware/chi.go:8`, `middleware/gin.go:6`).

- Root: the import path ends in `auth-client-go` but the package is `autom8yauth` (`go.mod:1`, `errors.go:2`), so callers alias it. It has no HTTP-framework dependency (`auth.go:3-10`, `jwks.go:3-11`).
- `middleware`: both adapters share one package, so using the Chi one also compiles Gin in (`middleware/gin.go:7`). "Chi" is only a name: the file imports nothing from chi (`middleware/chi.go:4-9`) and fits any router that takes standard `net/http` middleware:

> `func Chi(cfg ChiConfig) func(next http.Handler) http.Handler {` (`middleware/chi.go:40`)

CI also tests Go 1.21 (`.github/workflows/test.yml:17`), below the `go 1.22` the module declares (`go.mod:3`).

## Entry points and test seams

`NewClient` (`auth.go:38`) builds a `JWKSClient` (`auth.go:51`), which is also exported and usable alone (`jwks.go:45`). URL, TTL and issuer defaults are applied in `NewJWKSClient`, not `NewClient` (`jwks.go:46-54`). `RequireAccessToken` is a pointer so that unset means true (`auth.go:40-43`).

There is no interface over `Client`; both middleware configs take the concrete type, so a consumer cannot inject a fake validator:

> `Client *autom8yauth.Client` (`middleware/chi.go:28`, `middleware/gin.go:20`)

The other seam is the exported storage keys. A handler or guard test can skip the auth middleware and place `*UserClaims` directly, as this repo's tests do: `context.WithValue(r.Context(), ClaimsKey, claims)` (`middleware/chi_test.go:124`) or `c.Set(GinClaimsKey, claims)` (`middleware/gin_test.go:135`). The user-ID and business-ID getters read their own keys, not the claims (`middleware/chi.go:181`, `middleware/chi.go:188`, `middleware/gin.go:179`, `middleware/gin.go:190`), so set those too if the handler uses them.

## Request flow

1. The path is compared with `SkipPaths` by exact match (`middleware/chi.go:55`, `middleware/gin.go:46`). A skipped request carries no claims, so a `Require*` guard behind it answers 401 (`middleware/chi.go:85-88`, `middleware/gin.go:74-79`).
2. The header is split into scheme and token; the scheme is case-insensitive (`auth.go:109-116`).
3. The parser gets three options: RS256 only, issuer, mandatory expiry (`auth.go:80-82`). No audience option is passed:

> `jwt.WithValidMethods([]string{"RS256"}),` (`auth.go:80`)

4. `token_type` must be `access` unless disabled (`auth.go:94`).
5. Claims, user ID and business ID are stored (`middleware/chi.go:70-72`, `middleware/gin.go:61-63`).
6. `Require*` guards only read stored claims and never validate a token, so they must run after the auth middleware (`middleware/chi.go:80`, `middleware/gin.go:70`).

On failure `ErrorHandler` runs. Gin then aborts the chain itself (`middleware/gin.go:55-57`); Chi just does not call `next` (`middleware/chi.go:64-65`).

## The two adapters are parallel, not shared

Each guard and getter exists twice, the Gin one with a `Gin` suffix. Change both files together. They differ in:

- Storage. Gin uses `c.Set` and does not touch the request context (`middleware/gin.go:61-63`), so `GetUserClaims(c.Request.Context())` finds nothing; use `GetUserClaimsGin`.
- Key safety. Chi keys have an unexported type (`middleware/chi.go:12`), so another package's plain string key cannot collide. Gin keys are plain strings in the key space all Gin middleware shares; a later `c.Set` of the same name replaces the value, and a replaced claims value of another type reads as no claims (`middleware/gin.go:172`):

> `GinUserIDKey     = "user_id"` (`middleware/gin.go:13`)

- Error bodies. Gin serialises through `gin.H`; Chi concatenates JSON without escaping (`middleware/chi.go:92`, `middleware/chi.go:115`, `middleware/chi.go:196`).

## Error model

Failures are sentinels (`errors.go:7-40`), mostly wrapped in `ValidationError`, whose `Unwrap` makes `errors.Is` work (`errors.go:57-59`); compare with `errors.Is`, not `==`. `mapJWTError` runs typed checks first (`auth.go:135-149`), then substring matches on the message (`auth.go:154-164`):

> `if strings.Contains(errMsg, "kid") || strings.Contains(errMsg, "key") {` (`auth.go:162`)

- Issuer, algorithm and key-ID errors depend on the JWT library's wording; an upgrade can silently turn them into `ErrInvalidToken` (`auth.go:167`). Any other unmatched error that mentions "key" becomes `ErrUnknownKeyID`.
- The signature check precedes the algorithm check (`auth.go:143`, `auth.go:154`). If the library wraps a disallowed algorithm as a signature error, callers get `ErrInvalidSignature` (UNVERIFIED; the test feeds a synthetic error, `auth_test.go:150-152`).
- `ErrTokenRevoked` and `ErrPermissionDenied` (`errors.go:27`, `errors.go:33`) are never returned: there is no revocation check, and guards write 403 directly.

## JWKS lifecycle: names promise more than the code does

Fetching, caching and refresh are delegated to `keyfunc`, which receives only a context and the URL:

> `kf, err := keyfunc.NewDefaultCtx(ctx, []string{cfg.JWKSURL})` (`jwks.go:60`)

- `CacheTTL` has no effect: stored (`jwks.go:68`), never read. The README's 5-minute TTL (`README.md:402`) is not set by this code.
- `Close` only takes a lock (`jwks.go:87-91`), and the context is an uncancellable `context.Background()` (`jwks.go:56`). Whether a goroutine outlives the client is UNVERIFIED.
- `Refresh` swaps the whole `keyfunc` under the write lock (`jwks.go:95-107`). Nothing in the repo calls it and `Client` does not expose it, so refresh on an unknown key ID (`README.md:404`) rests on the library (UNVERIFIED). It passes on the caller's context (`jwks.go:100`), so a short-lived one may affect later refreshes (UNVERIFIED).
