# CLOUDMESH — Phase 13 Acceptance Criteria

## 1. Decision acceptance

Phase 13 is complete only if it demonstrates:

- every application data category was classified;
- persistence and restart requirements were evaluated;
- PostgreSQL options were compared;
- a clear MVP recommendation was provided;
- all no-database assumptions are backed by repository evidence;
- future database triggers are explicit and evidence-based.

## 2. MVP recommendation acceptance

The MVP must continue to use:

- process-local application sessions;
- process-local login transactions;
- process-local workload cursors;
- local operator-managed YAML authorization mapping;
- environment/config validation;
- live Kubernetes adapter reads;
- stdout structured logging.

PostgreSQL must remain outside the implementation.

## 3. Database schema acceptance

The schema proposal must be explicitly not applicable.

No future table or migration may replace the current file authority without a separately approved architecture decision.

No OIDC token, browser session identifier, CSRF secret, Kubernetes Secret, kubeconfig, or raw Kubernetes object may be stored in a future database design.

## 4. Security acceptance

The design must preserve:

- exact `(issuer, subject)` identity;
- server-managed authorization;
- no database as authentication authority;
- application authorization independent from Kubernetes RBAC;
- per-request mapping reload;
- fail-closed mapping-source errors;
- page authorization revalidation;
- server-side OIDC/Kubernetes credentials;
- database credentials separate from OIDC and Kubernetes credentials;
- no sensitive values in source control or logs.

## 5. OpenAPI and runtime acceptance

Validation must confirm:

- no runtime code change;
- no dependency change;
- no database installation or infrastructure;
- no OpenAPI change;
- OpenAPI remains 3.1.1;
- exactly four approved routes remain;
- API security remains cookie-only.

## 6. Verification acceptance

At minimum:

```bash
GOTOOLCHAIN=go1.27.4 go test ./...
git diff --check
```

No live database or live cluster verification is required or authorized for this phase.

## 7. Documentation acceptance

All eight required documents must exist and distinguish:

- current implementation;
- design recommendation;
- schema applicability;
- future deferred capabilities;
- unresolved decisions.

## 8. Final architecture acceptance

The decision is accepted only as an intentional no-database MVP:

- no PostgreSQL or other database dependency;
- no SQL schema or migration;
- no database credential configuration;
- no database runtime adapter;
- process-local session, transaction, and cursor loss is documented;
- horizontal replication is not claimed;
- future database reassessment triggers are documented.
