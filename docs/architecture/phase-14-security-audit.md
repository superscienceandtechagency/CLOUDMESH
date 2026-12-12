# CLOUDMESH — Phase 14 Local Security Audit

## Status

Audit and implementation-ready design only. No runtime code or configuration is changed.

## Executive summary

CLOUDMESH has a defensible local MVP security baseline:

- protected APIs authenticate only with a server-managed opaque cookie;
- Bearer headers are rejected;
- OIDC uses Authorization Code Flow, PKCE S256, state, nonce, issuer, signature, audience, and subject validation;
- logout requires session, exact Origin, and session-bound CSRF;
- application authorization is separate from Kubernetes authorization;
- mapping is reloadable and fail-closed;
- workload cursors are process-local and tightly bound;
- Kubernetes kubeconfig is restricted to HTTPS and verified context/cluster identity;
- Problem Details and logs avoid raw upstream and secret-bearing details.

The audit found no confirmed authentication-bypass or authorization-bypass defect in the repository evidence reviewed.

The most important verification gaps are:

- comprehensive OIDC claim tests and callback replay tests are incomplete;
- CSRF responses do not set explicit no-cache/no-store headers;
- mapping file permissions and ownership are not verified at runtime;
- live Keycloak and live-cluster behavior is not established;
- live Kubernetes RBAC permissions are not established.

## Audit scope

Reviewed areas:

- OIDC provider and login transactions;
- session and cookie lifecycle;
- logout and CSRF;
- protected HTTP middleware;
- authorization mapping;
- workload and namespace authorization;
- workload cursors;
- Kubernetes client configuration;
- logging and Problem Details;
- environment/config validation;
- dependencies and OpenAPI.

## Findings

| ID | Area | Severity | Status | Summary |
|---|---|---|---|---|
| S-01 | OIDC claim test coverage | High | DEFERRED | Library behavior is implemented but claims require complete negative test evidence |
| S-02 | Callback replay test coverage | High | DEFERRED | Transaction replay is unit-tested; HTTP callback replay needs focused coverage |
| S-03 | CSRF cache response | Medium | RESOLVED* | Origin and constant-time token checks exist; no-store headers should be added |
| S-04 | Mapping file permissions | High | DEFERRED | Runtime validates path but not permissions, ownership, or symlinks |
| S-05 | Live identity-provider outage | High | DEFERRED | Startup/discovery and callback fail closed in code; live outage tests are absent |
| S-06 | Live Kubernetes RBAC | High | BLOCKING for live trust | Test-only and proposed permissions exist, but no production binding evidence exists |
| S-07 | Session-store outage/capacity | Medium | RESOLVED | Current memory store capacity failures fail closed; no external outage exists |
| S-08 | OIDC/JWT leakage | Medium | RESOLVED | Tokens are not stored or logged by the reviewed paths |
| S-09 | Kubernetes credential separation | High | RESOLVED for code boundary | Kubeconfig credentials are server-side and separate from OIDC/session credentials |
| S-10 | Authorization bypass | High | RESOLVED | Adapter calls occur after session and mapping checks |
| S-11 | Namespace existence disclosure | Medium | RESOLVED | Namespace discovery intersects visible candidates with live names |
| S-12 | Dependency advisory verification | Medium | DEFERRED | Local module integrity passes; no external advisory database verification was performed |

`RESOLVED*` means existing control is present and one hardening change is recommended.

## Implementation evidence update

- CSRF cache directives are implemented and tested.
- OIDC negative claim, signature, expiry, discovery, callback failure, and replay tests are implemented.
- Mapping symlink and unsafe-mode checks are implemented and tested.
- Session concurrent revoke/capacity tests are implemented.
- Secret/log and Problem Details redaction tests are implemented.

Live Keycloak and live Kubernetes RBAC remain explicitly NOT VERIFIED.

## Scope boundaries

- no production readiness claim;
- no live cluster verification claim;
- no live OIDC outage verification claim;
- no database or Redis change;
- no API route or OpenAPI change;
- no formal organization or multi-cluster change.
