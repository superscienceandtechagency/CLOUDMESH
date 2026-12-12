# CLOUDMESH — Phase 14 Security Verification Evidence

## 1. Implementation summary

Phase 14 added one runtime hardening change and focused automated verification.

Runtime changes:

- `/auth/csrf` now sets `Cache-Control: no-store`, `Pragma: no-cache`, and `X-Content-Type-Options: nosniff`.
- authorization mapping loading now rejects symlinks, non-regular files, and files with group/other permissions.

No API route, OIDC identity model, session model, cursor model, OpenAPI contract, database, Kubernetes configuration, or prohibited Kubernetes operation changed.

## 2. Security requirement evidence

| Requirement | Implementation | Automated evidence | Status |
|---|---|---|---|
| Authorization Code Flow/PKCE S256 | `provider.go`, `server.go` | `TestAuthCodeURLUsesPKCES256` | IMPLEMENTED AND TESTED |
| Invalid issuer/audience/azp/nonce/subject/temporal claims | `provider.go validateClaims` | `TestValidateClaimsRejectsSecurityFailures` | IMPLEMENTED AND TESTED |
| Invalid signature | `go-oidc` verifier and `Exchange` | `TestExchangeRejectsInvalidSignature` | IMPLEMENTED AND TESTED |
| Expired ID token | `go-oidc` verifier and `Exchange` | `TestExchangeRejectsExpiredIDToken` | IMPLEMENTED AND TESTED |
| Discovery failure | `NewProvider` | `TestNewProviderDiscoveryFailure` | IMPLEMENTED AND TESTED |
| Token exchange failure | callback provider exchange | `TestCallbackProviderFailureCreatesNoSession` | IMPLEMENTED AND TESTED |
| Malformed callback and replay | transaction Consume and callback | `TestCallbackReplayAndMalformedParameters` | IMPLEMENTED AND TESTED |
| Replay resistance | transaction store | `TestTransactionCreateConsumeReplay` | IMPLEMENTED AND TESTED |
| Session fixation prevention | separate pre-auth/session identifiers | `TestSessionIdentifiersRotate`, callback tests | IMPLEMENTED AND TESTED |
| Secure cookie attributes | callback cookie construction | `TestLoginAndCallbackCreateSecureSession` | IMPLEMENTED AND TESTED |
| Logout invalidation | session Revoke | `TestLogoutCSRF` | IMPLEMENTED AND TESTED |
| Concurrent session access/revoke | mutex session store | `TestConcurrentResolveRevoke` | IMPLEMENTED AND TESTED |
| Session capacity failure | session Store Create | `TestSessionStoreCapacityFailsClosed` | IMPLEMENTED AND TESTED |
| CSRF no-cache response | `/auth/csrf` headers | `TestCSRFEndpointCacheHeaders` | IMPLEMENTED AND TESTED |
| Missing/wrong/cross-session CSRF | logout handler/store | `TestLogoutCSRF`, `TestInvalidOriginRejected`, `TestCrossSessionCSRFRejected` | IMPLEMENTED AND TESTED |
| Shared namespace isolation | separate principal mapping entries | `TestSharedNamespaceRequiresIndependentWorkloadGrant` | IMPLEMENTED AND TESTED |
| Authorization before adapter | workload handlers | existing denial tests plus shared-namespace test | IMPLEMENTED AND TESTED |
| Mapping removal revocation | fresh authorizer load | `TestMappingRemovalPreventsWorkloadContinuation` | IMPLEMENTED AND TESTED |
| Duplicate/malformed mapping | `FileMappingProvider` | existing mapping tests | IMPLEMENTED AND TESTED |
| Unsafe mapping file | `Lstat`, regular-file and mode checks | `TestMappingFileRejectsSymlinksAndUnsafePermissions` | IMPLEMENTED AND TESTED |
| Workload cursor principal/session/resource | cursor record and resolver | `TestWorkloadCursorCannotCrossPrincipalsOrSessions`, cross-resource test | IMPLEMENTED AND TESTED |
| Secret/log redaction | sanitized HTTP logging and Problem Details | `TestRequestLogUsesSanitizedFields`, `TestProblemDetailsDoNotContainSuppliedSecretValues` | IMPLEMENTED AND TESTED |
| Kubernetes application/RBAC separation | HTTP/workload and adapter boundaries | existing Forbidden/adapter denial tests | IMPLEMENTED AND TESTED |
| Kubernetes credential separation | server kubeconfig config | code inspection and kubeconfig tests | IMPLEMENTED AND TESTED LOCALLY |

## 3. Before/after hardening

Before:

- `/auth/csrf` lacked explicit cache directives.
- mapping load followed symlinks and accepted unsafe group/other-writable modes.

After:

- CSRF responses are marked no-store/no-cache and nosniff.
- mapping load rejects symlinks, directories/devices/FIFO-style non-regular files, and group/other writable modes.

## 4. Mapping file limitations

Ownership is not checked because portable ownership semantics are not available without platform-specific assumptions. The implementation instead:

- requires an absolute clean configuration path;
- rejects symlinks;
- requires a regular file;
- rejects group/other permissions;
- validates the complete YAML source.

Atomic replacement remains an operator responsibility. A symlink swap after `Lstat` remains theoretically possible in a local attacker scenario; restricted directory ownership and operator-only replacement are required.

## 5. Deferred and not verified items

NOT VERIFIED / DEFERRED:

- live Keycloak discovery, JWKS, callback, and outage behavior;
- live browser cookie behavior under a real HTTPS origin;
- live Kubernetes RBAC bindings and Secret/mutation/watch/exec/log denial;
- production advisory scan against an external vulnerability database;
- mapping file owner/ownership enforcement beyond mode and symlink checks;
- live atomic mapping replacement procedure.

BLOCKING only for a claim of production or live-cluster verification:

- live Kubernetes RBAC;
- live Keycloak deployment behavior.

They are not blockers for the approved local implementation scope.

## 6. Exact validation commands

| Command | Result |
|---|---|
| `GOTOOLCHAIN=go1.27.4 go test ./...` | PASS |
| `GOTOOLCHAIN=go1.27.4 go test -race ./...` | PASS |
| `GOTOOLCHAIN=go1.27.4 go vet ./...` | PASS |
| `GOTOOLCHAIN=go1.27.4 go mod verify` | PASS |
| `git diff --check` | PASS |
| OpenAPI validation script | PASS |

OpenAPI confirmed 3.1.1, exactly four approved routes, and only cookie `sessionCookie` security.

## 7. Changed scope

Runtime files changed:

- `backend/internal/httpapi/server.go`
- `backend/internal/authz/mapping.go`

Test files changed or added:

- `backend/internal/httpapi/server_test.go`
- `backend/internal/authz/mapping_test.go`
- `backend/internal/auth/oidc/provider_test.go`
- `backend/internal/auth/session/store_test.go`
- `backend/internal/logging/logging_test.go`
- `backend/internal/problem/problem_test.go`

No OpenAPI contract, Kubernetes resource, database, frontend, or infrastructure was changed.
