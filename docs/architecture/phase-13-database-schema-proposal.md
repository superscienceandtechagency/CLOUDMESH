# CLOUDMESH — Phase 13 Database Schema Proposal

## Applicability

**Not applicable to the current MVP.**

PostgreSQL is not recommended, so no runtime or migration schema is adopted. This document records the boundary and prevents a future implementation from silently replacing the approved file authority.

## 1. No-table recommendation

Do not create PostgreSQL tables for:

- user identities;
- namespace visibility;
- workload grants;
- application sessions;
- OIDC login transactions;
- OIDC tokens;
- workload cursors;
- organizations;
- cluster registry;
- Kubernetes resource mirrors.

## 2. Conditional future boundary

If PostgreSQL is later justified, a separate implementation phase must decide which data is authoritative. It must not be implemented in this phase.

The minimum future responsibilities may be:

- application session records only if durable/shared sessions are required;
- audit-event metadata only if durable retention is approved;
- authorization metadata only if server-managed file authority is deliberately replaced or supplemented;
- organization membership only after formal organization support is approved;
- cluster registry only after multi-cluster support is approved.

## 3. Rejected schema categories

The following are rejected for the MVP:

```text
principal
namespace_visibility
workload_grant
oidc_transaction
app_session
oidc_token
pagination_cursor
kubernetes_resource
secret
```

The `oidc_token`, `secret`, `kubeconfig`, and `pagination_cursor` concepts must never become database schemas in this security model.

## 4. Future schema constraints, if separately approved

Any future authorization schema must preserve:

- exact `(issuer, subject)` unique identity;
- no email or display-name alternate key;
- server-managed source status;
- namespace DNS-1123 validation;
- full-document or transaction consistency;
- fail-closed database outages;
- no stale authorization fallback;
- parameterized access;
- no secrets or raw Kubernetes resources;
- explicit foreign keys and unique constraints;
- indexes matched to actual lookups.

## 5. Future migration artifact location

No migration artifact is created by this phase. A later implementation would require reviewed SQL migrations and test database verification.

## 6. ER implication

```mermaid
flowchart LR
  A[PostgreSQL] -. not in current MVP .-> B[No application table]
  C[YAML mapping file] --> D[Per-request authorizer]
  E[In-memory session store] --> D
  D --> F[Kubernetes adapter]
```

This diagram represents a deliberately absent database dependency, not a proposed schema.

## 7. Final applicability

The proposal is permanently **NOT APPLICABLE** for the current MVP. It must not be used as a backlog implementation checklist until a future architecture decision changes the no-database ADR.
