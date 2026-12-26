---
domain: feat/error-contract
generated_at: "2026-12-26T12:34:10Z"
expires_after: "14d"
source_scope:
  - "./errors.go"
  - "./errors_test.go"
  - "./auth.go"
  - "./auth_test.go"
  - "./jwks.go"
  - "./.know/architecture.md"
generator: theoros
source_hash: "gitidx-v1:3b209730336235ed7b0734fee5feef374574d9f6c5aab4a0ca586a60d7e5ce8f"
source_commit: "956cc6791b3486f255ecaf5f19b8c24e328b2b26"
evidence_hash: "gitidx-v1:7513162a288791301e0108d3f13de6c1fb8b97dcece334aa8819cc4448b84dd4"
anchor_source: "stamp-pin"
stamp: {pin_id: "dae8abe4163f663c", pin_commit: "956cc6791b3486f255ecaf5f19b8c24e328b2b26", body_sha256: "6dff9d0ca96dbee334ab6ea0655784ba8350dedea4bc8582acfba35b21cc2ef6"}
confidence: 0.9
format_version: "1.0"
---

# Sentinel errors, ValidationError and JWT error mapping

## Purpose and Design Rationale

Callers get a fixed set of exported errors to test with `errors.Is`, so they can react to an expired, badly signed, wrong-issuer or missing token without importing the JWT library (`errors.go:6-40`, `README.md:290-317`). The typical use is telling a client to refresh when it sees `ErrTokenExpired` (`README.md:388-393`).

> "Sentinel errors for all validation failure cases" (`CHANGELOG.md:17`)

Visible design choices:

- **Sentinel plus context.** `ValidationError` adds a message to a sentinel, and `Unwrap` keeps the sentinel matchable (`errors.go:42-59`).
- **Library causes are not wrapped.** `mapJWTError` returns a new error around an SDK sentinel; at most it copies the library's text (`auth.go:163`, `auth.go:167`). JWKS failures likewise use `%v` for the cause (`jwks.go:62`, `jwks.go:102`). The cost is that callers cannot match the original error.

The rationale and any rejected alternatives are not recorded: the repo tracks no decision-record directory (`.know/design-constraints.md:112`), and the changelog lists the errors only as part of the first release (`CHANGELOG.md:8-17`).

## Conceptual Model

> "ValidationError wraps an underlying error with additional context." (`errors.go:42`)

- **Sentinel**: one of 11 package variables, `Err...` (`errors.go:7-40`). This is what callers branch on.
- **`ValidationError`**: a sentinel in `Err` and detail in `Message`. It prints as `Message: sentinel`, or the sentinel alone when the message is empty (`errors.go:43-54`).
- **Mapping**: `mapJWTError` turns a library error into one `ValidationError`; the first match wins (`auth.go:129-168`).

Use `errors.Is`, not `==`: a missing token is returned as the bare sentinel (`auth.go:70`, `auth.go:106`), but the other validation failures are normally wrapped (`auth.go:95`, `auth.go:111`, `auth.go:115`, `auth.go:136-167`).

| Sentinel | Returned when |
|---|---|
| `ErrMissingToken` | Header or token string is empty (`auth.go:69-71`, `auth.go:105-107`) |
| `ErrInvalidToken` | Bad header form or scheme (`auth.go:110-116`), malformed (`auth.go:139-141`), not valid yet (`auth.go:147-149`), or nothing else matched (`auth.go:167`) |
| `ErrTokenExpired` | Library reports expiry (`auth.go:135-137`) |
| `ErrInvalidSignature` | Library reports an invalid signature (`auth.go:143-145`) |
| `ErrInvalidAlgorithm` | Message contains "signing method" (`auth.go:154-156`) |
| `ErrInvalidIssuer` | Message contains "issuer" (`auth.go:158-160`) |
| `ErrUnknownKeyID` | Message contains "kid" or "key" (`auth.go:162-164`) |
| `ErrInvalidTokenType` | Token parsed, but `token_type` is not "access" while that check is on (`auth.go:94-97`) |
| `ErrJWKSFetch` | Client construction or `Refresh` fails, never token validation (`jwks.go:62`, `jwks.go:102`) |
| `ErrTokenRevoked`, `ErrPermissionDenied` | Never returned; declared only (`errors.go:27`, `errors.go:33`) |

## Implementation Map

> "mapJWTError maps jwt library errors to our sentinel errors." (`auth.go:128`)

Path of a failure:

1. `ValidateTokenFromHeader` checks the header, then calls `ValidateToken` (`auth.go:104-119`).
2. `ValidateToken` parses through the JWT library and sends any error to `mapJWTError` (`auth.go:76-87`).
3. `mapJWTError` tries typed checks in the order expired, malformed, signature, not-yet-valid (`auth.go:135-149`), then text checks in the order algorithm, issuer, key (`auth.go:154-164`), then falls back to `ErrInvalidToken` (`auth.go:167`).
4. The Chi and Gin middleware pass the error to a configurable `ErrorHandler` (`middleware/chi.go:62-66`, `middleware/gin.go:53-58`). The defaults answer 401 with the error text for every sentinel (`middleware/chi.go:193-197`, `middleware/gin.go:199-204`).

Construction is separate: `NewClient` wraps the JWKS error with `%w`, so `ErrJWKSFetch` still matches (`auth.go:51-54`, `jwks.go:60-63`).

Public surface: the sentinels, `ValidationError` and `NewValidationError` (`errors.go:7-67`). Dependencies: `golang-jwt/jwt/v5` v5.2.2 for typed errors and message text, and `keyfunc/v3` v3.7.0 for key lookup (`go.mod:6-8`).

Tests:

- `errors_test.go:8-89`: message format, unwrapping, and distinct sentinel messages.
- `auth_test.go:12-81` and `auth_test.go:307-349`: missing tokens and bad headers.
- `auth_test.go:83-190`: the mapping, fed bare library sentinels or hand-made strings rather than errors from parsing real tokens.
- Not covered: `ErrInvalidTokenType` appears in tests only in the distinctness list (`errors_test.go:62`), and no test exercises the `ErrJWKSFetch` paths (`.know/test-coverage.md:37`).

## Boundaries and Failure Modes

> "Check error message for additional context" (`auth.go:151`)

This feature does not:

- choose HTTP statuses per sentinel; the default handlers always send 401 (`middleware/chi.go:195`, `middleware/gin.go:200`);
- cover authorization; permission and role guards write 403 directly and bypass `ErrorHandler` (`middleware/chi.go:90-95`, `middleware/gin.go:81-87`);
- detect revoked tokens; `ValidateToken` has no such check (`auth.go:68-100`).

Known to be fragile:

- **Text matching.** Algorithm, issuer and key errors depend on the library's wording (`auth.go:152-164`). An upgrade that rewords them can silently change the sentinel, and any otherwise unmatched message containing "key" becomes `ErrUnknownKeyID` (`auth.go:162`).
- **Wrong algorithm looks like a bad signature.** The README promises `ErrInvalidAlgorithm` for non-RS256 tokens (`README.md:309-310`), but the signature check runs first (`auth.go:143`). `.know/design-constraints.md:45` records that the pinned library reports a known, disallowed algorithm as a signature error, so callers get `ErrInvalidSignature`. The unit test uses an invented string and does not show this (`auth_test.go:149-153`). The library source was not rechecked here (UNVERIFIED).
- **The token can steer the sentinel.** `.know/design-constraints.md:152` records that the library's key-lookup error includes the caller's `kid`. A `kid` containing "issuer" or "signing method" would then match before the key check (`auth.go:154-162`). The token is still rejected; alerts and counts by sentinel can mislead (UNVERIFIED by execution).
- **A JWKS outage can look like a bad token.** `.know/design-constraints.md:116` records that a failed first fetch is only logged, so later tokens fail as `ErrUnknownKeyID`. Do not rely on `ErrJWKSFetch` as an outage signal (dependency behaviour UNVERIFIED here).
- **Raw text reaches clients.** The key and fallback branches copy the library message (`auth.go:163`, `auth.go:167`), and the default Chi handler concatenates it into JSON without escaping (`middleware/chi.go:196`). The Gin handler builds its JSON through `c.JSON` (`middleware/gin.go:200-203`).

When changing the mapping, keep the check order deliberate and test with errors from really parsed tokens. Callers switch on these sentinels, so a reclassification changes behaviour for them (`.know/design-constraints.md:107`).
