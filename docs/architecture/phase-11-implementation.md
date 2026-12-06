# CLOUDMESH - Phase 11 Implementation

## Status

The Deployment and Service read-only collection APIs are implemented.

## Implemented Behavior

- `GET /api/namespaces/{namespace}/deployments`
- `GET /api/namespaces/{namespace}/services`
- Both routes use the existing server-session authentication middleware.
- Both routes resolve the exact session principal and reload workload authorization for every request.
- Authorization denial and mapping-source failure prevent Kubernetes adapter calls.
- Deployment and Service adapter methods accept limit and Kubernetes continuation values.
- Public responses use explicit HTTP DTOs.
- Both routes reuse the process-local cursor store and bind cursors to resource type, namespace, principal, session, cluster, and limit.

## Deployment DTO

The public Deployment response contains only:

- `name`
- `namespace`
- `desiredReplicas`
- `readyReplicas`
- `availableReplicas`
- `updatedReplicas`

Raw Deployment spec/status, selectors, templates, labels, annotations, container details, and metadata are excluded.

## Service DTO

The public Service response contains only:

- `name`
- `namespace`
- `type`
- `ports`

Each public port contains only `name` when present, `port`, and `protocol`. Raw selectors, target ports, IP details, ingress, status, labels, annotations, and metadata are excluded.

## Pagination

Both routes use default limit 50 and maximum limit 200. Public cursors are 43-character opaque base64url values. Kubernetes continuation tokens remain in process-local cursor records and are not serialized.

Deployment cursors bind `resource=deployments`; Service cursors bind `resource=services`. Cross-resource reuse is rejected as `invalid-page-token`.

## Verification Boundary

Automated tests use fake clients and HTTP fakes. The complete test suite, race suite, vet, and diff check pass. No live Keycloak or real-cluster verification is claimed.
