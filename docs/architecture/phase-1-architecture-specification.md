# CLOUDMESH — Phase 1 Architecture Specification

**Status:** Approved architecture direction consolidated into a specification. This document does not assert that any application component or security control has been implemented or tested.

## 1. Purpose, Goals, and Non-goals

### Goals

- Define a local-only, read-only Kubernetes management MVP for Super Science & Tech Agency.
- Use React + TypeScript + Vite, a Go Backend-for-Frontend (BFF), Keycloak/OpenID Connect (OIDC), REST + OpenAPI, and `client-go` for direct Kubernetes API access.
- Keep authentication, authorization, and Kubernetes access behind the Go BFF.
- Allow namespace names to be visible while limiting workload data to explicitly authorized namespaces.
- Preserve a future adapter boundary for Cluster Agent without introducing an agent into the MVP.

### Non-goals

- Production deployment.
- Kubernetes resource creation, update, patch, or deletion.
- Retrieval or exposure of Kubernetes Secret content.
- Cluster Agent or Meshery integration in the MVP.
- Full multi-tenant SaaS implementation.
- PostgreSQL unless a concrete persistence requirement justifies it.

## 2. Repository Baseline, Decisions, and Assumptions

### Verified repository baseline

The earlier repository audit observed:

- [README.md](../../README.md) containing only the project heading.
- [LICENSE](../../LICENSE) containing an MIT license.
- No visible application code, dependency manifests, Kubernetes configuration, authentication setup, RBAC configuration, or test configuration in that audit.

These are prior observations, not a fresh inspection or Git status check.

### Approved decisions

The approved direction for this specification is:

- Frontend: React + TypeScript + Vite.
- Backend: Go BFF with server-managed sessions.
- Identity provider: Keycloak using OIDC.
- OIDC: Authorization Code Flow + PKCE `S256`.
- Principal identity key: exact OIDC `(issuer, subject)` from a validated ID Token.
- Browser receives only an opaque session cookie, never access or refresh tokens.
- Kubernetes integration: `client-go`, direct Kubernetes API access.
- API: REST + OpenAPI.
- MVP access: read-only for Namespaces, Pods, Deployments, and Services.
- Namespace names may be visible; workload data is limited to explicitly authorized namespaces.
- Kubernetes Secret content and all Kubernetes resource mutation operations are prohibited in the MVP.
- Local development, execution, and testing only; production deployment is prohibited.
- Exactly 16 project phases; Phase 16 is final local verification and GitHub project closure.
- PostgreSQL is optional; Cluster Agent and Meshery remain outside the MVP absent a justified need within an existing phase.

### Proposed defaults and unverified assumptions

The realm/client design, claim mappings, RBAC permissions, cookie behavior, timeout values, local HTTPS/proxy setup, and acceptance checks below are recommendations or requirements to validate. No implementation or test evidence is asserted. Namespace visibility is approved: an authorized local operator administers a server-managed mapping keyed by the exact validated OIDC `(issuer, subject)` pair, with namespace-name visibility candidates separate from workload grants. The mapping is checked on every request, and mapping-source failures fail closed. The local Kubernetes credential source, mapping configuration format and integrity protections, and whether durable metadata/audit storage is needed remain unresolved.

## 3. System Context and Component Boundaries

```text
Browser
  │ HTTPS; opaque session cookie
  ▼
React + TypeScript + Vite
  │ Vite development proxy
  ▼
Go BFF / REST API
  ├── OIDC and session handling ───── Keycloak
  ├── Authentication and authorization
  ├── Kubernetes adapter ──────────── Kubernetes API
  └── Optional metadata/audit store ─ PostgreSQL, if justified
```

### React frontend

- Provides sign-in/sign-out navigation and read-only views for authorized resources.
- Calls only the CLOUDMESH API; it does not call Kubernetes directly.
- Does not receive or persist access or refresh tokens.
- Does not make authorization decisions. Hiding UI elements is not a security control.

### Go BFF and REST API

- Owns OIDC callback handling, authorization-code exchange, session creation, session expiry, and logout.
- Authenticates every protected request and separately authorizes each requested cluster, namespace, and resource.
- Validates input and maps internal errors to safe API responses.
- Calls the Kubernetes adapter only after authorization succeeds.
- Prevents tokens, cookies, credentials, Kubernetes Secret content, and disallowed sensitive resource fields from reaching logs or client responses.

### Keycloak

- Authenticates users and issues OIDC responses and tokens.
- Supplies claims and application roles through explicitly configured mappers.
- Does not determine Kubernetes resource access on its own; CLOUDMESH applies its own server-side policy.

### Kubernetes adapter

- Uses `client-go` for approved, read-only Kubernetes API access.
- Exposes only approved read operations to the application layer.
- Keeps Kubernetes client types and transport details behind a backend interface.
- Does not retrieve Secret content or provide create, update, patch, or delete operations.
- Maps Kubernetes resources to an allowlisted CLOUDMESH response model; it does not return Kubernetes objects wholesale.

### Future integration boundary

Keep Kubernetes operations behind an internal interface so a future Cluster Agent adapter could implement the same application-facing contract as the direct API adapter. The contract must preserve trusted user, tenant, cluster, and namespace authorization context. Agent identity, protocol, lifecycle, and deployment are outside the MVP.

## 4. Authentication and Authorization Flows

### Authentication: establishing who the user is

1. The browser requests login through the Go BFF.
2. The BFF creates a short-lived, single-use OIDC transaction containing `state`, `nonce`, and a PKCE `S256` verifier, stores transaction state server-side, binds it to the initiating browser, and redirects to Keycloak.
3. Keycloak authenticates the user and redirects to the registered callback with an authorization code and `state`.
4. The BFF validates `state`, exchanges the code server-to-server using the PKCE verifier, and validates the OIDC response.
5. The BFF verifies the configured issuer, signature using trusted Keycloak keys, expiry/time claims, ID-token audience, `nonce`, and applicable `azp`. If UserInfo is used, its subject must match the validated ID-token subject.
6. The BFF derives the principal from the exact validated `(issuer, subject)` pair; email, username, display name, and client-provided identity values are not substitutes.
7. The BFF creates a new server-side session, rotates the session identifier, and sets an opaque cookie. No access or refresh token is returned to the browser.

The selected callback flow must be compatible with the cookie behavior. With `SameSite=Lax`, use the compatible top-level authorization-code callback flow and bind the short-lived login transaction to the initiating browser. Any alternate response mode must be reviewed against cookie behavior.

A `state` mismatch, expired transaction, replayed code, invalid signature, invalid audience, wrong `nonce`, or failed PKCE check must fail closed.

### Authorization: deciding what the user may access

For every protected API request, the Go backend must:

1. Resolve the authenticated identity from the server-side session.
2. Resolve application roles only from validated identity-provider claims or an explicitly verified server-side mapping.
3. Check access to the requested cluster.
4. For workload resources, check the requested namespace against server-side authorization policy.
5. Call Kubernetes only if all relevant checks pass.

Clients must not be able to choose or alter their trusted identity, tenant, role, cluster access, or namespace permissions through request headers, query parameters, or request bodies. Kubernetes RBAC does not replace CLOUDMESH application authorization.

### Protected API authentication boundary

Protected API requests authenticate exclusively through the valid server-managed application session associated with the browser’s opaque session cookie. Client-presented Bearer tokens, including OIDC access tokens, are not accepted as an authentication mechanism for protected API requests. OIDC tokens, if used by the BFF, remain server-side and are not exposed to browser JavaScript.

A missing, invalid, expired, or revoked session must not authenticate or authorize a request. The backend must resolve the session and complete all applicable authentication and authorization checks before calling the Kubernetes adapter.

Kubernetes credentials are separate from the user’s OIDC tokens and application session. A Kubernetes credential or upstream authorization failure must not be classified as a failure of the browser user’s session.

Browser navigation that requires login uses the existing BFF-managed OIDC flow. An unauthenticated API request returns a machine-readable RFC 9457 Problem Details response and is not silently redirected to an HTML login page. This policy does not select an HTTP status code or a `WWW-Authenticate` challenge scheme; both remain unresolved.

### ID tokens and access tokens

- An **ID token** conveys authentication information for the OIDC client. It is not an API bearer credential.
- An **access token** is for access to a resource/API. If the BFF uses it, it remains server-side and must have the expected issuer, signature, expiry, `cloudmesh-api` audience, and relevant validated authorization claims.
- The API must not accept an ID token in place of an access token. Token receipt alone is not sufficient evidence that a claim is suitable for authorization.
- Keycloak tokens are not automatically Kubernetes credentials. The backend identity used by `client-go` is a separate, unresolved local-development decision. Do not assume user impersonation or delegated Kubernetes access.

## 5. Session, Cookie, CSRF, Token, and Logout Policies

### Session policy

The initial session store may be in-memory. This means sessions are lost on backend restart and are not shared across backend processes; validate whether these limitations are acceptable for local development.

**Proposed defaults requiring implementation-time validation:**

- Idle timeout: **15 minutes**.
- Absolute session lifetime: **8 hours**.
- Illustrative proposed role-freshness threshold: **5 minutes**; this value is not approved as a final policy.

Login success must rotate the session identifier to prevent session fixation. Expired or revoked sessions must not authorize requests.

Role freshness remains deferred. The five-minute value is illustrative only: it is not an approved or mandatory threshold, and this proposal authorizes no implementation behavior or enforcement interval. If role-based authorization is adopted, Phase 5 is responsible for defining the role-freshness mechanism and exact threshold, subject to explicit owner approval.

### Cookie policy

- The browser receives a random, opaque session identifier only.
- Set `HttpOnly`, `Secure`, `SameSite=Lax`, and a restricted `Path`; prefer a host-only cookie by omitting `Domain`.
- Use the `__Host-cloudmesh_session` cookie name with `Path=/`, `Secure`, `HttpOnly`, and `SameSite=Lax`; omit `Domain` so it is host-only.
- Do not encode identity, roles, tokens, or authorization scope in the cookie.
- Prefer local HTTPS to validate `Secure` cookie behavior.

### CSRF

Because cookies are sent automatically, cookie-authenticated requests need CSRF protection.

- Use server-validated CSRF tokens for unsafe methods and validate the expected `Origin` where applicable.
- `SameSite=Lax` is defense-in-depth, not the sole CSRF control.
- OIDC callback `state` protects the login transaction and is not a general API CSRF token.
- MVP resource APIs are read-only, but logout and any other unsafe endpoint still require a clear CSRF policy.

### Token lifecycle and logout

- Do not return or store bearer tokens in browser storage, including `localStorage`, `sessionStorage`, or IndexedDB.
- Do not store a refresh token unless a concrete requirement exists. If needed, keep it server-side and specify its rotation, revocation, and failure handling.
- On logout, invalidate the local server-side session and expire its cookie first. Then attempt Keycloak logout if configured.
- If Keycloak logout fails or is unavailable, local logout must still succeed. The Keycloak SSO session may remain active.
- On Keycloak or token-refresh outage, new authentication or refresh fails closed; do not silently fall back to anonymous or weaker authentication.

## 6. Keycloak Local Realm and Client Recommendations

These are proposed local-development settings, not verified configuration:

- Use a dedicated local-development realm.
- Use a confidential BFF client, with client authentication enabled.
- Enable Authorization Code Flow; disable Implicit Flow and Direct Access Grants.
- Use PKCE `S256` in addition to client authentication.
- Restrict callback and post-logout redirect URIs to explicit local addresses; avoid wildcard redirect URIs.
- Perform token exchange server-to-server.
- Keep client credentials out of the browser, frontend bundle, repository, logs, and test output.
- Keep the Keycloak issuer, Go backend, Vite proxy, and browser-visible host consistent. Validate any difference between container/internal hostnames and browser-visible `localhost`.
- Configure an explicit `cloudmesh-api` audience and an explicit application role mapping, such as a viewer role. The exact claim path and mapper must be specified and validated; do not assume Keycloak defaults.
- Use only claims from the validated issuer. A Keycloak role grants application capability only according to CLOUDMESH policy; it is not itself Kubernetes authorization.

## 7. Kubernetes Read-only RBAC Requirements

This is the minimum permission direction for the approved collection-list operations, not tested or implemented RBAC. No object-level `get` is required solely for these routes:

| Resource | API group | Verbs | Scope |
|---|---|---|---|
| `namespaces` | Core API group (`""`) | `list` | Cluster-scoped; backend intersects results with configured visible namespace candidates before responding |
| `pods` | Core API group (`""`) | `list` | Namespaced; only namespaces in the server-managed grant set |
| `services` | Core API group (`""`) | `list` | Namespaced; only namespaces in the server-managed grant set |
| `deployments` | `apps` | `list` | Namespaced; only namespaces in the server-managed grant set |
| `secrets` | Core API group (`""`) | No verbs | No access |

Requirements:

- Bind workload `list` permissions only in namespaces included in the union of server-managed workload grants. Application authorization still checks each user and namespace before every adapter call.
- Use no wildcard resources or verbs.
- Do not add `watch`, Pod subresource, or mutation permissions without a separate approved requirement; none are included in this MVP.
- Do not retrieve Kubernetes Secret content through any API endpoint or adapter call.
- Verify that the approved collection `list` requests work and object-level `get`, Secret access, `watch`, and create/update/patch/delete operations are denied.

Namespace `list` is cluster-scoped, so the backend can observe every namespace name. The API returns only names present in the authenticated principal's server-managed visibility mapping and verified as existing. This backend privilege is not user authorization; protect the Kubernetes service identity and never serialize the unfiltered list.

## 8. API Contract and Error Handling

- Define REST request and response contracts using OpenAPI.
- Keep Kubernetes-specific objects out of the public API where practical; return only fields needed by MVP views.
- Define explicit allowlists for fields returned from Namespaces, Pods, Deployments, and Services. Do not return objects wholesale or expose sensitive configuration fields.
- Apply authentication and authorization on every protected endpoint, including object-level checks.
- Use bounded pagination and request timeouts where collection sizes or API latency require them.
- Return explicit, sanitized failures for authentication, authorization, Kubernetes permission denial, timeout, and cluster unavailability. Do not convert errors into successful empty results.
- Avoid exposing stack traces, token endpoint responses, credentials, kubeconfig data, or sensitive resource fields.
- Never expose Kubernetes Secret content in API responses, logs, or error messages.

## 9. Data Storage and PostgreSQL Decision

PostgreSQL is optional and is not required merely to hold sessions.

- An in-memory session store avoids a database dependency but loses sessions on restart and is not shared between processes.
- Cluster configuration may use local development configuration if approved and if it contains no committed credentials.
- Do not mirror Kubernetes live state into a database without a concrete product requirement; Kubernetes remains authoritative.
- Add PostgreSQL only if a justified need emerges, such as durable audit retention, user-to-cluster mapping, or persisted application metadata.
- If added, define schema, ownership, tenant scoping, migrations, retention, backups, and access controls before relying on it.
- Do not store tokens, kubeconfig, or credentials in the repository or in plaintext database fields. Credential persistence requires a separately approved secret-protection design.

## 10. Security Threat Assumptions and Mitigations

| Threat assumption | Mitigation |
|---|---|
| XSS may execute requests as the logged-in user | Do not expose tokens to JavaScript; apply output encoding, CSP, and frontend input/output protections. `HttpOnly` does not prevent XSS from issuing authenticated requests. |
| CSRF may exploit automatically attached cookies | Use CSRF tokens and Origin validation for unsafe requests; treat `SameSite=Lax` as defense-in-depth. |
| Session fixation or replay may reuse a session identifier | Rotate session ID after login; use opaque high-entropy IDs, server-side invalidation, HTTPS, and bounded lifetimes. |
| Forged or misdirected OIDC claims may grant access | Validate issuer, audience, signature, expiry, `nonce`, and relevant claims; use only configured role mappings. |
| Client may manipulate namespace or identity scope | Resolve identity and permissions server-side; authorize each cluster/namespace request. |
| Kubernetes credentials, Secret content, or sensitive workload fields may leak through logs or responses | Redact tokens, cookies, credentials, and Secret content; allowlist response fields; avoid raw request/response dumps. |
| Excessive Kubernetes permissions may expose data or enable mutation | Apply least privilege; no Secret permissions, wildcard verbs, or mutation permissions. |
| Identity-provider or key-discovery outage may bypass validation | Fail closed for new login, refresh, and unvalidated signing keys; avoid weaker fallback authentication. |
| Local proxy or CORS may broaden browser access | Prefer the Vite development proxy; if cross-origin is needed, allow only the specific local origin and never use wildcard origins with credentials. |
| Future tenant boundary may be bypassed | Bind tenant, user, cluster, and namespace in server-side authorization; require cross-tenant negative tests before SaaS expansion. |

These are threat assumptions and proposed mitigations, not evidence that controls have been implemented or tested.

## 11. Local Development and Testing Architecture

- All development, execution, and testing remain local; production deployment is prohibited.
- Prefer a Vite development proxy to route browser API requests to the Go BFF.
- Use local HTTPS where practical so the browser's `Secure` cookie behavior can be validated.
- Ensure the browser-visible host, callback URI, Keycloak issuer, and proxy routing are consistent. A hostname mismatch may cause issuer or cookie failures.
- Do not put client secrets, tokens, cookies, or Kubernetes credentials into frontend-delivered configuration or repository files.
- If Vite and Go use separate origins, restrict credentialed CORS to the specific local frontend origin; never use wildcard origins with credentials.
- Local tests should cover OIDC callback validation, session lifecycle, CSRF, authorization boundaries, failure behavior, response field allowlists, and RBAC denials.
- No control described in this specification has been tested.

## 12. Exactly 16 Development Phases

All phases are local-only. Verified changes may be committed and pushed in stages under the project workflow; production deployment is not a deliverable.

| Phase | Goal and exit criteria |
|---:|---|
| **1** | Approve this architecture, MVP scope, security boundaries, and open decisions. |
| **2** | Review repository baseline and define local development/contribution expectations without assuming absent files. |
| **3** | Define REST/OpenAPI contract, component boundaries, and error model. |
| **4** | Define local Keycloak/OIDC client, login/callback, claim mapping, session, cookie, and logout behavior. |
| **5** | Define server-side role, cluster, and namespace authorization; specify negative cases. |
| **6** | Review Kubernetes RBAC resources, API groups, verbs, and scopes. |
| **7** | Establish Go BFF/API foundation and verify local contract/error behavior. |
| **8** | Implement and locally verify the direct `client-go` read-only adapter. |
| **9** | Implement and verify namespace visibility and namespace authorization behavior. |
| **10** | Implement and verify Pod read-only behavior and response field minimization. |
| **11** | Implement and verify Deployment and Service read-only behavior. |
| **12** | Verify tenant/organization boundary design and cross-scope negative tests for implemented paths. |
| **13** | Decide whether PostgreSQL is justified; if so, define and test required metadata/audit schema. |
| **14** | Run local security verification for OIDC, session, CSRF, logging, namespace isolation, response allowlists, and RBAC. |
| **15** | Run local end-to-end login → authorized read → logout verification and review reproducibility. |
| **16** | Complete final local verification and close agreed GitHub project-tracking work; no release or production deployment. |

No additional phase is proposed. Phase 16 means final local verification and closure of agreed GitHub tracking items. It does not assume a GitHub Project exists and does not imply a release, deployment, repository deletion, or production activity.

## 13. Phase 1 Acceptance Criteria

Phase 1 is acceptable when:

1. The approved stack and BFF-based OIDC architecture are recorded consistently.
2. The MVP scope is limited to Namespaces, Pods, Deployments, and Services with read-only access.
3. The proposed RBAC matrix identifies API group, verbs, and scope and is explicitly labeled untested pending local verification.
4. Secret-content access and all resource mutation operations are explicitly prohibited.
5. Authentication is distinguished from per-request authorization, including namespace restrictions.
6. Session and cookie policies include proposed defaults and identify which require implementation-time validation.
7. Where role-based authorization is explicitly adopted and approved, the authorization design must define how authorization freshness is established and how checks fail closed when the required authorization state cannot be established. The role-freshness mechanism, threshold, and enforcement interval remain deferred until defined through Phase 5 and explicitly approved by the owner. This criterion does not independently authorize role-based authorization or role-freshness enforcement.
8. Keycloak tokens are clearly distinguished from the Kubernetes identity used by `client-go`.
9. Workload responses use explicit field allowlists and do not return Kubernetes objects wholesale.
10. Local-only development/testing and the prohibition on production deployment are explicit.
11. PostgreSQL is optional and no session-database requirement is implied.
12. The roadmap contains exactly 16 phases, with final local verification and GitHub project closure in Phase 16.
13. Repository claims are limited to verified evidence; absent implementation or configuration is not implied.
14. No security control is claimed as implemented or tested without evidence.

## 14. Remaining Risks and Decisions for Future Validation

- Keycloak issuer, audience mapper, role claim path, and local redirect configuration.
- If role-based authorization is adopted, the role-freshness mechanism, exact threshold, and outage behavior.
- Local Kubernetes credential source and whether the backend uses one shared identity.
- Whether all namespace names may be listed.
- Cookie path/prefix choice and local HTTPS feasibility.
- Whether PostgreSQL is needed for durable audit or metadata.
- Local Kubernetes test environment and exact RBAC verification evidence.
- Audit event content, retention, access policy, and behavior if audit persistence is unavailable.
- What specific GitHub tracking items Phase 16 will close; no GitHub Project is assumed to exist.
