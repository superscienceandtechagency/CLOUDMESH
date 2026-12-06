# CLOUDMESH — Phase 9 Authorization Audit

## Status

Design audit for Phase 9. It identifies implemented and missing runtime behavior; it does not implement authorization.

## 1. Exact Phase 9 objective

Implement and verify namespace visibility and workload authorization behavior for the server-managed `(issuer, subject)` mapping. Preserve the four approved collection routes and separate application authorization from Kubernetes RBAC.

## 2. Implementation status

### Existing implementation

- OIDC principal validation exists in `backend/internal/auth/oidc/provider.go`.
- A server-side session store exists in `backend/internal/auth/session/store.go`.
- Session resolution and Bearer rejection exist in `backend/internal/httpapi/server.go`.
- Protected authentication middleware derives `session.Principal` and places it in request context.
- Session principal requires non-empty issuer and subject.
- CSRF and logout behavior are implemented.
- Kubernetes adapter interfaces and real adapter reads exist under `backend/internal/k8s`.
- Bearer headers are rejected by the protected API middleware.
- RFC 9457 Problem Details infrastructure exists for authentication failures.

### Interface-only or partial implementation

- `backend/internal/authz/interfaces.go` declares principal and authorization interfaces.
- It does not contain a concrete mapping provider or authorizer.
- No namespace visibility implementation exists.
- No workload grant implementation exists.
- No production mapping file is loaded.
- No pagination authorization implementation exists.
- No deny-before-adapter enforcement is implemented in HTTP handlers.

### Missing implementation

- `GET /api/namespaces` remains a `501 Not Implemented` stub.
- No Pods, Deployments, or Services collection handlers exist.
- No server-managed mapping source package exists.
- No duplicate identity or malformed mapping enforcement exists.
- No Kubernetes namespace filtering by mapping exists.
- No authorization problem translation is implemented.
- No tests cover mapping reload, missing grants, mapping outage, or adapter invocation denial.

## 3. Identity boundary

The existing `session.Principal` value is the correct Phase 9 identity shape:

```go
type Principal struct {
    Issuer string
    Subject string
}
```

Browser identity fields are not accepted by authentication middleware. Email, username, display name, and Keycloak role claims must remain excluded from authorization identity.

## 4. Session boundary

Session resolution happens before protected API authorization. A missing, expired, revoked, or unverifiable session rejects the request. Session-store failure is distinct from Kubernetes dependency failure.

## 5. Authorization boundary gaps

The current `authz.Interface` is too small for no production implementation: it does not expose typed mapping source errors or concrete mapping snapshots. Phase 9 should add a narrow mapping provider and authorizer while preserving this package boundary.

## 6. Adapter boundary

The Kubernetes adapter is implemented and can list Namespaces, Pods, Deployments, and Services. It does not authorize users and must not become an authorization decision point.

Any HTTP handler must complete session resolution and application authorization before invoking the adapter.

## 7. Kubernetes and application denial separation

- Application denial: mapping missing, invalid, unavailable, namespace/grant missing, or identity invalid.
- Kubernetes RBAC denial: backend identity Forbidden or credential rejection after application authorization succeeds.

Both must remain distinct in typed errors and RFC 9457 codes.

## 8. Phase 9 blocker

The only Phase 9 implementation blocker is the absence of concrete authorization runtime code and a real operator mapping source. The approved Kubernetes adapter and session foundations are present.

## 9. Classification labels

- Previously approved: mapping authority, `(issuer, subject)`, fail-close, no cache, per-request mapping, four routes.
- Existing implementation: session, principal, protected middleware, adapter.
- Newly proposed for Phase 9: file provider, authorizer, namespace filtering service, DTO handlers, typed authorization errors.
- Deferred: pagination implementation if absent, HTTP status/`WWW-Authenticate`, PostgreSQL.
