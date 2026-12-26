---
domain: conventions
generated_at: "2026-12-26T12:32:04Z"
expires_after: "7d"
source_scope:
  - "./**/*.go"
  - "./go.mod"
generator: theoros
source_hash: "gitidx-v1:0de6867d0ee8200ee6783dffa9bd5a994913096b9d2ddfc9dc591116e9b63537"
source_commit: "702fc61759b47cf1cb9aca779f06cbf489c477af"
evidence_hash: "gitidx-v1:5c30acff9079bcb9d1d20b354f42653246d459740c216a574e51f1dc35e1baa9"
anchor_source: "stamp-pin"
stamp: {pin_id: "568e2a2e2c056ff7", pin_commit: "702fc61759b47cf1cb9aca779f06cbf489c477af", body_sha256: "afe7a12fa97bf2fdd42f46f4866c6f5a8a619a3561e96bca3fa1f4b4b634e893"}
confidence: 0.5
format_version: "1.0"
update_mode: "full"
incremental_cycle: 0
max_incremental_cycles: 3
---

# Conventions

Go library with two packages: `autom8yauth` at the root and `middleware`. Test conventions belong to the test-coverage domain.

## Error handling

- **Failure categories are `Err*` sentinels in one `var` block** (`errors.go:7-40`). Add a new one there and to the hand-kept list in `errors_test.go:54-66`, which rejects duplicate messages.
- **Validation failures wrap a sentinel in `ValidationError`**, with a short lower-case message: `return nil, NewValidationError(ErrInvalidToken, "invalid authorization header format")` (`auth.go:111`). `Unwrap()` keeps `errors.Is` working (`errors.go:57-59`). Return the bare sentinel when there is nothing to add (`auth.go:70`, `auth.go:90`).
- **Setup failures use `fmt.Errorf`.** JWKS code wraps the sentinel and flattens the cause: `fmt.Errorf("%w: %v", ErrJWKSFetch, err)` (`jwks.go:62`, `jwks.go:102`), so callers can match `ErrJWKSFetch` but not the underlying error. `NewClient` adds a second `%w` layer (`auth.go:53`).
- **jwt library errors go through `mapJWTError`** (`auth.go:129-168`): typed `errors.Is` checks first, then substring matches on the message. Order decides the result:
  - A known algorithm other than RS256 maps to `ErrInvalidSignature`, not `ErrInvalidAlgorithm`: the pinned library (`go.mod:8`) wraps that failure in `ErrTokenSignatureInvalid`, so `auth.go:143` matches before `auth.go:154`. The `ErrInvalidAlgorithm` test feeds in a plain error (`auth_test.go:151`) and does not show this.
  - The `"key"` match (`auth.go:162`) is broad: any otherwise unmatched message containing "key" becomes `ErrUnknownKeyID`.
- **HTTP boundary.** Authentication failures go to the configurable `ErrorHandler`; the default is a 401 JSON body that includes `err.Error()` (`middleware/chi.go:193-197`, `middleware/gin.go:199-204`). `Require*` middleware bypasses that handler: 401 without claims, 403 when the check fails (`middleware/chi.go:85-95`, `middleware/gin.go:74-87`).
- Chi JSON bodies are concatenated strings, without escaping (`middleware/chi.go:92`, `middleware/chi.go:196`); the `Require*` ones use `http.Error`, which sets a plain-text content type. Gin uses `gin.H`.
- `ErrTokenRevoked` and `ErrPermissionDenied` (`errors.go:27`, `errors.go:33`) are exported, but no non-test code returns them, not even the 403 path.

## File organization

- Root files split by concern; constants sit beside their use: `const DefaultCacheTTL = 5 * time.Minute` (`jwks.go:17`).
- `middleware/` has one file per framework, each ordered config, constructor, `Require*`, context getters, default error handler (`middleware/chi.go:25-197`, `middleware/gin.go:17-204`). Put another framework in its own file.
- The root package imports no web framework; `middleware` imports the root as `autom8yauth "github.com/autom8y/auth-client-go"` (`middleware/chi.go:8`).
- There is no `internal/`, `cmd/` or generated code: every exported name is public API.
- No lint config or task runner file is tracked. The style gate is the CI lint job, golangci-lint at `version: latest` (`.github/workflows/test.yml:50-53`), so its rules can change without a change here. CI also holds the test and build commands (`.github/workflows/test.yml:31`, `.github/workflows/test.yml:66`).

## Idioms

- **Config structs passed by value, no functional options.** Zero values mean "use the default" (`jwks.go:46-54`). A boolean that defaults to true is a pointer, so unset differs from false: `RequireAccessToken *bool` (`auth.go:28`).
- **`CacheTTL` has no effect.** It is defaulted and stored (`jwks.go:49-51`, `jwks.go:68`) but never read or passed to the key set (`jwks.go:60`).
- **Chi and Gin are kept in parity by hand.** A `Require*` check or getter added to one needs a twin in the other (`middleware/chi.go:81`, `middleware/gin.go:71`). Decision logic belongs in the `UserClaims` predicates both call (`claims.go:40-97`).
- **Permissions and roles are opaque strings** compared by exact, case-sensitive equality, `if p == permission` (`claims.go:42`, `claims.go:52`), with no wildcard or hierarchy. The `resource:action` form is only an example convention (`README.md:171`, `claims_test.go:35`); nothing enforces it. The README prefers permission checks over role checks (`README.md:378`).
- **Empty argument lists:** `HasAll*` returns true and `HasAny*` false. Tests pin both (`claims_test.go:96`, `claims_test.go:205-212`), so `RequireAllPermissions()` with no arguments admits any authenticated user (`middleware/chi.go:159`).
- **Context getters never fail**; an absent value gives nil or an empty string (`middleware/chi.go:173-190`).
- `SkipPaths` matches the exact URL path, with no prefixes or patterns (`middleware/chi.go:55`).
- Domain terms: "business" is the tenant (`claims.go:13-14`); the user ID is the JWT subject (`claims.go:30-32`).

## Naming

- **The Chi / `net/http` form is unsuffixed; Gin functions end in `Gin`:** `func RequirePermissionGin(permission string) gin.HandlerFunc` (`middleware/gin.go:71`). Gin constants and types take a prefix instead: `GinClaimsKey`, `GinConfig` (`middleware/gin.go:12`, `middleware/gin.go:18`).
- Chi context keys use the unexported type `contextKey` (`middleware/chi.go:12`); Gin keys are plain strings with the same values (`middleware/gin.go:12-14`).
- Accessors carry a `Get` prefix, contrary to usual Go style (`claims.go:30`, `claims.go:35`, `jwks.go:81`). `Keyfunc()` is the exception (`jwks.go:74`).
- Import path, package name and README title differ: `auth-client-go` (`go.mod:1`), `autom8yauth` (`auth.go:1`), `autom8y-auth-go` (`README.md:1`). Code uses the first two.
