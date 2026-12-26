---
domain: architecture
generated_at: "2026-12-26T12:09:34Z"
expires_after: "7d"
source_scope:
  - "./**/*.go"
  - "./go.mod"
generator: theoros
source_hash: "gitidx-v1:0de6867d0ee8200ee6783dffa9bd5a994913096b9d2ddfc9dc591116e9b63537"
source_commit: "6f6f3f1328cb18d205bbca4009798ada2ec75b65"
evidence_hash: "gitidx-v1:1124b9617c02e08411e40dec149ab7c21bf5595eb3d47c402d841edde65f8fc1"
anchor_source: "stamp-pin"
stamp: {pin_id: "006eb87183cf1bef", pin_commit: "6f6f3f1328cb18d205bbca4009798ada2ec75b65", body_sha256: "bcc01f0448b09fab480f6c9e78afc2170d908a5d3cf7bb2898bd64d088739cf3"}
confidence: 0.5
format_version: "1.0"
update_mode: "full"
incremental_cycle: 0
max_incremental_cycles: 3
---

# Architecture

Go library (no `main`, no CLI) that validates auth-service JWTs against a remote JWKS and exposes the claims to HTTP handlers. Points marked UNVERIFIED depend on third-party code that was not read.

## Packages and import direction

Two packages, one direction: `middleware` imports the root package, never the reverse (`middleware/chi.go:8`, `middleware/gin.go:6`).

- Root package: the import path ends in `auth-client-go` but the package name is `autom8yauth` (`go.mod:1`, `errors.go:2`), so callers alias it. The README title uses a third name, `autom8y-auth-go` (`README.md:1`). The root package has no HTTP-framework dependency (`auth.go:3-10`, `jwks.go:3-11`).
- `middleware`: holds both framework adapters in one package, so importing it for Chi also compiles against Gin (`middleware/gin.go:7`). "Chi" is only a name: `middleware/chi.go:4-9` imports nothing from chi, `go.mod` does not require it, and the adapter is plain `net/http`:

> `func Chi(cfg ChiConfig) func(next http.Handler) http.Handler {` (`middleware/chi.go:40`)

It therefore fits any router that takes standard `net/http` middleware.

## Entry points

`NewClient` is the intended constructor (`auth.go:38`); it builds a `JWKSClient` (`auth.go:51`), which is also exported and usable alone (`jwks.go:45`). Defaults for URL, TTL and issuer are applied in `NewJWKSClient`, not `NewClient` (`jwks.go:46-54`). `RequireAccessToken` is a pointer so that unset can mean true:

> `requireAccessToken := true` (`auth.go:40`)

Per request, callers use `Chi`/`Gin`, or call `ValidateTokenFromHeader` / `ValidateToken` directly (`auth.go:104`, `auth.go:68`). There is no interface over `Client`: both middleware configs take the concrete `*autom8yauth.Client` (`middleware/chi.go:28`, `middleware/gin.go:20`), so a consumer cannot substitute a fake validator.

## Request flow

1. The path is compared with `SkipPaths` by exact match (`middleware/chi.go:55`, `middleware/gin.go:46`). A skipped request carries no claims, so a `Require*` guard behind it answers 401 (`middleware/chi.go:85-88`, `middleware/gin.go:74-79`).
2. The header is split into scheme and token; the scheme is case-insensitive (`auth.go:109-116`).
3. The token is parsed with three enforced options: the RS256-only method list, issuer, and a mandatory expiry (`auth.go:80-82`):

> `jwt.WithValidMethods([]string{"RS256"}),` (`auth.go:80`)

4. `token_type` must be `access` unless disabled (`auth.go:94`). No audience option is passed (`auth.go:76-83`).
5. Claims, user ID and business ID are stored for handlers (`middleware/chi.go:70-72`, `middleware/gin.go:61-63`).
6. `Require*` guards read the stored claims; they never validate a token, so they must run after the auth middleware (`middleware/chi.go:80`, `middleware/gin.go:70`).

On failure the auth middleware calls `ErrorHandler`. The Gin adapter aborts the chain itself afterwards (`middleware/gin.go:55-57`); the Chi adapter simply does not call `next` (`middleware/chi.go:64-65`).

## The two adapters are parallel, not shared

Each guard and getter exists twice, the Gin one with a `Gin` suffix. Change both files together. They differ in two ways:

- Storage. Chi writes to the request context under a private key type (`middleware/chi.go:12`); Gin writes plain string keys with `c.Set` and does not update the request context (`middleware/gin.go:61-63`). `GetUserClaims(c.Request.Context())` therefore does not find what the Gin adapter stored; use `GetUserClaimsGin`.
- Error bodies. Gin serialises through `gin.H`. Chi concatenates strings into JSON without escaping, both in the default handler and in the single-permission and single-role guards:

> ``w.Write([]byte(`{"error":"unauthorized","message":"` + err.Error() + `"}`))`` (`middleware/chi.go:196`)

The Chi guards also send their JSON through `http.Error` (`middleware/chi.go:91-93`), which sets a `text/plain` content type.

## Error model

Failures are sentinels (`errors.go:7-40`), usually wrapped in `ValidationError`, whose `Unwrap` makes `errors.Is` work (`errors.go:57-59`). `ErrMissingToken` is returned bare (`auth.go:70`, `auth.go:106`). `mapJWTError` translates library errors in a fixed order: typed checks first (`auth.go:135-149`), then substring matches on the message (`auth.go:154-164`):

> `if strings.Contains(errMsg, "kid") || strings.Contains(errMsg, "key") {` (`auth.go:162`)

Consequences:

- Issuer, algorithm and key-ID errors depend on the wording of the JWT library's messages; an upgrade can silently turn them into `ErrInvalidToken` (`auth.go:167`).
- The substring `key` is broad: any other unmatched error that mentions a key is reported as `ErrUnknownKeyID`.
- The signature check precedes the algorithm check (`auth.go:143`, `auth.go:154`). If the library wraps a disallowed algorithm as a signature error, callers get `ErrInvalidSignature`, not `ErrInvalidAlgorithm` (UNVERIFIED; the test feeds a synthetic unwrapped error, `auth_test.go:150-152`).
- `ErrTokenRevoked` and `ErrPermissionDenied` are declared (`errors.go:27`, `errors.go:33`) but no non-test code returns them. There is no revocation check, and guards write 403 directly.

## JWKS lifecycle: names promise more than the code does

`JWKSClient` delegates fetching, caching and refresh to `keyfunc` (`jwks.go:58-60`). Read these before relying on the configuration:

- `CacheTTL` has no effect. It is defaulted and stored (`jwks.go:49-51`, `jwks.go:68`) but never read or passed on; the constructor call takes only a context and the URL:

> `kf, err := keyfunc.NewDefaultCtx(ctx, []string{cfg.JWKSURL})` (`jwks.go:60`)

  The README's 5-minute TTL (`README.md:402`) is therefore not set by this code; the real interval is the library's.
- `Close` releases nothing. Its body only takes a lock (`jwks.go:87-91`), and the context given to `keyfunc` is an uncancellable `context.Background()` (`jwks.go:56`). Whether a background goroutine outlives the client is UNVERIFIED.
- `Refresh` replaces the whole `keyfunc` under the write lock (`jwks.go:95-107`), which is what the `RWMutex` protects. Nothing in the repo calls it and `Client` does not expose it, so refresh on an unknown key ID (`README.md:404`) rests entirely on the library (UNVERIFIED). It also hands the caller's context to the new `keyfunc` (`jwks.go:100`), so a short-lived request context may affect later refreshes (UNVERIFIED).

## Build constraint

> `go 1.22` (`go.mod:3`)

CI also lists Go 1.21 in its test matrix (`.github/workflows/test.yml:17`), below the version the module declares.
