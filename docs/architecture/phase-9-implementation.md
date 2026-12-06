# CLOUDMESH - Phase 9 Implementation

## Status

Phase 9 namespace visibility and application workload authorization runtime behavior is implemented.

## Implemented Behavior

- Protected namespace requests require a valid server-managed session cookie.
- The request principal is the exact validated `(issuer, subject)` session principal.
- The local YAML mapping provider reloads and validates the authoritative mapping for each authorization decision.
- Malformed, unreadable, missing, or duplicate mappings fail closed with `authorization-source-unavailable`.
- Missing principal entries return no visible namespaces and no workload grants.
- `GET /api/namespaces` intersects current mapping visibility candidates with live Kubernetes namespace summaries.
- Unmapped principals receive an empty collection without calling the Kubernetes adapter.
- Kubernetes Forbidden and credential failures remain separate from application authorization failures.
- Workload authorization enforcement is available through `AuthorizeWorkloadRequest`; Pod, Deployment, and Service HTTP handlers remain out of scope.

## Mapping Configuration

The mapping file is configured by `CLOUDMESH_AUTHORIZATION_MAPPING_FILE` and must be a clean absolute path. The file uses strict version 1 YAML entries keyed by exact issuer and subject.

## Problem Details

- `session-invalid` is used for missing or invalid sessions.
- `authorization-source-unavailable` is used for unreadable or invalid mapping sources.
- `authorization-denied` is used for missing workload grants and unauthorized namespaces.
- Kubernetes adapter failures retain their existing stable Kubernetes Problem Details codes.

## Verification

Automated verification is performed with:

- `GOTOOLCHAIN=go1.27.4 go test ./...`
- `GOTOOLCHAIN=go1.27.4 go test -race ./...`
- `GOTOOLCHAIN=go1.27.4 go vet ./...`
- `git diff --check`

The HTTP test suite verifies unmapped principals, mapping denial without adapter calls, authorized namespace filtering, and Kubernetes Forbidden translation.

## Limitations

- Pod, Deployment, and Service HTTP collection handlers are not implemented.
- Pagination, live Keycloak, and real-cluster RBAC behavior remain separate verification scopes.
- PostgreSQL and authorization caching are not used.
