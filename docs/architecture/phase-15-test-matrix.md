# CLOUDMESH — Phase 15 Test Matrix

## Unit tests

| Test | Preconditions | Steps | Expected | Evidence | Automation |
|---|---|---|---|---|---|
| Configuration validation | none | set valid/invalid Config values | unsafe values rejected | test output | Automated |
| Mapping validation | temp file | load malformed/duplicate/missing files | typed source/config errors | test output | Automated |
| OIDC claim validation | test Claims | submit valid/invalid values | invalid claims rejected | test output | Automated |
| Session lifecycle | memory store | create resolve expire revoke | secure lifecycle | test output | Automated |
| Cursor lifecycle | memory cursor store | create resolve expire mismatch | invalid mismatch | test output | Automated |

## HTTP integration tests

| Test | Preconditions | Steps | Expected | Evidence | Automation |
|---|---|---|---|---|---|
| Four routes | fake provider/store/adapter | send valid/invalid requests | only approved route behavior | status/body/adapter count | Automated |
| Authentication | session store | missing/Bearer/expired session | unauthorized no adapter call | status/problem | Automated |
| Authorization | fake mapping/adapter | grant/deny/malformed source | expected code no unauthorized adapter call | status/adapter count | Automated |
| Pagination | fake adapter continuation | first/subsequent/cross-scope | correct continuation | token shape/adapter continuation | Automated |
| CSRF/logout | session store | missing/valid/mismatched Origin/CSRF | expected logout/security result | status/cookie | Automated |
| Redaction | logging/problem helpers | supply secret-bearing test strings | values absent | logs/response text | Automated |

## OIDC integration tests

| Test | Preconditions | Steps | Expected | Evidence | Automation |
|---|---|---|---|---|---|
| Login redirect | disposable Keycloak | GET login | authorization URL and PKCE params | redacted Location | Automated/manual |
| Valid callback | Keycloak synthetic user | complete authorization code flow | opaque session cookie | status/cookie attributes | Manual initially |
| Invalid state/nonce | Keycloak test session | mutate state/nonce | no session | status/problem | Manual/automated HTTP |
| Replay/expiry | transaction store/Keycloak | replay callback/expire | no second session | status/session count | Automated/unit plus manual |
| Provider outage | stop Keycloak | login/discovery/callback | fail closed/sanitized | status/process output | Manual |

## Kubernetes adapter tests

| Test | Preconditions | Steps | Expected | Evidence | Automation |
|---|---|---|---|---|---|
| Mapping and summaries | fake client | list all approved resources | allowlisted summaries | unit result | Automated |
| Forbidden | fake reactor | list denied namespace | PermissionDenied typed error | adapter error kind | Automated |
| Timeout/unavailable | fake reactor | return timeout/unavailable | classified errors | adapter error kind | Automated |
| Continuation | fake client | preserve Continue | continuation propagated | page result | Automated |

## Local Kubernetes tests

| Test | Preconditions | Steps | Expected | Evidence | Automation |
|---|---|---|---|---|---|
| Namespace List | disposable cluster/reader | call adapter | live namespaces returned | sanitized names | Opt-in automated |
| Allowed workload List | test fixtures/RBAC | list Pods/Deployments/Services | allowed lists succeed | test output | Opt-in automated |
| Denied workload List | second namespace | list denied namespace | Kubernetes Forbidden | typed error | Opt-in automated |
| Prohibited operations | restricted identity | Secret/get/mutate/watch/exec/log | denied/unavailable | command output | Manual/opt-in |

## Full end-to-end tests

| Test | Preconditions | Steps | Expected | Evidence | Automation |
|---|---|---|---|---|---|
| Browser login to workload | Keycloak + cluster + frontend or browser HTTP client | login, callback, namespaces, workload | authorized response; sanitized DTO | redacted trace | Manual/integration |
| Logout invalidation | valid session | logout then API reuse | session invalid | status/cookie | Manual/integration |
| Mapping revocation | valid session/cursor | remove grant then continuation | denied no adapter call | status/adapter count | HTTP integration |
| Provider outage | stop Keycloak | start/login/callback | fail closed | status/process | Manual |
| Cluster outage | stop/deny cluster | protected workload | cluster unavailable or Forbidden | status | Manual/adapter |

## External dependency requirements

- Keycloak: local HTTPS disposable realm and client.
- Kubernetes: disposable isolated local cluster and restricted identity.
- Frontend: absent; no browser application test is available.
- PostgreSQL/Redis: not required.

## Implemented Phase 15 evidence

Executed:

- live disposable Keycloak Authorization Code PKCE flow;
- live disposable kind adapter test;
- restricted-RBAC positive/negative checks;
- shell syntax and Go prerequisite checks;
- readiness and Kubernetes-upstream HTTP integration tests.
