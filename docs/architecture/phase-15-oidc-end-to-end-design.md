# CLOUDMESH — Phase 15 OIDC End-to-End Design

## 1. Local flow

1. Browser requests `/auth/login`.
2. BFF creates state, nonce, PKCE verifier, and browser binding.
3. Browser redirects to Keycloak authorization endpoint.
4. Keycloak returns code and state to `/auth/oidc/callback`.
5. BFF validates callback parameters, state, browser binding, and transaction expiry.
6. BFF exchanges code with PKCE verifier.
7. BFF verifies signature, issuer, audience, authorized party, nonce, subject, and temporal claims.
8. BFF creates a separate opaque server-side session.
9. Browser receives the opaque `__Host-cloudmesh_session` cookie.
10. Protected APIs resolve session and then authorize namespace/workload scope.
11. Logout requires session, exact Origin, and CSRF token, then revokes session.

## 2. Test layers

Automated tests:

- unit transaction replay/expiry/binding;
- provider claim and verifier tests;
- HTTP callback parameter/replay tests;
- HTTP session cookie tests;
- HTTP protected API tests.

Local integration tests:

- disposable Keycloak realm and client;
- HTTPS browser/BFF origin;
- synthetic subject values;
- test mapping file;
- no real identity data.

Live external verification is deferred until the local setup is executed.

## 3. Positive preconditions

- Keycloak realm is `cloudmesh-local`;
- BFF issuer exactly matches browser-visible issuer;
- callback URL is exact and HTTPS-local;
- client secret is outside source control;
- PKCE S256 is enabled;
- signing algorithm allowlist is approved;
- TLS certificates are trusted by local browser;
- mapping entry exists for synthetic subject.

## 4. Negative scenarios

| Scenario | Expected |
|---|---|
| Invalid state | callback invalid; no transaction consume/session |
| Duplicate state/code parameter | invalid callback |
| Expired transaction | invalid callback |
| Replayed callback | invalid callback; no second session |
| Wrong browser binding | invalid callback |
| Invalid nonce | no session |
| Invalid issuer/audience/azp/subject | no session |
| Invalid signature/expired token | no session |
| Discovery unavailable | startup fails closed |
| Token endpoint unavailable | callback/session-invalid; no session |

## 5. Evidence collection

Record only:

- HTTP status and stable Problem Details code;
- whether session/cookie was created;
- whether transaction was consumed;
- whether protected API succeeded;
- redacted request IDs;
- sanitized provider failure category.

Do not record authorization codes, state, nonce, PKCE verifier, ID token, access token, refresh token, client secret, or session cookie.

## 6. Executed evidence

Disposable Keycloak 26.2.5 executed a live Authorization Code Flow with PKCE S256. The result verified state return, nonce, issuer, audience, subject, and secret-free output. The browser callback through the actual Go BFF was not executed because no frontend or browser host is present.
