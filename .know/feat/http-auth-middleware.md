---
domain: feat/http-auth-middleware
generated_at: "2026-12-26T12:34:18Z"
expires_after: "14d"
source_scope:
  - "./middleware/chi.go"
  - "./middleware/gin.go"
  - "./middleware/chi_test.go"
  - "./middleware/gin_test.go"
  - "./.know/architecture.md"
generator: theoros
source_hash: "gitidx-v1:42159ad8d2613b9b8a1af9f8f6764198e3012518326efc5310ac22ee598884a0"
source_commit: "956cc6791b3486f255ecaf5f19b8c24e328b2b26"
evidence_hash: "gitidx-v1:da002db4b361aaf1b567b7c558d8bdeb0581df028a1872c70d964f98480e78a8"
anchor_source: "stamp-pin"
stamp: {pin_id: "428989918e119e62", pin_commit: "956cc6791b3486f255ecaf5f19b8c24e328b2b26", body_sha256: "3fcfdde211cd98daec862adce4a62b980207bff1abe5fd4bff7a104c911e0d38"}
confidence: 0.95
format_version: "1.0"
---

# Authentication middleware for net/http (Chi) and Gin

## Purpose and Design Rationale

A Go service puts this middleware in front of its routes so that only requests with a valid bearer token reach the handlers, and so that handlers can read who is calling without parsing the token themselves (`middleware/chi.go:60-74`, `middleware/gin.go:51-65`).

> "Chi creates a Chi-compatible middleware for JWT authentication." (`middleware/chi.go:39`)

- Despite its name, `Chi` is plain `net/http`: it has the shape `func(next http.Handler) http.Handler` (`middleware/chi.go:40`) and chi is not a direct requirement of the module (`go.mod:5-9`). Any router that takes that shape can use it.
- Gin has its own version because it returns a `gin.HandlerFunc` and stores values in the Gin context (`middleware/gin.go:32`, `middleware/gin.go:60-63`).
- Both were part of the first release (`CHANGELOG.md:14-15`). The repo records no reason for this split and no rejected alternatives.
- Visible tradeoff: both live in one package, so a `net/http`-only service also compiles Gin (`middleware/gin.go:1-8`).

## Conceptual Model

Two layers, in order: *authentication* (`Chi`, `Gin`) validates the token and stores the caller; optional *guards* (`RequirePermission`, `RequireRole`, `RequireAnyPermission`, `RequireAllPermissions`, and the same names with a `Gin` suffix) then check the stored claims.

> "Must be used after the Chi authentication middleware." (`middleware/chi.go:80`)

| Request | Result | Anchor |
|---|---|---|
| Path is in `SkipPaths` | Handler runs, no claims stored | `middleware/chi.go:55-58`, `middleware/gin.go:46-49` |
| Token missing or rejected | Error handler runs, chain stops; default is 401 JSON | `middleware/chi.go:63-66`, `middleware/gin.go:54-58` |
| Token valid | Claims, user ID and business ID stored, handler runs | `middleware/chi.go:68-74`, `middleware/gin.go:60-65` |
| Guard finds no claims | 401 | `middleware/chi.go:85-88`, `middleware/gin.go:74-79` |
| Guard check fails | 403 | `middleware/chi.go:90-95`, `middleware/gin.go:81-87` |

The user ID is the token's subject claim (`claims.go:30-32`); the business ID is the tenant UUID (`claims.go:13-14`).

## Implementation Map

> "If nil, a default JSON error response is returned." (`middleware/chi.go:35`)

- `middleware/chi.go`: `ChiConfig` (`middleware/chi.go:26-37`), `Chi` (`middleware/chi.go:40-77`), guards (`middleware/chi.go:81-169`), getters `GetUserClaims`, `GetUserID`, `GetBusinessID` on `context.Context` (`middleware/chi.go:173-190`), default error handler (`middleware/chi.go:193-197`).
- `middleware/gin.go`: `GinConfig` (`middleware/gin.go:18-29`), `Gin` (`middleware/gin.go:32-67`), guards (`middleware/gin.go:71-163`), getters with a `Gin` suffix on `*gin.Context` (`middleware/gin.go:167-196`), default error handler (`middleware/gin.go:199-204`).
- Flow: `Authorization` header, then `Client.ValidateTokenFromHeader` (`auth.go:104-119`), then `ValidateToken`, which checks signature (RS256 only), issuer, expiry and token type (`auth.go:68-100`), then the context, then the handler.
- Depends on: the root package's `Client` (`auth.go:32-35`), its `UserClaims` checks (`claims.go:40-77`) and its errors (`errors.go:7-40`); signing keys come from the client's JWKS lookup (`jwks.go:58-63`); Gin is a direct module requirement (`go.mod:7`).
- Tests: `middleware/chi_test.go` and `middleware/gin_test.go` cover getters, guards, default error handlers and key distinctness, for example `middleware/chi_test.go:77-96` and `middleware/gin_test.go:109-123`. See the first item under fragile points: they do not currently build.

## Boundaries and Failure Modes

> "Exact match is used." (`middleware/chi.go:31`, `middleware/gin.go:23`)

What it does not do:

- It does not issue or refresh tokens; it only validates the one in the `Authorization` header (`middleware/chi.go:61-62`, `middleware/gin.go:52-53`).
- `SkipPaths` has no prefixes, patterns or method filter: only the exact URL path is looked up (`middleware/chi.go:55`, `middleware/gin.go:46`).
- `ErrorHandler` covers authentication only. Guards write their own 401 and 403 responses (`middleware/chi.go:86`, `middleware/chi.go:91-93`, `middleware/gin.go:75-86`).
- The two context stores do not mix. `Gin` writes only to the Gin context (`middleware/gin.go:61-63`), so `GetUserClaims` (`middleware/chi.go:173-176`) finds nothing behind it.

Known to be fragile:

- **The middleware tests do not build.** They import `github.com/autom8y/autom8y-auth-go` (`middleware/chi_test.go:9`, `middleware/gin_test.go:8`), while the module is `github.com/autom8y/auth-client-go` (`go.mod:1`) and does not require the other path (`go.mod:5-40`).
- **The main path has no tests.** No test calls `Chi` or `Gin`, so skipping, custom error handlers and claims reaching the handler would be uncovered even with the imports fixed (`middleware/chi.go:40-77`, `middleware/gin.go:32-67`).
- **Default Chi errors can be invalid JSON.** The handler joins the error text into the body unescaped (`middleware/chi.go:196`), and some validation errors pass library text through (`auth.go:162-167`). Guard names are joined the same way (`middleware/chi.go:92`, `middleware/chi.go:115`). Gin encodes its body properly (`middleware/gin.go:200-203`).
- **Chi guard bodies look like JSON but are sent with `http.Error`** (`middleware/chi.go:86`, `middleware/chi.go:91-93`), which labels them plain text; the default authentication error sets a JSON content type (`middleware/chi.go:194`).
- **Handlers on skipped paths get nil claims** (`middleware/chi.go:171-176`, `middleware/gin.go:165-171`). Check for nil before reading fields.
- **A nil `Client` is not rejected at setup** (`middleware/chi.go:40-50`, `middleware/gin.go:32-42`). A missing header still gives an ordinary error (`auth.go:105-107`), but a bearer token reaches a nil dereference (`auth.go:79`).
- **An empty "all permissions" guard admits every authenticated caller**, because the check is true for an empty list (`claims.go:70-77`); an empty "any" guard refuses everyone (`claims.go:60-67`).
- **A custom Chi error handler must write the response.** The middleware returns straight after calling it (`middleware/chi.go:63-66`), so a handler that writes nothing leaves an empty 200. Gin aborts the chain itself, but also leaves the status to the handler (`middleware/gin.go:54-58`).
