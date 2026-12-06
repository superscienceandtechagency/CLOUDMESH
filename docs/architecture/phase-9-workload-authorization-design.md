# CLOUDMESH — Phase 9 Workload Authorization Design

## Status

Newly proposed implementation design for Phase 9. It does not implement runtime handlers.

## 1. Exact request sequence

Every Pods, Deployments, and Services collection request follows this order:

1. Session middleware resolves and validates the cookie session.
2. Principal resolver extracts exact validated issuer and subject.
3. Handler validates namespace, limit, page token, and query parameters.
4. Authorizer loads the authoritative mapping fresh.
5. Authorizer validates the mapping source completely.
6. Authorizer verifies the requested namespace is in the principal workload grant set.
7. Authorizer revalidates cluster context for the request.
8. Only after success, the Kubernetes adapter calls the relevant namespaced `list` operation.
9. Adapter summaries pass through allowlisted mapping.
10. The HTTP handler returns the collection response or sanitized Problem Details.

Any failure before step 8 prevents adapter invocation.

## 2. Workload grant semantics

Pods, Deployments, and Services share the same workload namespace grant set. A visibility grant does not imply workload access.

Namespace validation must use the approved DNS-1123 label shape and exact comparison. It must not silently lowercase or otherwise rewrite input.

## 3. Uniform route behavior

All three routes use the same authorizer call. They differ only in the approved adapter method:

- Pods: `ListPods(ctx, namespace)`
- Deployments: `ListDeployments(ctx, namespace)`
- Services: `ListServices(ctx, namespace)`

## 4. Mapping states

- No mapping entry: deny workload access.
- Empty workload set: deny workload access.
- Missing grant: `authorization-denied`.
- Malformed source or duplicate identity: `authorization-source-unavailable` or `invalid-authorization-config`; provider failure must be distinguishable from ordinary denial.
- Mapping source unavailable: `authorization-source-unavailable`.
- Invalid identity: session invalid/authorization denied, with no adapter call.

## 5. Pagination

Before each page:

- re-resolve the session
- revalidate the principal
- reload and validate mapping
- recheck workload grant
- validate cursor binding
- invoke adapter only after all checks succeed

The cursor holds no authorization credential. A grant revocation or mapping outage fails the continuation page.

## 6. Kubernetes boundary

Application authorization denial must occur before Kubernetes adapter invocation. Kubernetes RBAC Forbidden after successful application authorization remains `kubernetes-permission-denied`.

Backend credential rejection remains `kubernetes-credentials-rejected`.

## 7. Disclosure prevention

The public denial should not reveal whether the namespace exists or whether another principal may have it. Keep details bounded and sanitized.

## 8. Test matrix

- authorized namespace for each workload route
- unauthorized namespace for each route
- no mapping entry
- empty workload set
- malformed namespace
- mapping outage
- duplicate mapping
- revoked grant between pages
- adapter not invoked on denial
- Kubernetes Forbidden after authorized app request
- session failure before authorizer
