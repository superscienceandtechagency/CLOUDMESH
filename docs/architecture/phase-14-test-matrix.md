# CLOUDMESH — Phase 14 Test Matrix

## Authentication and OIDC

| Test | Expected |
|---|---|
| Missing state/code | `invalid-request`; no transaction consume/session |
| Wrong state | transaction invalid; no session |
| Replay callback | second attempt invalid; one session |
| Wrong browser binding | callback invalid |
| Expired transaction | callback invalid |
| PKCE mismatch | provider exchange fails; no session |
| Wrong issuer | authentication fails; no session |
| Wrong subject | authentication fails; no session |
| Missing subject | authentication fails |
| Wrong audience | authentication fails |
| Wrong authorized party | authentication fails |
| Wrong nonce | authentication fails |
| Future iat or nbf | authentication fails |
| Invalid/expired ID token | authentication fails |
| Discovery failure | startup fails; no weaker fallback |
| JWKS unavailable/unknown KID | login fails closed |
| Token endpoint unavailable | callback returns session-invalid; no session |
| Authorization error callback | sanitized invalid callback; no session |

## Session and cookie

| Test | Expected |
|---|---|
| Session identifier entropy/length | opaque random 32-byte base64url |
| Session fixation | session ID differs from login binding |
| Secure/HttpOnly/SameSite/Path/Domain | exact `__Host-cloudmesh_session` attributes |
| Missing/expired/revoked session | protected API unauthorized |
| Idle expiry | resolved session expires |
| Absolute expiry | resolved session expires |
| Concurrent resolve/revoke | no post-revoke authorization |
| Session capacity | new session fails closed |
| Configuration generation change | old session revoked |
| Restart | old session unavailable |

## CSRF and logout

| Test | Expected |
|---|---|
| Missing CSRF | forbidden |
| Invalid CSRF | forbidden |
| Cross-session CSRF | forbidden |
| Missing/wrong Origin | forbidden |
| Valid session/CSRF/Origin | logout success and revoked session |
| Repeated logout | session invalid |
| CSRF endpoint | authenticated only; no-store/no-cache/nosniff |
| CSRF endpoint caching | no sensitive cacheable response |

## Authorization

| Test | Expected |
|---|---|
| Exact principal match | grant used |
| Wrong issuer/subject | no grant |
| Missing entry | no access |
| Visible-only namespace | visible but no workload |
| Shared namespace independent principals | no inherited workload grant |
| Malformed/duplicate mapping | source unavailable; no adapter call |
| Missing/unreadable mapping | source unavailable; no adapter call |
| Mapping removal | next request denied |
| Revocation between pages | continuation denied |
| Unauthorized namespace | authorization denied; no adapter call |

## Cursor

| Test | Expected |
|---|---|
| Cross-principal cursor | invalid-page-token |
| Cross-session cursor | invalid-page-token |
| Cross-resource cursor | invalid-page-token |
| Cross-namespace cursor | invalid-page-token |
| Cross-limit cursor | invalid-page-token |
| Cross-cluster cursor | invalid-page-token |
| Expired/tampered cursor | invalid-page-token |
| Cursor reuse after revocation | authorization denied |

## Kubernetes

| Test | Expected |
|---|---|
| Authorized app grant but Kubernetes Forbidden | `kubernetes-permission-denied` |
| Kubernetes credential rejection | `kubernetes-credentials-rejected` |
| HTTP kubeconfig | rejected |
| insecure kubeconfig | rejected |
| cluster/context mismatch | rejected |
| malformed kubeconfig | rejected |
| live namespace List least privilege | only if cluster test is performed |
| live workload List least privilege | only if cluster test is performed |
| live Secret/mutation/watch/exec/log denial | only if cluster test is performed |

## Logging and errors

| Test | Expected |
|---|---|
| ID/access/refresh token in fake upstream | absent from logs/errors |
| cookie/session/CSRF | absent from logs/errors |
| client secret/kubeconfig | absent from logs/errors |
| mapping contents | absent from logs/errors |
| raw Kubernetes objects | absent from logs/DTOs |
| panic | sanitized internal-error |
| Problem Details | stable code and sanitized detail |

## OpenAPI and dependencies

| Test | Expected |
|---|---|
| OpenAPI | 3.1.1 |
| Approved routes | exactly four |
| API security | only `sessionCookie` cookie scheme |
| Bearer/OAuth2/OIDC API scheme | absent |
| PostgreSQL/Redis dependency | absent |
| runtime code | unchanged for audit design |

## 13. Implemented test evidence

Named tests added or strengthened:

- `TestCSRFEndpointCacheHeaders`
- `TestCallbackReplayAndMalformedParameters`
- `TestCallbackProviderFailureCreatesNoSession`
- `TestValidateClaimsRejectsSecurityFailures`
- `TestExchangeRejectsInvalidSignature`
- `TestExchangeRejectsExpiredIDToken`
- `TestNewProviderDiscoveryFailure`
- `TestMappingFileRejectsSymlinksAndUnsafePermissions`
- `TestConcurrentResolveRevoke`
- `TestSessionStoreCapacityFailsClosed`
- `TestRequestLogUsesSanitizedFields`
- `TestProblemDetailsDoNotContainSuppliedSecretValues`
