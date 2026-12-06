# CLOUDMESH - Phase 11 Deployment and Service API Design

## Status

Audit and implementation design for the Deployment and Service read-only collection APIs.

## 1. Repository Findings

Phase 8 already provides:

- namespace-scoped `ListDeployments(ctx, namespace)`;
- namespace-scoped `ListServices(ctx, namespace)`;
- explicit deployment and service summary types;
- allowlisted Kubernetes-to-summary mapping;
- typed Kubernetes error classification.

Phase 10 provides:

- the cookie-only authentication middleware;
- exact `(issuer, subject)` principal context;
- workload authorization enforcement;
- an HTTP Pod route and explicit Pod DTO;
- a bounded process-local cursor store;
- Pod Kubernetes continuation-token handling;
- RFC 9457 Problem Details translation.

The remaining gaps are:

1. Deployment and Service routes are not registered.
2. Deployment and Service adapters lack limit and continuation arguments.
3. Deployment and Service page result types are absent.
4. HTTP DTO types for Deployments and Services are absent.
5. There are no Deployment or Service HTTP authorization, pagination, or sanitization tests.

## 2. Deployment API

`GET /api/namespaces/{namespace}/deployments` will authenticate, validate namespace and pagination input, reauthorize the workload grant, and then call the Kubernetes adapter.

The public DTO is:

```go
type DeploymentDTO struct {
    Name              string `json:"name"`
    Namespace         string `json:"namespace"`
    DesiredReplicas   int32  `json:"desiredReplicas"`
    ReadyReplicas     int32  `json:"readyReplicas"`
    AvailableReplicas int32  `json:"availableReplicas"`
    UpdatedReplicas   int32  `json:"updatedReplicas"`
}
```

This matches the approved OpenAPI `DeploymentSummary`. The response excludes raw DeploymentSpec, DeploymentStatus, Pod templates, selectors, environment values, Secret references, labels, annotations, container commands, images, and internal metadata.

## 3. Service API

`GET /api/namespaces/{namespace}/services` will use the same authentication, authorization, validation, pagination, and adapter sequence.

The public DTO is:

```go
type ServiceDTO struct {
    Name  string               `json:"name"`
    Namespace string           `json:"namespace"`
    Type  string               `json:"type"`
    Ports []ServicePortDTO     `json:"ports"`
}

type ServicePortDTO struct {
    Name     string `json:"name,omitempty"`
    Port     int32  `json:"port"`
    Protocol string `json:"protocol"`
}
```

The response exposes only name, namespace, normalized service type, and normalized service ports. ClusterIP, external IPs, node IPs, load-balancer ingress, raw selectors, raw target ports, labels, annotations, status, and internal metadata remain excluded.

Service types remain `ClusterIP`, `NodePort`, `LoadBalancer`, `ExternalName`, or `Other`. Port protocol remains `TCP`, `UDP`, or `SCTP`; missing protocol maps to `TCP`.

## 4. Adapter Pagination

The smallest compatible extension is resource-specific page types:

```go
type DeploymentPage struct {
    Items            []DeploymentSummary
    NextContinuation string
}

type ServicePage struct {
    Items            []ServiceSummary
    NextContinuation string
}

ListDeployments(ctx context.Context, namespace string, limit int, continuation string) (DeploymentPage, error)
ListServices(ctx context.Context, namespace string, limit int, continuation string) (ServicePage, error)
```

The adapter will pass `metav1.ListOptions{Limit, Continue}` to the typed client-go methods and preserve the Kubernetes continuation token only server-side.

## 5. Cursor Reuse

Phase 10's `cursorStore` can be reused without creating a second pagination subsystem. Its `cursorRecord` already contains principal, session, cluster, resource, namespace, limit, Kubernetes continuation, and expiry.

Deployment and Service cursors must set `Resource` to `deployments` or `services`. Every continuation validates:

- 43-character opaque token shape;
- process-local record existence;
- expiry;
- exact principal;
- exact session;
- configured cluster identity;
- resource kind;
- namespace;
- page limit.

A Deployment cursor cannot be resolved at the Service endpoint because resource-kind mismatch is an explicit `invalid-page-token`. The same rule prevents cross-namespace and cross-principal reuse.

## 6. Authorization and Error Flow

Each request uses:

1. existing authentication middleware;
2. trusted session principal;
3. exact namespace workload authorization;
4. cursor validation;
5. Kubernetes adapter operation;
6. explicit DTO serialization.

Application denial uses `authorization-denied`. Mapping failures use `authorization-source-unavailable`. Kubernetes RBAC and credential failures remain distinct from application authorization.

## 7. Security Considerations

The HTTP boundary must not expose Kubernetes objects or internal fields. Denied workload requests and mapping failures must return before adapter invocation. Cursors are never authorization credentials and must reauthorize every page.
