# CLOUDMESH - Phase 10 Test Matrix

## Executed Coverage

The HTTP and Kubernetes fake-client suites include authorization denial, Pod DTO, Kubernetes Forbidden, malformed mapping, empty collections, limit validation, cursor binding, cursor mismatch, cursor expiration, and continuation state tests.

## Authentication

| Test | Expected result |
|---|---|
| Missing session cookie | `session-invalid`; no authorizer or adapter call |
| Invalid or revoked session | `session-invalid`; no authorizer or adapter call |
| Bearer-only request | `session-invalid`; no authorizer or adapter call |
| Valid cookie session | Request proceeds to route validation and authorization |

## Authorization

| Test | Expected result |
|---|---|
| Authorized principal and namespace | Adapter is called once |
| Unauthorized namespace | `authorization-denied`; no adapter call |
| Unmapped principal | `authorization-denied`; no adapter call |
| Malformed or duplicate mapping | `authorization-source-unavailable`; no adapter call |
| Missing mapping file | `authorization-source-unavailable`; no adapter call |
| Mapping revoked between pages | Continuation denied; no adapter call |
| Session principal mismatch | Continuation denied |

## Pod Collection

| Test | Expected result |
|---|---|
| Successful collection | `200`, only allowlisted Pod DTO fields |
| Empty collection | `200` with `items: []` |
| Multiple Pods | Deterministic allowlisted summaries |
| Kubernetes Forbidden | `kubernetes-permission-denied` |
| Kubernetes unauthorized credentials | `kubernetes-credentials-rejected` |
| Kubernetes unavailable | `cluster-unavailable` |
| Timeout or canceled context | `upstream-timeout` |
| Unexpected adapter failure | `internal-error` or approved stable internal category |

## DTO Security

Tests must assert that the response contains only:

- `name`
- `namespace`
- `phase`
- `readyContainers`
- `totalContainers`

Tests must reject or prove absence of environment values, Secret references, raw PodSpec, raw PodStatus, IPs, node names, container commands, container arguments, labels, annotations, and Kubernetes UID.

## Pagination

| Test | Expected result |
|---|---|
| Default limit | Kubernetes page limit 50 |
| Maximum limit | Kubernetes page limit 200 |
| Limit 0 or above 200 | `invalid-request` |
| Duplicate limit or pageToken | `invalid-request` |
| Unsupported query parameter | `invalid-request` |
| Malformed pageToken | `invalid-page-token` |
| Expired pageToken | `invalid-page-token` |
| Tampered pageToken | `invalid-page-token` |
| Namespace mismatch | `invalid-page-token` |
| Resource mismatch | `invalid-page-token` |
| Cluster mismatch | `invalid-page-token` |
| Principal or session mismatch | `invalid-page-token` |
| Authorization revoked between pages | `authorization-denied` |

## HTTP Contract

Tests must verify:

- exact method and path;
- only `limit` and `pageToken` are accepted;
- `items` is always present;
- `nextPageToken` is omitted on the final page;
- responses use `application/json`;
- failures use `application/problem+json`;
- no Pod detail or mutation route exists;
- cookie-only API authentication remains intact;
- no Bearer or OAuth2 security scheme is introduced.
