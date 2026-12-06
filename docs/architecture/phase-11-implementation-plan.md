# CLOUDMESH - Phase 11 Implementation Plan

## Status

Implementation plan for Deployment and Service read-only collection APIs. Runtime handlers and paginated adapters are implemented.

## 1. Required Changes

- `backend/internal/k8s/summary.go`: add `DeploymentPage` and `ServicePage`.
- `backend/internal/k8s/adapter.go`: add limit and continuation support to Deployment and Service list methods.
- `backend/internal/k8s/adapter_test.go`: verify pagination options, continuation propagation, sanitization, and errors.
- `backend/internal/httpapi/server.go`: register two routes and add explicit Deployment and Service handlers.
- `backend/internal/httpapi/server_test.go`: add authentication, authorization, DTO, pagination, cursor mismatch, and Kubernetes error tests.
- `backend/internal/httpapi/cursor.go`: reuse unchanged for cursor identity and expiry.
- `docs/architecture/openapi.yaml`: preserve routes and complete response parameter alignment.
- Phase 11 documentation files.

## 2. Implementation Sequence

1. Add failing Deployment and Service adapter/HTTP tests.
2. Extend summary types and paginated adapter signatures.
3. Add explicit Deployment and Service HTTP DTO types.
4. Register the two collection routes with existing authentication middleware.
5. Reuse workload authorization before adapter calls.
6. Reuse cursor validation and resource-specific cursor binding.
7. Add sanitized Problem Details tests.
8. Run all Go and OpenAPI verification commands.
9. Update the Phase 11 acceptance record only with executed evidence.

## 3. Handler Flow

Both handlers must:

- validate namespace syntax;
- reject unsupported or duplicate query parameters;
- enforce limit range 1–200;
- derive principal and session ID from middleware context;
- call `AuthorizeWorkloadRequest`;
- validate resource-specific cursor state;
- call the corresponding Kubernetes adapter method;
- convert summaries to explicit HTTP DTOs;
- create a next cursor only when the upstream continuation is nonempty.

## 4. Scope Exclusions

Do not implement:

- detail routes;
- mutation or scaling;
- watch, exec, logs, proxy, or port-forward;
- Secret or ConfigMap content;
- Node, Ingress, or cluster management;
- PostgreSQL or Redis cursor storage;
- authentication or authorization redesign;
- production deployment.

## 5. Verification

Implementation must run:

- `gofmt -w` on modified Go files;
- `GOTOOLCHAIN=go1.27.4 go test ./...`;
- `GOTOOLCHAIN=go1.27.4 go test -race ./...`;
- `GOTOOLCHAIN=go1.27.4 go vet ./...`;
- `git diff --check`;
- OpenAPI YAML parsing;
- exact four-route verification;
- cookie-only security verification.
