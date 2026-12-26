---
domain: feat/jwks-key-management
generated_at: "2026-12-26T12:34:06Z"
expires_after: "14d"
source_scope:
  - "./jwks.go"
  - "./auth.go"
  - "./auth_test.go"
  - "./.know/architecture.md"
generator: theoros
source_hash: "gitidx-v1:92a6d1803bad52e308a0249f2ae064a3e6fe8793541b963201067e4464243748"
source_commit: "956cc6791b3486f255ecaf5f19b8c24e328b2b26"
evidence_hash: "gitidx-v1:e92f355439050617393a84f6c3dccab16a05eeed0f057d28cc4c503b325453d4"
anchor_source: "stamp-pin"
stamp: {pin_id: "513a6df22f602d82", pin_commit: "956cc6791b3486f255ecaf5f19b8c24e328b2b26", body_sha256: "97d09d944b53e2f9fb24bcd1271019016709dd6bd2a99c0a229b8650749ffa33"}
confidence: 0.95
format_version: "1.0"
---

# JWKS key fetching, caching and refresh

Library behaviour below was read from source at the pinned versions, keyfunc v3.7.0 (`go.mod:6`) and jwkset v0.11.0 (`go.mod:12`), and was not executed. Library locations are written `module@version/file:line`.

## Purpose and design rationale

A service that accepts the auth service's JWTs needs that service's public keys. This feature gets them from a JWKS URL, so no shared secret is needed (`CHANGELOG.md:34`), and supplies them to the token parser (`auth.go:76-83`). A caller can leave the URL and issuer blank and get the platform defaults (`jwks.go:46-54`).

The main design choice is delegation: this repo writes no HTTP, cache or scheduling code of its own.

> `// keyfunc v3 handles caching and background refresh internally` (`jwks.go:59`)

- Benefit: `jwks.go` stays a thin wrapper of 107 lines.
- Cost: the library's defaults decide the behaviour, and some differ from what this repo's names and README promise (see Boundaries).
- The feature arrived whole in the initial release, commit `c794fc8`. Neither that commit message nor the source comments record rejected alternatives.

## Conceptual model

- **JWKS**: the published set of public keys. **kid**: the key ID in a token header that selects one of them.
- **`JWKSClient`**: holds the current key set behind a read-write lock, plus URL, TTL and issuer (`jwks.go:20-26`). The issuer is only carried here; the parser checks it (`auth.go:81`).
- **Key function**: the callback the JWT parser calls to find the key for a token (`jwks.go:73-78`).

Keys are fetched at four moments:

1. **Construction**: one blocking fetch (`github.com/MicahParks/jwkset@v0.11.0/storage.go:321-323`).
2. **Every hour**, in a background goroutine (`github.com/MicahParks/jwkset@v0.11.0/http.go:103`).
3. **Unknown kid**: a fetch inside the validation call, limited to one per 5 minutes (`github.com/MicahParks/jwkset@v0.11.0/http.go:90`, `http.go:167-188`). This is the automatic path for key rotation.
4. **`Refresh(ctx)`**: replaces the whole key set object.

> `// Recreate the keyfunc to force a refresh` (`jwks.go:99`)

A successful fetch by paths 2 or 3 replaces all stored keys, so withdrawn keys disappear; a failed one leaves the old keys in place (`github.com/MicahParks/jwkset@v0.11.0/storage.go:255-293`).

## Implementation map

| Piece | Where |
|---|---|
| Default URL and TTL constants | `jwks.go:14`, `jwks.go:17` |
| `JWKSConfig`, `NewJWKSClient` | `jwks.go:29-41`, `jwks.go:45-71` |
| `Keyfunc`, `GetIssuer`, `Close`, `Refresh` | `jwks.go:74`, `jwks.go:81`, `jwks.go:87`, `jwks.go:95` |
| Construction from the public `Config` | `auth.go:45-54` |
| Use during validation | `auth.go:76-83` |
| Key-lookup failure mapped to `ErrUnknownKeyID` | `auth.go:162-164` |
| `ErrJWKSFetch`, `ErrUnknownKeyID` | `errors.go:24`, `errors.go:21` |

Flow: `NewClient` builds a `JWKSClient`, which builds the keyfunc and does the first fetch. Later, the Chi and Gin middleware call `ValidateTokenFromHeader` (`middleware/chi.go:62`, `middleware/gin.go:53`), and `ValidateToken` passes the key function to the parser:

> `c.jwks.Keyfunc(),` (`auth.go:79`)

**Tests** cover little of this. `TestDefaultConstants` checks the two constants (`auth_test.go:297-304`). `TestJWKSClientConfigDefaults` recomputes the defaults itself instead of calling the constructor (`auth_test.go:271-294`), and `TestClientClose` uses a nil JWKS client (`auth_test.go:352-361`). No test calls `NewJWKSClient`, `NewClient` or `Refresh`, or starts a fake JWKS server. `Config.JWKSURL` (`auth.go:16`) is the place to plug one in.

## Boundaries and failure modes

The feature does NOT check signatures, algorithm, expiry or issuer; the JWT parser does (`auth.go:76-83`). It does not read the environment: settings come only from the config structs (`auth.go:13-29`, `jwks.go:29-41`).

Known fragile points:

- **`CacheTTL` has no effect.** It is defaulted and stored (`jwks.go:49-51`, `jwks.go:68`), then never read. The constructor receives only a context and the URL:
  > `kf, err := keyfunc.NewDefaultCtx(ctx, []string{cfg.JWKSURL})` (`jwks.go:60`)

  The README's "Default TTL: 5 minutes" (`README.md:402`) is therefore wrong: refresh is hourly. A withdrawn key can stay trusted for about an hour, or longer if fetches fail. `NewDefaultOverrideCtx` accepts an interval (`github.com/MicahParks/keyfunc/v3@v3.7.0/keyfunc.go:107-126`); a fix must cover both `jwks.go:60` and `jwks.go:100`.
- **A failed first fetch is not returned.** The library only logs it (`github.com/MicahParks/jwkset@v0.11.0/http.go:92-102`, `storage.go:325-331`), so `NewClient` succeeds with no keys. `ErrJWKSFetch` (`jwks.go:62`) appears for setup errors such as an unparsable URL. An outage then tends to surface as `ErrUnknownKeyID` (`auth.go:162-164`).
- **`Refresh` can make things worse.** For the same reason it returns nil after a failed fetch, having swapped a working key set for an empty one (`jwks.go:100-106`).
- **`Refresh` keeps the caller's context.** That context also ends the hourly goroutine (`github.com/MicahParks/jwkset@v0.11.0/storage.go:295-312`), so a request-scoped one stops hourly refresh when it ends. The unknown-kid path still works.
- **`Refresh` blocks validation.** It holds the write lock during the fetch (`jwks.go:96-100`), which may last up to the library's one-minute timeout (`github.com/MicahParks/jwkset@v0.11.0/storage.go:240-242`), while `Keyfunc()` needs the read lock (`jwks.go:75`).
- **`Refresh` is out of reach for `Client` users.** The `jwks` field is private (`auth.go:33`) and nothing in the repo calls `Refresh`. They have only the automatic paths.
- **`Close` releases nothing.** It takes and drops the lock (`jwks.go:87-91`). The construction context is `context.Background()` (`jwks.go:56`), so the goroutine lives as long as the process, and each `Refresh` with an uncancelled context adds another.
- **Unknown kids are rate-limited.** Once the 5-minute allowance is spent, a token signed with a newly rotated key can be rejected until a later fetch. `ValidateToken` takes no context (`auth.go:68`), so a caller cannot bound the fetch it may trigger.

Before changing `jwks.go`, add tests against a local JWKS server covering rotation, outage and `Refresh`.
