---
domain: db
generated_at: "2026-12-26T12:09:12Z"
expires_after: "7d"
source_scope:
  - "./**/*.go"
  - "./go.mod"
generator: theoros
source_hash: "gitidx-v1:0de6867d0ee8200ee6783dffa9bd5a994913096b9d2ddfc9dc591116e9b63537"
source_commit: "6f6f3f1328cb18d205bbca4009798ada2ec75b65"
evidence_hash: "gitidx-v1:97f7960d2941862591b6f13ba8a389d1a46fcdd9f5727639d688fe0b6b4e4015"
anchor_source: "stamp-pin"
stamp: {pin_id: "433c5cd5d5887195", pin_commit: "6f6f3f1328cb18d205bbca4009798ada2ec75b65", body_sha256: "aab0ff63c4c2106e19024db24bfa2f02339278aa02dd7d16f6603e6252d92f05"}
confidence: 0.95
format_version: "1.0"
update_mode: "full"
incremental_cycle: 0
max_incremental_cycles: 3
---

# Database Schema

**Status**: No database layer detected.

This project does not manage a relational schema. If incorrect, check for:
ORM model files, migration directories, or driver dependencies.

It is a JWT-validation library: its three direct dependencies are a JWKS key-function library, the Gin web framework and a JWT library (`go.mod:5-9`), for example `github.com/golang-jwt/jwt/v5 v5.2.2` (`go.mod:8`). None is a database driver or ORM. The only state it holds is the in-memory JWKS key function, `keyfunc  keyfunc.Keyfunc` (`jwks.go:22`).

## Tenant identifier for consumers

The tenant key exists here only as a token claim, documented as "BusinessID is the tenant/organization UUID." (`claims.go:13-14`). Consumers that filter their own database by it must check for an empty value themselves: `ValidateToken` has no check on it (`auth.go:68-100`), and the context accessor discards the lookup result, `businessID, _ := ctx.Value(BusinessIDKey).(string)` (`middleware/chi.go:188`), so a missing value comes back as an empty string.
