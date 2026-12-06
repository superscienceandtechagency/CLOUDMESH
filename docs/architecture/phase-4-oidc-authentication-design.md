# CLOUDMESH Phase 4 — OIDC Authentication Design

**Status:** Approved Phase 4 design decisions consolidated; implementation is not asserted or authorized by this document.
**Scope:** Define local Keycloak/OIDC client, login/callback, claim mapping, session, cookie, and logout behavior.

This design records the owner-approved Phase 4 decisions and identifies deferred decisions. It does not assert that any OIDC, session, CSRF, or application security control is implemented or tested. It preserves the approved 16-phase roadmap and the Phase 1–3 architecture.

## 1. Scope and invariants

Phase 4 defines authentication behavior through the Go Backend-for-Frontend (BFF). It does not implement authentication or authorization, establish or provision a local Keycloak runtime, create the Phase 7 Go/API foundation, or change Kubernetes integration, authorization mapping, Kubernetes RBAC, or the API contract.

The following decisions remain unchanged:

- The BFF uses OIDC Authorization Code Flow with PKCE `S256`.
- The authenticated principal key is the exact validated OIDC `(issuer, subject)` pair.
- Protected application APIs accept only the server-managed session cookie. They do not accept client-presented Bearer tokens.
- OIDC tokens are never exposed to browser JavaScript.
- The cookie is named `__Host-cloudmesh_session`.
- Authentication and applicable application authorization must complete before any future Kubernetes adapter call.
- Kubernetes credentials are separate from OIDC tokens and application sessions.
- Namespace-name visibility and workload authorization are distinct. Their server-managed mapping and per-request fail-closed enforcement are not implemented in Phase 4.
- The API remains the four approved collection `GET` routes in [openapi.yaml](./openapi.yaml). No API route, HTTP authentication status, or `WWW-Authenticate` challenge is added or selected.
- Development, execution, and testing remain local-only; production deployment is out of scope.

## 2. Architecture flow

1. The browser begins sign-in by top-level navigation to the Go BFF. React does not handle authorization codes or tokens.
2. The BFF creates an opaque pre-authentication session and stores an OIDC transaction server-side. The transaction contains independent `state`, `nonce`, and PKCE verifier values, is bound to the initiating browser, and is short-lived and single-use.
3. The BFF redirects to the trusted Keycloak issuer using Authorization Code Flow with PKCE `S256`. The BFF sends the PKCE challenge, not the verifier. Use a top-level authorization-code callback compatible with `SameSite=Lax`; any alternate response mode requires a separate cookie-compatibility review.
4. The callback validates the browser-bound transaction and exact `state`, rejects expired or replayed transactions, and exchanges the authorization code server-to-server with the stored verifier.
5. Before creating an authenticated session, the BFF validates the ID Token: signature, configured issuer, audience, applicable `azp`, temporal claims, and the transaction `nonce`.
6. Only after validation does the BFF derive the principal from the exact validated `(issuer, subject)` pair. Email, username, display name, UserInfo, browser headers, and request parameters are not identity substitutes.
7. The BFF consumes the transaction, rotates the pre-authentication session identifier, creates an authenticated server-side session, and issues the opaque session cookie.
8. A protected API request resolves its identity from that server-side session. The future application authorization layer must freshly authorize the requested scope before any Kubernetes adapter call.

The BFF's login and callback are OIDC protocol-flow handlers, not additional collection API routes. This design does not specify their route paths or change the approved REST API inventory.

## 3. Component responsibilities and token handling

### Browser and React

- Initiate sign-in/sign-out navigation and make protected requests with the opaque session cookie.
- Never receive, store, or process ID, access, or refresh tokens.
- Never provide trusted identity, cluster choice, roles, or namespace permissions.

### Go BFF

- Own OIDC transaction creation, authorization-code exchange, token validation, server-side session lifecycle, CSRF controls, and safe error translation.
- Derive the principal only from validated identity information.
- Keep provider secrets, OIDC tokens, session secrets, and validation diagnostics out of browser responses and logs.
- Never forward an OIDC token as a protected application API credential or as a Kubernetes credential.

### Keycloak

- Authenticate the user and issue the OIDC response for the dedicated local-development realm `cloudmesh-local` and confidential BFF client `cloudmesh-bff-local`.
- Keycloak is independently managed in the developer's local environment and remains outside the CLOUDMESH repository. Phase 4 adds no Keycloak deployment, realm-export, or infrastructure artifact.
- The client uses Authorization Code Flow with PKCE `S256`; Implicit Flow and Direct Access Grants/password grant are disabled.
- BFF client authentication uses `client_secret_basic`. The secret remains server-side and is never placed in a browser, URL, source file, frontend bundle, CLI output, or log.
- Use an exact HTTPS localhost callback placeholder, `https://localhost:<BFF_PORT>/<OIDC_CALLBACK_PATH>`, and an exact HTTPS localhost post-logout placeholder, `https://localhost:<APP_PORT>/`. These placeholders do not select actual ports or paths. Wildcard redirect URIs are prohibited.
- Keycloak Web Origins remain empty or unset for this BFF-only architecture. The browser does not call Keycloak APIs directly; CORS is not needed for BFF-to-Keycloak server requests.
- Use one canonical HTTPS localhost issuer placeholder, `https://localhost:<KEYCLOAK_PORT>/realms/cloudmesh-local`. The configured issuer, discovery document issuer, and validated ID Token `iss` must match exactly. Do not normalize distinct issuer identifiers or accept aliases.
- Discovery and JWKS trust are pinned to this configured issuer and retrieved with TLS verification. The BFF uses an explicit signing-algorithm allowlist and bounded JWKS caching. On an unknown `kid`, perform one controlled refresh from the pinned JWKS endpoint; if the key remains unknown or refresh fails, reject validation and fail closed.
- The exact Keycloak version, algorithm names, clock-skew bound, and numeric JWKS cache duration remain deferred.
- Request only the `openid` scope by default. Do not request `profile`, `email`, or `offline_access`; do not use UserInfo or request/store refresh tokens by default.

### Server-side transaction and session store

- Hold pre-authentication transactions and authenticated session records; neither transaction state nor session contents are encoded into the cookie.
- Store no namespace grants. Phase 5's server-managed authorization mapping remains authoritative and uncached.
- Session-store unavailability fails closed. It must not be replaced by an anonymous or weaker authentication fallback.
- In-memory storage is a candidate for local development only; restart behavior and acceptance of its limitations remain to be decided.

### Token minimization

The BFF validates the ID Token server-side and then retains only the principal and session metadata needed by the application. Do not retain tokens without a justified server-side use. UserInfo and refresh tokens are not used by default. If a later approved requirement retains any token, it remains exclusively in a protected server-side store with explicit expiry, revocation, and failure handling. No token reaches browser storage, HTML, JavaScript, API DTOs, or error messages.

### Configuration and secret management

- Non-secret settings include the canonical issuer, realm ID, client ID, exact HTTPS localhost callback and post-logout URI placeholders, requested scopes, and the explicitly configured signing-algorithm allowlist.
- Secrets include the confidential client secret and any future session-store cryptographic keys. Prefer operating-system secret storage or a secure process environment. A locally created `.env.local` file is a restricted fallback only; protect its filesystem permissions and never commit it. The repository's existing `.gitignore` ignores `.env.local`, but ignore rules do not replace secret protection.
- Never expose secrets through frontend code, command-line arguments/output, repository files, logs, or error responses. Do not include real credentials or secret values in examples.
- Missing or invalid authentication configuration fails closed: do not start authentication or redirect to an issuer, callback, or client method supplied by a request; do not disable TLS verification or fall back to a public client, wildcard redirect, alternate issuer, or weaker flow.
- Reject insecure or unexpected redirect configuration, including non-HTTPS/non-localhost values, wildcard URIs, and values not exactly registered and allowlisted. Require exact configured issuer and discovery issuer matching.
- Do not hot-reload authentication trust configuration initially. A configuration-generation change invalidates existing sessions. Secret-rotation behavior beyond this rule remains unresolved and is not specified here.

## 4. Transaction, callback, and token-validation controls

- Generate `state`, `nonce`, and the PKCE verifier independently using a cryptographically secure random-number generator. Use unpredictable values with sufficient entropy and conform to the PKCE verifier format requirements.
- Store transaction values server-side, bind the record to the initiating pre-authentication session, enforce a short bounded lifetime, and consume the transaction atomically once. The exact lifetime remains **DEFERRED** under C2.
- Send the PKCE `S256` challenge in the authorization request. Never send the verifier through the browser.
- Require the callback's `state` to match the transaction exactly and require that the transaction is present, unexpired, browser-bound, and unused. Reject duplicate callback/replay attempts.
- Exchange the code only from the BFF to the configured token endpoint. Do not accept a code, identity, or claims supplied through any other client-controlled path.
- Validate the ID Token signature against trusted issuer keys obtained through securely configured discovery/JWKS. Use an explicit server-configured signing-algorithm allowlist; do not select algorithms or key sources based on untrusted token headers. Support key rotation without accepting untrusted keys. On unknown `kid`, refresh the pinned JWKS once; reject if still unknown. Exact algorithm names and numeric JWKS cache duration remain deferred.
- Require exact matching against the configured issuer; do not silently normalize distinct issuer identifiers. Require a present, non-empty string `sub` and preserve it exactly.
- Validate `aud` for the BFF client and `azp` where applicable. Validate `exp`, `iat`, applicable `nbf`, bounded clock skew, and exact transaction `nonce`.
- Trust discovery metadata and JWKS only for the configured canonical issuer, retrieved over TLS with certificate verification. Require exact discovery `issuer` equality. Do not follow token-provided URLs or accept an unexpected issuer.
- Any state, browser binding, nonce, signature, issuer, audience, temporal, PKCE, code-exchange, or replay failure prevents authenticated-session creation. No fallback identity or weaker flow is permitted.
- UserInfo is not used by default and is not needed for the selected principal key. If later approved for display data, its `sub` must match the validated ID Token `sub`; it must never replace the authenticated identity.

### Claim classification and handling

| Claim | Classification | Validation, use, and retention |
|---|---|---|
| `iss` | Required for authentication | Require exact match to the one configured canonical issuer; preserve the exact value as part of the principal key. |
| `sub` | Required for authentication | Require a present, non-empty string from the validated ID Token; preserve the exact value as part of the principal key. |
| `aud` | Required for authentication | Require the configured BFF client ID as an audience; reject an incorrect audience. |
| `azp` | Required/validated when applicable | Validate against the configured client when present and as required by OIDC audience rules; do not use as identity or authorization. |
| `exp` | Required for authentication | Require and reject an expired ID Token. |
| `iat` | Required for authentication | Require and validate as an applicable temporal claim; precise clock-skew policy remains deferred. |
| `nbf` | Required validation when present | Reject if the token is not yet valid, subject to the deferred clock-skew policy. |
| `nonce` | Required for this flow | Require exact match to the single-use server-side transaction nonce. |
| `preferred_username`, `email`, `name` | Optional display-only information | Not requested or retained by default. They are mutable, never identity keys, and cannot authorize. Any later display use requires separate approval. |
| `realm_access.roles`, `resource_access` | Not trusted for application authorization | Ignore for Phase 4 authorization. Phase 5 owns whether any role source is accepted and how it is evaluated. |
| Unknown optional/custom claims | Unnecessary and not retained | Ignore unknown optional claims. Reject malformed required claims. Never allow an unknown claim to expand identity or permissions. |

Validate the signature and trusted key before relying on claims. Authentication success establishes the principal only; it does not imply application authorization.

## 5. Session and cookie lifecycle

### Cookie

The only authenticated browser credential is the opaque `__Host-cloudmesh_session` cookie. Set:

- `Secure`
- `HttpOnly`
- `Path=/`
- `SameSite=Lax`
- No `Domain` attribute (host-only)

The `__Host-` prefix requires `Secure`, `Path=/`, and no `Domain`. The cookie contains only an opaque, high-entropy identifier. It must not contain identity claims, tokens, roles, cluster selection, or namespace authorization. Local development must account for Secure-cookie behavior; exact local HTTPS/browser setup remains to be established.

### Creation and rotation

- A pre-authentication session may hold only the OIDC transaction binding and grants no protected API access.
- On successful callback and complete token validation, invalidate the pre-authentication identifier and create a distinct authenticated session identifier to prevent fixation.
- Session creation is atomic with transaction consumption; if the session store cannot complete this safely, fail closed and do not authenticate.

### Expiration and invalidation

- Enforce idle and absolute expiration server-side. Expired, revoked, missing, or unverifiable sessions cannot authenticate.
- Exact session-store choice, transaction lifetime, idle timeout, and absolute timeout remain **DEFERRED**. Phase 1's 15-minute idle timeout and 8-hour absolute lifetime remain proposed defaults only, not approved values.
- Do not hot-reload authentication trust configuration initially. A configuration-generation change invalidates existing sessions. Secret-rotation behavior beyond this rule remains unresolved and is not specified here.
- Invalidate sessions on logout. Session revocation and expiry must not depend solely on client cookie deletion.
- Session-store failure denies protected requests and prevents Kubernetes adapter calls.

### Logout

- Invalidate the local server-side session first and expire the cookie using the same `Secure`, `HttpOnly`, `Path=/`, `SameSite=Lax`, host-only attributes.
- If configured, then attempt Keycloak end-session logout using only exact allowlisted local post-logout redirect URIs.
- Local logout succeeds even if Keycloak logout fails or is unavailable; the IdP SSO session may remain active.
- The logout method and its CSRF mechanism remain **DEFERRED** under C5. No new protected API route is introduced by this document.

## 6. CSRF, authorization boundary, and failure handling

### CSRF

- `SameSite=Lax` is defense-in-depth, not the sole CSRF control.
- OIDC `state` and browser binding protect the login transaction; they are not general API CSRF tokens.
- The approved collection `GET` operations must remain side-effect-free.
- Any future unsafe cookie-authenticated operation, including logout if implemented as POST, requires a server-validated CSRF token and appropriate `Origin` validation.
- The CSRF token mechanism and exact logout operation are not finalized here.

### Authentication and Kubernetes authorization boundary

- Protected API identity is resolved only from the validated server-side session. No Bearer token is accepted.
- Authentication completes before authorization. The future application authorization layer must resolve the current server-managed mapping on every request and fail closed on missing or unavailable authorization data.
- Namespace visibility does not grant workload access. Authorization must precede every applicable Kubernetes adapter call, including each pagination request.
- The Kubernetes client uses a separate backend credential identity. OIDC/session credentials are never treated as Kubernetes credentials. Kubernetes RBAC remains a separate backend control and does not replace application authorization.
- Phase 4 defines no Kubernetes adapter operation, authorization mapping implementation, RBAC change, or business logic.

### Failure behavior

- Provider denial, callback errors, invalid required claims, wrong issuer/audience, missing or empty subject, invalid signature, expired/invalid temporal claims, nonce mismatch, state mismatch, callback/code replay, or PKCE failure reject authentication. No authenticated session is created; no authorization succeeds and no Kubernetes adapter call is possible.
- On an unknown signing-key `kid`, refresh only the pinned JWKS once. If still unknown, or if JWKS is unavailable, reject the new authentication attempt. Do not accept untrusted or stale keys as a fallback.
- Keycloak/token endpoint/discovery unavailability or a missing/invalid client secret rejects a new login. Invalid redirect configuration is rejected before redirecting. No weaker client method, alternate issuer, or insecure redirect fallback is allowed.
- A session/transaction store failure fails closed. Do not create a session; reject an existing session that cannot be verified; do not call an adapter.
- Unexpected optional claims are ignored. Malformed required claims reject authentication. Role claims are ignored for Phase 4 authorization; their presence or manipulation cannot grant application or Kubernetes access.
- If remote Keycloak logout fails, local session invalidation and cookie expiry still succeed; do not report that remote logout succeeded.
- Mapping absence or mapping-source failure denies access before the adapter; Phase 5 owns implementation and detailed authorization behavior.
- Safe logs may record a bounded event category, processing stage, timestamp, and correlation ID. Never log raw JWTs, claims, role lists, tokens, authorization codes, state/nonce/verifier values, cookies or session IDs, client secrets, Kubernetes credentials, raw provider responses, stack traces, or sensitive diagnostics. Omit identity values unless a separately approved privacy-minimized audit need exists.
- Unauthenticated API HTTP status and `WWW-Authenticate` challenge remain **DEFERRED**. This design selects neither.

## 7. Decision records and deferred decisions

### A1–A6 — preserved approved architecture

- **A1:** OIDC Authorization Code Flow through the Go BFF with PKCE `S256`.
- **A2:** Principal identity is the exact validated `(issuer, subject)` pair; mutable profile claims are not identity keys.
- **A3:** OIDC tokens remain server-side; the browser receives no OIDC tokens.
- **A4:** Protected application APIs authenticate only with the opaque `__Host-cloudmesh_session` cookie; Authorization-header token authentication is not accepted.
- **A5:** Authentication is separate from application authorization. Phase 5 owns authorization; the approved server-managed namespace mapping remains authoritative, uncached, and fail-closed. Namespace visibility does not grant workload access.
- **A6:** Preserve the four approved collection `GET` routes and OpenAPI 3.1.1 contract. Unauthenticated HTTP status and `WWW-Authenticate` challenge remain deferred.

### B1–B15 — owner-approved Phase 4 decisions

| ID | Approved decision |
|---|---|
| B1 | Keycloak is independently managed in the developer's local environment, outside the CLOUDMESH repository. Phase 4 adds no Keycloak deployment or infrastructure artifacts. |
| B2 | Local realm ID is `cloudmesh-local`; confidential BFF client ID is `cloudmesh-bff-local`. |
| B3 | BFF client authentication uses `client_secret_basic`; the client secret remains server-side. |
| B4 | Use an exact HTTPS localhost callback URI placeholder; wildcard callback URIs are prohibited. |
| B5 | Use an exact HTTPS localhost post-logout URI placeholder; wildcard post-logout URIs are prohibited. |
| B6 | Keycloak Web Origins remain empty or unset for the BFF-only architecture; no direct browser-to-Keycloak API calls. |
| B7 | Use one canonical HTTPS localhost issuer and exact issuer matching. Do not normalize distinct issuer identifiers. |
| B8 | Pin discovery/JWKS trust to the configured issuer; verify TLS; use an explicit algorithm allowlist and bounded JWKS caching; on unknown `kid`, perform one controlled JWKS refresh and then fail closed if still unknown. Exact algorithm names and numeric cache duration remain deferred under C1. |
| B9 | Prefer OS secret storage or secure process environment. `.env.local` is a restricted fallback only. Never commit secrets or expose them through frontend code, CLI output, or logs. |
| B10 | Missing or invalid authentication configuration fails closed; no insecure fallback behavior. |
| B11 | No hot reload initially. Configuration-generation changes invalidate existing sessions. Secret-rotation behavior is not specified by this decision. |
| B12 | Request only `openid` by default; do not request `profile`, `email`, or `offline_access`; do not use UserInfo or refresh tokens by default. |
| B13 | Ignore `realm_access.roles` and `resource_access` for Phase 4 authorization. Phase 5 owns authorization decisions and any future role-source decision. |
| B14 | Do not request or retain display claims by default. Username, email, or name may be considered later for display only with separate approval; never as identity keys. |
| B15 | Ignore unknown optional claims; reject malformed required claims; never log raw JWTs, raw claims, roles, tokens, cookies, or secrets. Use bounded, safe logging. |

### C1–C6 — explicitly deferred

| ID | Deferred decision |
|---|---|
| C1 | Exact Keycloak version, signing-algorithm names, clock-skew value, and numeric JWKS cache duration. The approved requirements for an explicit allowlist, bounded cache, and controlled unknown-`kid` refresh remain in force. |
| C2 | Exact session-store choice, transaction TTL, idle timeout, and absolute timeout. Phase 1's 15-minute idle and 8-hour absolute values remain proposed defaults only. |
| C3 | Role freshness mechanism. Phase 1's proposed five-minute maximum role freshness is not approved as a final value. If Phase 5 selects roles as an input, it must resolve freshness and fail-closed behavior before relying on them. |
| C4 | Issuer/account/subject migration and account linking. The exact `(issuer, subject)` identity remains in force; no linking or migration is approved. |
| C5 | CSRF mechanism and exact logout method/flow. Existing CSRF requirements remain; no method or mechanism is selected here. |
| C6 | Unauthenticated API status and `WWW-Authenticate` challenge. Neither is selected by this design. |

### D1–D3 — outside Phase 4 scope

| ID | Scope boundary |
|---|---|
| D1 | Do not implement namespace mapping. Preserve the approved Phase 3 logical mapping policy; Phase 5 owns authorization design and implementation. |
| D2 | Do not implement Kubernetes integration, RBAC, or API routes. The approved four collection routes remain unchanged. |
| D3 | Do not implement Phase 7 backend foundation or deployment work. Do not add application modules, dependencies, Docker/Compose, realm-export, database, or infrastructure files. |

## 8. Phase 4 design acceptance criteria

The Phase 4 design is acceptable when the approved documentation specifies:

1. Authorization Code Flow through the Go BFF with PKCE `S256`.
2. Secure generation, browser binding, exact validation, expiry, and one-time consumption of `state`, `nonce`, and the PKCE verifier.
3. Callback validation, code replay/login-CSRF protection, and no session creation on invalid callbacks.
4. ID Token signature, exact issuer, audience/`azp`, expiry/time, and nonce validation before principal/session creation.
5. Exact `(issuer, subject)` identity; no email, username, display name, or unvalidated claim substitution.
6. Server-only token handling; no OIDC token in browser JavaScript, cookies, API responses, logs, or errors; no protected API Bearer authentication.
7. The approved cookie name/attributes and session creation, rotation, expiry, invalidation, and logout behavior.
8. CSRF defenses distinguished from OIDC state validation.
9. Sanitized fail-closed behavior for provider, validation, transaction-store, and session-store failures.
10. Clear separation of OIDC/session credentials, future application authorization, and Kubernetes backend credentials, with authorization before any adapter call.
11. No changes to the four approved collection routes, API authentication status/challenge, authorization mapping, Kubernetes RBAC, or Phase 7 foundation scope.
12. A future validation plan covering invalid issuer/audience/signature/expiry/nonce, state mismatch, callback replay, PKCE failure, session fixation/expiry/store outage, CSRF, provider outage, and local logout despite remote logout failure.

These are design acceptance criteria, not evidence that implementation or runtime security tests have passed.
