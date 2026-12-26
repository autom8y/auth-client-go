---
domain: test-coverage
generated_at: "2026-12-26T12:31:59Z"
expires_after: "7d"
source_scope:
  - "./**/*.go"
  - "./go.mod"
generator: theoros
confidence: 0.5
format_version: "1.0"
update_mode: "full"
incremental_cycle: 0
max_incremental_cycles: 3
source_hash: "gitidx-v1:0de6867d0ee8200ee6783dffa9bd5a994913096b9d2ddfc9dc591116e9b63537"
source_commit: "702fc61759b47cf1cb9aca779f06cbf489c477af"
evidence_hash: "gitidx-v1:096e47e5d9b6900278f01b9ce47f7600823cec629bbbc9e69b7b48547c0c27d1"
anchor_source: "stamp-pin"
stamp: {pin_id: "8e429da8d72817da", pin_commit: "702fc61759b47cf1cb9aca779f06cbf489c477af", body_sha256: "583a3189a83b3a9912b069bcc04e6ccf387f86a1bb2d2be7961f7706d7da1f97"}
---

# Test Coverage

## State of the suite

Two Go packages, both with internal (same-package) unit tests. Only the root package's tests run.

- **`middleware` tests do not build.** Both files import `autom8yauth "github.com/autom8y/autom8y-auth-go"` (`middleware/chi_test.go:9`, `middleware/gin_test.go:8`), but the module is `module github.com/autom8y/auth-client-go` (`go.mod:1`). `go test -cover ./...` reports `middleware [setup failed]` and exits 1. Until both imports are corrected, no middleware test counts as coverage.
- **The root package passes at 57.8% of statements** (same command).
- CI runs on push and pull request to `main` only (`.github/workflows/test.yml:3-7`). Its test job runs `go test -v -race -coverprofile=coverage.out ./...` (`.github/workflows/test.yml:31`). The build job's `go build -v ./...` (`.github/workflows/test.yml:66`) skips test files, so it cannot see the broken imports. No coverage threshold is set, and a failed upload is ignored: `fail_ci_if_error: false` (`.github/workflows/test.yml:38`).
- There are no integration tests, build tags, `TestMain`, `testdata/`, fuzz tests or benchmarks. No test contacts a JWKS endpoint, real or fake.

## Gaps, highest risk first

1. **The middleware suite is not running** (above). Fix the imports before adding tests there.
2. **No test passes a non-empty token to `ValidateToken`.** Everything from `token, err := jwt.ParseWithClaims(` (`auth.go:76`) to the successful return (`auth.go:99`) is unexercised: signature, RS256 enforcement, issuer, required expiry, token type.
3. **Wrong-algorithm mapping is tested only with an invented error**, `errors.New("invalid signing method")` (`auth_test.go:151`). The pinned jwt v5.2.2 (`go.mod:8`) wraps a disallowed algorithm in `ErrTokenSignatureInvalid`, which `mapJWTError` matches (`auth.go:143`) before its string check (`auth.go:154`). From reading both, a token signed with another supported algorithm yields `ErrInvalidSignature`, not `ErrInvalidAlgorithm`.
4. **The JWKS client is untested**: no test calls `NewClient` (`auth.go:38`), `NewJWKSClient` (`jwks.go:45`), its `ErrJWKSFetch` path (`jwks.go:62`) or `Refresh` (`jwks.go:95`). Nothing would reveal that `CacheTTL` is stored (`jwks.go:68`) but never passed to `keyfunc.NewDefaultCtx` (`jwks.go:60`).
5. **`Chi()` and `Gin()` have no tests, even once the imports are fixed**: skip paths, custom error handler, claims reaching the context (`middleware/chi.go:40-77`, `middleware/gin.go:32-67`).
6. **Smaller middleware gaps**: the 401 no-claims branch of the any/all permission guards (`middleware/chi.go:131`, `middleware/chi.go:154`, `middleware/gin.go:122`, `middleware/gin.go:146`), and the Chi error handler's unescaped `err.Error()` in JSON (`middleware/chi.go:196`); its test only rejects an empty body (`middleware/chi_test.go:93`).

## Tests that prove less than their names say

- These assert on a copy of production logic, so breaking the real code does not fail them: `TestConfig_Defaults` and `TestConfig_ExplicitFalse` (`auth_test.go:192-220`), `TestJWKSClientConfigDefaults` (`auth_test.go:271-294`), and `TestUserClaimsTokenType`, which evaluates its own `hasError := tt.requireAccessToken && claims.TokenType != "access"` (`auth_test.go:262`).
- `TestDefaultConstants` compares two constants with their literals (`auth_test.go:297-304`); one is the TTL that has no effect.
- `TestValidateTokenFromHeader_WrongScheme` checks the message only inside `if errors.As(err, &ve) {` (`auth_test.go:76`), so an error of another type passes.
- `TestClientClose` covers only a nil JWKS client (`auth_test.go:352-361`).

## Conventions for new tests

- Name tests `TestSubject_Case`, e.g. `func TestValidateToken_EmptyToken(t *testing.T)` (`auth_test.go:12`). Multi-case tests use a `tests` slice and `t.Run(tt.name, ...)` (`claims_test.go:38-55`).
- Use the standard library only: `t.Errorf` with got/want, `t.Fatal` before dereferencing a possibly nil result (`middleware/chi_test.go:21-23`), `errors.Is` for sentinels (`auth_test.go:20`).
- Test data is inline struct literals; there are no shared helpers.
- Do not extend the `jwks: nil` client (`auth_test.go:14-17`) past the early rejections: a non-empty token calls `c.jwks.Keyfunc()` (`auth.go:79`), which locks through the nil pointer (`jwks.go:75`).
- There is no signed-token pattern yet. Gap 2 and the success paths of gaps 4 and 5 need one; `Config.JWKSURL` (`auth.go:16`) is the seam for a local test server.
- Chi guards: inject claims with `context.WithValue(r.Context(), ClaimsKey, claims)` and assert on an `httptest` recorder (`middleware/chi_test.go:113-132`).
- Gin guards: put a handler that calls `c.Set(GinClaimsKey, claims)` before the guard (`middleware/gin_test.go:125-146`).
