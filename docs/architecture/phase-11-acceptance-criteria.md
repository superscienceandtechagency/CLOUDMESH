# CLOUDMESH - Phase 11 Acceptance Criteria

## Implementation Criteria

Phase 11 may be accepted only after:

1. Both approved collection routes are registered.
2. Both routes require the server-managed session cookie.
3. Both routes use exact `(issuer, subject)` principals.
4. Current workload authorization succeeds before adapter invocation.
5. Mapping and workload denial prevent Kubernetes calls.
6. Deployment and Service Kubernetes objects are mapped to explicit DTO allowlists.
7. Both routes enforce default and maximum limits.
8. Both routes reuse process-local cursor storage with 10-minute expiry.
9. Deployment cursors cannot be used for Services and vice versa.
10. Every continuation reauthenticates and reauthorizes.
11. Kubernetes RBAC and credential failures remain distinct from application denial.
12. Pagination and upstream failures never become empty successful responses.
13. OpenAPI remains 3.1.1 with exactly four collection routes.
14. Cookie-only `sessionCookie` security remains the only API security scheme.
15. No mutation or detail route is introduced.

## Verification Criteria

No acceptance claim is valid without:

- `GOTOOLCHAIN=go1.27.4 go test ./...`;
- `GOTOOLCHAIN=go1.27.4 go test -race ./...`;
- `GOTOOLCHAIN=go1.27.4 go vet ./...`;
- `git diff --check`;
- OpenAPI syntax, route, and security verification.

No live Keycloak or real-cluster behavior may be claimed without executed evidence.

## Current Audit Status

Audit and design are complete. Phase 11 is ready to implement the Deployment and Service collection APIs using existing authentication, workload authorization, Kubernetes summaries, Problem Details, and the Phase 10 cursor store.
