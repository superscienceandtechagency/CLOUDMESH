# CLOUDMESH — Phase 14 Threat Model

## T-01 Authentication bypass

- **Scenario:** Request omits or forges session cookie or presents Bearer token.
- **Impact:** Unauthorized protected API access or identity confusion.
- **Existing control:** authentication middleware validates session cookie and rejects any Authorization header.
- **Evidence:** bearer/missing-session HTTP tests.
- **Missing control:** none confirmed.
- **Required test:** missing, malformed, expired, revoked, wrong-cookie-name, and Bearer-only requests.
- **Severity:** Critical.
- **Status:** RESOLVED.

## T-02 OIDC token confusion

- **Scenario:** ID token or access token is accepted as application API authentication.
- **Impact:** alternate identity/authentication authority.
- **Existing control:** protected middleware accepts only opaque session cookie.
- **Evidence:** bearer rejection test and callback session creation.
- **Missing control:** comprehensive claim negative tests.
- **Required test:** wrong issuer, subject, audience, azp, nonce, signature, expiry, and replay.
- **Severity:** Critical.
- **Status:** DEFERRED for test evidence.

## T-03 Login transaction replay

- **Scenario:** callback state/code is replayed or callback binding is stolen.
- **Impact:** duplicate session creation or attacker login.
- **Existing control:** transaction consumed atomically once and browser binding required.
- **Evidence:** unit replay test.
- **Missing control:** HTTP callback replay test and provider-exchange-failure cleanup test.
- **Required test:** repeat callback after success and failed exchange.
- **Severity:** High.
- **Status:** DEFERRED.

## T-04 Session hijacking

- **Scenario:** session cookie is stolen or sent over insecure transport.
- **Impact:** impersonation.
- **Existing control:** random opaque ID, Secure/HttpOnly/SameSiteLax/host-only cookie, idle and absolute expiry.
- **Evidence:** cookie and session tests.
- **Missing control:** live TLS/browser verification.
- **Required test:** cookie attributes, session expiry, concurrent revoke, restart invalidation.
- **Severity:** High.
- **Status:** DEFERRED for browser/live-TLS evidence.

## T-05 Session fixation

- **Scenario:** attacker provides or reuses pre-auth identifier as authenticated session.
- **Impact:** forced authenticated session.
- **Existing control:** separate transaction and session random values.
- **Evidence:** session identifier rotation test.
- **Missing control:** callback fixation scenario test.
- **Required test:** callback creates ID different from login binding and pre-auth cookie is cleared.
- **Severity:** High.
- **Status:** RESOLVED for implementation evidence.

## T-06 Logout CSRF

- **Scenario:** cross-origin unsafe request revokes a victim session.
- **Impact:** denial of service or forced logout.
- **Existing control:** exact Origin, session-bound CSRF, POST route.
- **Evidence:** logout and cross-session tests.
- **Missing control:** no-store headers on CSRF endpoint.
- **Required test:** missing/invalid/mismatched Origin/CSRF and cache headers.
- **Severity:** Medium.
- **Status:** RESOLVED*.

## T-07 Authorization bypass

- **Scenario:** workload request uses namespace without visible or workload grant.
- **Impact:** workload data disclosure or unauthorized Kubernetes call.
- **Existing control:** mapping checks before adapter; per-page reauthorization.
- **Evidence:** denial and adapter-call-count tests.
- **Missing control:** none confirmed.
- **Required test:** every resource, shared namespace, visibility-only, missing mapping, malformed mapping.
- **Severity:** Critical.
- **Status:** RESOLVED.

## T-08 Cursor reuse

- **Scenario:** cursor is reused across principals, sessions, resources, namespaces, limits, clusters, or scopes.
- **Impact:** continuation state crosses security boundaries.
- **Existing control:** server-side record bound to all existing fields.
- **Evidence:** cross-resource and cross-principal/session tests.
- **Missing control:** namespace cursors are not implemented, intentionally.
- **Required test:** cross-user/session/resource/namespace/limit/cluster and expiry/tamper.
- **Severity:** High.
- **Status:** RESOLVED for current workload cursors; namespace pagination DEFERRED.

## T-09 Mapping tampering

- **Scenario:** mapping file is replaced partially or broadened.
- **Impact:** unauthorized namespace/workload access.
- **Existing control:** strict full-document validation and fresh load.
- **Evidence:** malformed/duplicate/missing mapping tests.
- **Missing control:** file mode/ownership/symlink checks and runtime atomic replacement.
- **Required test:** world-writable file, wrong owner, symlink, partial replacement, source outage.
- **Severity:** High.
- **Status:** DEFERRED.

## T-10 Stale authorization

- **Scenario:** grant is revoked or mapping becomes unavailable after cursor issuance.
- **Impact:** old continuation returns data.
- **Existing control:** authorizer called on continuation; no stale cache.
- **Evidence:** mapping removal/revocation tests.
- **Missing control:** none confirmed for workload routes.
- **Required test:** remove grant, change grant, remove file, malformed file between pages.
- **Severity:** Critical.
- **Status:** RESOLVED.

## T-11 Kubernetes privilege escalation

- **Scenario:** backend credentials exceed application authorization or expose prohibited operations.
- **Impact:** cluster-wide Secret, mutation, watch, exec, or logs exposure.
- **Existing control:** narrow adapter methods and HTTPS/context validation.
- **Evidence:** source audit and test-only RBAC evidence.
- **Missing control:** production RBAC manifest/live cluster verification.
- **Required test:** live least-privilege and negative operations.
- **Severity:** Critical for live trust.
- **Status:** BLOCKING.

## T-12 Secret or token leakage

- **Scenario:** tokens, cookies, kubeconfig, mapping, or upstream bodies enter logs or errors.
- **Impact:** credential and topology disclosure.
- **Existing control:** allowlisted logs/DTOs, sanitized errors, no secret-bearing fields.
- **Evidence:** source and Problem Details implementation.
- **Missing control:** centralized redaction test and cache headers.
- **Required test:** representative secret/cookie/token/upstream payload redaction suite.
- **Severity:** High.
- **Status:** DEFERRED for stronger test evidence.

## T-13 Provider outage

- **Scenario:** discovery/JWKS/token endpoint fails.
- **Impact:** unauthorized login fallback or stale JWKS acceptance.
- **Existing control:** startup/provider exchange errors fail closed; bounded JWKS cache.
- **Evidence:** provider implementation.
- **Missing control:** outage and unknown-key tests.
- **Required test:** discovery, JWKS, token endpoint, unknown KID, stale key behavior.
- **Severity:** High.
- **Status:** DEFERRED.

## T-14 Namespace existence disclosure

- **Scenario:** unauthorized namespace names are enumerated through list or errors.
- **Impact:** topology disclosure.
- **Existing control:** candidate intersection and generic authorization problems.
- **Evidence:** namespace handler tests.
- **Missing control:** no namespace cursor, current test suite limited to basic filtering.
- **Required test:** nonexistent, unauthorized, Kubernetes Forbidden, and mapping failure candidates.
- **Severity:** Medium.
- **Status:** RESOLVED for current route design.

## 15. Phase 14 implementation status

Implemented and tested:

- CSRF cache hardening;
- OIDC claim and callback negative tests;
- provider exchange/discovery failure tests;
- concurrent session/capacity tests;
- mapping symlink/unsafe-mode checks;
- logging and Problem Details redaction tests.

NOT VERIFIED:

- live Keycloak;
- live browser HTTPS/cookie behavior;
- live Kubernetes RBAC;
- external dependency advisory database.
