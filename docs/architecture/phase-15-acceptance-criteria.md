# CLOUDMESH — Phase 15 Acceptance Criteria

## 1. Repository readiness

The audit is accepted only if it identifies:

- backend build/start process;
- absence or presence of frontend;
- environment template gaps;
- Keycloak setup gaps;
- Kubernetes setup gaps;
- mapping setup;
- test ownership and evidence.

## 2. Backend lifecycle

Accepted implementation plan must cover:

- config validation;
- OIDC startup;
- session/transaction initialization;
- mapping load behavior;
- Kubernetes initialization;
- HTTPS lifecycle;
- graceful shutdown;
- startup dependency failures;
- readiness semantics.

## 3. OIDC end-to-end

Positive and negative tests must cover login, callback, state, nonce, PKCE, replay, expiry, invalid identity, provider outage, session cookie, protected API, logout, and invalidated-session reuse.

Live Keycloak evidence is optional for local MVP acceptance only if explicitly marked NOT VERIFIED.

## 4. Kubernetes

The implementation plan must use an isolated local cluster and restricted identity. It must verify or defer:

- initialization;
- namespace and workload reads;
- pagination/cursors;
- authorization before adapter;
- Kubernetes Forbidden;
- unavailable cluster;
- no prohibited permissions.

Production/live RBAC remains NOT VERIFIED unless actual evidence exists.

## 5. Frontend

The plan must state that no frontend exists and no frontend implementation is assumed.

Future browser integration must preserve cookie-only authentication and four routes.

## 6. Developer workflow

Documentation must cover:

- prerequisites;
- environment variables;
- TLS;
- Keycloak;
- mapping;
- Kubernetes;
- test/build/run commands;
- troubleshooting;
- safe cleanup;
- secret handling.

## 7. Test strategy

The matrix must separate unit, HTTP, OIDC, adapter, local cluster, full end-to-end, and manual tests and include evidence and external dependencies.

## 8. OpenAPI and boundaries

Validation must confirm:

- OpenAPI 3.1.1;
- exactly four routes;
- cookie-only security;
- no database/Redis;
- no organization/multi-cluster model;
- no prohibited Kubernetes operations;
- no frontend implementation outside scope.

## 9. Validation acceptance

Required audit baseline:

```bash
GOTOOLCHAIN=go1.27.4 go test ./...
GOTOOLCHAIN=go1.27.4 go vet ./...
git diff --check
```

## 10. Status categories

- IMPLEMENTED AND TESTED;
- IMPLEMENTED, NOT FULLY VERIFIED;
- DOCUMENTED/DEFERRED;
- NOT VERIFIED;
- BLOCKING.

## 11. Implementation status

Local backend integration and developer workflow requirements are implemented and evidence-backed. Browser callback through the BFF and production/live identity or cluster verification remain explicitly deferred.

## 12. Phase 16 reconciliation

The mandatory uncached Go test, race, vet, build, module, formatting, shell syntax, diff, safety-fixture, and OpenAPI/cookie/route checks pass. Live Keycloak callback, live Kind cluster, browser E2E, and production RBAC remain `DOCUMENTED/DEFERRED` or `NOT VERIFIED`, as permitted by the implementation scope.
