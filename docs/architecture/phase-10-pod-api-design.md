# CLOUDMESH - Phase 10 Pod API Design

## Status

Audit and implementation design for the Pod read-only collection API. The runtime handler, bounded cursor store, and paginated adapter are implemented.

## 1. Audit Findings

The repository already contains the Phase 8 Pod adapter:

- `k8s.Adapter.ListPods(ctx, namespace)` validates the namespace, lists Pods, and maps them to `k8s.PodSummary`.
- `PodSummary` contains only the approved fields: name, namespace, phase, regular-container ready count, and regular-container total count.
- The Kubernetes mapper excludes PodSpec details, environment values, Secret references, Pod IPs, node names, conditions, labels, annotations, and raw Pod status.
- Kubernetes errors are converted to typed adapter categories and do not expose raw upstream details.

Phase 9 provides session middleware, exact `(issuer, subject)` principals, YAML reload, and fail-closed workload authorization through `AuthorizeWorkloadRequest`.

The implementation gaps are:

1. `Server.Handler()` has no Pod route.
2. There is no Pod HTTP handler or Pod DTO layer.
3. The Pod adapter accepts no limit or Kubernetes continuation token.
4. There is no pagination utility or application-level cursor store.
5. No Pod authorization or Pod HTTP tests exist.

## 2. Pod Request Flow

The handler for `GET /api/namespaces/{namespace}/pods` will use this order:

1. Authentication middleware rejects missing or invalid cookies and Bearer-only requests.
2. The handler validates the namespace path parameter and `limit`/`pageToken` query parameters.
3. The trusted session principal is resolved from request context.
4. The authorizer reloads the authoritative mapping and calls `AuthorizeWorkloadRequest(ctx, principal, namespace)`.
5. Mapping and workload denial stop before Kubernetes adapter invocation.
6. The handler validates or creates the application cursor.
7. The adapter performs one read-only Pod list for the exact namespace.
8. Kubernetes summaries are copied to an explicit Pod JSON DTO.
9. Typed failures are translated to sanitized RFC 9457 Problem Details.

There is no fallback to namespace discovery, an empty collection, or a second Kubernetes call after authorization failure.

## 3. Pod DTO

The public Pod DTO is explicitly defined in HTTP code rather than serialized from Kubernetes or internal adapter types:

```go
type PodDTO struct {
    Name            string `json:"name"`
    Namespace       string `json:"namespace"`
    Phase           string `json:"phase"`
    ReadyContainers int32  `json:"readyContainers"`
    TotalContainers int32  `json:"totalContainers"`
}
```

This matches the approved OpenAPI `PodSummary` schema. UID, timestamps, IP addresses, node names, container names, restart counts, container states, PodSpec, PodStatus, environment variables, Secret references, and all raw metadata remain excluded.

## 4. Adapter Extension

The smallest compatible Phase 10 extension is to replace the current Pod list signature with paginated Pod collection behavior:

```go
type PodPage struct {
    Items          []PodSummary
    NextKubernetes string
}

ListPods(ctx context.Context, namespace string, limit int, continuation string) (PodPage, error)
```

The adapter must validate the namespace, pass the requested limit and continuation to `client-go`, map returned Pods, and classify all upstream errors. The Kubernetes continuation token remains server-side. Existing callers and tests must be updated to the paginated signature.

No label selector, field selector, cluster parameter, watch operation, get operation, log operation, exec operation, or mutation operation is added.

## 5. Pagination

Phase 10 uses the approved architecture:

- Default `limit`: 50.
- Maximum `limit`: 200.
- Public `pageToken`: 43-character unpadded base64url.
- Maximum lifetime: 10 minutes.
- Public cursor values never contain or reveal Kubernetes continuation tokens.
- Kubernetes continuation state is held in process-local cursor records.
- Unsupported or duplicate query parameters and invalid limits are rejected.

Cursor records bind:

- validated principal issuer;
- validated principal subject;
- current session identifier;
- configured cluster identity;
- resource kind `pods`;
- requested namespace;
- effective supported query state;
- requested page size;
- Kubernetes continuation token.

On every page:

1. Resolve and validate the session.
2. Reload the mapping.
3. Reauthorize the exact namespace workload grant.
4. Validate cursor binding and expiry.
5. Call the Kubernetes Pod page operation only after all checks pass.

Revoked authorization, changed mapping scope, session expiry, mismatched cursor scope, tampering, and upstream expired continuations are explicit failures. They never become empty successful collections.

## 6. Error Mapping

Phase 10 preserves the existing Problem Details codes:

| Condition | Code | HTTP behavior |
|---|---|---|
| Missing or invalid session | `session-invalid` | Existing authentication translation |
| Mapping unavailable or invalid | `authorization-source-unavailable` | Service unavailable |
| Missing namespace workload grant | `authorization-denied` | Forbidden |
| Kubernetes Forbidden | `kubernetes-permission-denied` | Forbidden |
| Kubernetes credential rejection | `kubernetes-credentials-rejected` | Unauthorized |
| Context deadline or timeout | `upstream-timeout` | Gateway timeout |
| Kubernetes unavailable/connection/TLS | `cluster-unavailable` | Service unavailable |
| Invalid namespace or limit | `invalid-request` | Bad request |
| Malformed, expired, or mismatched cursor | `invalid-page-token` | Bad request |
| Unexpected internal failure | `internal-error` | Internal server error |

No mapping contents, namespace existence, Kubernetes response body, session value, cookie, credential, or stack trace is returned.
