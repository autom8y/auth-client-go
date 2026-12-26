---
domain: test-coverage
generated_at: "2026-12-26T12:09:36Z"
source_commit: "6f6f3f1328cb18d205bbca4009798ada2ec75b65"
evidence_hash: "gitidx-v1:8f15ac9495227bd48c4f7201c0ddb65068b98094bdbeedc35d92f90ab31837f2"
anchor_source: "stamp-pin"
stamp: {pin_id: "ba774bb9bfb7c47e", pin_commit: "6f6f3f1328cb18d205bbca4009798ada2ec75b65", body_sha256: "0825e114b2ab2838b6d7ad33b22905b5281a05bf07cc4c55a12bdf3ea339c5cf"}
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
---

# Test Coverage

## State of the suite

Two Go packages, both with internal (same-package) unit tests. Only the root package's tests run.

- **`middleware` tests do not build.** Both files import the module under a path that `go.mod` does not provide: `autom8yauth "github.com/autom8y/autom8y-auth-go"` (`middleware/chi_test.go:9`, `middleware/gin_test.go:8`). The module is `module github.com/autom8y/auth-client-go` (`go.mod:1`), and the non-test code imports that path (`middleware/chi.go:8`, `middleware/gin.go:6`). `go test -cover ./...` reports `middleware [setup failed]` and exits 1. Until the two imports are corrected, no middleware test counts as coverage.
- **Root package passes at 57.8% of statements** (`go test -cover ./...`). `claims.go` and `errors.go` are directly tested; most of the shortfall is in `auth.go` and `jwks.go` (see gaps).
- CI command: `go test -v -race -coverprofile=coverage.out ./...` (`.github/workflows/test.yml:31`). The coverage upload cannot fail the job: `fail_ci_if_error: false` (`.github/workflows/test.yml:38`). The workflow sets no coverage threshold.
- There are no integration tests, build tags, `TestMain`, `testdata/`, fuzz tests or benchmarks. No test contacts a JWKS endpoint, real or fake.

## Gaps, highest risk first

1. **Middleware suite is not running** (above). Fix the import path before adding tests there.
2. **No test passes a non-empty token to `ValidateToken`.** Everything from `token, err := jwt.ParseWithClaims(` (`auth.go:76`) to the successful return (`auth.go:99`) is unexercised: signature, RS256 enforcement, issuer, required expiry, token type. The clients in the tests are built with `jwks: nil` (e.g. `auth_test.go:14-17`), so they can only reach the early rejections.
3. **Wrong-algorithm mapping is tested only with an invented error.** The test feeds `errors.New("invalid signing method")` (`auth_test.go:151`) and expects `ErrInvalidAlgorithm`. The pinned jwt v5.2.2 parser wraps a disallowed algorithm in `ErrTokenSignatureInvalid`, which `mapJWTError` matches first (`auth.go:143`), before its string check (`auth.go:154`). From reading both, a real non-RS256 token would yield `ErrInvalidSignature`. No test runs this case.
4. **JWKS client is untested**: `NewJWKSClient` (`jwks.go:45`), its `ErrJWKSFetch` failure path (`jwks.go:62`), `Refresh` (`jwks.go:95`) and `NewClient` (`auth.go:38`) are never called by a test. Nothing checks that `CacheTTL` has an effect; it is stored (`jwks.go:68`) but not passed to `keyfunc.NewDefaultCtx` (`jwks.go:60`).
5. **`Chi()` and `Gin()` have no tests, even once the import is fixed**: skip paths, custom error handler, and claims reaching the context (`middleware/chi.go:40-77`, `middleware/gin.go:32-67`).
6. **Smaller middleware gaps**: the 401 no-claims branch is not tested for the any/all permission guards (`middleware/chi.go:131`, `middleware/chi.go:154`, `middleware/gin.go:122`, `middleware/gin.go:146`). The default error handlers are checked only for a non-empty body (`middleware/chi_test.go:93`), so the Chi handler's unescaped `err.Error()` concatenation into JSON (`middleware/chi.go:196`) is not checked.

## Tests that prove less than their names say

These copy production logic into the test and assert on the copy, so breaking the real code does not fail them:

- `TestConfig_Defaults` and `TestConfig_ExplicitFalse` re-implement the `NewClient` default (`auth_test.go:192-220`).
- `TestUserClaimsTokenType` evaluates its own expression, `hasError := tt.requireAccessToken && claims.TokenType != "access"` (`auth_test.go:262`).
- `TestJWKSClientConfigDefaults` applies the defaults itself, then checks them (`auth_test.go:271-294`).

`TestClientClose` covers only the nil-JWKS case (`auth_test.go:352-361`).

## Conventions for new tests

- Name tests `TestSubject_Case`, e.g. `func TestValidateToken_EmptyToken(t *testing.T)` (`auth_test.go:12`). Multi-case tests use a `tests` slice, `tt`, and `t.Run(tt.name, ...)` (`claims_test.go:38-55`).
- Standard library assertions only: `t.Errorf` with got/want, and `t.Fatal` before dereferencing a possibly nil result (`middleware/chi_test.go:21-23`). There is no assertion library.
- Check errors by identity with `errors.Is(err, ErrMissingToken)` (`auth_test.go:20`); use `errors.As` to reach `ValidationError.Message` (`auth_test.go:75-77`).
- Test data is inline struct literals. There are no shared helpers and no `t.Helper`, `t.Skip`, `t.TempDir` or `t.Parallel`.
- Chi guards: wrap a 200 handler, inject claims with `context.WithValue(r.Context(), ClaimsKey, claims)`, assert on an `httptest` recorder (`middleware/chi_test.go:113-132`).
- Gin guards: `gin.CreateTestContext`, with a preceding handler that calls `c.Set(GinClaimsKey, claims)` (`middleware/gin_test.go:125-146`). Test mode is set once in `init` (`middleware/gin_test.go:12-15`).
- There is no pattern yet for signed tokens. Closing gaps 2 to 5 needs one; `Config.JWKSURL` (`auth.go:16`) is the seam for pointing a client at a local test server.
