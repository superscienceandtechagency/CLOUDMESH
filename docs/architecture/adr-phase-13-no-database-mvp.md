# ADR — Phase 13 No-Database MVP

**Status:** Accepted

**Decision scope:** Current CLOUDMESH MVP only

## Context

CLOUDMESH is a standalone, local, read-only Kubernetes management platform with a Go BFF, Keycloak OIDC Authorization Code Flow with PKCE, server-managed application sessions, server-managed authorization mappings, client-go, and one server-configured Kubernetes cluster.

The repository currently uses:

- a process-local in-memory application session store;
- a process-local in-memory OIDC login-transaction store;
- a process-local in-memory workload cursor store;
- an operator-managed YAML authorization mapping file;
- environment-backed application configuration;
- the Kubernetes API for live resource data;
- structured stdout logging.

The browser receives an opaque application session cookie. OIDC tokens remain server-side and are not browser credentials. Kubernetes credentials remain server-side and separate from OIDC and application session credentials.

## Decision

CLOUDMESH will not introduce PostgreSQL or another database in the current MVP.

This is an intentional architecture decision, not a deferred implementation gap.

The MVP will retain:

- operator-managed YAML for authorization mappings;
- process-local in-memory application sessions;
- process-local in-memory OIDC login transactions;
- process-local in-memory workload pagination cursors;
- live Kubernetes API reads through client-go;
- server-side handling of OIDC tokens;
- structured log output without persistent application audit storage.

No database dependency, migration, connection pool, repository adapter, SQL schema, Redis store, or database infrastructure is adopted.

## Data ownership and lifecycle

| Data | Owner | Lifecycle |
|---|---|---|
| OIDC login transaction | Go transaction store | 5-minute process-local lifetime |
| Application session | Go session store | 15-minute idle and 8-hour absolute lifetime |
| Session CSRF secret | Go session record | Session lifetime |
| Workload cursor | Go cursor store | 10-minute maximum lifetime |
| Principal/namespace mapping | Operator-managed YAML file | Reloaded and validated per authorization decision |
| Kubernetes live resources | Kubernetes API | Retrieved live; not cached or persisted |
| Application configuration | Environment and validated startup config | Deployment/process lifetime |
| Audit/security events | Structured stdout logs | External retention is not defined |

Restart behavior is explicit:

- application sessions are lost;
- login transactions are lost;
- workload cursors are lost;
- authorization mappings persist because they are operator-managed files;
- live Kubernetes data remains live;
- no horizontal process replication or shared revocation is claimed.

## Alternatives considered

### PostgreSQL for sessions

Rejected for the MVP. It would add a database driver, connection lifecycle, migration, backup, expiry, revocation, outage handling, credential management, and cross-process complexity without a demonstrated durability or scaling requirement.

### PostgreSQL for authorization mapping

Rejected. It would create a second or replacement authorization authority and could diverge from the operator-managed file. The approved mapping remains file-backed and fail-closed.

### PostgreSQL for cursors

Rejected. Public workload cursors are short-lived opaque keys with server-side Kubernetes continuation state. Process restart can invalidate them; no cross-process cursor requirement exists.

### PostgreSQL for live Kubernetes data

Rejected. Kubernetes is the source of truth for Namespaces, Pods, Deployments, and Services. Mirroring those resources would create stale state and unnecessary synchronization.

### PostgreSQL for audit events

Rejected. No audit retention requirement or compliance policy is established. Structured stdout logging remains the MVP boundary.

### Broad PostgreSQL application store

Rejected. It would combine credentials, authorization metadata, sessions, and operational data in one infrastructure dependency and increase migration and failure scope.

## Reasons for rejection

PostgreSQL is not justified when the decision criteria are evaluated against the MVP:

- no restart-durable session requirement;
- no cross-process session or logout requirement;
- no cross-process cursor requirement;
- no durable authorization-metadata requirement;
- no Kubernetes resource mirroring requirement;
- no database-backed audit-retention requirement;
- no formal organization or cluster registry requirement;
- no approved horizontal replication requirement;
- no concrete backup or restore requirement.

## Security implications

The no-database decision reduces the authentication and authorization attack surface:

- no database is an alternate authentication authority;
- OIDC tokens are not persisted;
- browser cookies contain only opaque identifiers;
- session and CSRF secrets remain server-side;
- authorization remains keyed by exact validated `(issuer, subject)`;
- mapping-source failure remains fail-closed;
- mapping is reloaded for each authorization decision;
- application authorization remains independent from Kubernetes RBAC;
- Kubernetes credentials remain separate from OIDC and sessions;
- no Kubernetes Secret or resource object is mirrored into application storage.

The decision accepts process-local availability and restart trade-offs. A database outage cannot affect this MVP because no database exists in the critical path.

## Operational trade-offs

Accepted limitations:

- sessions end on backend restart;
- login transactions end on backend restart;
- workload cursors end on backend restart;
- logout and session revocation are reliable only within the running process;
- horizontal process replication is unsupported;
- distributed session migration is unsupported;
- distributed rate and revocation state are unsupported;
- audit retention depends on external log collection;
- mapping file permissions and atomic operator replacement remain operational controls.

These are accepted MVP constraints, not missing database implementation.

## Conditions for reassessment

PostgreSQL or another database should be reassessed only after a concrete requirement, such as:

- required session continuity across backend restarts;
- shared sessions across two or more backend processes;
- distributed logout or revocation;
- durable authorization metadata owned by application storage;
- formal organization membership;
- durable organization or namespace ownership data;
- cluster registry or multi-cluster support;
- approved durable audit/security-event retention;
- repeatable backup and recovery requirements for application state.

An alternative or database must also justify migration, outage, consistency, credential, and backup complexity.

## Consequences

- No Phase 13 runtime implementation is required.
- No PostgreSQL or other database dependency is added.
- No SQL migration or schema is created.
- The authorization mapping remains the file-based authority.
- The process-local session design remains accepted.
- Process-local cursors remain accepted.
- Live cluster resources remain Kubernetes-owned.
- Future database work requires a separate architecture decision and implementation phase.
