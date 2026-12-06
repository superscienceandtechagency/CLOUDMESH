# CLOUDMESH — Phase 8 RBAC and Test Strategy

## Status

Implemented test strategy with fake-client coverage. Real-cluster RBAC evidence remains unavailable. It documents the Phase 6 prerequisite discrepancy and does not claim RBAC deployment or real-cluster verification.

## 1. Phase 6 prerequisite audit

The Phase 6 milestone is PARTIAL.

Repository evidence establishes a detailed proposed/technical least-privilege matrix and explicitly excludes forbidden operations. It does not establish an approved or deployed RBAC policy because no manifest, binding, test script, cluster, or execution evidence exists.

Therefore:

- The RBAC matrix may be used as the Phase 8 implementation recommendation.
- It must not be labeled an implemented or owner-approved real-cluster policy without evidence.
- Phase 8 acceptance must remain blocked from claiming real RBAC verification until local-cluster tests execute.
- A later prompt may create Kubernetes RBAC manifests only if it is explicitly authorized and remains in local-only scope.

## 2. Proposed permission matrix

| Resource | API group | Verbs | Scope | Status |
|---|---|---|---|---|
| Namespaces | `""` core | `list` | Cluster | Proposed; no object `get` |
| Pods | `""` core | `list` | Namespaced in granted union | Proposed |
| Services | `""` core | `list` | Namespaced in granted union | Proposed |
| Deployments | `apps` | `list` | Namespaced in granted union | Proposed |
| Secrets | `""` core | None | No access | Proposed deny |

No wildcard resource or wildcard verb is proposed.

Object-level `get` is not required by the four collection routes and must not be added solely to support list operations.

## 3. Prohibited capabilities

The backend and test identity must not have:

- Secret `get`, `list`, or `watch`
- resource creation, update, patch, or deletion
- watch on approved or other resources
- Pod exec or attach
- Pod logs
- port-forward
- arbitrary subresources
- cluster-wide Pod/Deployment/Service list permissions outside the workload-grant union
- wildcard resources or verbs

Application authorization remains separate and may deny access before the adapter call even if Kubernetes RBAC would allow it.

## 4. Unit test plan

Configuration tests:

- valid local kubeconfig context
- missing kubeconfig path
- malformed kubeconfig
- missing context
- missing cluster server
- HTTP Kubernetes host rejection
- malformed cluster identity
- missing TLS configuration
- credential source ambiguity
- no fallback to another context

Adapter behavior tests:

- context propagation
- context cancellation
- configured timeout
- namespace validation
- typed namespace/Pod/Deployment/Service mapping
- field allowlist enforcement
- Forbidden, Unauthorized, NotFound, timeout, unavailable, TooManyRequests, TLS, connection, and unexpected response classification
- no raw Kubernetes objects in returned domain summaries
- no credential or upstream Status in returned errors

Interface tests:

- only the four approved list methods exist
- no Secret, mutation, watch, exec, logs, port-forward, or proxy method exists
- mock/fake adapter behavior is deterministic

## 5. Fake-client test plan

Use `k8s.io/client-go/kubernetes/fake` and a typed fake clientset.

Test cases:

- namespace list returns mapped namespace summaries
- Pod list in a requested namespace returns only mapped fields
- Deployment list in a requested namespace returns only mapped fields
- Service list in a requested namespace returns only mapped fields and ports
- fake reactor returns Forbidden and it becomes `PermissionDenied`
- fake reactor returns Unauthorized and it becomes `UnauthorizedCredential`
- context cancellation is propagated
- NotFound and unavailable responses classify explicitly
- unexpected object types or nil objects are rejected instead of empty success
- fake client records no mutation/watch/Secret calls

The fake client is not evidence of Kubernetes RBAC enforcement.

## 6. Real local-cluster test plan

The real-cluster suite must be opt-in and exclude normal unit test execution.

Prerequisites:

- separate test kubeconfig outside the repository
- explicit test context and cluster identity
- isolated test namespaces
- least-privilege test identity and RoleBindings
- a known test service account and no cluster administrator use
- no Secret values in test fixture output

Minimum verification cases:

1. Namespace `list` succeeds for the backend identity.
2. Approved Pod `list` succeeds in a granted test namespace.
3. Approved Deployment `list` succeeds in a granted test namespace.
4. Approved Service `list` succeeds in a granted test namespace.
5. Secret `get` and `list` are denied.
6. Pod/Deployment/Service mutation operations are denied.
7. Watch is denied on approved and sensitive resources.
8. Pod exec and logs are denied or unavailable as unconfigured permissions.
9. Port-forward and arbitrary subresources are denied.
10. Object `get` is denied if the test identity is intentionally not granted it.
11. TLS and credential configuration are correct.
12. Cluster mismatch prevents fallback.

Use local test assertions and recorded command evidence. Do not access or modify a real cluster in this design prompt.

## 7. RBAC manifest design

No manifest should exist yet in Master Prompt 1. A future manifest should:

- create explicit namespaced Role/RoleBinding objects in test namespaces
- use one ClusterRole only for Namespace `list` if cluster listing is required
- avoid wildcard resources and verbs
- exclude Secrets
- exclude mutations, watch, subresources, exec, logs, and port-forward

A namespace-specific Role in each granted namespace is safer than cluster-wide workload grants.

## 8. Negative testing

Negative tests must distinguish:

- application authorization denial
- Kubernetes RBAC denial
- backend credential rejection
- Kubernetes API timeout
- cluster unavailable
- adapter misconfiguration

No unauthorized test case may fall through to a successful empty collection.

## 9. Evidence status

Evidence currently available:

- Phase 1 and Phase 3 proposed RBAC documentation
- Phase 5 least-privilege and authorization constraints
- Phase 6 acceptance language requiring real-cluster final verification
- Fake-client test infrastructure not yet created
- No local-cluster test evidence
- No RBAC manifest evidence

## 10. Phase exit criteria

Phase 8 may be design-ready in this prompt even though real verification is deferred. Runtime Phase 8 completion requires later implementation and evidence that:

- approved reads pass against a real local cluster
- denied operations fail under test
- TLS and credential configuration work
- no forbidden capability exists
- fake and real tests are reported separately

No claim of real-cluster success is accepted without command/output evidence.
