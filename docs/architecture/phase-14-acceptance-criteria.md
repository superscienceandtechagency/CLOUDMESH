# CLOUDMESH — Phase 14 Acceptance Criteria

## 1. Authentication acceptance

The implementation is accepted only if tests prove:

- Authorization Code Flow and PKCE S256;
- state, nonce, browser binding, and single-use callback;
- exact issuer and subject;
- signature/JWKS verification;
- audience and authorized party;
- expiry/temporal and replay handling;
- provider outage fail-close;
- no browser token exposure.

Live Keycloak verification remains separate from unit test acceptance.

## 2. Session acceptance

The implementation is accepted only if tests prove:

- opaque secure random IDs;
- separate login and session identifiers;
- exact cookie name and attributes;
- idle/absolute expiry;
- logout revocation;
- concurrent safety;
- process-local restart behavior;
- no OIDC token in session records or browser storage.

## 3. CSRF acceptance

Logout must reject missing, invalid, mismatched, or cross-session CSRF and Origin. Valid logout must revoke locally. CSRF responses must be non-cacheable.

No Referer fallback is required.

## 4. Authorization acceptance

Every protected request must revalidate the exact principal and current mapping before adapter access. Shared namespaces remain independent principal grants. Visibility never grants workload access.

Malformed, duplicate, missing, removed, or unavailable mapping must fail closed.

## 5. Cursor acceptance

Workload cursors must remain bound to principal, session, cluster, resource, namespace, and limit. Cross-boundary reuse must fail `invalid-page-token`. Every continuation must reauthorize.

Namespace pagination must remain unsupported.

## 6. Kubernetes acceptance

The implementation must preserve:

- server-side credentials;
- HTTPS TLS verification;
- exact cluster/context selection;
- application authorization first;
- distinct Kubernetes RBAC errors;
- no Secret/mutation/watch/exec/log/proxy operations.

Production/live RBAC acceptance requires actual manifests and live-cluster evidence.

## 7. Logging acceptance

Logs and errors must exclude tokens, cookies, CSRF, client secrets, kubeconfig, mapping contents, raw Kubernetes objects, and upstream secret-bearing diagnostics.

## 8. Configuration acceptance

Environment and file configuration must remain validated and secrets outside source control. Mapping file integrity should be operator-enforced or, if approved, runtime-validated.

## 9. Dependency acceptance

`go mod verify` is baseline module-integrity evidence. External advisory acceptance requires a dated advisory source and remediation record.

## 10. Contract acceptance

OpenAPI must remain 3.1.1 with exactly four routes and cookie-only `sessionCookie` security. No database, Redis, organization, cluster registry, or namespace pagination is introduced.

## 11. Validation acceptance

Required:

```bash
GOTOOLCHAIN=go1.27.4 go test ./...
GOTOOLCHAIN=go1.27.4 go test -race ./...
GOTOOLCHAIN=go1.27.4 go vet ./...
git diff --check
```

## 12. Status rules

- local implementation/control with executed evidence: PASS;
- missing test evidence or live verification: NOT VERIFIED/DEFERRED;
- confirmed runtime weakness without an approved safe fix: BLOCKING;
- live RBAC or live OIDC: NOT VERIFIED until actual evidence exists.

## 13. Implemented acceptance evidence

The mandatory local controls are supported by named tests and exact commands in `phase-14-verification-evidence.md`.

Live Keycloak and live Kubernetes RBAC remain DOCUMENTED/DEFERRED and do not invalidate the approved local implementation scope.
