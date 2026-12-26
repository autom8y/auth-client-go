---
domain: api
generated_at: "2026-12-26T12:32:21Z"
expires_after: "7d"
source_scope:
  - "./**/*.go"
  - "./go.mod"
generator: theoros
source_hash: "gitidx-v1:0de6867d0ee8200ee6783dffa9bd5a994913096b9d2ddfc9dc591116e9b63537"
source_commit: "702fc61759b47cf1cb9aca779f06cbf489c477af"
evidence_hash: "gitidx-v1:d5bbcafed2f3e476cf3e60ad4dd8897817e18026d4342eae67244abf72bd9730"
anchor_source: "stamp-pin"
stamp: {pin_id: "6a480ac7d7c3ed49", pin_commit: "702fc61759b47cf1cb9aca779f06cbf489c477af", body_sha256: "a6789deffb54b20ca6cb9c54dcb110ec06a68166f1c545325d5582188a717199"}
confidence: 0.5
format_version: "1.0"
update_mode: "full"
incremental_cycle: 0
max_incremental_cycles: 3
---

# API Surface

A library: no routes, no OpenAPI or proto spec, no server. Its API is the exported Go surface, a token validator (root package) plus Chi/`net/http` and Gin middleware (`middleware/`). Consumers inherit the HTTP contract below.

## Token validation

- The parser gets three options: `jwt.WithValidMethods([]string{"RS256"})`, the issuer, and a required `exp` (`auth.go:80-82`). No audience or leeway option is passed, `Config` has no field for either (`auth.go:13-29`), and there is no revocation lookup.
- An empty `Issuer` becomes `auth.api.autom8y.io` (`jwks.go:52-54`); leaving it blank does not turn the check off.
- `token_type` must be `access` unless `RequireAccessToken` points to `false`; nil means true (`auth.go:40-43`, `auth.go:94-97`).
- The header splits on the first space only: `strings.SplitN(authHeader, " ", 2)` (`auth.go:109`). A second space becomes part of the token. No space, or a scheme other than case-insensitive `bearer`, gives `ErrInvalidToken` (`auth.go:110-116`); a scheme followed by an empty token gives `ErrMissingToken` (`auth.go:69-71`).

## Token payload

`UserClaims` is "the JWT payload from the autom8y auth service" (`claims.go:5`): the registered claims plus `email`, `business_id`, `business_name` (the only `omitempty`), `roles`, `permissions` and `token_type` (`claims.go:7-27`). User ID is `sub`, token ID is `jti` (`claims.go:30-37`).

- Only `token_type` is checked among the custom claims (`auth.go:93-99`). A token without `email` or `business_id` passes with empty strings.
- Nil `roles` or `permissions` make the single-value checks false (`claims_test.go:215-229`). The `HasAll*` methods return true when called with no arguments (`claims.go:70-77`, `claims.go:90-97`), so `RequireAllPermissions()` with an empty list admits any authenticated token.

## Middleware contract

- Public or authenticated is decided by exact path alone, with no prefix or method matching: `if skipSet[r.URL.Path] {` (`middleware/chi.go:55`, `middleware/gin.go:46`).
- Mount guards after the authentication middleware. Without claims, including on a skipped path, a guard answers 401, not 403 (`middleware/chi.go:84-88`, `middleware/gin.go:73-79`).
- There is no any-role or all-roles guard, although the claims type has both predicates (`claims.go:80-97`).
- Chi and Gin do not share storage. Chi uses the request context under `type contextKey string` (`middleware/chi.go:12`, `middleware/chi.go:69-74`); Gin uses string keys on `gin.Context` (`middleware/gin.go:11-15`, `middleware/gin.go:61-63`). Use the `*Gin` getters and guards with Gin.
- A custom `ErrorHandler` shapes the response but cannot let the request through (`middleware/chi.go:63-66`, `middleware/gin.go:54-58`).

## Error responses

| Case | Status | JSON fields |
|---|---|---|
| Validation failure, default handler | 401 | `error`, `message` = error text (`middleware/chi.go:193-197`, `middleware/gin.go:199-204`) |
| Guard finds no claims | 401 | `error` only (`middleware/chi.go:86`, `middleware/gin.go:75-77`) |
| Guard refuses | 403 | `error`, `message` (`middleware/chi.go:91-93`, `middleware/gin.go:82-85`) |

- `ErrorHandler` replaces only the first row. No response sets `WWW-Authenticate`.
- Chi's default handler concatenates JSON: `"message":"` + err.Error() + `"}` (`middleware/chi.go:196`). Unmapped parser text passes through (`auth.go:162-167`), so a quote in it breaks the JSON. Gin serializes the value.
- Chi guards use `http.Error` (`middleware/chi.go:91`), which sets a plain-text content type (standard-library behaviour, not tested here).

## Go error contract

Match with `errors.Is`; `ValidationError` unwraps to a sentinel (`errors.go:57-59`).

- `ErrTokenRevoked` and `ErrPermissionDenied` are declared (`errors.go:27`, `errors.go:33`) but never returned.
- `ErrJWKSFetch` comes only from client construction and `Refresh` (`jwks.go:62`, `jwks.go:102`), not from token validation.
- A not-yet-valid token has no sentinel: it is `ErrInvalidToken` with "token is not valid yet" (`auth.go:147-149`).
- Algorithm, issuer and key-ID errors are recognised by message text, e.g. `strings.Contains(errMsg, "signing method")` (`auth.go:154-164`), so JWT library wording affects the sentinel.
- The signature check runs first (`auth.go:143-145`). Whether a real wrong-algorithm token reaches `ErrInvalidAlgorithm` is UNVERIFIED; the test uses a hand-made error (`auth_test.go:151`).

## Outbound dependency: JWKS

The only outbound call fetches keys from `JWKSURL`, by default `https://auth.api.autom8y.io/.well-known/jwks.json` (`jwks.go:14`). It is set through `Config`, not the environment.

- `CacheTTL` has no effect: it is stored (`cacheTTL: cfg.CacheTTL,`, `jwks.go:68`) but never passed to the key library (`jwks.go:60`). The real refresh interval is UNVERIFIED.
- `Close` releases nothing (`jwks.go:87-91`); the key client is built on `context.Background()` (`jwks.go:56`).
- `Client` users cannot force a refresh: the JWKS client is unexported (`auth.go:33`) and nothing in the module calls `Refresh`.
- `Refresh` ties the new key client to the caller's context (`jwks.go:100`); check the effect of a short-lived one first.

## Documentation trust

The code is the authority. `README.md` promises "Default TTL: 5 minutes" (`README.md:402`), which this code does not implement, and refresh on unknown key ID (`README.md:404`), which only the key library could provide (UNVERIFIED). It also lists both never-returned sentinels (`README.md:329`, `README.md:331`). The import path is `github.com/autom8y/auth-client-go` (`go.mod:1`), the package name `autom8yauth` (`auth.go:1`).
