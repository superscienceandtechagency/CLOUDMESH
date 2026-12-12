# CLOUDMESH — Phase 13 Verification Evidence

## 1. Final decision

PostgreSQL is **not required or adopted** for the current MVP. The selected architecture is intentionally no-database.

The authoritative current state is:

- operator-managed YAML authorization mapping;
- process-local application sessions;
- process-local OIDC login transactions;
- process-local workload pagination cursors;
- Kubernetes API for live cluster resource data;
- server-side OIDC token handling;
- structured stdout logging.

No database implementation or dependency was added.

## 2. Data ownership verification

Repository evidence confirms:

- `backend/internal/auth/session/store.go` owns sessions in a process-local map.
- `backend/internal/auth/oidc/transaction.go` owns login transactions in a process-local map.
- `backend/internal/httpapi/cursor.go` owns workload continuation cursors in a process-local map.
- `backend/internal/authz/mapping.go` reads the operator-managed mapping file.
- `backend/internal/k8s/adapter.go` obtains live Kubernetes resource data.
- `backend/internal/config/config.go` owns validated environment-backed startup configuration.
- `backend/internal/logging/logging.go` writes structured events to stdout.

There is no PostgreSQL dependency in `go.mod` or database package in the repository.

## 3. Restart and replication findings

Accepted limitations are:

- backend restart removes application sessions;
- backend restart removes OIDC login transactions;
- backend restart removes workload cursors;
- logout and revocation are process-local;
- horizontal process replication is unsupported;
- authorization mappings survive in operator-managed files;
- live Kubernetes data is not persisted.

These limitations are accepted MVP behavior, not incomplete implementation.

## 4. Cross-phase consistency

Consistent accepted decisions:

- Phase 1 permits an in-memory initial session store and optional PostgreSQL only with a concrete need.
- Phase 6 recommends keeping mapping metadata file-backed and rejects database mirroring of Kubernetes resources and tokens.
- The Phase 7 ADR accepts process-local sessions and transactions.
- Phase 9 keeps server-managed file mapping as the authorization authority.
- Phase 12 preserves workload cursors, per-request authorization, and no organization or cluster API entity.
- The Phase 13 ADR and documents preserve exact `(issuer, subject)`, cookie-only authentication, and Kubernetes separation.

No genuine contradiction was found.

Phase 6 and Phase 13 describe a conditional future database model. These statements remain non-implemented alternatives, not an active MVP requirement.

No Phase 13 change rewrites the previous accepted architecture decisions.

## 5. Security evidence

The no-database decision preserves:

- exact `(issuer, subject)` identity;
- server-side OIDC token handling;
- opaque browser session cookie;
- server-managed mapping authority;
- per-request mapping reload;
- workload authorization before adapter calls;
- independent Kubernetes RBAC;
- separate Kubernetes credentials;
- fail-closed mapping-source errors;
- no database credential in OIDC or Kubernetes configuration.

## 6. Validation commands

| Command | Result |
|---|---|
| `GOTOOLCHAIN=go1.27.4 go test ./...` | PASS |
| `git diff --check` | PASS |
| OpenAPI 3.1.1 validation | PASS |
| Exactly four-route validation | PASS |
| Cookie-only API security validation | PASS |
| PostgreSQL dependency scan | PASS: no database dependency found |

OpenAPI validation confirmed:

- version `3.1.1`;
- `/api/namespaces`;
- `/api/namespaces/{namespace}/pods`;
- `/api/namespaces/{namespace}/deployments`;
- `/api/namespaces/{namespace}/services`;
- only `sessionCookie` API security;
- no database or API security contract change.

## 7. Changed scope

Phase 13 work in this finalization is documentation-only:

- final no-database architecture ADR;
- alignment of the eight Phase 13 design documents;
- Phase 13 verification evidence.

No runtime application code was modified by the Phase 13 finalization. The only earlier runtime-adjacent changes are existing Phase 12 test modifications.

No PostgreSQL package or database infrastructure was added.

No OpenAPI, session, transaction, mapping, cursor, Kubernetes, frontend, or API route behavior was changed.

No files were staged, committed, or pushed.

## 8. Deferred reassessment triggers

A future database design must be reconsidered only if a concrete requirement emerges for:

- shared or durable sessions;
- distributed logout/revocation;
- durable authorization metadata;
- formal organization membership;
- cluster registry or multi-cluster support;
- durable audit retention;
- approved backup/recovery requirements.
