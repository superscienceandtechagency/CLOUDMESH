# CLOUDMESH — Phase 13 Data Storage Audit

## Status

Design-only audit. PostgreSQL is not implemented or required by this phase.

## 1. Scope

This audit inventories every current application data category and determines whether it requires PostgreSQL for the local, single-cluster MVP.

## 2. Current architecture findings

### 2.1 Authentication

OIDC discovery and ID-token verification are performed by `backend/internal/auth/oidc/provider.go`. The backend validates issuer, subject, audience, nonce, authorized party, and temporal claims. It uses no email, username, or display-name claim as authorization identity.

The OIDC login transaction store is process-local and contains state, nonce, PKCE verifier, destination, binding, and short expiry. It is implemented in `backend/internal/auth/oidc/transaction.go`. These records expire after five minutes and disappear on process restart.

OIDC access or refresh tokens are not retained. The provider exchange produces only a subject and validated claims used to create an application session.

### 2.2 Application sessions

`backend/internal/auth/session/store.go` stores application sessions in a process-local map. A session record contains the exact `(issuer, subject)` principal, creation and activity timestamps, idle and absolute expiry, CSRF secret, configuration generation, and revoked state.

The browser receives only `__Host-cloudmesh_session`, an opaque opaque session identifier. Session secrets remain server-side. Logout sets the revoked state and removes the in-process record.

Session persistence across backend restarts is not a current requirement. The accepted ADR explicitly allows process-local in-memory sessions.

### 2.3 Authorization mapping

`backend/internal/authz/mapping.go` reads a local operator-managed YAML file on every authorization decision. Its entry key is exact `(issuer, subject)` and contains visible and workload namespace sets.

PostgreSQL is not the authorization authority. Mapping-source parse, read, validation, or availability failures fail closed.

### 2.4 Pagination cursors

`backend/internal/httpapi/cursor.go` stores workload cursors in a process-local map. Records contain the principal, session ID, cluster ID, resource, namespace, limit, Kubernetes continuation, and expiry. Public cursors are opaque 43-character base64url values.

Namespace `pageToken` remains unsupported. Cursors do not require database persistence for the MVP.

### 2.5 Live Kubernetes state

`backend/internal/k8s/adapter.go` retrieves live Namespaces, Pods, Deployments, and Services from Kubernetes. Domain summaries are mapped to allowlisted data and Kubernetes objects are not persisted.

### 2.6 Configuration

`backend/internal/config/config.go` loads application configuration from environment variables and validates it. The authorization mapping is a separate operator-managed file.

### 2.7 Logging and audit state

`backend/internal/logging/logging.go` writes structured request events to stdout. There is no audit-event table or persistent audit subsystem.

No audit retention requirement, compliance requirement, or durable security-event requirement is established in the accepted architecture.

## 3. Persistence matrix

| Data category | Current owner | Restart persistence | PostgreSQL required |
|---|---|---|---|
| Validated `(issuer, subject)` | Session record in memory | No | No |
| Authorization mapping | YAML file | Operator-managed file | No |
| Namespace visibility | Mapping file | Operator-managed file | No |
| Workload grants | Mapping file | Operator-managed file | No |
| OIDC login transaction | In-memory transaction store | No | No |
| Application session | In-memory session store | No | No |
| OIDC tokens | Not retained | Not required | No |
| Workload cursors | In-memory cursor store | No | No |
| Application configuration | Environment/config validation | External process environment | No |
| Audit/security events | Stdout structured logs | Retention external to app | Not established |
| Organization membership | Not implemented | Not applicable | Deferred |
| Cluster registry | Not implemented | Not applicable | Deferred |

## 4. Existing persistence abstraction

The repository has concrete process-local session and transaction types but no general database repository interface. The authorization provider interface is narrow and file-backed. Kubernetes and HTTP boundaries are already abstracted through interfaces.

PostgreSQL would add a new repository and connection lifecycle. It would not improve the mapping authority because the approved source remains a server-managed configuration file.

## 5. Audit conclusion

PostgreSQL is not justified for the MVP. The current data model is intentionally ephemeral or operator-owned:

- sessions are process-local;
- login transactions are short-lived;
- cursors are short-lived;
- authorization policy is file-owned;
- Kubernetes data is live and not cached;
- no durable audit or metadata requirement exists.

PostgreSQL should remain a future option triggered by a demonstrated persistence requirement, such as durable shared sessions or formally implemented organizations.

This is a final MVP decision, not an unfinished database implementation.

## 6. Accepted restart and replication limitations

- Backend restart removes application sessions, login transactions, and workload cursors.
- Authorization mappings persist only as operator-managed files and are reloaded on demand.
- Logout and revocation are process-local.
- Horizontal process replication is not supported.
- Kubernetes live resource data is not cached in application storage.
