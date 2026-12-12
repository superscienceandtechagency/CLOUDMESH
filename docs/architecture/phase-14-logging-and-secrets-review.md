# CLOUDMESH — Phase 14 Logging and Secrets Review

## 1. Logging behavior

`logging.Logger.Event` writes category, event, UTC timestamp, correlation ID, method, route, status, and duration.

It does not receive mapping contents, OIDC tokens, cookies, CSRF values, Kubernetes objects, or credentials.

## 2. Existing controls

| Sensitive value | Evidence | Status |
|---|---|---|
| OIDC access/ID/refresh tokens | provider exchange memory only; no logging | Verified |
| Session cookie | middleware never logs cookie value | Verified |
| CSRF secret | no logging in session or handler | Verified |
| OIDC client secret | config field; no logging | Verified |
| Kubernetes kubeconfig | only used to build REST config; no logging | Verified |
| Mapping contents | authorizer errors are typed; no values logged | Verified |
| Kubernetes raw objects | mapper outputs allowlisted summaries | Verified |
| Kubernetes upstream bodies | sanitizer replaces raw transport details | Verified |
| Stack traces | panic recovery returns sanitized internal-error | Verified |

## 3. Error behavior

RFC 9457 Problem Details contains stable code, title, sanitized detail, status, type, and optional correlation instance.

Kubernetes Forbidden remains `kubernetes-permission-denied`. Credential rejection, timeout, unavailable, and unexpected errors remain distinct.

Authorization source failures use `authorization-source-unavailable`.

## 4. CSRF response

The CSRF endpoint returns token JSON only. It currently lacks explicit no-store headers, so cache-hardening is recommended.

## 5. Mapping and kubeconfig files

No application log emits mapping contents or kubeconfig contents. Startup/config errors are generic in `main`.

The mapping file can contain sensitive authorization metadata and should be operator-owned and restricted.

## 6. Findings

### S-12 Secret redaction

**Severity:** High.

**Existing control:** allowlisted logs, DTOs, and sanitized errors.

**Gap:** no centralized secret-redaction policy or log-event allowlist test.

**Required test:** pass representative tokens, secrets, cookies, kubeconfig text, and upstream bodies to error/log paths and assert absence.

**Status:** DEFERRED for stronger automated evidence.

### S-13 Dependency advisory

**Severity:** Medium.

**Existing control:** `go.mod` and `go mod verify` show locally verified modules.

**Gap:** no external advisory scan was performed.

**Required test:** run a future dependency-vulnerability tool and record date/source.

**Status:** DEFERRED.

## 7. Implemented verification update

`TestRequestLogUsesSanitizedFields` verifies the actual HTTP log field allowlist.

`TestProblemDetailsDoNotContainSuppliedSecretValues` verifies representative secret values do not appear in Problem Details and security headers remain present.
