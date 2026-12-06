# CLOUDMESH — Phase 8 client-go Integration Specification

## Status

Implemented dependency and integration specification. Kubernetes modules are pinned and the adapter package is implemented. It does not modify `go.mod` or create Kubernetes runtime code.

## 1. Context

Use `k8s.io/client-go` because it is maintained, exposes typed Core and Apps clients, supports REST timeout and context cancellation, and integrates with fake-client testing. The current Go toolchain is verified as Go 1.27.4.

## 2. Dependency decision

Design target: `k8s.io/client-go v0.34.1`.

Evidence:

- It declares Go `1.24.0`, compatible with Go 1.27.4.
- It aligns `client-go`, `k8s.io/api`, and `k8s.io/apimachinery` on `v0.34.1`.
- It is a maintained stable module line rather than an alpha/beta version.
- It is available in the Go module proxy and can be fetched during implementation.

Master Prompt 1 does not add this dependency to `go.mod`; Master Prompt 2 should add all Kubernetes modules in a consistent version set:

```text
k8s.io/client-go v0.34.1
k8s.io/api v0.34.1
k8s.io/apimachinery v0.34.1
```

No other Kubernetes module version may be mixed at implementation time. Dependency drift must be detected in `go list -m all` and dependency tests.

## 3. Configuration source

Implement an explicit configuration builder:

```go
func NewClientConfig(cfg Config) (*rest.Config, error)
```

Local MVP source: kubeconfig only.

```text
CLOUDMESH_KUBECONFIG=/absolute/path/to/local/kubeconfig
CLOUDMESH_KUBE_CONTEXT=<exact-context-name>
CLOUDMESH_KUBE_CLUSTER_ID=<operator-assigned-id>
CLOUDMESH_KUBE_REQUEST_TIMEOUT=10s
```

Do not commit a real kubeconfig, context with credentials, bearer token, client certificate, or private key.

The implementation must:

- call `clientcmd.NewNonInteractiveDeferredLoadingClientConfig` with an explicit `ConfigOverrides.CurrentContext`
- validate the selected context and cluster
- reject an empty server URL
- require HTTPS
- verify TLS certificates with the selected kubeconfig CA or system trust as configured
- never set `Insecure` or `InsecureSkipTLSVerify`
- never accept credentials or cluster choice from HTTP requests

## 4. In-cluster boundary

Keep `rest.InClusterConfig` available as a future explicitly selected mode only. It must not be used as an implicit fallback and must not be enabled without deployment configuration.

An in-cluster implementation would require a separately approved service account, namespace RoleBindings, Secret exclusions, and TLS trust. It does not alter the local MVP source in this design.

## 5. REST configuration

Set:

- `Host` from the validated cluster context
- `Timeout` to the configured bounded request timeout
- `TLSClientConfig` from validated kubeconfig CA/client credentials
- `UserAgent` with an application-specific stable prefix
- connection reuse through the default transport behavior
- a bounded HTTP transport, not a custom transport that disables verification

Do not log kubeconfig data, CA values, credentials, tokens, headers, or rest.Config.

## 6. Clientset creation

Create a typed clientset once:

```go
kubernetes.NewForConfig(restConfig)
```

The adapter owns it and exposes narrow methods. No HTTP package should receive or inspect `kubernetes.Interface` or `*kubernetes.Clientset`.

The implementation can accept a narrow Core/Apps interface for tests, but must avoid exposing `kubernetes.Interface` as an application dependency.

## 7. Request timeout and context cancellation

Every operation receives `ctx` and uses `metav1.ListOptions` with the collection request. If both `ctx` and REST timeout exist, the shorter effective deadline wins.

Do not launch a request in a goroutine detached from the caller context. Context cancellation must return `Canceled` and must not be translated as cluster success.

## 8. Transport reuse and rate limiting

Reuse the REST transport for all operations. `client-go` may apply configured QPS and burst values for its REST client. Use conservative defaults and a bounded rate limit; do not disable throttling solely to improve local test timing.

No aggressive retry loop is defined in this phase. `client-go`'s transport behavior may remain, and the implementation may add a narrow bounded retry for explicitly transient transport errors later if justified by tests.

## 9. API operations

Only these operations are exposed:

- `CoreV1().Namespaces().List(ctx, metav1.ListOptions{})`
- `CoreV1().Pods(namespace).List(ctx, metav1.ListOptions{})`
- `AppsV1().Deployments(namespace).List(ctx, metav1.ListOptions{})`
- `CoreV1().Services(namespace).List(ctx, metav1.ListOptions{})`

Namespace strings must already be validated and authorized before these calls. Adapter methods must still reject empty or invalid names where the method is namespace-scoped.

The namespace list method must use no label selector unless a later approved query parameter exists. Pagination is deliberately separate from the adapter collection method and must not add unsupported public behavior.

## 10. Unsupported operations

The adapter package must not contain public methods or helpers for:

- Get individual resources
- Secret retrieval
- Create, update, patch, or delete
- Watch or watch-to-channel behavior
- Exec or attach
- Pod logs
- Port-forward
- Proxy or arbitrary subresource access

Client-go interfaces may technically support these operations. The application-facing adapter prevents their use.

## 11. Cluster identity and credential separation

The browser session principal is separate from backend Kubernetes credentials. A browser identity cannot alter credentials or target cluster. Kubernetes RBAC evaluates the backend service identity, while Phase 5 authorization evaluates the browser principal.

The BFF must not forward OIDC access tokens to Kubernetes.

## 12. TLS and connection security

- TLS verification always enabled.
- Certificate authority and client credentials loaded from the configured kubeconfig or future approved in-cluster source.
- No insecure HTTP Kubernetes host.
- No endpoint supplied by browser input or HTTP headers.
- No fallback from failed TLS validation to insecure transport.

## 13. Error mapping

The integration layer should classify API status using `k8s.io/apimachinery/pkg/api/errors`, then map only sanitized categories upward.

Raw Kubernetes Status objects remain behind the adapter. HTTP code/status mapping remains the responsibility of the centralized Problem Details boundary.

## 14. Testing compatibility

The fake clientset must come from `k8s.io/client-go/kubernetes/fake`. It is suitable for deterministic typed list tests but does not prove Kubernetes RBAC, TLS, or real API-server behavior.

Real-cluster tests should use a separately configured kubeconfig and test namespaces. They must not be invoked by unit tests or normal Phase 8 design validation.

## 15. Deferred decisions

- Exact local kubeconfig context name
- Exact CA/client credentials supplied for the local environment
- Kubernetes API server version in the actual test cluster
- Production/in-cluster credential mode
- Exact REST timeout and rate limit values
- Retry budget
