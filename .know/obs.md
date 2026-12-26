---
domain: obs
generated_at: "2026-12-26T12:32:00Z"
expires_after: "7d"
source_scope:
  - "./**/*.go"
  - "./go.mod"
generator: theoros
source_hash: "gitidx-v1:0de6867d0ee8200ee6783dffa9bd5a994913096b9d2ddfc9dc591116e9b63537"
source_commit: "702fc61759b47cf1cb9aca779f06cbf489c477af"
evidence_hash: "gitidx-v1:e21df1d1c546e7c3191254ea00fe22eb93246fdbc5d5a8525532ee2216b31177"
anchor_source: "stamp-pin"
stamp: {pin_id: "f53c401ebff5022a", pin_commit: "702fc61759b47cf1cb9aca779f06cbf489c477af", body_sha256: "1a99810b23eefc91d040974b9b896a8283e850f5485bf3f7fad633742e90eeab"}
confidence: 0.95
format_version: "1.0"
update_mode: "full"
incremental_cycle: 0
max_incremental_cycles: 3
---

# Observability

**Status**: No observability stack detected.

This Go library emits no telemetry of its own: no source file imports a logger, metrics or tracing package, and `go.mod:5-40` lists no telemetry SDK. The repo holds no push credentials, SLOs, alert rules or runbooks. The README's logging line is advice to the consuming service, not a feature:

> `log.Info("request", "jti", claims.GetJTI(), "user", claims.GetUserID())` (`README.md:385`)

## What a consuming service can observe

- **Authentication failures**: only `ErrorHandler` receives the error from the middleware (`middleware/chi.go:62-66`, `middleware/gin.go:53-58`). It replaces the default 401 writer (`middleware/chi.go:47-50`, `middleware/gin.go:39-42`), so a counting handler must also write the response.
  > `errorHandler(w, r, err)` (`middleware/chi.go:64`)
- **Permission and role denials bypass that hook**: `Require*` middleware write 401 or 403 directly (`middleware/chi.go:85-95`, `middleware/gin.go:74-87`). Count them by response status in outer middleware. `ErrPermissionDenied` is declared but never returned (`errors.go:33`).
- **Classify by sentinel, not message**: `ValidationError` unwraps to its sentinel (`errors.go:57-59`), so `errors.Is` gives stable labels. Some messages carry the JWT library's text (`auth.go:163`, `auth.go:167`).

## Blind spots

- **Key fetching**: no callback, counter or last-refresh time; refresh is left to the dependency.
  > `// keyfunc v3 handles caching and background refresh internally` (`jwks.go:59`)

  `ErrJWKSFetch` comes only from client construction or `Refresh` (`jwks.go:60-63`, `jwks.go:100-103`), so its absence does not prove fetches work. RISK-001 (`.know/design-constraints.md:104`) records that a failing endpoint is only logged through `slog` by the dependency, while `NewClient` still succeeds. If so, that log is the only direct signal, and a rise in `ErrUnknownKeyID` (`auth.go:162-163`) can mean a key-fetch outage, not bad tokens. UNVERIFIED: the dependency source was not read.
- **Cache age**: `CacheTTL` is stored but never passed to the key fetcher (`jwks.go:60`, `jwks.go:68`). Do not base a freshness alert on it.
- **Revocation**: `ErrTokenRevoked` is declared but never returned (`errors.go:27`), so no revocation errors says nothing about revoked tokens.
