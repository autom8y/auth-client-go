---
domain: conventions
generated_at: "2026-12-26T12:09:45Z"
expires_after: "7d"
source_scope:
  - "./**/*.go"
  - "./go.mod"
generator: theoros
source_hash: "gitidx-v1:0de6867d0ee8200ee6783dffa9bd5a994913096b9d2ddfc9dc591116e9b63537"
source_commit: "6f6f3f1328cb18d205bbca4009798ada2ec75b65"
evidence_hash: "gitidx-v1:cd0651a1adcd8152b7034b2ea92c13d29af90ca8f32acee06456f5cdd0c32c7d"
anchor_source: "stamp-pin"
stamp: {pin_id: "857fd648cc65afa3", pin_commit: "6f6f3f1328cb18d205bbca4009798ada2ec75b65", body_sha256: "78ce167050c8a23cb7ac5c1f486bd30e2a7c11b65d689676c45912b78d84d661"}
confidence: 0.5
format_version: "1.0"
update_mode: "full"
incremental_cycle: 0
max_incremental_cycles: 3
---

# Conventions

Go library with two packages: `autom8yauth` at the root and `middleware`. Test conventions belong to the test-coverage domain.

## Error handling

- **Failure categories are sentinels in one `var` block**, `Err*`, each with a doc comment (`errors.go:7-40`). Add a new one there and to the hand-kept list in `errors_test.go:54-66`, which rejects duplicate messages.
- **Validation failures wrap a sentinel in `ValidationError`.** Use the constructor with a short lower-case message: `return nil, NewValidationError(ErrInvalidToken, "invalid authorization header format")` (`auth.go:111`). `Error()` prints message, then sentinel (`errors.go:49-54`); `Unwrap()` keeps `errors.Is` working (`errors.go:57-59`). Return a bare sentinel when there is nothing to add (`auth.go:70`, `auth.go:90`).
- **Setup failures use `fmt.Errorf`, not `ValidationError`.** JWKS code wraps the sentinel and flattens the cause: `fmt.Errorf("%w: %v", ErrJWKSFetch, err)` (`jwks.go:62`, `jwks.go:102`). Callers can match `ErrJWKSFetch` but not the underlying error. `NewClient` adds a second `%w` layer (`auth.go:53`).
- **jwt library errors go through `mapJWTError`** (`auth.go:129-168`), called at `auth.go:86`. Typed `errors.Is` checks come first, then substring matches on the message. Order decides the result:
  - A token whose algorithm is known but not RS256 maps to `ErrInvalidSignature`, not `ErrInvalidAlgorithm`. The pinned library (`go.mod:8`) reports "signing method ... is invalid" wrapped in `ErrTokenSignatureInvalid`, so `auth.go:143` matches before `strings.Contains(errMsg, "signing method")` at `auth.go:154`. The `ErrInvalidAlgorithm` test passes only because it feeds in a plain error (`auth_test.go:152`).
  - The `"key"` substring test (`auth.go:162`) is broad: any otherwise unmatched message containing "key" becomes `ErrUnknownKeyID`.
- **HTTP boundary.** Authentication failures go to the configurable `ErrorHandler`; the default is a 401 JSON body that includes `err.Error()` (`middleware/chi.go:193-197`, `middleware/gin.go:199-204`). `Require*` middleware bypasses that handler and writes its own response: 401 without claims, 403 when the check fails (`middleware/chi.go:85-95`, `middleware/gin.go:74-87`).
- **Chi JSON bodies are built by string concatenation, without escaping** (`middleware/chi.go:92`, `middleware/chi.go:196`). The `Require*` ones use `http.Error`, which sets a plain-text content type. Gin uses `gin.H` (`middleware/gin.go:82-85`).
- `ErrTokenRevoked` and `ErrPermissionDenied` are exported (`errors.go:27`, `errors.go:33`) but no non-test code returns them. In particular, a 403 from `Require*` does not carry `ErrPermissionDenied`.

## File organization

- Root files split by concern: `errors.go` holds sentinels and `ValidationError`, `claims.go` the payload type and its predicates, `jwks.go` key fetching, `auth.go` the public `Client`. Constants sit beside their use, not in a shared file: `const DefaultCacheTTL = 5 * time.Minute` (`jwks.go:17`).
- `middleware/` has one file per framework, each holding config, constructor, `Require*`, context getters and default error handler in that order (`middleware/chi.go:25-197`, `middleware/gin.go:17-204`). Put another framework in its own file.
- The root package does not import a web framework; `middleware` imports the root under an explicit alias: `autom8yauth "github.com/autom8y/auth-client-go"` (`middleware/chi.go:8`).
- The package doc comment lives in one file per package (`errors.go:1`, `middleware/chi.go:1`). There is no `internal/`, `cmd/` or generated code; every exported name is public API.

## Idioms

- **Config structs passed by value, no functional options.** Zero values mean "use the default", and each field comment states it (`auth.go:13-29`, `jwks.go:46-54`). A boolean that defaults to true is a pointer so that unset differs from false: `RequireAccessToken *bool` (`auth.go:28`).
- **`CacheTTL` currently has no effect.** It is defaulted and stored (`jwks.go:49-51`, `jwks.go:68`) but never read; the key set is built with `keyfunc.NewDefaultCtx(ctx, []string{cfg.JWKSURL})` (`jwks.go:60`). `Close` only takes the lock (`jwks.go:87-91`).
- **Chi and Gin are kept in parity by hand.** A `Require*` check or context getter added to one has a twin in the other (`middleware/chi.go:81`, `middleware/gin.go:71`). Decision logic belongs in `UserClaims` predicates that both call (`claims.go:40-97`).
- **Context getters never fail.** They return nil or an empty string when the value is absent: `claims, _ := ctx.Value(ClaimsKey).(*autom8yauth.UserClaims)` (`middleware/chi.go:174`).
- `SkipPaths` is an exact match on the URL path, with no prefixes or patterns (`middleware/chi.go:42-55`).
- Domain terms: "business" is the tenant (`claims.go:13-14`); the user ID is the JWT subject (`claims.go:30-32`); `token_type` separates access from refresh tokens (`claims.go:25-26`).

## Naming

- **The Chi / `net/http` form is unsuffixed; Gin functions end in `Gin`:** `func RequirePermissionGin(permission string) gin.HandlerFunc` (`middleware/gin.go:71`). Gin constants and types take a prefix instead: `GinClaimsKey`, `GinConfig` (`middleware/gin.go:12`, `middleware/gin.go:18`).
- Chi context keys use the unexported type `contextKey` (`middleware/chi.go:12`); Gin keys are plain strings with the same values (`middleware/gin.go:12-14`).
- Accessors carry a `Get` prefix, contrary to usual Go style: `GetUserID`, `GetJTI`, `GetIssuer` (`claims.go:30`, `claims.go:35`, `jwks.go:81`). `Keyfunc()` is the exception (`jwks.go:74`).
- Initialisms stay upper case (`JWKSURL`, `BusinessID`, `GetJTI`), and JSON tags are snake_case: `json:"business_id"` (`claims.go:14`).
- Import path, package name and README title differ: `auth-client-go` (`go.mod:1`), `autom8yauth` (`auth.go:1`), `autom8y-auth-go` (`README.md:1`). The first two are the ones code uses.
