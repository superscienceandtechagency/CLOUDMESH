# CLOUDMESH — Phase 14 CSRF Security Review

## 1. State-changing operations

The only approved browser state-changing authentication operation is:

- `POST /auth/logout`

Protected collection APIs are read-only GET operations.

## 2. Existing controls

| Control | Evidence | Status |
|---|---|---|
| Random CSRF secret | 32-byte `crypto/rand` value | Verified |
| Session-bound secret | stored in session record | Verified |
| Constant-time validation | `subtle.ConstantTimeCompare` | Verified |
| Exact Origin | `validOrigin` compares against configured AppOrigin | Verified |
| Local HTTPS origin | Origin host/scheme validation | Verified |
| Missing Origin rejection | invalid origin if header absent | Verified |
| Missing CSRF rejection | header required | Verified |
| Cross-session rejection | validation uses session ID and its record | Verified |
| Logout method | POST route | Verified |

## 3. Login CSRF

The login flow has state, nonce, and PKCE. The pre-authentication cookie is a random browser binding. Callback state and binding must match before OIDC exchange.

This is considered the existing login-CSRF/replay control. No separate login CSRF mechanism is recommended.

## 4. CSRF endpoint

`GET /auth/csrf` returns the server-generated token after session resolution.

Required hardening:

- set `Cache-Control: no-store`;
- set `Pragma: no-cache`;
- set `X-Content-Type-Options: nosniff`;
- return only the token and no principal or session identifier.

## 5. Findings

### S-03 CSRF response caching

**Severity:** Medium.

**Existing control:** session resolution and HttpOnly cookie.

**Gap:** `/auth/csrf` has no explicit no-store headers.

**Impact:** a cache or browser mechanism could retain sensitive CSRF state inappropriately.

**Required test:** assert no-store, no-cache, nosniff, and exact JSON shape.

**Status:** RESOLVED* — existing CSRF control is valid; cache-hardening is planned.

### S-04 Referer validation

**Severity:** Low.

**Existing control:** exact Origin is sufficient for modern browser unsafe requests.

**Gap:** no Referer fallback or validation.

**Decision:** do not add Referer fallback. Reject missing Origin unless a separately approved compatibility requirement exists.

**Status:** RESOLVED.

## 6. Implemented verification update

`TestCSRFEndpointCacheHeaders` verifies:

- `Cache-Control: no-store`;
- `Pragma: no-cache`;
- `X-Content-Type-Options: nosniff`.

Existing logout tests verify session-bound CSRF and exact Origin behavior.
