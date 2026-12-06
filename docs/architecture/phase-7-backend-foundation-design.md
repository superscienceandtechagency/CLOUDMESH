# CLOUDMESH — Phase 7 Backend Foundation Design

## Status

Phase 7 implementation specification with the runtime foundation now implemented. This document does not create a Go module, server, router, runtime dependency, or application source code.

## 1. Context and scope

Phase 7 establishes the implementation-ready Go backend foundation and authentication/session boundaries. It does not implement authorization, Kubernetes access, PostgreSQL, frontend features, deployment, or external infrastructure.

This design preserves:

- React + TypeScript + Vite frontend
- Go BFF with direct `client-go` integration in a later implementation slice
- OIDC Authorization Code Flow + PKCE `S256`
- opaque `__Host-cloudmesh_session` cookie
- exact validated `(issuer, subject)` principal identity
- cookie-only protected API authentication
- server-managed mapping as the Phase 5 authorization authority
- exactly four protected collection routes in OpenAPI
- RFC 9457 Problem Details
- local-only, single-cluster, read-only MVP

## 2. Go module and compatibility

Use Go 1.27.4 from `.go-version` as the repository baseline. The future module may use `module cloudmesh` for a standalone local repository. A public module prefix must not be invented for an organization that does not exist in the repository.

Package layout:

```text
backend/
  cmd/cloudmesh-bff/main.go
  internal/app/
  internal/config/
  internal/httpapi/
  internal/auth/
    oidc/
    session/
  internal/authz/
  internal/k8s/
  internal/problem/
  internal/logging/
```

This layout keeps HTTP, authentication, authorization integration, and Kubernetes behind explicit package boundaries. Runtime implementation is deferred, but later code should fit this package shape rather than create a competing architecture.

## 3. Dependency strategy

Prefer the Go standard library for HTTP serving, routing, JSON, TLS, context, and lifecycle primitives. Add only narrowly justified libraries for OIDC/JWT correctness and maintained Kubernetes integration.

Candidate implementation dependencies:

- `github.com/coreos/go-oidc/v3/oidc` for pinned issuer, discovery, JWKS, and ID-token verification
- `golang.org/x/oauth2` for authorization-code and token-exchange HTTP behavior
- `k8s.io/client-go` for the Kubernetes adapter in its designated later phase

Dependencies are not added by this design. The implementation may replace candidate libraries only with a maintainable equivalent that preserves issuer pinning, signing-algorithm allowlisting, PKCE, and exact claim validation.

## 4. HTTP foundation

Use `net/http` plus `http.ServeMux`. It provides method-aware routing, bounded middleware composition, HTTP/2 support through `Server.Serve`, and no framework dependency. Register exact protocol and operational paths; protected `/api` routes remain the same four collection paths.

Proposed protocol routes:

- `GET /auth/login` starts the browser OIDC flow.
- `GET /auth/oidc/callback` receives the authorization response.
- `GET /auth/csrf` returns a same-site CSRF token for the authenticated browser session.
- `POST /auth/logout` validates CSRF and Origin, revokes the local session, and expires the cookie.

The callback and logout URI paths must be exact configured values. Placeholder paths are not approved real URLs until local configuration supplies exact HTTPS localhost values.

Operational routes:

- `GET /health/live` verifies process liveness.
- `GET /health/ready` verifies configuration and only the dependencies this BFF requires at startup.

Health routes are operational endpoints, not protected Kubernetes collection API routes and not additions to `openapi.yaml`.

## 5. Server lifecycle

At startup:

1. Load and validate environment/configuration before listening.
2. Construct stores and OIDC provider trust only after validating HTTPS issuer and redirect configuration.
3. Start session/OIDC cleanup workers.
4. Register routes and middleware.
5. Use bounded read, write, and idle HTTP timeouts.

Use `http.Server.Shutdown(ctx)` with a bounded grace period. Stop accepting new connections, drain in-flight requests, stop cleanup workers, and then close stores. Context cancellation must propagate through OIDC HTTP calls, session lookups, authorization checks, and future Kubernetes/database calls.

## 6. Configuration loading

Configuration must use explicit environment variables. No real issuer, secret, password, or token may be committed.

Core settings:

- `CLOUDMESH_HTTP_ADDR`
- `CLOUDMESH_HTTPS_ENABLED`
- `CLOUDMESH_OIDC_ISSUER`
- `CLOUDMESH_OIDC_CLIENT_ID`
- `CLOUDMESH_OIDC_CLIENT_SECRET`
- `CLOUDMESH_OIDC_CALLBACK_URL`
- `CLOUDMESH_OIDC_POST_LOGOUT_URL`
- `CLOUDMESH_OIDC_ALGORITHMS`
- `CLOUDMESH_OIDC_JWKS_MAX_AGE_SECONDS`
- `CLOUDMESH_SESSION_IDLE_TIMEOUT`
- `CLOUDMESH_SESSION_ABSOLUTE_TIMEOUT`
- `CLOUDMESH_TRANSACTION_TTL_SECONDS`
- `CLOUDMESH_AUTHORIZATION_MAPPING_FILE`
- `CLOUDMESH_CLUSTER_CONFIG_FILE`
- `CLOUDMESH_REQUEST_TIMEOUT`
- `CLOUDMESH_SHUTDOWN_TIMEOUT`

The actual HTTPS issuer and callback remain placeholders until local Keycloak configuration is supplied. A production-style secret string must never appear in examples or logs.

Invalid or missing configuration fails startup. The server must not start OIDC redirects with request-controlled URLs, disable TLS verification, or accept wildcard callback configuration.

## 7. Middleware architecture

Recommended middleware order:

1. recovery and panic containment
2. request context and correlation ID
3. structured request logging with redaction
4. HTTP method and body policy validation
5. session resolution for protected routes
6. principal resolution
7. authorization integration for protected routes
8. handler execution
9. centralized Problem Details translation

Public protocol routes and operational routes must not reuse protected API authentication middleware. Protected `/api` middleware must reject missing, invalid, expired, or unavailable sessions before authorization or adapter work.

## 8. Structured logging and correlation

Use structured JSON logs in future implementation. Each log entry may contain category, event, timestamp, correlation ID, HTTP method, route template, status, and bounded duration. Never log raw JWTs, ID/access/refresh tokens, authorization codes, state, nonce, PKCE verifier, cookies, session IDs, OIDC claims, CSRF tokens, client secrets, mapping contents, Kubernetes credentials, kubeconfig, or raw provider/upstream responses.

Use `X-Correlation-ID` only as an optional request-supplied value after validation and length bounds. Generate a server-owned correlation ID if absent or invalid. Return it in a safe response header; do not expose it as authorization evidence.

## 9. Error handling and API boundary

Transport and validation errors, authentication failures, authorization failures, and upstream failures remain distinct typed errors. The HTTP layer translates them centrally to RFC 9457 `application/problem+json` payloads.

The unauthenticated API HTTP status and `WWW-Authenticate` behavior remain deferred. The implementation must not invent a Bearer challenge or redirect API requests to HTML.

Database, session-store, OIDC, authorization, and Kubernetes dependency outages remain explicit failures. They must not become successful empty collections or bypass prior security checks.

## 10. Context propagation and timeouts

Every server request creates a context containing bounded deadlines and a correlation ID. OIDC discovery, JWKS, code exchange, session operations, authorization mapping reads, and future Kubernetes operations receive that context.

Use separate deadlines for provider calls and Kubernetes calls so an upstream timeout remains distinguishable from browser session failure. Handler cancellation must cancel downstream work where the implementation can safely do so.

## 11. Health and readiness boundaries

Liveness means only that the process is running and able to serve HTTP. Readiness means configuration validation, session-store availability, and readiness of locally required OIDC/application dependencies. It must not call Kubernetes merely to prove API readiness, because Kubernetes availability is request-scoped and should remain explicit in API failures.

Startup with missing OIDC or session configuration must fail closed.

## 12. Dependency injection

The future `internal/app` composition root should construct concrete dependencies once and pass interfaces into handlers and services:

- session store
- OIDC provider/verifier
- transaction store
- principal resolver
- authorization service
- Kubernetes adapter
- Problem Details translator
- structured logger

Handlers must not own SQL, Kubernetes client operations, or OIDC provider implementation details.

## 13. Testing organization

- `internal/*` unit tests with local fakes.
- HTTP handler tests using `httptest.Server` and `httptest.ResponseRecorder`.
- OIDC tests with local HTTPS/TLS test servers and pinned test issuers.
- Integration tests with no live Keycloak/Kubernetes dependency for deterministic cases.
- Race tests for concurrent session and transaction access.
- Graceful shutdown tests with active requests.

Executable runtime tests belong to the later implementation, not this design milestone.

## 14. Deferred decisions

- unauthenticated API status and `WWW-Authenticate`
- exact Keycloak version
- exact OIDC signing algorithms beyond explicit server allowlist configuration
- issuer/account/subject migration
- role freshness, because Keycloak roles are not the MVP authorization source
- exact local certificate provisioning and browser trust setup

## 15. Alternatives considered

- A framework such as Gin or Echo was rejected as unnecessary before a single modular BFF exists.
- A microservice or separate authn service was rejected because it adds deployment and secret boundaries outside the local MVP.
- PostgreSQL for initial sessions was rejected because a concrete shared/durable session requirement does not exist.
- Kubernetes or authorization caches were rejected; authorization is revalidated every request/page.

## 16. Traceability

This design derives from Phase 1 architecture, Phase 3 routes, Phase 4 OIDC/session rules, Phase 5 authorization integration, and the Phase 6 accepted data foundation. It introduces no protected API route, mutation, Secret operation, or Kubernetes capability.
