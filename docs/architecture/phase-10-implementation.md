# CLOUDMESH - Phase 10 Implementation

## Status

The Phase 10 Pod read-only collection API is implemented.

## Implemented Components

- `GET /api/namespaces/{namespace}/pods` is registered with the existing authentication middleware.
- Session and exact `(issuer, subject)` principal resolution occur before authorization.
- `AuthorizeWorkloadRequest` reloads current mapping and rejects missing workload grants before Kubernetes access.
- Kubernetes Pod listing accepts namespace, limit, and continuation parameters.
- Kubernetes Pod summaries are copied to an explicit HTTP DTO containing only name, namespace, phase, ready containers, and total containers.
- A bounded process-local cursor store holds opaque public cursor keys and server-side Kubernetes continuation state.
- Cursor records bind principal, session, cluster, resource, namespace, and limit.
- Cursor expiry is 10 minutes.

## Request Flow

1. Reject missing, revoked, expired, or Bearer-only authentication.
2. Validate namespace and pagination query parameters.
3. Resolve the trusted session principal.
4. Reload and validate authorization mapping.
5. Authorize the exact workload namespace.
6. Validate cursor binding and expiry when `pageToken` is supplied.
7. Call `ListPods` with the limit and Kubernetes continuation.
8. Return sanitized Pod DTO items and an optional opaque `nextPageToken`.

## Error Behavior

- Application workload denial uses `authorization-denied`.
- Malformed or unavailable mapping uses `authorization-source-unavailable`.
- Kubernetes Forbidden uses `kubernetes-permission-denied`.
- Kubernetes credential rejection uses `kubernetes-credentials-rejected`.
- Kubernetes timeout uses `upstream-timeout`.
- Invalid namespace or limit uses `invalid-request`.
- Invalid, expired, mismatched, or tampered cursors use `invalid-page-token`.

## Security Boundaries

The public response does not include Kubernetes Pod objects or sensitive Pod fields. Raw Kubernetes continuation tokens are retained only in the process-local cursor store and are never serialized.

The cursor store is process-local and is invalidated by process restart. It is bounded and concurrency-safe.

## Known Limitations

- Live Keycloak and real-cluster Pod behavior were not executed.
- Pagination state is not durable across process restarts.
- Deployment and Service handlers remain out of scope.
