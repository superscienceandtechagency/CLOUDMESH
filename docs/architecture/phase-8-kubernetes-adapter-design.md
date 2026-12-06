# CLOUDMESH — Phase 8 Kubernetes Adapter Design

## Status

Implementation specification for the direct Kubernetes adapter. The runtime package is implemented and fake-client tested; real-cluster verification is unavailable. No adapter runtime, `client-go` dependency, Kubernetes credential, cluster manifest, or application route is implemented by this document.

## 1. Context

The Phase 8 roadmap objective is to implement and locally verify a direct `client-go` read-only adapter. This phase stops at the adapter boundary and deterministic verification; it does not implement namespace visibility, Pod/Deployment/Service HTTP behavior, tenant boundaries, PostgreSQL, or frontend features.

The adapter is one of the Go BFF dependencies. Browser users never communicate directly with Kubernetes, and client requests never select a cluster or credentials.

## 2. Requirements

- Use one server-configured trusted local Kubernetes cluster.
- Encapsulate all Kubernetes transport and typed client-go types.
- Expose only approved collection reads:
  - list Namespaces
  - list Pods in a namespace
  - list Deployments in a namespace
  - list Services in a namespace
- Accept `context.Context` and honor cancellation/deadlines.
- Map upstream Kubernetes types to typed internal summaries or safe adapter errors.
- Never expose Kubernetes objects or credentials through HTTP.
- Keep Kubernetes RBAC separate from Phase 5 application authorization.
- Never convert upstream failure to a successful empty collection.

## 3. Recommended package boundary

```text
backend/internal/k8s/
  adapter.go
  config.go
  errors.go
  mapping.go
  fake_test.go
```

A future implementation may use subpackages, but HTTP handlers must depend only on a narrow interface.

```go
type Adapter interface {
    ListNamespaces(ctx context.Context) ([]NamespaceSummary, error)
    ListPods(ctx context.Context, namespace string) ([]PodSummary, error)
    ListDeployments(ctx context.Context, namespace string) ([]DeploymentSummary, error)
    ListServices(ctx context.Context, namespace string) ([]ServiceSummary, error)
}
```

This interface deliberately omits `kubernetes.Interface`, Secret reads, mutations, watches, exec, logs, port-forward, arbitrary subresources, and cluster selection.

## 4. Cluster configuration

Use `CLOUDMESH_KUBECONFIG` as the explicit local kubeconfig path for the MVP. Defaulting to an implicit kubeconfig location or arbitrary credential source is not permitted.

Before startup, validate:

- the path is absolute or explicitly resolved in a documented local path
- the kubeconfig is readable and structurally valid
- exactly one configured context is selected
- the selected cluster identity matches `CLOUDMESH_KUBE_CLUSTER_ID`
- the REST host uses HTTPS
- the TLS configuration and CA validation are valid
- no client credentials are embedded in logs or source

The server will reject startup for missing or ambiguous cluster configuration. It will not silently fall back to another context or cluster.

In-cluster configuration is an allowed future deployment boundary, but it is not required or enabled in the local MVP. Adding it requires an explicit configuration mode and separate security review.

## 5. REST and typed client design

Use `client-go` typed clients:

- `CoreV1().Namespaces().List(...)`
- `CoreV1().Pods(namespace).List(...)`
- `AppsV1().Deployments(namespace).List(...)`
- `CoreV1().Services(namespace).List(...)`

Create one typed `kubernetes.Clientset` at application composition time from a validated `*rest.Config`. Reuse HTTP transport and connection pooling. Do not expose the clientset or REST configuration to handlers.

Set a bounded REST request timeout in addition to context deadlines. The timeout must be configurable and short enough for local operations, but must not silently turn upstream latency into success.

## 6. Cluster identity

Define a stable server-side cluster identity such as `CLOUDMESH_KUBE_CLUSTER_ID`. The identity is configuration state, not user input. It should identify the trusted local cluster for cursor binding and diagnostics without containing host credentials or tokens.

A mismatched current context, server host, or configured identity fails closed.

## 7. Internal summary types

The adapter should return domain summaries, not `corev1.Pod`, `appsv1.Deployment`, `corev1.Service`, or `corev1.Namespace` objects.

Recommended internal fields remain identical to the approved Phase 3 DTO allowlist:

- Namespace: name
- Pod: name, namespace, phase, ready regular containers, total regular containers
- Deployment: name, namespace, desired, ready, available, updated replicas
- Service: name, namespace, type, allowlisted ports

Kubernetes labels, annotations, UID, conditions, Secret references, environment values, Pod IPs, ClusterIPs, load-balancer ingress, node names, and target ports must not cross the boundary.

## 8. Error model

Adapter errors must be stable typed categories:

- `ConfigurationError`
- `PermissionDenied`
- `UnauthorizedCredential`
- `NotFound`
- `Timeout`
- `Canceled`
- `Unavailable`
- `RateLimited`
- `TLSValidation`
- `ConnectionFailure`
- `UnexpectedResponse`

Use `apierrors.IsForbidden`, `IsUnauthorized`, `IsNotFound`, `IsTimeout`, `IsServerTimeout`, `IsTooManyRequests`, and context checks to classify before sanitizing.

Translation should preserve the Phase 3 public codes:

- Kubernetes Forbidden: `kubernetes-permission-denied`
- rejected backend credentials: `kubernetes-credentials-rejected`
- timeout/context deadline: `upstream-timeout` or context-canceled behavior
- cluster unavailable: `cluster-unavailable`
- invalid configuration: `internal-error` or a dedicated adapter configuration public category if the accepted contract permits it

Raw Kubernetes Status, response bodies, URLs, certificates, and credentials must not reach HTTP details or logs.

## 9. Authorization boundary

The adapter must not decide user authorization. It receives only a trusted namespace argument after the application authorization service has checked the validated principal and namespace.

Namespace listing is a backend capability and must be intersected with the principal-visible candidate set before the public response. Workload list operations require an independent workload grant.

## 10. Retry and rate limiting

Use `client-go` transport and REST defaults conservatively. Do not add an aggressive application retry loop that changes resource semantics or increases load unexpectedly.

A future implementation may use the client-go default request throttling and a bounded exponential retry for explicitly transient transport/status conditions. Retry must:

- preserve context cancellation
- remain bounded
- not retry after authorization denial
- not retry mutating operations because none are exposed
- not turn repeated upstream failure into an empty success

## 11. Alternatives considered

- Dynamic Kubernetes `Interface` passed to handlers was rejected because it exposes a broad API.
- Generic proxy/resource endpoints were rejected because they bypass the MVP's allowlist.
- In-cluster mode by default was rejected for the local MVP because no in-cluster deployment exists.
- Database-cached Kubernetes resources were rejected because Kubernetes remains authoritative live state.
- Cluster selection from HTTP input was rejected as a security boundary violation.

## 12. Deferred decisions

- Real-cluster credential source and exact kubeconfig context name
- RBAC manifest materialization and real-cluster verification evidence
- Exact request timeout and retry counts
- Kubernetes API server version compatibility expectations
- Future in-cluster configuration mode
- Pagination continuation implementation

## 13. Phase boundary

Phase 8 implements no Phase 9 visibility policy, no Phase 10 Pod API behavior, and no Phase 11 Deployment/Service API behavior. It establishes only the narrow adapter and its verification plan.
