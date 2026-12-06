# CLOUDMESH — Phase 7 OIDC Authentication Design

## Status

Implemented Phase 7 OIDC integration design; live Keycloak verification remains pending. No OIDC runtime, Keycloak configuration, provider, callback, or secret is created by this document.

## 1. Context

Phase 7 implements the approved BFF OIDC flow after the Go foundation exists. It preserves Phase 4's Authorization Code Flow, PKCE `S256`, confidential local Keycloak client, exact issuer matching, server-side tokens, and cookie-only protected APIs.

## 2. Protocol flow

1. Browser navigates to `GET /auth/login`.
2. BFF validates login configuration and any existing pre-authentication state.
3. BFF generates independent 32-byte cryptographic random values for `state` and `nonce`, and a PKCE verifier from the approved verifier character set.
4. BFF creates a short-lived pre-authentication record bound to a pre-authentication cookie or browser-bound transaction identifier.
5. BFF stores `state`, `nonce`, PKCE verifier, issued time, expected redirect URI, and a bounded login purpose.
6. BFF redirects only to the exact configured Keycloak authorization endpoint with `response_type=code`, `client_id`, exact callback URL, `scope=openid`, `state`, `nonce`, and the PKCE `S256` challenge.
7. Keycloak authenticates the user and redirects top-level to the exact callback.
8. Callback verifies the browser binding and exact state, then consumes the transaction atomically before code exchange.
9. BFF exchanges the code server-to-server using `client_secret_basic`, the exact callback, and stored PKCE verifier.
10. BFF validates discovery issuer, ID-token signature, explicit signing allowlist, `aud`, applicable `azp`, `exp`, `iat`, `nbf`, and exact nonce.
11. BFF requires non-empty `iss` and `sub`, preserving exact strings.
12. BFF derives the principal only as `(issuer, subject)` and creates a new authenticated session.
13. BFF rotates away the pre-authentication identifier and sets `__Host-cloudmesh_session`.

No access or refresh token, raw ID token, claim set, or Keycloak role is placed in the browser or cookie.

## 3. State, nonce, and replay controls

- Generate `state`, `nonce`, and PKCE values with `crypto/rand`, never copied from a request.
- Exact string comparison for `state` and `nonce` is required.
- State lifetime is 5 minutes. This Phase 7 choice is separate from the deferred authenticated session lifetime and is bounded for local login only.
- Transactions are single-use and atomically consumed before code exchange.
- Concurrent callbacks consume one result; duplicate replay fails closed.
- Bind the transaction to the browser using an opaque pre-authentication cookie with `Secure`, `HttpOnly`, `Path=/`, `SameSite=Lax`, and no `Domain`.
- Concurrent independent login attempts may create independent transactions, but must not overwrite an existing authenticated session.

## 4. Token and claim validation

The implementation must use exact configured issuer pinning and exact discovery issuer equality. Discovery and JWKS requests require TLS verification and must not follow token-supplied URLs.

Required claims:

- `iss`: exact configured canonical issuer
- `sub`: present, non-empty, exact preserved string
- `aud`: contains configured BFF client ID; reject unexpected audience
- `azp`: validate against client ID when applicable
- `exp`: present and unexpired
- `iat`: present and valid
- `nbf`: validate when present
- `nonce`: exact transaction nonce

Unknown optional claims are ignored. Missing/malformed required claims reject authentication. Realm and client role claims are ignored for authorization.

## 5. Signature and JWKS decision

The implementation must configure an explicit signing-algorithm allowlist. Algorithm names remain unapproved by existing architecture and must come only from validated server configuration. A secure implementation default is to reject algorithm negotiation based on token headers and reject any algorithm outside the configured allowlist.

Bounded JWKS cache: 1 hour is the proposed implementation default. On unknown `kid`, refresh the pinned JWKS once. If the key remains unknown or refresh fails, reject authentication. JWKS entries and JWKS errors must not be logged with key material or raw provider responses.

If local Keycloak proves that a non-configurable algorithm is required, the implementation must update configuration explicitly in a later Phase 7 implementation step. This design does not invent or deploy a Keycloak algorithm value.

## 6. Temporal policy

Use a 30-second clock-skew allowance for `exp`, `iat`, and `nbf`. Rejection is fail-closed outside that bounded allowance. Exact local clock synchronization remains an operator prerequisite.

## 7. Callback errors and redirects

Validate callback `error`, `error_description`, `state`, and `code` before processing. Never echo provider-provided descriptions or raw callback parameters. Provider denial, invalid state, replay, missing code, exchange failure, invalid token, and transaction expiry produce bounded, sanitized Problem Details or a safe local login-failure navigation.

Open redirects are prohibited. Callback and post-logout destinations come only from exact configuration allowlists. Browser navigation may return to an exact application root; protected API requests never redirect to HTML.

## 8. Configuration and secrets

Required non-secret configuration:

- canonical issuer
- realm identifier
- client ID
- exact callback URL
- exact post-logout URL
- requested scopes
- signing algorithm allowlist
- JWKS cache duration
- transaction and session durations

Required secret:

- confidential client secret

The secret comes from OS secret storage or a secure process environment. `.env.local` is a restricted fallback only, ignored by Git and protected locally. Never put the secret in frontend code, CLI arguments, logs, source examples, or API errors.

## 9. Principal creation

Only after complete OIDC validation may the BFF create a principal:

```text
Principal {
  issuer: exact validated iss,
  subject: exact validated sub
}
```

Email, preferred username, display name, realm roles, client roles, browser headers, query parameters, and request bodies cannot create or alter principal identity.

## 10. Failure behavior

- Provider outage: reject login, no fallback session.
- Discovery/JWKS outage: reject authentication.
- Unknown `kid` after one refresh: reject authentication.
- Invalid callback/state/code/nonce/audience/signature/time: reject authentication.
- Transaction-store outage: reject login and callback; no session creation.
- Session-store outage: reject protected API access.
- Logout failure: local logout must still revoke and expire locally; remote Keycloak logout failure is not reported as success.

## 11. Test strategy

Executable later tests must cover state, nonce, PKCE, issuer pinning, discovery issuer mismatch, audience and `azp`, signature, expiry, `iat`, `nbf`, unknown `kid`, JWKS refresh limits, replay, transaction expiry, concurrent callbacks, callback errors, open redirects, secret redaction, and session fixation prevention.

These tests are not claimed executed by this design.

## 12. Deferred decisions

- Exact Keycloak version
- exact local algorithm names outside explicit server configuration
- exact local HTTPS certificate setup
- issuer/account/subject migration
- unauthenticated API status and `WWW-Authenticate`
