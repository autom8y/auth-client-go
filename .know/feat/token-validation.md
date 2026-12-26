---
domain: feat/token-validation
generated_at: "2026-12-26T12:34:03Z"
expires_after: "14d"
source_scope:
  - "./auth.go"
  - "./auth_test.go"
  - "./.know/architecture.md"
generator: theoros
source_hash: "gitidx-v1:64db36c5a5f35bfb4c8b8c5e5145ad617529cf4a4069b10cc07e5118fa35a4ab"
source_commit: "956cc6791b3486f255ecaf5f19b8c24e328b2b26"
evidence_hash: "gitidx-v1:aa3b1b5581cc386858a68f38637df1130cee14e43d8dd04c4af2e07e60fac017"
anchor_source: "stamp-pin"
stamp: {pin_id: "ae612ecd853259ae", pin_commit: "956cc6791b3486f255ecaf5f19b8c24e328b2b26", body_sha256: "c88a98b048c9afcaa107a8f92d466dd0595a643662b3239428d8d1eb6dfd25bf"}
confidence: 0.95
format_version: "1.0"
---

# JWT access-token validation

Library behaviour below was read from source at the version pinned in `go.mod:8` (jwt v5.2.2) and was not executed. Library locations are written as `module@version/file`.

## Purpose and Design Rationale

A Go service hands this feature a raw JWT or an `Authorization` header and gets back either the caller's typed claims or an error it can test with `errors.Is` (`auth.go:68`, `auth.go:104`, `README.md:298-316`). The service needs no shared secret, because signatures are checked with public keys from the auth service's JWKS (`CHANGELOG.md:34`).

> "Enforces RS256 algorithm for all token validation" (`CHANGELOG.md:31`)

Choices visible in the code:

- **RS256 only.** The accepted-method list has one entry (`auth.go:80`); the changelog names HS256 as rejected (`CHANGELOG.md:23`).
- **Expiry is mandatory.** `WithExpirationRequired` is set (`auth.go:82`) because the library otherwise treats `exp` as optional (`github.com/golang-jwt/jwt/v5@v5.2.2/validator.go:102-104`).
- **Access tokens only, by default.** `RequireAccessToken` is a `*bool`, so leaving it unset means true and only an explicit false turns the check off (`auth.go:26-28`, `auth.go:40-43`).
- **Own error vocabulary.** Library errors are translated to the package's sentinels (`auth.go:128-168`), so callers need not import the JWT library to classify a failure.

The repo records no decision documents or rejected alternatives for these choices; the feature arrived whole in the initial release (commit `c794fc8`, `CHANGELOG.md:8-13`).

## Conceptual Model

> "Expects format: \"Bearer <token>\"" (`auth.go:103`)

- **Client**: built once by `NewClient`, then used for each validation. It holds a key source and the token-type switch (`auth.go:32-35`, `auth.go:38-60`).
- **Claims**: `UserClaims`, the standard registered claims plus email, business ID and name, roles, permissions and token type (`claims.go:7-27`).
- **Sentinel and wrapper**: most failures are a `ValidationError` carrying a message and unwrapping to a sentinel (`errors.go:43-59`). An empty input returns the bare `ErrMissingToken` (`auth.go:69-71`, `auth.go:105-107`).

A validation is a single pass with no state kept between calls in `auth.go`: header split, parse, method check, key lookup, signature, claims, token type (`auth.go:104-118`, `auth.go:68-99`; library order in `github.com/golang-jwt/jwt/v5@v5.2.2/parser.go:57-131`).

Relationships:

- Consumes the JWKS key source for the key function and expected issuer (`auth.go:79`, `auth.go:81`, `jwks.go:74-83`).
- Provides claims to the Chi and Gin middleware, which both call `ValidateTokenFromHeader` (`middleware/chi.go:62`, `middleware/gin.go:53`).

## Implementation Map

> "Parse and validate the token with RS256 algorithm enforcement" (`auth.go:75`)

| Part | Location | Role |
|---|---|---|
| `Config`, `NewClient` | `auth.go:13-60` | Settings; builds the key source and applies the token-type default |
| `ValidateTokenFromHeader` | `auth.go:104-119` | Splits at the first space, accepts `bearer` in any letter case, delegates |
| `ValidateToken` | `auth.go:68-100` | Runs all token checks and returns the claims |
| `mapJWTError` | `auth.go:129-168` | Library error to sentinel |
| `Close` | `auth.go:122-126` | Passes through to the key source; safe when that is nil |
| `UserClaims` | `claims.go:7-27` | Result type |
| Sentinels, `ValidationError` | `errors.go:7-67` | Failure vocabulary |
| Key source | `jwks.go:45-83` | Default URL and issuer, key function |

`mapJWTError` checks library sentinels first, in the order expired, malformed, signature, not yet valid (`auth.go:135-149`). It then searches the message text for "signing method", "issuer", and "kid" or "key" (`auth.go:154-164`). Anything left becomes `ErrInvalidToken` (`auth.go:167`). A token that is both expired and from the wrong issuer is reported as expired, because the library joins claim errors (`github.com/golang-jwt/jwt/v5@v5.2.2/validator.go:105-156`) and expiry is tested first.

Tests in `auth_test.go` cover empty input, header format and scheme (`auth_test.go:12-81`, `auth_test.go:307-349`), error mapping from supplied errors (`auth_test.go:83-190`) and `Close` with a nil key source (`auth_test.go:352-361`).

## Boundaries and Failure Modes

> "Validate token type if required" (`auth.go:93`)

It starts at a string and ends at claims or an error. This feature does NOT:

- check revocation: `ErrTokenRevoked` is declared (`errors.go:26-27`) but neither `ValidateToken` nor `mapJWTError` returns it (`auth.go:68-168`);
- check the audience, or require a non-empty subject or business ID: only method, issuer and expiry options are passed (`auth.go:80-82`), followed by the token-type check (`auth.go:94`). A not-before time is checked when present (`github.com/golang-jwt/jwt/v5@v5.2.2/validator.go:109-113`);
- decide permissions: the claims type offers helpers (`claims.go:39-97`) and the middleware applies them (`middleware/chi.go:81-100`);
- accept a request context, so a caller cannot bound a key lookup (`auth.go:68`).

Error paths:

| Condition | Sentinel | Anchor |
|---|---|---|
| Empty token or header | `ErrMissingToken` | `auth.go:69-71`, `auth.go:105-107` |
| Header without a space, or not Bearer | `ErrInvalidToken` | `auth.go:110-116` |
| Expired | `ErrTokenExpired` | `auth.go:135-137` |
| Bad signature | `ErrInvalidSignature` | `auth.go:143-145` |
| Wrong issuer | `ErrInvalidIssuer` | `auth.go:158-160` |
| Key lookup failed | `ErrUnknownKeyID` | `auth.go:162-164` |
| Token type is not `access` | `ErrInvalidTokenType` | `auth.go:94-97` |
| `exp` or `iss` missing, and anything unmatched | `ErrInvalidToken` | `auth.go:167`; `github.com/golang-jwt/jwt/v5@v5.2.2/validator.go:310-312` |

Known fragile points:

- **HS256 is rejected under the wrong name.** The library reports a disallowed method as an invalid signature (`github.com/golang-jwt/jwt/v5@v5.2.2/parser.go:73-76`), and that branch runs before the "signing method" search (`auth.go:143`, `auth.go:154`). Callers get `ErrInvalidSignature`, not the documented `ErrInvalidAlgorithm` (`README.md:333`). The unit test uses an invented error string and does not show this (`auth_test.go:150-152`).
- **Classification depends on message wording.** A library upgrade that rewords an error can change the returned sentinel (`auth.go:151-164`). Key-lookup and unmatched failures also pass the raw library message to the caller (`auth.go:163`, `auth.go:167`).
- **`CacheTTL` has no effect.** It is passed on (`auth.go:47`) and stored (`jwks.go:68`), but the key library is built without it (`jwks.go:60`).
- **The security path has no end-to-end test.** No test in `auth_test.go` validates a signed token, and the token-type and default tests repeat the logic instead of calling it (`auth_test.go:196-199`, `auth_test.go:262`). Add signed-token tests before changing `auth.go:76-97`.
- **Keep the four checks together**: method list, issuer, required expiry and token type (`auth.go:80-82`, `auth.go:94`). With `RequireAccessToken` set to false, a refresh token that passes the other checks is accepted (`auth.go:94-99`).
