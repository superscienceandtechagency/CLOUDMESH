# CLOUDMESH — Phase 7 Session and CSRF Design

## Status

Implemented process-local server-managed session and logout lifecycle specification. No session runtime or runtime code is created.

## 1. Context

The MVP uses an opaque server-managed application session. It does not persist session state in PostgreSQL initially. The browser receives only `__Host-cloudmesh_session`; OIDC tokens and authorization grants remain server-side.

## 2. Storage decision

Use an in-memory, process-local session and login-transaction store for the local MVP.

Reasons:

- no additional PostgreSQL dependency is justified for sessions
- implementation is simple and maintainable
- it matches the approved local, single-process development architecture
- it naturally isolates no-sensitive session identifiers from browser JavaScript

Consequences:

- sessions and pre-authentication transactions are lost on restart
- sessions are not shared across processes
- local horizontal scaling is unsupported
- logout and revocation are process-local until a later durable store is explicitly approved

PostgreSQL must not become an implicit session store. A durable session-store requirement requires a separate approved design.

## 3. Session identifier

Generate 32 random bytes with `crypto/rand` and encode as unpadded base64url. The 43-character value is only the session identifier form. It must not contain identity, issuer, subject, roles, cluster, or namespace scope.

The browser stores it only in the session cookie. Never log the identifier or expose it in response bodies or `Problem Details`.

## 4. Session record

A session record should contain only:

- opaque random record key
- exact `(issuer, subject)` principal
- authenticated-at time
- last-used time
- absolute-expiry time
- idle-expiry time
- configuration-generation identifier
- CSRF token
- revocation state

It must not contain raw ID/access/refresh tokens, JWT strings, authorization mappings, cookie values, or Kubernetes credentials.

## 5. Time limits

Resolve the Phase 4 proposed defaults as local-MVP implementation values:

- idle timeout: 15 minutes
- absolute timeout: 8 hours
- login transaction TTL: 5 minutes

These values are implementation-ready for local MVP design. They can be changed only through validated configuration and should not be interpreted as production defaults.

The idle deadline is renewed only after successful authenticated session lookup. Expired records are removed by bounded cleanup and on lookup.

## 6. Session creation and rotation

At successful callback:

1. Validate OIDC and consume the login transaction atomically.
2. Reject if session-store write cannot complete safely.
3. Generate a distinct high-entropy authenticated session identifier.
4. Store principal and lifecycle metadata.
5. Generate a separate CSRF token.
6. Set the opaque cookie.

Never reuse a pre-authentication identifier as an authenticated session identifier. Login success rotates the session and invalidates the transaction state.

## 7. Lookup and concurrent requests

Session lookup takes the opaque cookie value and exact server-side record key. It must:

- reject missing or malformed identifiers
- enforce idle and absolute expiry
- enforce configuration generation
- enforce revocation
- return a validated `(issuer, subject)` principal only

Concurrent requests must read consistent record state. Session idle activity updates should not race revocation or logout. Use one mutex-protected store implementation or a compatible concurrency-safe store.

## 8. Cookie attributes

Set `__Host-cloudmesh_session` with:

- `Secure`
- `HttpOnly`
- `Path=/`
- `SameSite=Lax`
- no `Domain`

Local HTTPS is required to exercise Secure cookie behavior safely. The cookie contains no identity or authorization scope.

## 9. CSRF decision

Because the BFF receives authenticated cookies automatically, use a server-validated anti-CSRF token plus exact Origin validation for unsafe browser endpoints.

For the MVP:

- logout is `POST /auth/logout`
- an authenticated browser obtains a CSRF token with `GET /auth/csrf`
- logout sends `X-CSRF-Token` and an expected same-origin `Origin`
- the server verifies the token against the authenticated session using constant-time comparison
- it also requires `Origin` to equal the configured exact browser origin
- missing, mismatched, or repeated token use rejects the request

The protected collection APIs are GET-only and require no mutation CSRF. `SameSite=Lax` remains defense-in-depth rather than the sole control. OIDC `state` is login-transaction protection and is not reused as the CSRF token.

## 10. Logout behavior

At `POST /auth/logout`:

1. Resolve and validate the application session.
2. Validate CSRF and exact Origin.
3. Remove/revoke the server-side session first.
4. Expire the cookie using the same cookie attributes.
5. Attempt configured Keycloak end-session navigation or HTTP logout if configured.
6. Return local logout success even if remote logout fails or is unavailable.

Do not report remote logout success unless the end-session attempt succeeds. The browser may remain signed into the Keycloak SSO session after local logout.

## 11. Session revocation and store outage

A missing, expired, revoked, malformed, or unverifiable session denies protected APIs. Store outage also denies protected APIs. It must never create an anonymous fallback or call the Kubernetes adapter.

Configuration-generation changes invalidate all authenticated sessions and pre-authentication transactions. A stable generation identifier is required in configuration and session records.

## 12. Cleanup

Perform bounded opportunistic cleanup on lookup and a periodic cleanup ticker. Cleanup must not block request handling excessively and must hold locks only for record removal, not for OIDC or adapter work.

## 13. Safe logging

Never log cookie values, session identifiers, pre-authentication identifiers, CSRF tokens, PKCE values, OIDC tokens, principal identity values unless separately approved, mapping contents, or upstream provider details.

## 14. Test strategy

Later tests must cover identifier entropy, session creation, lookup, idle expiry, absolute expiry, rotation, revocation, logout, cookie attributes, concurrent requests, store outage, configuration-generation invalidation, CSRF mismatch, Origin mismatch, and cleanup.

## 15. Deferred decisions

- durable/shared session storage
- production scaling and distributed logout
- exact cert provisioning
- unauthenticated API status and Bearer challenge
- role freshness
