# CLOUDMESH — Phase 8 Implementation Plan

## Status

Implementation sequencing and evidence record. It creates no runtime source, dependency, kubeconfig, RBAC manifest, or cluster test.

## 1. Objective

Prepare a deterministic, maintainable direct `client-go` adapter implementation and verification milestone without crossing into namespace policy or API handler phases.

## 2. Sequencing

1. Add a consistent Kubernetes module set to `go.mod`:
   - `k8s.io/client-go v0.34.1`
   - `k8s.io/api v0.34.1`
   - `k8s.io/apimachinery v0.34.1`
2. Add `backend/internal/k8s/config.go` for kubeconfig loading and validation.
3. Add `backend/internal/k8s/errors.go` for typed upstream error categories.
4. Add `backend/internal/k8s/summary.go` for allowlisted internal result types.
5. Add `backend/internal/k8s/mapper.go` for Kubernetes-to-summary conversion.
6. Add `backend/internal/k8s/adapter.go` with the four narrow list methods.
7. Add a composition-root constructor to create one typed clientset.
8. Add unit and fake-client tests.
9. Add an opt-in real-cluster test suite and fixture commands.
10. Update Phase 8 acceptance only after implementation evidence exists.

Do not implement Phase 9 authorization behavior or Phase 10/11 HTTP handlers in this sequence.

## 3. Package boundaries

- `backend/internal/k8s/config.go`: config loading and cluster identity
- `backend/internal/k8s/adapter.go`: typed narrow adapter interface and clientset ownership
- `backend/internal/k8s/errors.go`: typed sanitized failure categories
- `backend/internal/k8s/mapper.go`: Kubernetes object allowlist mapping
- `backend/internal/k8s/testing`: optional test helpers or fake client factories

HTTP handlers must depend on the adapter interface, never `kubernetes.Interface`, raw Kubernetes objects, or REST configuration.

## 4. Configuration implementation

Add fields and environment variables without introducing real credentials:

- `CLOUDMESH_KUBECONFIG`
- `CLOUDMESH_KUBE_CONTEXT`
- `CLOUDMESH_KUBE_CLUSTER_ID`
- `CLOUDMESH_KUBE_REQUEST_TIMEOUT`

Startup must fail if local kubeconfig configuration is missing or invalid. The implementation must not search for or silently choose a different credential source.

## 5. Implementation details

- Use `clientcmd.ClientConfigLoadingRules`
- use `clientcmd.NewNonInteractiveDeferredLoadingClientConfig`
- require an explicit context or reject ambiguity
- call `rest.TLSConfigFor` only through supported validated kubeconfig fields
- create one `kubernetes.Clientset`
- call typed List methods with context
- map through allowlists before returning
- classify errors once and preserve them to the application boundary

## 6. Tests

Unit and fake tests:

- configuration validation
- context cancellation
- timeout
- all approved List operations
- Forbidden/Unauthorized/NotFound/timeout/unavailable/rate-limit/TLS/connection/unexpected errors
- namespace name validation
- no raw or sensitive fields
- no unsupported methods on the application-facing interface

Real-cluster tests:

- opt-in build/run mode
- explicit test kubeconfig
- isolated namespace fixtures
- approved reads
- denied Secret and mutation operations
- denied watch, exec, logs, port-forward, and subresources

## 7. Security gates

Implementation must not proceed to cluster tests until:

- exact cluster identity is configured
- TLS verification is enabled
- the test identity is least privilege
- no Secret permission exists
- no mutation/watch/subresource permission exists
- test output redaction is configured

No real-cluster test is considered evidence unless command output is retained and the test suite reports which cases passed and failed.

## 8. Error translation

The adapter returns typed categories. HTTP/public translation later maps categories to RFC 9457 stable codes:

- PermissionDenied -> `kubernetes-permission-denied`
- UnauthorizedCredential -> `kubernetes-credentials-rejected`
- Timeout/Canceled -> `upstream-timeout`
- unavailable/connection/TLS -> `cluster-unavailable` as allowed by the accepted contract
- ConfigurationError -> sanitized internal/config failure

No public adapter error may include a raw Kubernetes response or credential.

## 9. Dependency and build validation

Future implementation validation:

- `GOTOOLCHAIN=go1.27.4 go mod tidy`
- `GOTOOLCHAIN=go1.27.4 go list -m all`
- `GOTOOLCHAIN=go1.27.4 gofmt -w backend`
- `GOTOOLCHAIN=go1.27.4 go test ./...`
- `GOTOOLCHAIN=go1.27.4 go test -race ./...`
- `GOTOOLCHAIN=go1.27.4 go vet ./...`

Dependency versions must remain aligned across `client-go`, `api`, and `apimachinery`.

## 10. Scope exclusions

Do not implement:

- Namespace visibility policy or handlers
- Pod/Deployment/Service HTTP handlers
- DTO HTTP serialization
- PostgreSQL
- tenant boundaries
- generic Kubernetes proxy
- watch, exec, logs, mutation, or Secret methods
- in-cluster mode by default
- real-cluster access in this design prompt

## 11. Deferred items

- Exact real-cluster context and credential source
- Real-cluster evidence and RBAC manifest approval
- Reconfiguration of malformed environment timeout values as a startup error
- Kubernetes API server version compatibility with the local environment
- Actual timeout/retry/rate-limit values
- Future Cluster Agent implementation
- Pagination implementation

## 12. Remaining verification result

Local real-cluster verification completed successfully against a disposable kind cluster and restricted test ServiceAccount. The cluster and temporary kubeconfig were removed after evidence collection.

Production RBAC approval and application authorization runtime verification remain separate from the Phase 8 adapter verification.

## 13. Verification artifacts

Use [phase-8-rbac-audit.md](./phase-8-rbac-audit.md), [phase-8-local-cluster-test-environment.md](./phase-8-local-cluster-test-environment.md), [phase-8-real-cluster-verification-matrix.md](./phase-8-real-cluster-verification-matrix.md), and [phase-8-verification-evidence.md](./phase-8-verification-evidence.md) as the evidence set.

## 14. Traceability

Phase 8 depends on Phase 1, Phase 3, Phase 5, and Phase 7. It fulfills only the direct adapter objective and does not claim the later Phase 9-12 capabilities or Phase 14 security verification.
