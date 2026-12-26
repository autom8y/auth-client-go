---
domain: feat/rbac-claims-and-guards
generated_at: "2026-12-26T12:34:03Z"
expires_after: "14d"
source_scope:
  - "./claims.go"
  - "./claims_test.go"
  - "./middleware/chi.go"
  - "./middleware/gin.go"
  - "./middleware/chi_test.go"
  - "./middleware/gin_test.go"
  - "./.know/architecture.md"
generator: theoros
source_hash: "gitidx-v1:7d411e5e4303bc5a8300074dd03a48b51d46612f49bfafe0d28190a980cb84ac"
source_commit: "956cc6791b3486f255ecaf5f19b8c24e328b2b26"
evidence_hash: "gitidx-v1:8a7373a1d3316fb0f22c9f5122808fc0bd811f1c521867c6afdb3927ecfcdde1"
anchor_source: "stamp-pin"
stamp: {pin_id: "057b94cec5a7eec0", pin_commit: "956cc6791b3486f255ecaf5f19b8c24e328b2b26", body_sha256: "5757b310c8872276b291764afdea50b93cfc8489ba2aa9401aee786461625479"}
confidence: 0.9
format_version: "1.0"
---

# User claims, role and permission checks, and route guards

## Purpose and Design Rationale

A Go service that has verified a caller's token needs to know who the caller is and whether they may do something. This feature supplies a typed view of the token, `UserClaims` (`claims.go:7-27`), yes/no checks on roles and permissions (`claims.go:39-97`), and route guards for `net/http`-style routers and for Gin (`middleware/chi.go:79-169`, `middleware/gin.go:69-163`). A guard answers 401 when no claims are present and 403 when the role or permission is missing (`middleware/chi.go:85-95`, `middleware/gin.go:74-87`).

> "Must be used after the Chi authentication middleware." (`middleware/chi.go:80`)

What the repo shows of the design:

- Decisions use only what the token carries; the checks loop over slices in the claims and call no service (`claims.go:40-57`). By consequence, a role or permission change is not seen until the caller presents a new token.
- The README recommends permissions over roles: "Prefer `HasPermission()` over role checks" (`README.md:378`).
- The feature shipped whole in the initial release (`CHANGELOG.md:10-21`). No recorded rationale or rejected alternatives were found in the changelog or README; the reasons for the two parallel router versions are unknown.

## Conceptual Model

> "UserClaims represents the JWT payload from the autom8y auth service." (`claims.go:5`)

- **User**: the token subject, read with `GetUserID()` (`claims.go:29-32`). `GetJTI()` returns the token's own ID (`claims.go:34-37`).
- **Business**: the tenant, `BusinessID`, with an optional display name (`claims.go:13-17`).
- **Roles and permissions**: two independent string lists (`claims.go:19-23`). Matching is exact string equality (`claims.go:42`, `claims.go:52`): no wildcards, no hierarchy, no role-to-permission expansion.
- **Any / All**: "any" of an empty list is false and "all" of an empty list is true (`claims.go:60-97`); tests pin both (`claims_test.go:96`, `claims_test.go:121`).

Request lifecycle: the authentication middleware validates the token and stores the claims; a guard reads them and either stops the request or passes it on; the handler can read them again (`middleware/chi.go:60-74`, `middleware/chi.go:84-97`).

## Implementation Map

> "Add claims and convenience values to context" (`middleware/chi.go:68`)

| Part | `net/http` / Chi | Gin |
|---|---|---|
| Stores claims, user ID, business ID | `Chi` (`middleware/chi.go:68-74`) | `Gin` (`middleware/gin.go:60-65`) |
| One permission | `RequirePermission` (`middleware/chi.go:81`) | `RequirePermissionGin` (`middleware/gin.go:71`) |
| One role | `RequireRole` (`middleware/chi.go:104`) | `RequireRoleGin` (`middleware/gin.go:95`) |
| Any permission | `RequireAnyPermission` (`middleware/chi.go:127`) | `RequireAnyPermissionGin` (`middleware/gin.go:119`) |
| All permissions | `RequireAllPermissions` (`middleware/chi.go:150`) | `RequireAllPermissionsGin` (`middleware/gin.go:143`) |
| Read back in a handler | `GetUserClaims`, `GetUserID`, `GetBusinessID` (`middleware/chi.go:171-190`) | `GetUserClaimsGin`, `GetUserIDGin`, `GetBusinessIDGin` (`middleware/gin.go:165-196`) |

There is no any-role or all-roles guard; `HasAnyRole` and `HasAllRoles` exist only as methods to call in code (`claims.go:79-97`).

Dependencies: token validation fills the claims (`auth.go:73-99`); `jwt.RegisteredClaims` supplies the standard fields (`claims.go:8`); the Gin versions need `gin-gonic/gin` (`middleware/gin.go:7`).

Tests: `claims_test.go` covers every helper, including empty and nil lists (`claims_test.go:183-229`). `middleware/chi_test.go:98-294` and `middleware/gin_test.go:109-323` are written for the guards' allow and deny paths, but see the import fault below.

## Boundaries and Failure Modes

The feature starts once claims exist and ends when the guard passes the request on or writes the refusal. It does not validate tokens (that is `ValidateToken`, `auth.go:68-100`) and does not check that a user or business ID is non-empty: the getters return an empty string when none is stored.

> "Returns empty string if not present." (`middleware/chi.go:179`)

Known fragile points:

- **Middleware tests import the wrong module.** Both files import `github.com/autom8y/autom8y-auth-go` (`middleware/chi_test.go:9`, `middleware/gin_test.go:8`), while the module is `github.com/autom8y/auth-client-go` (`go.mod:1`). `.know/test-coverage.md:27` records the package as failing setup, so the guards have no effective test coverage until this is fixed.
- **An empty "all" guard admits everyone authenticated.** `RequireAllPermissions()` with no arguments passes any request that has claims (`middleware/chi.go:159`, `claims.go:70-77`); the Gin twin does the same (`middleware/gin.go:153`). Take care when the list is built at run time.
- **Order matters, but fails closed.** A guard placed before authentication, or on a path listed in `SkipPaths`, finds no claims and returns 401 (`middleware/chi.go:54-58`, `middleware/chi.go:85-88`).
- **The two routers do not share storage.** Chi keys have the private type `contextKey` in the request context (`middleware/chi.go:12-23`); Gin keys are plain strings in the Gin context (`middleware/gin.go:11-15`, `middleware/gin.go:61-63`). Use the getter that matches the middleware.
- **Refusals differ by router and cannot be customised.** Chi guards send a JSON-looking string through `http.Error`, which labels it plain text, and join the role or permission name in unescaped (`middleware/chi.go:91-93`, `middleware/chi.go:114-116`). Gin guards send encoded JSON (`middleware/gin.go:82-85`). `ErrorHandler` covers authentication failures only (`middleware/chi.go:34-36`).
- **`ErrPermissionDenied` is not a signal from here.** It is exported (`errors.go:32-33`), but the guards write 403 directly and the checks return only a boolean (`middleware/chi.go:90-95`, `claims.go:40`).
- **Guards are duplicated by hand.** A behaviour change must be made in both `middleware/chi.go:79-169` and `middleware/gin.go:69-163`.
- **JSON tags are a contract with the token issuer.** Renaming one, such as `json:"permissions"` (`claims.go:23`), would leave the field empty and turn checks into refusals.
