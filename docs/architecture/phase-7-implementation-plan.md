# CLOUDMESH — Phase 7 Implementation Plan

## Status

Phase 7 implementation sequencing plus implemented-runtime boundary record. Runtime code and pinned dependencies are now implemented in the repository.

## 1. Objective

Provide an implementation-ready boundary for a future Phase 7 implementation while keeping this Master Prompt documentation-only.

## 2. Implementation sequence

1. Initialize a Go module compatible with Go 1.27.4.
2. Add configuration types and strict startup validation.
3. Add structured logging, correlation, HTTP server, and graceful shutdown.
4. Add in-memory login-transaction and session stores.
5. Add OIDC discovery, JWKS, PKCE, callback, and token validation.
6. Add login, callback, CSRF-token, and logout protocol handlers.
7. Add protected API session middleware and principal resolution.
8. Add repository interfaces for Phase 5 authorization integration.
9. Add centralized RFC 9457 translation.
10. Add deterministic unit and HTTP tests before Kubernetes integration.
11. Run OpenAPI and cross-document consistency validation.

Authorization runtime and Kubernetes adapter implementation remain separate and must occur only when later code scope explicitly assigns them. Phase 7 may create interfaces and integration seams, not a fake authorization or Kubernetes implementation.

## 3. Package boundaries

- `internal/config`: environment parsing and startup validation
- `internal/logging`: structured logging and redaction
- `internal/problem`: typed errors and RFC 9457 translation
- `internal/httpapi`: router, middleware, protocol handlers
- `internal/auth/oidc`: OIDC provider, transaction, exchange, claim and token validation
- `internal/auth/session`: session store and principal extraction
- `internal/authz`: principal and authorization interfaces only
- `internal/app`: composition root and lifecycle

## 4. Configuration-first startup

No unsafe fallback is allowed for missing issuer, client ID, client secret, callback URI, post-logout URI, algorithm allowlist, or session duration. Configuration validation must happen before listener startup.

Example placeholder environment file:

```dotenv
CLOUDMESH_HTTP_ADDR=127.0.0.1:8080
CLOUDMESH_HTTPS_ENABLED=true
CLOUDMESH_OIDC_ISSUER=https://localhost:<KEYCLOAK_PORT>/realms/cloudmesh-local
CLOUDMESH_OIDC_CLIENT_ID=cloudmesh-bff-local
CLOUDMESH_OIDC_CLIENT_SECRET=<FROM_OS_SECRET_STORE>
CLOUDMESH_OIDC_CALLBACK_URL=https://localhost:<BFF_PORT>/auth/oidc/callback
CLOUDMESH_OIDC_POST_LOGOUT_URL=https://localhost:<APP_PORT>/
CLOUDMESH_OIDC_ALGORITHMS=<SERVER_APPROVED_LIST>
CLOUDMESH_TRANSACTION_TTL_SECONDS=300
CLOUDMESH_SESSION_IDLE_TIMEOUT=15m
CLOUDMESH_SESSION_ABSOLUTE_TIMEOUT=8h
CLOUDMESH_AUTHORIZATION_MAPPING_FILE=/absolute/local/path/cloudmesh-authorizations.yaml
CLOUDMESH_REQUEST_TIMEOUT=10s
CLOUDMESH_SHUTDOWN_TIMEOUT=10s
```

This is illustrative only. No actual value or secret is provided.

## 5. Authorization integration contract

Authentication middleware must emit a trusted session context. Principal resolution must return only exact `(issuer, subject)`.

Future protected handlers receive:

```text
Principal { Issuer, Subject }
```

The authorization service interface remains:

```text
ResolvePrincipal(session)
VisibleNamespaces(context, principal)
AuthorizeWorkloadRequest(context, principal, namespace)
ReauthorizePage(context, principal, cursor, resource, namespace, limit)
```

Authorization is a separate package and must run before adapter access. Mapping is loaded or refreshed per request with no authorization cache. If mapping is unavailable, malformed, or duplicate, protected access fails closed.

## 6. Cursor integration

The existing Phase 3/6 contract remains authoritative: opaque cursor, 10-minute maximum lifetime, binding to principal/session/resource/namespace/effective query/cluster/page size, fresh authentication and authorization on every page.

The implementation must not reveal hidden namespace information through invalid cursor or authorization errors.

## 7. Database boundary

No PostgreSQL dependency is required for Phase 7 foundation or session storage. Phase 6 PostgreSQL remains a conditional future metadata design. This implementation must not create migrations, repositories, or database connections solely to support authentication.

## 8. Security test plan

- configuration missing/invalid/insecure
- exact issuer and discovery mismatch
- ID-token signature, audience, `azp`, temporal claims, and nonce
- state and transaction expiry/replay
- PKCE challenge/verifier
- unknown `kid` and JWKS refresh limit
- session creation, lookup, expiry, rotation, and outage
- logout and cookie attributes
- CSRF and Origin rejection
- Bearer-token rejection
- API status Problem Details translation
- authorization denial before adapter access
- redaction of secrets and token values
- shutdown with active requests

## 9. Test organization

Use table-driven unit tests and local TLS test servers only. HTTP tests should use `httptest`. No live Keycloak, Kubernetes, or PostgreSQL is required for the design-phase test specification.

Later runtime tests must distinguish executed tests from design-only tests and must not claim external dependencies passed unless they were actually exercised.

## 10. Implementation boundaries

Phase 7 implementation must not add:

- protected API routes beyond the four approved collection routes
- mutation/watch/exec/log/Secret endpoints
- raw Kubernetes object DTOs
- Keycloak role authorization
- PostgreSQL-backed session or authorization fallback
- production infrastructure or deployment
- access/refresh token browser exposure

## 11. Deferred decisions

- unauthenticated API status and challenge
- exact Keycloak version and algorithm names
- exact clock and JWKS cache values beyond the proposed Phase 7 values
- shared/durable session store
- CSRF library selection
- issuer/account migration
- role freshness

## 12. Phase dependencies

Prerequisites: accepted Phases 1, 3, 4, 5, and 6.

Downstream integration: Kubernetes adapter and approved API handlers depend on this foundation but remain independent implementation slices. No later runtime behavior is claimed here.
