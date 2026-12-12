# CLOUDMESH — Phase 14 Authentication Security Review

## 1. Authentication flow

The implementation uses Authorization Code Flow:

1. `/auth/login` creates state, nonce, PKCE verifier, and browser binding.
2. It sets `__Host_cloudmesh_login` with Secure, HttpOnly, and SameSite=Lax.
3. It redirects with `code_challenge_method=S256`.
4. `/auth/oidc/callback` requires exactly one `state` and `code`.
5. It consumes the browser-bound transaction atomically.
6. It exchanges the code with the configured redirect URI and PKCE verifier.
7. It verifies the ID token, claims, issuer, audience, nonce, and subject.
8. It creates a separate opaque application session.

## 2. Existing controls

| Control | Evidence | Status |
|---|---|---|
| Authorization Code Flow | `provider.go` and `oauth2.Config.Exchange` | Implemented |
| PKCE S256 | `AuthCodeURL` adds challenge/method; `PKCEChallenge` hashes verifier | Implemented |
| State | callback requires exactly one state and transaction Consume matches state/binding | Implemented |
| State replay | transaction is deleted on Consume | Implemented |
| Browser binding | pre-auth cookie binding is matched by transaction store | Implemented |
| Transaction expiry | configured 5-minute TTL | Implemented |
| Issuer | provider verifier pins configured issuer; claims recheck issuer | Implemented |
| Signature/JWKS | `go-oidc` ID-token verifier and bounded JWKS key set | Implemented |
| Audience | claims audience supports string/array and exact client ID | Implemented |
| Authorized party | mismatch rejected when `azp` is present | Implemented |
| Subject | claims subject and verifier subject must match and be non-empty | Implemented |
| Temporal claims | verifier handles expiry; code rejects future `iat` and future `nbf` | Implemented |
| Callback redirect | OAuth config uses configured callback URL | Implemented |
| Token browser exposure | callback creates only opaque session cookie | Implemented |

## 3. Missing test evidence

Existing provider tests verify audience arrays and the PKCE challenge but do not directly test:

- wrong issuer;
- wrong subject;
- nonce mismatch;
- audience mismatch;
- authorized-party mismatch;
- future issued-at;
- future not-before;
- missing ID token;
- invalid signature;
- expired token;
- JWKS outage;
- discovery outage;
- callback with wrong state;
- callback replay;
- callback replay after provider exchange failure.

## 4. Findings

### S-01 OIDC negative claim coverage

**Severity:** High.

**Existing control:** `go-oidc` verifier and explicit claim checks.

**Gap:** Unit tests do not provide complete negative evidence.

**Required test:** table test for every claim and provider failure with no session creation and no adapter call.

**Status:** DEFERRED until negative test evidence exists.

### S-02 Callback replay

**Severity:** High.

**Existing control:** transaction store consumes atomically once.

**Gap:** no HTTP callback replay test demonstrates the session created once.

**Required test:** invoke callback twice; second invocation returns invalid transaction and creates no second session.

**Status:** DEFERRED.

### S-03 Identity-provider outage

**Severity:** High.

**Existing control:** startup discovery and callback exchange failures return errors; no weak fallback authentication exists.

**Gap:** live/local outage behavior is not verified.

**Required test:** discovery failure, JWKS failure, token endpoint failure, and invalid key; no session or adapter call.

**Status:** DEFERRED.

## 5. Deferred OIDC decisions

Not silently approved:

- exact expired/access-token audience product policy beyond the ID token;
- refresh-token use or storage;
- remote Keycloak logout behavior;
- alternate issuer or realm support;
- live claim-mapper behavior.

## 6. Implemented verification update

The following actual validation paths now have automated coverage:

- `validateClaims` negative claim table;
- `Exchange` invalid-signature and expired-ID-token tests;
- `NewProvider` discovery failure;
- HTTP callback replay and malformed parameters;
- HTTP provider exchange failure.

Live provider discovery and live Keycloak behavior remain NOT VERIFIED.
