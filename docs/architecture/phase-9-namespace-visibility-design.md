# CLOUDMESH — Phase 9 Namespace Visibility Design

## Status

Newly proposed implementation design based on previously approved architecture.

## 1. Objective

Define exact behavior for `GET /api/namespaces` while ensuring Kubernetes namespace-list permission does not imply application-user namespace access.

## 2. Request sequence

1. Session middleware resolves and validates the server-side session.
2. Middleware derives the exact validated `(issuer, subject)` principal.
3. Namespace handler validates query/pagination input.
4. Authorizer loads the authoritative mapping fresh for this request.
5. Mapping provider validates the entire source before use.
6. The authorizer derives that principal's visible namespace candidates.
7. Kubernetes adapter calls `ListNamespaces` only after authorization source success.
8. The service intersects mapped candidates with live Kubernetes namespace names.
9. Nonexistent or inaccessible candidates are omitted without leaking existence.
10. The public page contains only visible namespace summaries and an optional next cursor.

Unknown principals have no visible candidates and receive a successful empty namespace collection. They are not an authorization-source failure.

## 3. Mapping lookup

Lookup key is exact `issuer + subject`. No display claim or profile claim is used.

Missing entry means no grants, not broad access:

- visible namespaces: empty set
- workload namespaces: empty set
- namespace response: empty collection
- workload requests: authorization denied

Malformed or duplicate principal entries mean source invalid, not an unknown user. The source failure returns an authorization-source problem and prevents adapter access.

## 4. Kubernetes existence validation

The adapter lists Namespaces internally. The application compares exact Kubernetes `metadata.name` values to the mapping candidate set.

The implementation must:

- preserve exact lowercase names
- not normalize or rewrite names
- omit nonexistent candidates
- never include an unfiltered Namespace count or list
- never include unauthorized candidates in cursors or errors

## 5. Filtering boundary

Filtering occurs in the application service after adapter return and before DTO serialization. Kubernetes types never reach HTTP code.

The namespace adapter may observe cluster namespace names only as a backend capability. It does not establish application-user visibility.

## 6. Pagination

Every namespace page validates session, loads mapping fresh, and rechecks the visibility scope before adapter invocation.

Namespace cursors bind to:

- principal issuer and subject
- configured cluster identity
- resource kind
- effective query
- page size
- visibility-scope fingerprint

A cursor mismatch or stale scope returns `invalid-page-token`, not an empty collection.

## 7. Kubernetes failure handling

- Forbidden: `kubernetes-permission-denied`
- Unauthorized credentials: `kubernetes-credentials-rejected`
- Timeout: `upstream-timeout`
- unavailable/connection/TLS: `cluster-unavailable` or existing accepted category
- unexpected: `internal-error`

Kubernetes errors never become successful empty namespace collections.

## 8. Disclosure prevention

Namespace candidates and mapping contents must not appear in logs or Problem Details. An unauthorized request must not reveal whether a namespace exists.

For workload paths, missing grant and unauthorized namespace should use the generic `authorization-denied` public code unless the implementation has a separately approved namespace-specific code.

## 9. Testing

Test one namespace, multiple namespaces, no mapping, malformed source, duplicate source, mapping outage, nonexistent namespace, unauthorized namespace name, Kubernetes Forbidden, and namespace cursor scope mismatch.
