# CLOUDMESH — Phase 13 Data Classification

## 1. Classification rules

- Sensitive: authentication, authorization, credential-adjacent, or security-state data.
- Live-only: data that must reflect Kubernetes state and need not be copied.
- No established retention: no requirement has been approved.
- No PostgreSQL unless a specific category requires restart or cross-process persistence.

## 2. Category analysis

### User identity references

- Storage: session `Principal{Issuer, Subject}` in memory.
- Restart persistence: no.
- Sensitive: medium; identity metadata.
- Reads/writes: high read, low write.
- Consistency: exact issuer and subject must match OIDC validation.
- Retention: session expiry only.
- PostgreSQL: not justified.
- Safest alternative: current in-memory session plus exact pair.

### User-to-namespace authorization mapping

- Storage: operator-managed YAML file.
- Restart persistence: yes through file.
- Sensitive: high.
- Reads/writes: read per request; operator file writes.
- Consistency: full-document validation before activation.
- Retention: operator-owned; no application retention policy.
- PostgreSQL: not justified.
- Safest alternative: restricted local file with atomic operator replacement.

### Workload authorization grants

- Storage: `workloadNamespaces` in the YAML file.
- Restart persistence: yes through file.
- Sensitive: high.
- Reads/writes: read per request; operator file writes.
- Consistency: separate from visibility and exact namespace match.
- Retention: operator-owned.
- PostgreSQL: not justified.
- Safest alternative: file authority, full-source validation, no cache.

### OIDC session state

This refers to the five-minute login transaction state:

- Storage: process-local transaction map.
- Restart persistence: no.
- Sensitive: high because nonce, state, and PKCE verifier are security values.
- Reads/writes: create and consume once.
- Consistency: atomic consume and binding match.
- Retention: five-minute TTL.
- PostgreSQL: not justified.
- Safest alternative: memory-only, bounded store.

### Application sessions

- Storage: process-local session map.
- Restart persistence: no.
- Sensitive: high for CSRF and session state.
- Reads/writes: every protected request resolves; logout mutates.
- Consistency: idle/absolute expiry and revocation must be atomic in the process.
- Retention: 15-minute idle and 8-hour absolute configured values.
- PostgreSQL: not justified.
- Safest alternative: memory-only, opaque cookie.

### OIDC tokens

- Storage: no application persistence.
- Restart persistence: no.
- Sensitive: high if present.
- Reads/writes: exchange and validation only.
- Consistency: provider validation on login.
- Retention: none.
- PostgreSQL: not justified.
- Safest alternative: no storage and server-side only if a future need requires transient handling.

### Pagination cursor state

- Storage: process-local cursor map.
- Restart persistence: no.
- Sensitive: high enough to bind continuation and authorization context.
- Reads/writes: create first page, resolve continuation page.
- Consistency: principal, session, cluster, resource, namespace, limit, and expiry.
- Retention: ten-minute maximum.
- PostgreSQL: not justified.
- Safest alternative: opaque random key and server-side Kubernetes continuation.

### Application configuration

- Storage: environment variables and validated `Config`.
- Restart persistence: deployment environment.
- Sensitive: OIDC and TLS inputs are sensitive; kubeconfig credentials remain external.
- Reads/writes: startup and operator configuration.
- Consistency: startup validation.
- Retention: deployment-managed.
- PostgreSQL: not justified.
- Safest alternative: environment and restricted files outside source control.

### Audit events and security events

- Storage: structured stdout request logging.
- Restart persistence: depends on external log collection.
- Sensitive: medium; must exclude secrets and mapping values.
- Reads/writes: append for requests.
- Consistency: correlation ID and sanitized status.
- Retention: not established.
- PostgreSQL: not justified because no retained audit product requirement exists.
- Safest alternative: stdout logs plus separately managed log retention.

### Organization membership

- Storage: no implementation.
- Restart persistence: not applicable.
- Sensitive: high if introduced.
- Reads/writes: future membership evaluation.
- Consistency: future server-managed authority.
- Retention: not established.
- PostgreSQL: deferred.
- Safest alternative: no implementation for MVP.

### Cluster registry

- Storage: no implementation; one server-configured cluster.
- Restart persistence: configuration-owned.
- Sensitive: high for connection and credential metadata.
- Reads/writes: startup.
- Consistency: cluster ID and kubeconfig must match.
- Retention: deployment-managed.
- PostgreSQL: deferred.
- Safest alternative: server configuration only.
