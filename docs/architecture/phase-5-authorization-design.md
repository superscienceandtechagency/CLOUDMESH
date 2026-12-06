# CLOUDMESH — Phase 5 Authorization Design

**Status:** Design-only authorization specification for the approved MVP. This document does not assert runtime implementation, database creation, policy-engine deployment, or testing completion.

## 1. Architecture overview

This Phase 5 design defines the server-side authorization boundary for the CLOUDMESH MVP. It applies only to the approved local-only, read-only Kubernetes management scenario described in the Phase 1 architecture specification, Phase 3 REST API contract, and Phase 4 OIDC design.

The design remains intentionally narrow:

- Authentication remains the responsibility of the Go BFF and the validated OIDC session.
- Application authorization is implemented separately from Kubernetes RBAC.
- The authoritative application authorization source is a server-managed namespace mapping keyed by the exact validated `(issuer, subject)` identity.
- No role-based authorization is introduced in this phase.
- No database is introduced solely for authorization metadata.
- No runtime authorization code is implemented here.

This design is compatible with:

- React + TypeScript + Vite frontend
- Go BFF and REST API
- direct Kubernetes API integration via `client-go`
- local Keycloak + OIDC via Authorization Code Flow with PKCE `S256`
- browser session cookie auth only
- RFC 9457 Problem Details error handling
- the existing four approved GET collection routes

## 2. Authorization principles

1. Identity is established by the validated OIDC session only.
2. Application authorization is server-managed and checked on every protected request.
3. Namespace visibility and workload authorization are evaluated separately.
4. The authoritative mapping is resolved on every request and on every pagination page.
5. Missing mapping, invalid data, malformed records, duplicate identity entries, or mapping-source outage fail closed.
6. Mapping failures prevent Kubernetes adapter execution.
7. There is no role-based authorization in the MVP authorization model.
8. Kubernetes RBAC remains distinct from application authorization and must not be used as a substitute for application policy.
9. Authorization must not be inferred from URL path parameters, request body values, query parameters, or client-side state.
10. Authorization failures must not leak hidden namespace existence or sensitive upstream diagnostics.

## 3. Principal resolution

### 3.1 Identity source

The approved identity key is the exact validated OIDC `(issuer, subject)` pair from the server-side session context.

The principal resolver must:

- resolve identity only from the authenticated server-side session
- validate the issuer and subject are present, non-empty, and correctly formatted
- reject missing, malformed, or untrusted identity
- reject identity derived from headers, query parameters, request-body values, or frontend state
- never use email, username, display name, or mutable claims as an authorization key
- treat multiple identifiers for the same user as a configuration error if the source data is inconsistent

### 3.2 Session and trust requirements

The session must already have been created by the BFF after successful OIDC validation. The session is the trusted boundary for all subsequent authorization decisions.

The principal resolver must not accept:

- `X-User-*` headers
- query strings that override identity
- request-body identity fields
- any browser-provided claim value as a trusted authorization input

If the session is missing, invalid, expired, or not attributable to a validated OIDC flow, the request is rejected before any authorization logic is evaluated.

## 4. Mapping data model

The design uses a single server-managed mapping source as the application authorization authority. This mapping is not a database schema requirement, and no database is introduced solely for this purpose.

### 4.1 Recommended representation

A practical representation for the approved MVP is an operator-managed local configuration file, such as YAML or JSON, stored outside the repository in a controlled local configuration directory. The file should be read-only to the application runtime and replaced atomically during updates.

The design does not require a database or policy engine for the MVP. The application may load the mapping file from a local operator-managed path, validate it, and keep it in memory for the current process only.

Recommended file structure (conceptual only):

```yaml
version: 1
entries:
  - issuer: "https://localhost:8443/realms/cloudmesh-local"
    subject: "user-123"
    visibleNamespaces:
      - "team-a"
      - "team-b"
    workloadNamespaces:
      - "team-a"
      - "team-b"
```

This is an example format only; the actual format is an implementation choice if it preserves the required semantics.

### 4.2 Required fields

Each mapping entry must contain:

- issuer
- subject
- visible namespace candidates
- workload namespace grants

The mapping must be keyed by the exact validated `(issuer, subject)` pair. The values are:

- `visibleNamespaces`: the set of namespaces the user may see by name
- `workloadNamespaces`: the set of namespaces in which workload collection is permitted

The model must keep visibility and workload authorization distinct. Workload permissions do not flow automatically from namespace visibility.

### 4.3 Validation rules

The mapping provider must validate the following before applying the data:

- issuer is a non-empty string matching the approved configured issuer
- subject is a non-empty string
- visible namespaces are valid Kubernetes namespace names
- workload namespaces are valid Kubernetes namespace names
- there are no duplicates within each namespace set
- there is no mixing of mapping formats or malformed record structures
- each mapping entry is independent and cannot override another entry for the same principal

A mapping record is malformed if:

- required fields are absent
- namespace names are invalid
- duplicate identity entries exist for the same `(issuer, subject)` pair
- the file cannot be parsed
- the configuration is structurally inconsistent

### 4.4 Duplicate detection and invalid identity handling

Duplicate identity entries are invalid. The application must not silently merge conflicting entries. A duplicate identity entry is a fail-closed condition for the affected principal.

Behavior:

- duplicate identity record = reject mapping source as invalid
- malformed record = reject mapping source as invalid
- unknown user = no visible namespaces, no workload access
- empty visible set = empty namespace collection
- empty workload set = workload requests denied

### 4.5 Unknown user behavior

If no entry exists for the validated principal:

- namespace listing returns an empty collection
- workload requests are denied before any Kubernetes adapter call
- no fallback to a broader access model is allowed

This avoids implicit broad access and keeps the authorization model fail-closed.

### 4.6 Namespace name validation

Namespace names must satisfy the Kubernetes naming rules used by the approved API contract and must be normalized before comparison. A namespace name is not authorized merely because it appears in the URL. The requested namespace must match the authenticated principal’s current workload grant before the adapter call.

### 4.7 Atomic configuration updates

To preserve safety, the configuration should be replaced atomically rather than mutated in place. A safe update model is:

1. read new configuration
2. validate it completely
3. write to a temporary file
4. atomically rename to the active path
5. reload the validated mapping into the runtime

The runtime must never partially apply a mapping file. A failed write or validation failure keeps the last known-good configuration active.

### 4.8 Safe reload behavior

On reload:

- the new mapping is validated entirely before activation
- invalid or partial configuration must not replace the previous safe configuration
- the runtime must continue using the last known-good mapping when the new mapping is invalid
- mapping-source outage or invalid configuration triggers fail-closed behavior for all protected requests

### 4.9 Configuration failure behavior

If the mapping source is unreadable, malformed, invalid, or unavailable:

- the request fails closed
- the Kubernetes adapter is not called
- the response is a sanitized RFC 9457 Problem Details payload
- the application must not expose the internal mapping-source detail

## 5. Namespace discovery algorithm

This algorithm defines the exact sequence for `GET /api/namespaces`.

### 5.1 Sequence

1. Validate the HTTP session.
2. Resolve the authenticated principal from the validated session context.
3. Load the authoritative mapping for the current principal.
4. If the mapping is missing, invalid, or unavailable, deny.
5. Obtain the set of visible namespace candidates from the mapping.
6. Use the least-privilege Kubernetes read strategy to determine which candidate namespaces currently exist.
7. Return only the intersection of mapped candidates and existing namespaces.

### 5.2 Least-privilege read strategy

The design does not assume cluster-wide namespace listing exists. The backend should use the narrowest practical mechanism for namespace existence checks that preserves correctness.

Recommended approach for the MVP:

- use the Kubernetes `list` operation for cluster-scoped `namespaces` only if that permission is available to the backend service account
- filter the results in backend code before constructing the response
- do not serialize unfiltered Kubernetes namespace lists

Required Kubernetes permissions for namespace discovery:

- cluster-scoped `list` on `namespaces` for the backend service identity
- no read of Secret content
- no mutation or watch permissions
- no `get` on unrelated cluster objects

This is a backend-only capability and does not grant user access to those namespaces.

### 5.3 Namespace disclosure prevention

A user may receive only the intersection of:

- explicit visible namespace candidates in the server-managed mapping
- namespaces that exist in the current cluster

The backend must never respond with a list of all namespaces from the cluster if the principal is not authorized to see them. Unauthorized namespace existence must not be disclosed.

If the user has no visible candidates or the mapping denies access, the service returns an empty collection rather than exposing hidden namespace names.

## 6. Workload authorization algorithm

The design applies identical authorization rules for Pods, Deployments, and Services.

### 6.1 Sequence for each workload route

1. Validate the HTTP session.
2. Resolve the principal from the server-side session.
3. Load the current authoritative mapping.
4. If the mapping is missing, invalid, malformed, or unavailable, deny before adapter execution.
5. Check whether the requested namespace is in the principal’s workload grant set.
6. If the requested namespace is not authorized, deny before any Kubernetes adapter call.
7. If authorized, call only the relevant read operation for Pods, Deployments, or Services.
8. Convert the upstream Kubernetes objects to an allowlisted DTO before serializing.

### 6.2 Required deny-before-call behavior

Authorization decisions occur before adapter invocation. This is a design requirement, not an optional optimization.

The authorization service must deny if:

- the identity is invalid or missing
- the mapping is unavailable
- the workload grant is absent
- the namespace is not authorized
- the request is malformed
- the principal has been revoked or revalidated mapping no longer grants access

The adapter is never called for unauthorized workload requests.

### 6.3 DTO mapping and allowlisting

The application service maps Kubernetes API objects to explicit DTOs and only emits selected fields. No raw Kubernetes object should reach the HTTP layer.

Allowed resource types for the MVP:

- `NamespaceSummary` for namespace list responses
- `PodSummary` for pods
- `DeploymentSummary` for deployments
- `ServiceSummary` for services

The DTO rules must align with the approved Phase 3 contract and OpenAPI. The explicit allowlist is enforced before serialization.

## 7. Pagination authorization

Pagination is an authorization-sensitive boundary. The cursor must never function as an authorization credential.

### 7.1 Cursor scope

A cursor is bound to the authenticated principal, cluster, resource kind, namespace, limit, and the effective authorization context for that page.

It must not be valid across:

- different principals
- different clusters
- different resource types
- different namespaces
- different request limits
- different authorization snapshots

### 7.2 Cursor integrity and validation

Each cursor should be opaque and server-generated. It must be validated as server-side state and evaluated against the current authorization context. If a cursor is expired, invalid, or no longer authorized, it must be rejected.

Required behaviors:

- reauthorize on every page before accepting cursor continuation
- reject expired or tampered cursor data
- reject any cursor that cannot be linked to the current principal and effective namespace grant
- reject continuation when the principal’s grant was revoked or the mapping changed
- deny access if any page requires a mapping refresh that cannot be completed

### 7.3 Cursor expiration and revocation

Cursor lifetime should be short. The approved phase 3 contract permits cursor lifetime at most 10 minutes, with a local design using an opaque server-managed cursor key and revalidation on every page.

If a mapping is revoked or the page exceeds the authorization context, the application must fail the page rather than continue with stale results.

### 7.4 Invalid cursor behavior

An invalid cursor must not fall back to a broad list or an empty success result. It must be treated as a sanitised authorization or pagination error according to the Problem Details contract.

## 8. Failure and error matrix

The following behavior is required and must align with the existing RFC 9457 Problem Details contract and deferred HTTP status/challenge decisions.

| Condition | Required behavior |
|---|---|
| Unauthenticated request | Deny before authorization checks; fail closed |
| Unknown identity | Deny; no fallback |
| Missing mapping | Deny before adapter call |
| Invalid mapping | Deny before adapter call |
| Mapping source outage | Deny before adapter call |
| Unauthorized namespace | Deny before adapter call; do not disclose hidden namespace existence |
| Nonexistent namespace | Return a sanitized failure or an empty result only when that is already approved contract behavior; do not reveal unauthorized existence |
| Kubernetes RBAC Forbidden | Treat as distinct from application authorization failure; do not misreport as app authz denial |
| Kubernetes authentication failure | Return sanitized failure; do not leak credentials or upstream details |
| Kubernetes API unavailable | Return sanitized failure without exposing cluster internals |
| Expired cursor | Reject as invalid pagination state |
| Invalid cursor | Reject as invalid pagination state; do not authorize by cursor |

The application must avoid exposing:

- raw tokens
- secrets
- cookies
- kubeconfig
- Kubernetes RBAC detailed errors
- hidden namespace existence
- internal storage paths
- mapping contents

## 9. Security boundaries

This design explicitly assigns responsibilities to each boundary to make authorization-before-adapter execution enforceable and testable.

### 9.1 HTTP middleware

Responsible for:

- validating the session cookie
- resolving the authenticated principal from the server-side session
- rejecting unauthenticated requests before route logic
- ensuring no browser-provided identity is trusted

### 9.2 Authentication/session layer

Responsible for:

- OIDC validation
- session creation and rotation
- session expiry and invalidation
- cookie security
- server-side principal resolution

### 9.3 Principal resolver

Responsible for:

- converting the validated session into the exact `(issuer, subject)` principal
- rejecting any malformed or untrusted identity
- ensuring identity is not derived from request data

### 9.4 Mapping provider

Responsible for:

- reading the authoritative mapping
- validating record structure and contents
- failing closed on malformed, duplicate, or unreadable mapping data
- protecting the mapping source from user influence

### 9.5 Authorization service

Responsible for:

- checking the current principal against the mapping
- distinguishing visibility from workload grants
- checking the exact namespace grant before any adapter call
- rechecking on every protected request and pagination page
- denying when authorization state cannot be established

### 9.6 Application service

Responsible for:

- calling the authorization service before adapter execution
- enforcing request scoping for namespace and resource type
- building explicit DTOs only after authorization succeeds
- preventing raw Kubernetes objects from leaving the backend boundary

### 9.7 Kubernetes adapter

Responsible for:

- executing only the approved read-only `list` operations
- doing nothing when authorization fails
- not handling authorization decisions itself
- not reading Secrets or performing mutation/watch/logs operations

### 9.8 DTO mapper

Responsible for:

- explicit field allowlisting
- normalizing values
- removing raw upstream metadata and sensitive fields
- ensuring the public JSON matches the approved contract

### 9.9 Error translator

Responsible for:

- converting backend, adapter, and auth failures into sanitized Problem Details
- keeping application authorization errors separate from Kubernetes RBAC errors
- not leaking hidden namespace existence or upstream internals

## 10. Kubernetes RBAC requirements

The design must remain within the approved minimal read-only scope.

### 10.1 Required minimum permissions

For the backend service identity:

- `list` on `namespaces` at cluster scope for namespace discovery
- `list` on `pods` in authorized namespaces only
- `list` on `deployments` in authorized namespaces only
- `list` on `services` in authorized namespaces only

No permission is required or authorized for:

- `create`, `update`, `patch`, `delete`
- `watch`
- `get` on Secret resources
- `get` on other sensitive resource types
- `exec`
- logs access
- wildcard verbs or wildcard resource scopes

### 10.2 Required operational boundary

Kubernetes RBAC is a technical enforcement boundary but not a substitute for application authorization. The backend must still perform its own server-managed namespace mapping checks before adapter execution.

### 10.3 Namespace discovery permission note

Even if namespace listing is available to the backend service identity, application code must still must filter by the principal’s visible namespace mapping before constructing the public namespace list. The cluster-scoped permission is a backend capability, not a user grant.

## 11. Threat mitigations

### 11.1 Threats covered by this design

- identity spoofing via headers or query parameters
- namespace escalation via request-path tampering
- unauthorized workload access through stale or missing grants
- hidden namespace disclosure through enumeration
- stale cursor reuse as an authorization bypass
- mapping-source poisoning or malformed configuration
- partial application of config changes
- fallback-to-open behavior during mapping outage
- downstream leak of raw Kubernetes objects or Secret data

### 11.2 Mitigations

- exact validated `(issuer, subject)` identity only
- server-managed mapping source only
- fail-closed behavior on any authz uncertainty
- separate visible namespace set and workload grant set
- deny before adapter call
- apply exact namespace matching for workload access
- validate and reject malformed mappings
- use atomic config reloads
- sanitize all RFC 9457 responses
- explicit DTO allowlists before serialization
- distinct handling of app authz errors and Kubernetes RBAC errors

## 12. Example configuration patterns

The following examples are fictional and non-production. They are included solely to clarify the design contract.

### 12.1 Example: authorized user with visible and workload access

```yaml
entries:
  - issuer: "https://localhost:8443/realms/cloudmesh-local"
    subject: "user-123"
    visibleNamespaces:
      - "team-a"
      - "team-b"
    workloadNamespaces:
      - "team-a"
```

Interpretation:

- user-123 may see team-a and team-b namespace names
- workload reads are permitted only in team-a
- any request for pods/deployments/services in team-b is denied
- a call for `GET /api/namespaces` may still return only existing namespaces after intersection

### 12.2 Example: user with no mapping

```yaml
entries: []
```

Interpretation:

- no namespace visibility
- no workload grant
- namespace collection returns empty set
- workload routes are denied

### 12.3 Example: invalid duplicate identity

```yaml
entries:
  - issuer: "https://localhost:8443/realms/cloudmesh-local"
    subject: "user-123"
    visibleNamespaces: ["team-a"]
    workloadNamespaces: ["team-a"]
  - issuer: "https://localhost:8443/realms/cloudmesh-local"
    subject: "user-123"
    visibleNamespaces: ["team-b"]
    workloadNamespaces: ["team-b"]
```

Interpretation:

- duplicate identity entry
- configuration invalid
- mapping source must fail closed; no partial authorization is applied

## 13. Testing requirements

This document defines the required design acceptance tests, not runtime implementation. A Phase 3 or Master Prompt 3 implementation must cover the following cases.

### 13.1 Principal validation tests

- valid session resolves to exact `(issuer, subject)`
- missing session denies
- malformed session denies
- forged headers are ignored
- `email` or `username` is not accepted as identity

### 13.2 Mapping validation tests

- valid mapping loads correctly
- missing mapping denies
- malformed mapping denies
- duplicate identity record denies
- invalid namespace names deny
- empty workload grant denies workload requests
- atomic update uses last known-good configuration on failure

### 13.3 Namespace discovery tests

- visible candidate list intersects properly with actual cluster namespaces
- hidden namespaces never appear
- unauthorized namespace existence is not disclosed
- empty mapping yields empty collection
- cluster list is filtered before public response

### 13.4 Workload authorization tests

- authorized namespace passes
- unauthorized namespace denies before adapter call
- malformed namespace path denies
- workload grant revocation denies subsequent requests
- each of Pods, Deployments, and Services share the same authorization rules

### 13.5 Pagination tests

- valid cursor is bound to principal, cluster, resource, namespace, and limit
- cross-principal cursor fails
- expired cursor fails
- cursor bound to a different namespace fails
- cursor does not grant access by itself
- page reauthorization occurs for every new page

### 13.6 Error handling tests

- Problem Details body is returned consistently
- Kubernetes RBAC Forbidden is distinct
- mapping outage is sanitized
- hidden namespace existence is not leaked
- no raw tokens, cookies, or secrets appear in logs or responses

## 14. Implementation guidance for Master Prompt 3

Master Prompt 3 should use the design above as the authoritative contract for implementation. The implementation sequence should remain disciplined and narrow:

1. Add a server-managed mapping provider and validation layer.
2. Add principal resolution based only on the validated session.
3. Add application authorization checks before adapter execution.
4. Add namespace visibility filtering and workload grant enforcement.
5. Add pagination reauthorization checks.
6. Add sanitized Problem Details responses.
7. Add allowlisted DTO translation.
8. Verify no role-based authorization path is introduced.
9. Verify no database is added without a demonstrated requirement.

This sequence follows the architecture and maintains the separation between authentication, authorization, and Kubernetes RBAC.

## 15. Requirements traceability

| Requirement | Section |
|---|---|
| Use server-managed namespace mapping as sole app auth authority | 4, 5, 6, 9 |
| Do not use Keycloak roles for MVP authorization | 2, 4, 11, 13 |
| Use validated `(issuer, subject)` as only identity key | 3, 4 |
| One uniform workload grant for Pods/Deployments/Services | 6 |
| Keep namespace visibility separate from workload grants | 4, 5, 6 |
| Recheck mapping on every request and pagination page | 5, 6, 7 |
| Missing/invalid/malformed mapping fails closed | 4, 8, 9 |
| Mapping failure prevents adapter execution | 5, 6, 8, 9 |
| Keep mapping config local and operator-managed | 4.1, 4.7, 4.8 |
| Prevent namespace existence disclosure | 5.3, 8, 11 |
| No authorization cache | 2, 7 |
| No DB or policy engine without necessity | 4.1 |
| Preserve REST/OpenAPI and RFC 9457 contracts | 1, 8, 13 |
| Preserve cookie-only session auth and deferred WWW-Authenticate status | 1, 8 |

## 16. Summary

This Phase 5 authorization design keeps the approved CLOUDMESH architecture intact while narrowing the authorization model to a safe, explicit, server-managed namespace mapping. It does not add roles, does not add a database, does not authorize production deployment, and does not permit any unauthorized resource access.

The resulting pattern is intentionally simple and auditable:

- validate session
- resolve exact principal
- load current mapping
- check visibility and workload grants
- deny before adapter call
- filter and allowlist responses
- recheck on every page
- fail closed on uncertainty

This is consistent with the approved MVP and with the project’s strict local-only, read-only scope.
