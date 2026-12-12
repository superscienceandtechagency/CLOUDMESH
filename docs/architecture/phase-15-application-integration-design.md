# CLOUDMESH — Phase 15 Application Integration Design

## 1. Request lifecycle

```mermaid
flowchart LR
  B[Browser] -->|HTTPS + opaque cookie| H[BFF HTTP handler]
  H -->|resolve cookie| S[Server-side session store]
  S -->|issuer, subject| A[Application authorizer]
  M[Authorization YAML] -->|reload and validate| A
  A -->|authorize namespace/workload| K[Kubernetes adapter]
  K -->|typed list operation| X[Kubernetes API]
  X -->|Kubernetes object| M2[Allowlisted mapper]
  M2 -->|sanitized DTO| B
```

## 2. Integration boundaries

| Boundary | Owner | Failure behavior |
|---|---|---|
| Browser/BFF HTTPS | HTTP server | TLS/config failure |
| Login/OIDC | provider and transaction store | no session |
| Cookie/session | session store | authentication failure |
| Mapping | file provider/authorizer | source unavailable or ordinary no-access |
| Workload/namespace authorization | authorizer | authorization denied |
| Cursor | cursor store | invalid-page-token |
| Kubernetes adapter | client-go adapter | classified Kubernetes problem |
| DTO mapping | HTTP/Kubernetes mappers | explicit allowlist |

## 3. Four approved routes

- `GET /api/namespaces`;
- `GET /api/namespaces/{namespace}/pods`;
- `GET /api/namespaces/{namespace}/deployments`;
- `GET /api/namespaces/{namespace}/services`.

No detail, mutation, watch, exec, logs, Secret, or proxy route may be introduced.

## 4. Positive flow

1. OIDC login creates session.
2. Browser sends cookie.
3. middleware resolves exact principal.
4. route validates namespace/query/cursor.
5. authorizer loads mapping and validates grant.
6. adapter performs namespaced or namespace-list read.
7. mapper constructs allowlisted DTO.
8. handler returns JSON or RFC 9457 Problem Details.

## 5. Failure ordering

Failure checks should remain ordered as:

- HTTP/method/query validation;
- authentication;
- application authorization;
- cursor validation;
- Kubernetes adapter call;
- Kubernetes error classification;
- DTO serialization.

The order must not allow a Kubernetes call before app authorization.

## 6. Integration test ownership

- Go unit tests own pure validation and mapping behavior.
- HTTP integration tests own middleware, route, cookie, cursor, and adapter-call behavior.
- OIDC integration tests own live provider exchange if executed.
- Kubernetes adapter tests own client-go/DTO behavior.
- opt-in local cluster tests own actual RBAC and API behavior.

## 7. Current integration blocker

No frontend provides a browser-driven end-to-end runner. Backend HTTP tests provide server integration coverage; live browser and Keycloak evidence remains a manual or future integration task.

## 8. Implemented evidence

HTTP integration tests now include readiness dependency failure and all four routes under Kubernetes upstream failure.
