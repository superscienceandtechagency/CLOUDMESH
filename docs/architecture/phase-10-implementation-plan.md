# CLOUDMESH - Phase 10 Implementation Plan

## Status

Implementation plan for the Pod collection API. The Pod route, DTO, cursor store, and adapter pagination are implemented. Deployment and Service handlers remain out of scope.

## 1. Required File Changes

- `backend/internal/k8s/summary.go`: add a paginated Pod result type if the HTTP-independent page boundary is preferred.
- `backend/internal/k8s/adapter.go`: accept namespace, limit, and continuation; return mapped Pod items plus an upstream continuation token.
- `backend/internal/k8s/adapter_test.go`: cover Pod page limits, continuation, cancellation, and upstream errors.
- `backend/internal/k8s/real_cluster_test.go`: retain opt-in real-cluster coverage, but do not claim it unless executed.
- `backend/internal/httpapi/server.go`: register `GET /api/namespaces/{namespace}/pods`, validate input, reauthorize, call the adapter, and serialize an explicit DTO.
- `backend/internal/httpapi/server_test.go`: add Pod authentication, authorization, adapter-call safety, DTO, pagination, and upstream-error tests.
- `docs/architecture/openapi.yaml`: verify; no route or security-semantic change is required if the existing Pod operation already matches implementation behavior.
- `docs/architecture/phase-10-*`: retain Phase 10 design, tests, and acceptance records.

## 2. Implementation Sequence

1. Add failing HTTP and fake-adapter tests for the Pod route.
2. Extend the Pod adapter page contract and add adapter unit tests.
3. Add the application cursor store and cursor binding data.
4. Add explicit Pod response DTO conversion.
5. Add the authenticated and authorized Pod handler.
6. Register the single Pod route.
7. Add Problem Details assertions for mapping, authorization, pagination, and Kubernetes failures.
8. Run the complete Go verification suite.
9. Parse and validate OpenAPI route and security invariants.
10. Update the Phase 10 acceptance record only with executed evidence.

## 3. Authentication and Authorization

The route must use the existing `AuthenticationMiddleware`. Bearer headers remain rejected. The handler must derive the principal only from the trusted session record.

The exact namespace path value is not an authorization credential. It must:

- match Kubernetes namespace syntax;
- be passed to `AuthorizeWorkloadRequest`;
- be passed to the adapter only after authorization succeeds.

Mapping reload and authorization occur for the first page and every continuation page.

## 4. Pagination Implementation Boundary

Use a process-local cursor store. It must not be a Kubernetes continuation proxy or authorization grant cache. Cursor records contain opaque server state and bind to principal/session, cluster, resource, namespace, query, limit, and upstream continuation.

The public cursor key must be cryptographically random and unpadded base64url. Internal cursor state must never be logged or returned. Expired records must be removed.

An implementation may reject pagination as unsupported if approved scope forbids it, but it must not silently ignore `pageToken`. Phase 10 requires the approved cursor behavior.

## 5. Scope Exclusions

Do not implement:

- Pod detail endpoints;
- Pod mutation, watch, exec, logs, or proxy;
- Deployment or Service handlers;
- Namespace API redesign;
- PostgreSQL;
- Redis;
- Bearer API authentication;
- OAuth2 API security;
- new cluster selection input;
- real-cluster verification without explicit execution.

## 6. Verification

Run:

- `gofmt -w` on modified Go files;
- `GOTOOLCHAIN=go1.27.4 go test ./...`;
- `GOTOOLCHAIN=go1.27.4 go test -race ./...`;
- `GOTOOLCHAIN=go1.27.4 go vet ./...`;
- `git diff --check`;
- OpenAPI syntax and route/security checks.
