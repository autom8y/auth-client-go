---
domain: design-constraints
generated_at: "2026-12-26T12:32:24Z"
source_commit: "702fc61759b47cf1cb9aca779f06cbf489c477af"
evidence_hash: "gitidx-v1:5117275b3d0b122408428ab530c5ff525490b8af6b06c25f483d88793f3346e0"
anchor_source: "stamp-pin"
stamp: {pin_id: "4696bf2886348565", pin_commit: "702fc61759b47cf1cb9aca779f06cbf489c477af", body_sha256: "f536f8d26e4b25f9114fcd935cd55d0f18930d9e2506c7f94716948e54551bc1"}
expires_after: "7d"
source_scope:
  - "./**/*.go"
  - "./go.mod"
generator: theoros
confidence: 0.5
format_version: "1.0"
update_mode: "incremental"
incremental_cycle: 1
max_incremental_cycles: 3
source_hash: "gitidx-v1:0de6867d0ee8200ee6783dffa9bd5a994913096b9d2ddfc9dc591116e9b63537"
---

# Design Constraints

Dependency behaviour cited below was read from source at the versions pinned in `go.mod` (jwt v5.2.2, keyfunc v3.7.0, jwkset v0.11.0) and was not executed. Dependency locations are written as `module@version/file`. Changeability ratings and resolution costs are judgement. The reasons for past choices are not recorded in the repo.

## TENSION-001: CacheTTL is accepted, defaulted and stored but never applied

Type: dead configuration / documentation mismatch. `Config.CacheTTL` flows into `JWKSClient.cacheTTL`, and nothing reads that field again. The keyfunc library is built with `NewDefaultCtx`, which takes no interval and refreshes hourly at the pinned version. The README and CHANGELOG promise a 5-minute cache. Trade-off: the short library constructor was used; the reason is not recorded. Ideal: pass the TTL as `RefreshInterval` through `keyfunc.NewDefaultOverrideCtx`, in both `NewJWKSClient` and `Refresh`. Cost: low in code, but it changes the request rate to the JWKS endpoint for every consumer (hourly to every 5 minutes by default). Until then, a key removed from the JWKS can stay trusted for up to about an hour, or longer if refreshes fail. Do not rely on CacheTTL for revocation timing.

Evidence: `jwks.go:24`, `jwks.go:49-51`, `jwks.go:60`, `jwks.go:68` (the only cacheTTL uses in Go files); `README.md:64-66` and `README.md:402`; `CHANGELOG.md:24`; `github.com/MicahParks/jwkset@v0.11.0/http.go:103` (RefreshInterval: time.Hour); `github.com/MicahParks/keyfunc/v3@v3.7.0/keyfunc.go:107-126` (override form).

## TENSION-002: Close releases nothing, and Refresh adds another background goroutine

Type: lifecycle abstraction without an implementation. `JWKSClient.Close` only takes and releases the lock; its comment says the library cleans up automatically. The library ends its refresh goroutine only when the construction context is cancelled, and `NewJWKSClient` passes `context.Background()`. The goroutine therefore lives for the whole process. `Refresh` builds a new keyfunc without stopping the old one, so each call with a non-cancelled context adds another. Ideal: hold a cancel function in `JWKSClient`, call it from `Close`, and cancel the previous generation when `Refresh` swaps. Cost: low to medium, internal to `jwks.go`. Keep `Close` in the public API: the README tells callers to defer it, so a real fix can land there without a caller change.

Evidence: `jwks.go:56-60`, `jwks.go:87-91`, `jwks.go:95-107`; `README.md:367-371`; `github.com/MicahParks/jwkset@v0.11.0/storage.go:295-312` (goroutine returns only on options.Ctx.Done()).

## TENSION-003: Refresh ties future background refresh to the caller's context

Type: context lifetime mismatch. `Refresh(ctx)` hands the caller's context to `keyfunc.NewDefaultCtx`, which uses it for the first fetch and also for the life of the periodic refresh goroutine. A request-scoped or timeout context therefore stops periodic refresh of the new key set once it ends; only the unknown-kid path still fetches. The natural Go habit of passing a request context is the harmful one here. Ideal: a long-lived client context for the goroutine, with the caller's context bounding only the fetch. Cost: medium, best solved together with TENSION-002. Until then, callers of `Refresh` need a context that lives as long as the client.

Evidence: `jwks.go:93-107`; `github.com/MicahParks/keyfunc/v3@v3.7.0/keyfunc.go:88-93`; `github.com/MicahParks/jwkset@v0.11.0/storage.go:295-312`.

## TENSION-004: Two error-mapping systems, with ErrInvalidAlgorithm masked for ordinary wrong algorithms

Type: order-dependent dual system. `mapJWTError` first matches library sentinels with `errors.Is`, then falls back to substrings of the message. The library reports a known but disallowed algorithm (for example HS256) as `ErrTokenSignatureInvalid` with the text "signing method ... is invalid". The signature branch runs first, so callers get `ErrInvalidSignature`, not the documented `ErrInvalidAlgorithm`. The "signing method" branch is reached only for an unavailable or unspecified algorithm. The token is still rejected; only the classification is wrong. The unit test hides this by passing a hand-made `errors.New` string. Ideal: check the algorithm case before the signature case, and use `jwt.ErrTokenInvalidIssuer` instead of the "issuer" substring. Cost: low in code, but callers that switch on `ErrInvalidSignature` will see a different sentinel.

Evidence: `auth.go:134-167`; `errors.go:38-39`; `README.md:309-310` and `README.md:333`; `auth_test.go:149-153`; `github.com/golang-jwt/jwt/v5@v5.2.2/parser.go:75` (disallowed method), `parser.go:193` and `parser.go:196` (unavailable or unspecified); `github.com/golang-jwt/jwt/v5@v5.2.2/errors.go` (ErrTokenInvalidIssuer).

## TENSION-005: ErrTokenRevoked and ErrPermissionDenied are exported but never returned

Type: premature abstraction. Both sentinels are public and documented, but no non-test code returns them. There is no revocation check anywhere in the SDK, and the permission and role middleware writes 403 responses directly instead of producing an error. Consequence: a consumer may believe revocation is enforced, and a custom `ErrorHandler` never sees authorization failures. Ideal: implement and route them, or document them as reserved. Cost: documenting is trivial; removing them breaks the public API of a tagged v1 module.

Evidence: `errors.go:26-27`, `errors.go:32-33`; the only other uses in Go files are `errors_test.go:61` and `errors_test.go:63`; `README.md:329` and `README.md:331`; `middleware/chi.go:90-95`; `middleware/gin.go:81-87`.

## TENSION-006: Chi and Gin middleware are parallel implementations with divergent output

Type: missing abstraction. The authentication flow, four authorization guards, three context getters and the default error handler each exist twice. The Gin copy builds JSON with an encoder. The Chi copy concatenates strings, and its guards use `http.Error`, which sets a plain-text content type on a JSON body. Trade-off: each framework gets a native API, and the reason for not sharing a core is not recorded. Ideal: a framework-neutral decision function (token or claims in, status and error out) with thin adapters. Cost: medium. Until then, every behaviour or security change must be made in both files and tested in both test files.

Evidence: `middleware/chi.go:40-197` and `middleware/gin.go:32-204`; Chi guards using http.Error at `middleware/chi.go:86`, `91-93`, `109`, `114-116`, `132`, `137-139`, `155`, `160-162`; string concatenation at `middleware/chi.go:196`; gin.H at `middleware/gin.go:200-203`.

## TENSION-007: One middleware package makes net/http consumers compile against Gin

Type: layering / dependency coupling. The `Chi` middleware is plain `net/http` and imports no chi package, but it shares package `middleware` with `gin.go`. Importing it therefore compiles Gin and its dependency tree. The name also suggests a chi-only API although it works with any `net/http` router. Ideal: separate packages per framework, or a separate module for Gin. Cost: high, because the import path and exported names are public; it needs a deprecation period or a major version.

Evidence: `middleware/chi.go:4-9` (imports) and `middleware/chi.go:40` (signature); `middleware/gin.go:3-8`; `go.mod:5-9` (gin required, chi absent).

## TENSION-008: Three names for one library

Type: naming mismatch. The module path is `auth-client-go`, the Go package is `autom8yauth`, and the README title is `autom8y-auth-go`. The last path element does not match the package name, so examples and the middleware import it with an explicit alias. The reason is not recorded. Ideal: one name. Cost: the README title is free to change; the module path and package name are breaking changes for importers. Keep the explicit alias in new code.

Evidence: `go.mod:1`; `auth.go:1`; `README.md:1` and `README.md:21`; `middleware/chi.go:8`; `middleware/gin.go:6`.

## TENSION-009: The middleware tests import a module path that this module does not provide

Type: naming mismatch that breaks a build. Both middleware test files import the library as `github.com/autom8y/autom8y-auth-go`, while the module is `github.com/autom8y/auth-client-go`. `go.mod` has no requirement or replacement for the other path, so the test build of package `middleware` cannot resolve its imports, and none of the getter, guard or error-handler tests in those files run. The non-test packages resolve normally, so a plain build does not show the fault. The reason is not recorded; the README title carries the same name (TENSION-008). Ideal: change the import in both test files to the module path. Cost: trivial, with no public API effect. Until then, do not count the middleware tests as protection for a change in `middleware/`; fix the import first, then make the change. Do not add a requirement on the other path to silence the error: the tests would then use claim types from a different module than the code under test. Related: TENSION-006, TENSION-008, RISK-002, RISK-006.

Evidence: `middleware/chi_test.go:9`; `middleware/gin_test.go:8`; `go.mod:1`; `go.mod:5-40` (no such requirement, no replace); `middleware/chi.go:8` and `middleware/gin.go:6` (correct path); `README.md:1`. An offline `go list -e -test ./...` with `-mod=readonly` reported for the middleware test package: `middleware/chi_test.go:9:2: cannot find module providing package github.com/autom8y/autom8y-auth-go`. The tests themselves were not run.

## TENSION-010: The exported JWKSClient cannot be reached from, or supplied to, a Client

Type: disconnected public surface. `JWKSClient`, `NewJWKSClient` and `Refresh` are exported, but `Client` keeps its `JWKSClient` in a private field, always builds its own, and has no accessor, no refresh method and no way to accept one. A consumer that uses `NewClient` therefore cannot call `Refresh` on the key set that validates its tokens. Calling `Refresh` on a separately built `JWKSClient` changes nothing for the `Client`. The `Refresh` comment recommends it for unknown key IDs, but a `Client` consumer has only the library's own rate-limited refresh for that. The reason is not recorded. Ideal: a context-taking refresh method on `Client`, added only after TENSION-002, TENSION-003 and the `Refresh` part of RISK-001 are fixed, because exposing it now would make those faults reachable for every consumer. Cost: low, and additive to the public API. Removing the exported type instead would be a breaking change.

Evidence: `auth.go:32-35` (private field); `auth.go:45-59` (always constructs its own); `auth.go:121-126` (`Close` is the only lifecycle method on `Client`); `jwks.go:20`, `jwks.go:45`, `jwks.go:93-107`; a search of Go files for `.Refresh(` returned no caller.

## Load-bearing: signature, issuer, expiry and token-type checks in ValidateToken

Security boundary and hot path: both middleware flows reach it through `ValidateTokenFromHeader`. Four parts must stay together: the RS256-only `WithValidMethods` list, `WithIssuer`, `WithExpirationRequired`, and the `token_type` check after parsing. The naive fixes that hurt are widening the algorithm list, dropping `WithExpirationRequired` (the library treats exp as optional without it), or treating the token-type check as redundant (it is what stops a refresh token being used as an access token). `RequireAccessToken` is a `*bool` so that unset means true; a plain bool would silently default to accepting any token type. A safe refactor needs end-to-end tests with signed tokens and a local JWKS server first, because the present tests do not cover this path (RISK-006).

Evidence: `auth.go:26-28`, `auth.go:40-43`, `auth.go:75-97`, `auth.go:104-118`; callers `middleware/chi.go:62` and `middleware/gin.go:53`; `github.com/golang-jwt/jwt/v5@v5.2.2/validator.go` (Validate comment: exp is optional by default, requireExp makes it mandatory).

## Load-bearing: context keys differ in type between Chi and Gin

The Chi side stores values in the request context under the private type `contextKey`; the Gin side stores them in the Gin context under plain strings with the same text. The two are not interchangeable: `GetUserClaims(ctx)` does not find claims set by the `Gin` middleware, because that middleware never writes to the request context. The guards depend on these keys and answer 401 when claims are missing, so a mismatch fails closed. Merging the constants or changing their type breaks the getters and any consumer that reads the exported keys directly. A safe change updates middleware, getters, guards and tests together.

Evidence: `middleware/chi.go:12-23`, `middleware/chi.go:68-74`, `middleware/chi.go:173-190`; `middleware/gin.go:11-15`, `middleware/gin.go:60-63`, `middleware/gin.go:167-196`.

## Evolution constraints: changeability by area

The module has a v1.0.0 tag and its changelog commits to Semantic Versioning, so exported names are the main constraint. No deprecated markers, compatibility shims, decision records or in-progress migrations were found.

| Area | Rating | Why |
|---|---|---|
| Exported types, functions, sentinels and context keys | migration | Public API of a tagged v1 module |
| `UserClaims` JSON tags | frozen without an issuer-side decision | Wire contract with the auth service's tokens |
| Default JWKS URL and issuer | coordinated | Must match the auth service; the issuer literal is repeated in code and tests |
| `ValidateToken` checks | coordinated | Security boundary for both middleware flows |
| `mapJWTError` classification | coordinated | Callers switch on sentinels, and matching depends on library message text |
| Default error response bodies | coordinated | Clients may parse them; Chi and Gin must be kept aligned |
| `JWKSClient` private fields and lifecycle | safe | Internal to `jwks.go` if signatures stay |
| JWT and keyfunc dependency upgrades | coordinated | Error text and refresh defaults are relied on implicitly |

Evidence: `git tag -l` returns v1.0.0; `CHANGELOG.md:5-8`; `claims.go:7-27`; `jwks.go:14` and `jwks.go:53`; `auth_test.go:282`; `auth.go:129-168`; `go.mod:5-9`; a search of Go files for TODO, FIXME, HACK and Deprecated returned no match; no decision-record directory is tracked.

## RISK-001: A JWKS outage is not reported by NewClient and later looks like a bad token

Missing guard: readiness and fetch-failure detection. The library constructor sets `NoErrorReturnFirstHTTPReq: true`, so an unreachable or failing JWKS endpoint is only logged through slog and `NewClient` still succeeds with an empty key set. Tokens with a kid then fail in the key lookup, whose message contains "key", so callers see `ErrUnknownKeyID` and the middleware answers 401. `ErrJWKSFetch` is returned only for construction failures such as an unparsable URL. The same default lets `Refresh` return nil after a failed fetch, having replaced a working key set with an empty one. Recommended guard: build storage with first-request errors enabled or check that keys were loaded, and swap in `Refresh` only after a successful fetch. Related: TENSION-001, TENSION-004.

Evidence: `jwks.go:58-63` and `jwks.go:99-106`; `auth.go:162-164`; `errors.go:23-24`; `github.com/MicahParks/jwkset@v0.11.0/http.go:99-104`; `github.com/MicahParks/jwkset@v0.11.0/storage.go:250-253` and `storage.go:321-333`; `github.com/MicahParks/keyfunc/v3@v3.7.0/keyfunc.go:230-233`.

## RISK-002: Chi default error handler writes unescaped error text into JSON

Missing guard: output encoding. `defaultErrorHandler` concatenates `err.Error()` into a JSON string. For an unknown key ID, `mapJWTError` passes on the full library message, which holds the kid in double quotes and a newline from `errors.Join`. The body is then invalid JSON, and part of it comes from the unauthenticated caller's token header. The Chi permission and role guards concatenate their configured names the same way. The existing test checks only that the body is not empty. Recommended guard: `encoding/json` in the Chi handler and guards, and a fixed message for unknown keys. The Gin handler encodes correctly but also returns the raw library message. Related: TENSION-006.

Evidence: `middleware/chi.go:92`, `middleware/chi.go:115`, `middleware/chi.go:193-197`; `auth.go:162-164`; `middleware/chi_test.go:77-96`; `middleware/gin.go:199-203`; `github.com/MicahParks/jwkset@v0.11.0/http.go:200` (%w %q with keyID); `github.com/MicahParks/keyfunc/v3@v3.7.0/keyfunc.go:232` (errors.Join).

## RISK-003: Key fetches can stall requests, and the caller cannot bound them

Missing guard: request-scoped timeout. `ValidateToken` takes no context, so key lookup runs under the background context rather than the request's. An unknown kid triggers a network refresh inside the request, limited to one per 5 minutes with a wait ceiling of one minute; a rotated key met while the limiter is spent can be rejected until the next refresh. `Refresh` holds the write lock during its HTTP fetch, whose library timeout is one minute, and `Keyfunc()` needs the read lock, so a slow endpoint blocks all validations meanwhile. `NewClient` can block for the same minute. Recommended guard: fetch outside the lock and swap under it, set a shorter HTTP timeout, and add a context-taking validation method beside the existing one. Related: TENSION-003.

Evidence: `auth.go:68` and `auth.go:79`; `jwks.go:56-60`, `jwks.go:74-78`, `jwks.go:95-107`; `github.com/MicahParks/jwkset@v0.11.0/http.go:87-91` and `http.go:167-188`; `github.com/MicahParks/jwkset@v0.11.0/storage.go:240-242` and `storage.go:321-323`; `github.com/MicahParks/keyfunc/v3@v3.7.0/keyfunc.go:260-263`.

## RISK-004: Audience and identity claims are not checked

Missing guard: claim validation beyond issuer, time and token type. No audience option is configured and `Config` has no audience field, so a token from the same issuer meant for another service is accepted. Empty `sub` and `business_id` also pass, and the string getters return an empty string both for a missing claim and for missing middleware. Whether the auth service sets an audience is not visible in this repo. Recommended guard: an optional expected audience in `Config`, and an explicit empty check on the business ID in consumers before it is used to scope tenant data.

Evidence: `auth.go:13-29` and `auth.go:76-99`; `claims.go:13-14`; `middleware/chi.go:178-190`; `middleware/gin.go:176-196`; a case-insensitive search of Go files for "audience" returned no match; `github.com/golang-jwt/jwt/v5@v5.2.2/validator.go` (audience verified only when expectedAud is set).

## RISK-005: Middleware configuration is not validated at construction

Missing guard: precondition checks. A nil `Client` is accepted by `Chi` and `Gin`; a request without an Authorization header still gets a normal 401, but one with a bearer token dereferences the nil client and panics. `RequireAllPermissions()` and its Gin twin called with no arguments let every authenticated user through, because `HasAllPermissions` is true for an empty list; the "any" variants with no arguments deny everyone. The guards must run after the authentication middleware, which only comments state, though missing claims fail closed with 401. Recommended guard: reject a nil client and an empty "all" list when the middleware is built. Related: TENSION-006.

Evidence: `middleware/chi.go:26-28`, `middleware/chi.go:62`, `middleware/chi.go:148-159`; `middleware/gin.go:18-20`, `middleware/gin.go:53`, `middleware/gin.go:141-153`; `auth.go:68-79` and `auth.go:104-118`; `claims.go:60-77`.

## RISK-006: Tests do not exercise real token validation or the authentication middleware

Missing guard: regression coverage on the security boundary. No test calls `NewClient`, `NewJWKSClient`, `Refresh`, `Chi` or `Gin`, and none validates a signed token. Several tests recompute the production logic inline (config defaults, the token-type rule), so they stay green if the real code changes. The error-mapping tests use invented strings, which is why TENSION-004 is not caught. Recommended guard: an `httptest` JWKS server with a generated RSA key, covering valid, expired, wrong-issuer, HS256, unknown-kid, refresh-token and JWKS-down cases through both middleware flows. Add this before changing `auth.go` or `jwks.go`.

Evidence: `NewClient(` and `NewJWKSClient` appear in Go files only at `auth.go:38`, `auth.go:51` and `jwks.go:43-45`; `.Refresh(` has no caller; `Chi(` appears only at `middleware/chi.go:40`; the test functions in `middleware/chi_test.go` and `middleware/gin_test.go` cover only getters, guards, default handlers and key checks; `auth_test.go:141-174`, `auth_test.go:192-220`, `auth_test.go:256-267`, `auth_test.go:271-294`.

## RISK-007: The caller's key ID can steer which sentinel error is returned

Missing guard: classification independent of untrusted text. For a key lookup failure, the library error includes the token header's `kid`, and `mapJWTError` searches that whole message for substrings. The "signing method" and "issuer" searches run before the key search. An unauthenticated caller who sends an RS256 token with an unknown `kid` containing one of those words therefore gets `ErrInvalidAlgorithm` or `ErrInvalidIssuer` instead of `ErrUnknownKeyID`. The token is still rejected, so this is not a bypass; the harm is to consumers that alert, count or branch on the sentinel. Recommended guard: classify with `errors.Is` on the library sentinels, handle the key lookup failure before any text search, and never match on text that contains header values. This was read from source and not executed. Related: TENSION-004, RISK-002.

Evidence: `auth.go:152-164` (search order); `github.com/MicahParks/jwkset@v0.11.0/http.go:200` (`%w %q` with keyID); `github.com/MicahParks/keyfunc/v3@v3.7.0/keyfunc.go:230-233`; `github.com/golang-jwt/jwt/v5@v5.2.2/parser.go:92-95` (wraps the key function error as unverifiable, which no earlier `errors.Is` branch matches); `github.com/golang-jwt/jwt/v5@v5.2.2/errors_go1_20.go:29-47` (inner text is kept in the message).

## RISK-008: Nothing in the repo flags outdated dependencies, and the CI Go range disagrees with go.mod

Missing guard: dependency upkeep on a security library. The only tracked automation is the test workflow. It has no vulnerability or dependency-update step, and no update-bot configuration is tracked. The code and its pins date from the v1.0.0 release in December 2025, so an upgrade happens only if someone remembers it. The repo is public under the MIT licence, so importers may exist that the maintainers cannot list; treat the "migration" rating on exported names accordingly. The workflow also tests Go 1.21 while `go.mod` declares Go 1.22, so the 1.21 leg does not show support for 1.21. As of 2026-12-26 the forge listed no run of the test workflow, so the repo's CI has no visible passing result to rely on. Recommended guard: a scheduled vulnerability check and dependency-update configuration, a Go matrix that starts at the declared version, and one confirmed green run after TENSION-009 is fixed. Whether any pinned version has a published advisory was not checked. Related: TENSION-009, RISK-006.

Evidence: `.github/workflows/test.yml` is the only tracked path under `.github/`; `.github/workflows/test.yml:3-7`, `:17`, `:30-31`, `:65-66`; `go.mod:3`, `go.mod:5-9`; `LICENSE:1`; tag v1.0.0; `git log` shows no code commit after 2025-12-14 (`6f6f3f1`); forge listing on 2026-12-26: visibility PUBLIC, last push 2025-12-15, no runs returned for the test workflow.
