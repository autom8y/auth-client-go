---
domain: api
generated_at: "2026-12-26T12:09:33Z"
expires_after: "7d"
source_scope:
  - "./**/*.go"
  - "./go.mod"
generator: theoros
source_hash: "gitidx-v1:0de6867d0ee8200ee6783dffa9bd5a994913096b9d2ddfc9dc591116e9b63537"
source_commit: "6f6f3f1328cb18d205bbca4009798ada2ec75b65"
evidence_hash: "gitidx-v1:53c414f63caf412aaa68db6e3f0eac8c3eded1bea1277596f9caf518376c60bd"
anchor_source: "stamp-pin"
stamp: {pin_id: "0cf2855abb0c145f", pin_commit: "6f6f3f1328cb18d205bbca4009798ada2ec75b65", body_sha256: "c23d65f94c2011c0a33253ef57251a11a335bbb23e3c915bed093520350e363c"}
confidence: 0.5
format_version: "1.0"
update_mode: "full"
incremental_cycle: 0
max_incremental_cycles: 3
---

# API Surface

This module is a library. It serves no routes and ships no OpenAPI or proto spec; non-test code registers no handlers and starts no server. Its API is the exported Go surface: a token validator (root package) plus Chi/`net/http` and Gin middleware that consumers mount on their own routes. The HTTP contract below is what those consumers inherit.

## Validation flow

The middleware reads `Authorization`, calls `ValidateTokenFromHeader`, then `ValidateToken` (`middleware/chi.go:61-62`, `middleware/gin.go:52-53`, `auth.go:104-118`).

- The scheme match is case-insensitive: `if !strings.EqualFold(parts[0], "bearer") {` (`auth.go:114`).
- Three checks are always passed to the parser (`auth.go:80-82`): `jwt.WithValidMethods([]string{"RS256"})`, the issuer, and a required `exp`. An empty `Issuer` becomes `auth.api.autom8y.io` (`jwks.go:52-54`), so leaving it blank does not turn the issuer check off.
- `token_type` must be `access` unless `RequireAccessToken` points to `false`; it is a `*bool`, and nil means true (`auth.go:40-43`, `auth.go:94-97`).
- No audience option is passed and there is no revocation lookup (`auth.go:76-83`).

Custom claims use snake_case JSON names, for example `json:"business_id"` (`claims.go:11-26`). The user ID is the `sub` claim and the token ID is `jti` (`claims.go:30-37`).

## Middleware contract

- Each request is public or authenticated by path alone. `SkipPaths` is an exact lookup with no prefix or method matching: `if skipSet[r.URL.Path] {` (`middleware/chi.go:55`, `middleware/gin.go:46`).
- A skipped path carries no claims, so a `Require*` guard on it answers 401, not 403 (`middleware/chi.go:84-88`, `middleware/gin.go:73-79`).
- Guards must be mounted after the authentication middleware: `// Must be used after the Chi authentication middleware.` (`middleware/chi.go:80`).
- There are guards for one permission, one role, any permission and all permissions. There is no any-role or all-roles guard, although the claims type has `HasAnyRole` and `HasAllRoles` (`claims.go:80-97`).
- The Chi and Gin halves do not share storage. Chi puts values in the request context under a private key type, `type contextKey string` (`middleware/chi.go:12`, `middleware/chi.go:69-74`); Gin uses plain string keys on `gin.Context` (`middleware/gin.go:11-15`, `middleware/gin.go:61-63`). Use the `*Gin` getters and guards with Gin.
- `Chi` depends only on `net/http` types: `func Chi(cfg ChiConfig) func(next http.Handler) http.Handler {` (`middleware/chi.go:40`).

## Error responses

| Case | Status | Body |
|---|---|---|
| Any validation failure, default handler | 401 | `error` = `unauthorized`, `message` = the error text (`middleware/chi.go:193-197`, `middleware/gin.go:199-204`) |
| Guard finds no claims | 401 | `error` only (`middleware/chi.go:86`, `middleware/gin.go:75-77`) |
| Guard refuses | 403 | `error` = `forbidden`, plus `message` (`middleware/chi.go:91-93`, `middleware/gin.go:82-85`) |

- `ErrorHandler` replaces only the first row; the guards write their own responses.
- The Chi default handler builds JSON by concatenation: `"message":"` + err.Error() + `"}` (`middleware/chi.go:196`). Error text containing a quote would produce invalid JSON, and unmapped parser errors are passed through as text (`auth.go:162-167`). Gin serializes the value instead.
- The Chi guards send their JSON through `http.Error` (`middleware/chi.go:91`), which sets a plain-text content type (standard-library behaviour, not asserted by the tests here). Only the default handler sets `application/json` (`middleware/chi.go:194`).

## Go error contract

Match with `errors.Is`; `ValidationError` unwraps to a sentinel (`errors.go:57-59`). Points the sentinel list does not show:

- `ErrTokenRevoked` and `ErrPermissionDenied` are declared (`errors.go:27`, `errors.go:33`) but no non-test code returns them. Guard refusals are HTTP responses only.
- Bad algorithm, issuer and key ID are recognised by searching the parser's message, for example `if strings.Contains(errMsg, "signing method") {` (`auth.go:154-164`). A change in the JWT library's wording can therefore change which sentinel callers see.
- The signature check comes before that search (`auth.go:143-145`), so any wrong-algorithm error that also wraps the library's signature error becomes `ErrInvalidSignature`. The tests cover the algorithm mapping only with a hand-made error, `errors.New("invalid signing method")` (`auth_test.go:151`); what the real parser yields is UNVERIFIED.

## Outbound dependency: the JWKS endpoint

The only outbound call is fetching keys from `JWKSURL`, by default `https://auth.api.autom8y.io/.well-known/jwks.json` (`jwks.go:14`). It is set through `Config`; the module reads no environment variables.

- `CacheTTL` has no effect. It is defaulted and stored, `cacheTTL: cfg.CacheTTL,` (`jwks.go:68`), but never read or passed to the key library, which is given only a context and the URL (`jwks.go:60`). The 5-minute refresh promised at `README.md:402` is not implemented by this code; the actual interval is the library's default (UNVERIFIED).
- `Close` releases nothing. Its body is a lock and the comment `// keyfunc v3 handles cleanup automatically` (`jwks.go:87-91`), while the key client is built on `context.Background()` (`jwks.go:56`), which is never cancelled.
- `JWKSClient.Refresh` has no caller in the module, and `Client` keeps its JWKS client in an unexported field (`auth.go:33`), so `Client` users cannot force a refresh. The refresh on unknown key ID claimed at `README.md:404` would have to come from the key library (UNVERIFIED).
- `Refresh` builds the replacement key client on the caller's context: `keyfunc.NewDefaultCtx(ctx, []string{c.jwksURL})` (`jwks.go:100`). Check the effect of a short-lived context before using it.

## Documentation trust

With no spec, the code is the authority. `README.md` matches the exported names and signatures but overstates caching (above) and lists both never-returned sentinels as available (`README.md:329`, `README.md:331`). Its title is `# autom8y-auth-go` (`README.md:1`), while the import path is `github.com/autom8y/auth-client-go` (`go.mod:1`) and the package name is `autom8yauth` (`auth.go:1`).
