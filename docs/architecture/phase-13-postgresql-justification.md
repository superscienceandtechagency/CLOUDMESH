# CLOUDMESH — Phase 13 PostgreSQL Justification

## Decision

**Recommendation: continue with the current configuration and process-local in-memory approach. Do not introduce PostgreSQL in the MVP.**

## 1. Decision evidence

No current category requires PostgreSQL:

1. Exact principal identity is derived at authentication and stored in short-lived sessions.
2. Authorization mappings are operator-managed YAML and loaded from disk.
3. Kubernetes resources are live cluster state and must not be mirrored.
4. OIDC tokens are not retained.
5. Login transactions and application sessions are intentionally process-local.
6. Workload cursors are short-lived continuation records.
7. No audit retention requirement exists.
8. Organizations and cluster registries are explicitly deferred.
9. Horizontal scaling is not an MVP requirement.
10. The repository has no database dependency or migration infrastructure.

## 2. Option comparison

| Criterion | A. Current in-memory/file model | B. PostgreSQL sessions plus state | C. Broad PostgreSQL store |
|---|---|---|---|
| Security | Small surface; opaque server secrets | More credential, encryption, and outage concerns | Largest authority and leakage surface |
| Complexity | Low | Moderate | High |
| Reliability | Restart loss accepted; local-only | Requires database HA or fail-closed outage handling | Many backup/recovery and migration dependencies |
| Scalability | Single process by ADR | Enables shared sessions | Enables broad metadata sharing |
| Consistency | Local mutex and file reload | Transaction and expiry correctness needed | Complex authorization consistency |
| Backup/recovery | External config backup only | Database backup and restore required | Broadest backup scope |
| Development/testing | Existing Go tests | Add driver, migrations, test database | Largest test matrix |
| Migration | No schema migration | Schema and session transition | Multiple schemas and compatibility paths |
| Future multi-user | Limited by process-local state | Supports shared state | May support future metadata |
| MVP fit | Direct and sufficient | Not demonstrated | Overengineering |

## 3. Option A selected

Continue with:

- process-local sessions;
- process-local login transactions;
- process-local workload cursors;
- file-based server-managed authorization mapping;
- environment/config validation;
- live Kubernetes reads;
- stdout structured logs.

This satisfies current local-only MVP requirements. It avoids adding database credentials, network availability, schema migrations, backup responsibilities, or a second authorization authority.

## 4. When PostgreSQL would become justified

PostgreSQL becomes a candidate only after a concrete requirement appears:

- durable or shared application sessions across processes;
- durable authorization metadata owned by a database instead of a file;
- formally implemented organization membership;
- durable cluster registry;
- durable audit/security-event retention with an approved retention policy;
- multiple replicas or operational requirements that exceed process-local storage.

The next step must be a separate, evidence-based design. It must not be justified solely by anticipated scale.

## 5. Consequences of the decision

Accepted consequences:

- sessions and login transactions disappear on restart;
- workload cursors disappear on restart;
- logout and revocation are reliable within the running process;
- horizontal process replication is unsupported;
- authorization policy changes are observed through file reload on each request;
- Kubernetes remains the live resource source.

## 6. Security outcome

The no-PostgreSQL decision:

- keeps OIDC tokens out of persistent storage;
- keeps CSRF and session secrets in memory;
- preserves exact `(issuer, subject)` identity;
- preserves the file mapping as authorization authority;
- avoids database availability from becoming a second authentication outage;
- keeps Kubernetes RBAC separate from application authorization.

## 7. Rejected data mirroring

The following must not be added to PostgreSQL:

- raw OIDC access or refresh tokens;
- browser cookies or session identifiers as durable plaintext;
- Kubernetes Secrets or raw resource objects;
- kubeconfig contents or Kubernetes credentials;
- email or display-name as an identity key;
- a database copy of authorization policy that silently diverges from the file authority.

## 8. Final decision

The no-database architecture is intentional and accepted for the MVP. It does not require a later database implementation to be considered complete.
