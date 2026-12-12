# CLOUDMESH — Phase 14 Security Implementation Plan

## Status

Implementation-ready plan for a later security-hardening phase. This phase creates no runtime changes.

## Task 1: Add OIDC claim and callback replay tests

**Files:**
- Modify `backend/internal/auth/oidc/provider_test.go`
- Modify `backend/internal/httpapi/server_test.go`

**Steps:**
1. Add table tests for wrong issuer, subject, audience, authorized party, nonce, future iat, future nbf, missing token, invalid signature, and expired token.
2. Add a callback replay test that consumes the transaction once and creates only one session.
3. Assert provider-exchange failure creates no session.
4. Assert no adapter call in every authentication failure.

**Verification:** targeted tests pass and fail closed.

## Task 2: Add provider-outage tests

**Files:**
- Modify `backend/internal/auth/oidc/provider_test.go`
- Modify `backend/internal/httpapi/server_test.go`

**Steps:**
1. Test discovery failure, JWKS failure, unknown KID, and token endpoint failure.
2. Keep startup or callback failure sanitized.
3. Assert no login session or Kubernetes call.

**Verification:** no weak fallback or stale key use is observed.

## Task 3: Harden CSRF response

**Files:**
- Modify `backend/internal/httpapi/server.go`
- Modify `backend/internal/httpapi/server_test.go`

**Steps:**
1. Set `Cache-Control: no-store` on `/auth/csrf`.
2. Set `Pragma: no-cache`.
3. Set `X-Content-Type-Options: nosniff`.
4. Retain only session resolution, exact CSRF, and Origin checks.

**Verification:** valid logout passes; cache/missing/mismatched Origin and CSRF tests fail correctly.

## Task 4: Add mapping file integrity validation

**Files:**
- Modify `backend/internal/config/config.go`
- Modify `backend/internal/authz/mapping.go`
- Add focused config/mapping tests

**Steps:**
1. Verify mapping path remains absolute and clean.
2. Reject symlink, non-regular-file, or unsafe ownership/mode if policy requirements are explicit.
3. Never log mapping contents.
4. Keep full-document validation and source-outage fail-close behavior.

**Verification:** unsafe file state fails closed before adapter calls.

Do not implement atomic replacement in the application. It remains operator procedure unless a future approved design requires runtime publication.

## Task 5: Add concurrent session and cleanup tests

**Files:**
- Modify `backend/internal/auth/session/store_test.go`
- Modify `backend/internal/httpapi/server_test.go`

**Steps:**
1. Test concurrent Resolve/Revoke.
2. Test concurrent Resolve/Resolve idle expiry.
3. Test capacity cleanup and expired record cleanup.
4. Assert no revoked record remains usable.

**Verification:** race suite passes.

## Task 6: Add secret/redaction tests

**Files:**
- Modify or add HTTP/logging tests.

**Steps:**
1. Test representative token, cookie, CSRF, secret, kubeconfig, mapping, and upstream payload values.
2. Assert no value appears in logs or Problem Details.
3. Assert only approved route/status/duration/correlation fields are logged.

**Verification:** redaction suite passes.

## Task 7: Preserve and verify Kubernetes separation

**Files:**
- Existing `backend/internal/k8s/*`
- Existing `backend/internal/httpapi/*`

**Steps:**
1. Do not add prohibited adapter methods.
2. Preserve app authorization before adapter calls.
3. Preserve HTTPS and cluster/context mismatch checks.
4. Add live-cluster tests only in an explicit opt-in suite.

**Verification:** unit suite passes; live suite is labeled not production-verified.

## Task 8: Dependency and advisory verification

**Files:**
- no source changes required unless a vulnerability is confirmed
- update verification evidence only

**Steps:**
1. Run `go mod verify`.
2. If authorized, run a maintained Go vulnerability tool.
3. Record advisory source, date, affected module, severity, and disposition.

**Verification:** no unsupported web claim is accepted; update docs only when evidence exists.

## Explicitly deferred

- live Keycloak deployment;
- live Kubernetes cluster deployment or RBAC changes;
- OIDC refresh-token policy;
- remote Keycloak logout policy;
- database or cache persistence;
- organization/multi-cluster support;
- namespace pagination;
- API/OpenAPI changes.

## Implementation status

Completed local items:

- CSRF no-store/no-cache hardening;
- OIDC claim, callback, replay, signature, expiry, and provider-failure tests;
- concurrent session revoke and capacity tests;
- mapping symlink and unsafe-mode validation;
- logging and Problem Details redaction tests.

Live Keycloak, live browser TLS, external advisory, and live Kubernetes verification remain outside the implemented scope.
