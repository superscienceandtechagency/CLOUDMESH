# CLOUDMESH — Phase 13 Test Matrix

## 1. Baseline persistence tests

| Case | Expected |
|---|---|
| Backend restart | Sessions, transactions, and cursors are lost as documented |
| Logout in running process | Session revoked and cookie invalid |
| Session idle expiry | Session invalid |
| Session absolute expiry | Session invalid |
| Login transaction replay | Rejected once |
| Login transaction expiry | Rejected |
| Cursor expiry | Rejected |

## 2. Authorization mapping tests

| Case | Expected |
|---|---|
| Valid mapping reload | Current grants are used |
| Mapping removal | `authorization-source-unavailable`; no adapter call |
| Mapping parse failure | `authorization-source-unavailable`; no adapter call |
| Duplicate principal | Source invalid; no adapter call |
| Duplicate namespace | Source invalid; no adapter call |
| Malformed namespace | Source invalid; no adapter call |
| Mapping grant removed | New request denied |
| Mapping grant removed between pages | Continuation denied; no adapter call |

## 3. No-PostgreSQL invariants

| Case | Expected |
|---|---|
| PostgreSQL unavailable/not configured | No effect because no dependency exists |
| Runtime database package import | Phase 13 prohibited; must remain absent |
| Database migration startup | No migration or database startup |
| Secret or OIDC token persistence | Never present |
| Kubernetes resource persistence | Never present |
| Authorization database authority | Never present |

## 4. Future PostgreSQL tests, if justified

These tests are deferred and must not be implemented as MVP behavior:

- database connection outage;
- migration incompatibility at startup;
- transaction rollback on grant update;
- concurrent revoke and resolve;
- session expiry in a shared store;
- cursor reuse after revocation;
- duplicate and foreign-key constraints;
- SQL injection resistance;
- backup and restore round trip;
- stale authorization fallback rejection;
- mapping-source/database outage fail close.

## 5. OpenAPI and dependency validation

| Case | Expected |
|---|---|
| OpenAPI version | `3.1.1` |
| Approved routes | Exactly four |
| Protected API security | Cookie-only `sessionCookie` |
| Bearer/OAuth2/OIDC API scheme | Absent |
| Go dependency set | No PostgreSQL dependency introduced |
| Runtime code | Unchanged |

## 6. Required baseline commands

```bash
GOTOOLCHAIN=go1.27.4 go test ./...
git diff --check
```

## 7. Final no-database evidence

The baseline validation must show no database dependency and no runtime database initialization. Restart, migration, and replication tests for PostgreSQL are deferred because PostgreSQL is outside the MVP.
