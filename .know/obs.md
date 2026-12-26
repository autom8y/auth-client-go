---
domain: obs
generated_at: "2026-12-26T12:09:25Z"
expires_after: "7d"
source_scope:
  - "./**/*.go"
  - "./go.mod"
generator: theoros
source_hash: "gitidx-v1:0de6867d0ee8200ee6783dffa9bd5a994913096b9d2ddfc9dc591116e9b63537"
source_commit: "6f6f3f1328cb18d205bbca4009798ada2ec75b65"
evidence_hash: "gitidx-v1:8f623ccdaafaddb4e430554d204d890f5695467647835f5c477c1be477b6ac67"
anchor_source: "stamp-pin"
stamp: {pin_id: "6a9744a5800bc595", pin_commit: "6f6f3f1328cb18d205bbca4009798ada2ec75b65", body_sha256: "5a0effcd8e78e522a680f5d3ab29cf846b940ea96471d7cf052199a8f344935f"}
confidence: 0.95
format_version: "1.0"
update_mode: "full"
incremental_cycle: 0
max_incremental_cycles: 3
---

# Observability

**Status**: No observability stack detected.

This repo is a Go library with no telemetry of its own. No non-test source file imports a logger, metrics or tracing package (`auth.go:3-10`, `jwks.go:3-11`, `errors.go:4`, `middleware/chi.go:4-9`, `middleware/gin.go:3-8`), and `go.mod:5-40` lists no telemetry SDK. The tracked files hold no telemetry agent config, push credentials, SLOs, alert rules, dashboards or runbooks. The direct dependencies are key fetching, HTTP routing and JWT parsing only:

> `github.com/MicahParks/keyfunc/v3 v3.7.0` (`go.mod:6`)

The README's logging line and its `/metrics` skip path are advice to the consuming service, not features of this library (`README.md:375`, `README.md:383-386`).

## What a consuming service can observe

Failures surface only as returned errors and HTTP responses, so instrumentation belongs in the consumer.

- **Authentication failures**: the `ErrorHandler` hook is the one place the middleware hands over the error (`middleware/chi.go:62-66`, `middleware/gin.go:53-58`). Setting it replaces the default 401 writer (`middleware/chi.go:47-50`, `middleware/gin.go:39-42`), so a handler added for counting must also write the response.
  > `errorHandler(w, r, err)` (`middleware/chi.go:64`)
- **Permission and role denials bypass that hook**: the `Require*` middleware write their 401 or 403 directly (`middleware/chi.go:85-95`, `middleware/gin.go:74-87`) and never return `ErrPermissionDenied`, which is only declared (`errors.go:33`). Count these from response status in an outer middleware.
- **Classify by sentinel, not message**: `ValidationError` unwraps to its sentinel (`errors.go:57-59`), so `errors.Is` gives stable labels. Some messages carry the underlying library's text (`auth.go:163`, `auth.go:167`).
- **Audit correlation**: the token ID is available through `GetJTI` (`claims.go:35`).

## Blind spots

- **Key fetching**: `ErrJWKSFetch` is returned only when the client is created or `Refresh` is called (`jwks.go:60-63`, `jwks.go:100-103`). Background refresh is delegated to the dependency, and this library exposes no callback, counter or last-refresh time for it.
  > `// keyfunc v3 handles caching and background refresh internally` (`jwks.go:59`)
- **Cache age**: `CacheTTL` is stored but never passed to the key fetcher (`jwks.go:60`, `jwks.go:68`). Do not base a freshness alert on the configured value.
- **Revocation**: `ErrTokenRevoked` is declared but no code returns it (`errors.go:27`), so an absence of revocation errors says nothing about revoked tokens.
