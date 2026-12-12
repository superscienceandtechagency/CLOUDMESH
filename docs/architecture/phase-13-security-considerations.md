# CLOUDMESH — Phase 13 Security Considerations

## 1. No database security boundary

The selected MVP has no PostgreSQL credential, connection, or database outage surface.

Current sensitive state is protected as follows:

- application sessions and CSRF secrets are process-local;
- OIDC login transactions are process-local;
- workload cursors are process-local and opaque;
- browser cookies contain only opaque session or pre-auth identifiers;
- authorization policy is an operator-managed file;
- Kubernetes credentials remain server configuration.

## 2. Session revocation

In-memory revocation is reliable within the process. The process exit or configuration generation change invalidates records. There is no durable revocation store.

If PostgreSQL becomes necessary for shared sessions, revocation must be checked transactionally and stale database records must not survive expiry or logout.

## 3. Concurrent requests

The in-memory session and cursor stores use mutexes. Future durable session implementation must use transactions or conditional updates for revocation and expiry.

The authorization mapping file must be loaded and validated for each request. A changed file must take effect on the next authorization decision; a source failure must deny rather than retain stale grants.

## 4. Database unavailability

PostgreSQL is not in the MVP critical path. Therefore it cannot currently cause an authentication or authorization outage.

A future database-backed state implementation must:

- fail closed for authorization and protected session resolution;
- return sanitized errors;
- avoid empty-success fallback;
- distinguish database outage from ordinary no-access;
- not bypass the exact principal or Kubernetes authorization checks.

## 5. At-rest and in-transit protection

Current sensitive in-memory values are not written to source control or Kubernetes resource objects. A future PostgreSQL deployment must:

- use TLS for remote database connections;
- store database credentials outside source control;
- separate database credentials from OIDC and Kubernetes credentials;
- hash or protect any durable secret material only when justified;
- avoid storing raw OIDC tokens, refresh tokens, browser session cookies, CSRF secrets, or Kubernetes credentials.

## 6. Authorization separation

PostgreSQL must never become an alternate authentication authority or replace the exact `(issuer, subject)` identity model. It must not infer identity from email or display name.

Application authorization remains separate from Kubernetes RBAC. A future database outage or stale row must not cause Kubernetes calls.

## 7. Mapping integrity

The local YAML file must remain restricted to operators. Malformed or unavailable source behavior must fail closed.

Future database-backed authorization must reproduce:

- full document validation;
- duplicate identity rejection;
- duplicate namespace rejection;
- exact issuer validation;
- namespace-name validation;
- per-request revalidation;
- revocation on grant removal.

## 8. Backup and recovery

No database backup is required for the MVP.

If PostgreSQL is introduced later:

- session and cursor data may need no backup due to short TTL;
- authorization and audit data require separately justified backup policies;
- restore must not merge stale grants or revive revoked identities;
- database credentials and backups require access control.

## 9. Logging and data leakage

The application must not log:

- session identifiers;
- CSRF secrets;
- PKCE or OIDC values;
- mapping file contents;
- database credentials;
- raw Kubernetes objects or Secret-related data.

Future repositories must use parameterized queries and sanitized errors.

## 10. Final security decision

No database credentials or connections are part of the MVP. The process-local stores and operator-managed mapping file remain the approved security and operational model.
