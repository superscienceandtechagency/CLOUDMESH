# CLOUDMESH — Phase 12 Tenant / Organization Boundary Audit

## Status

Audit only. This document is implementation evidence and design guidance; it does not modify runtime behavior.

## 1. Scope

This audit answers whether CLOUDMESH has a tenant or organization boundary, whether its namespace and workload controls are sufficient for the single-cluster MVP, and where configuration or context mistakes could allow cross-scope access.

The approved architecture remains:

- Exact identity key: `(issuer, subject)`.
- Server-managed authorization mapping is authoritative.
- Email, username, display name, and Keycloak roles do not authorize access.
- Namespace visibility is separate from workload authorization.
- Mapping is evaluated for every protected request and continuation page.
- Authorization-source or mapping failure fails closed.
- Kubernetes calls occur only after authentication and application authorization.
- Kubernetes RBAC is independent and subordinate.
- Protected APIs use the server-managed cookie; client Bearer tokens are rejected.
- The MVP uses one server-configured local Kubernetes cluster.

## 2. Executive findings

1. CLOUDMESH has **no implemented tenant or organization entity**.
2. The implemented authorization scope is the exact OIDC `(issuer, subject)` principal plus that principal's namespace sets.
3. The server-managed mapping file currently has one entry shape: issuer, subject, visibleNamespaces, and workloadNamespaces. It has no organization or tenant identifier.
4. A user can receive multiple namespace grants, but the repository does not model membership in one or more organizations. It therefore has no formal way to distinguish shared namespace use from cross-organizational use.
5. Namespace names act as the effective scope in the MVP. That is sufficient only under an operator invariant that namespace ownership is unambiguous and namespaces are not assigned to unrelated organizations.
6. Namespace overlap is possible in the current mapping format: different principals may list the same namespace in their visible/workload sets. The current code has no organization context with which to identify or reject this overlap.
7. The lack of an organization model does not create an observed cross-organization bypass in the current implementation because no organization boundary exists. It does create a **gap for a future or unintended multi-organization interpretation** of the namespace grants.
8. Pagination is isolated to principal, session, cluster, resource, namespace, and limit. It is not isolated to an organization or organization-membership generation because neither field exists.
9. Namespace discovery filters Kubernetes results by the principal's candidates. It can disclose only names in that candidate set. The route does not return an unfiltered namespace list.
10. The implementation reloads and validates mapping on every protected request and workload continuation. Missing entries are ordinary no-access; malformed or unavailable source is fail-closed.

## 3. Repository evidence

### 3.1 Identity and session

- `backend/internal/auth/session/store.go` stores `Principal{Issuer, Subject}` in server sessions.
- `backend/internal/auth/oidc/provider.go` validates issuer, audience, nonce, subject, signature, and temporal claims.
- `backend/internal/httpapi/server.go` rejects protected requests carrying an `Authorization` header and derives the principal only from the server session.
- Session creation uses the exact claims-derived identity pair. Email and display names are not stored or used as authorization inputs.

### 3.2 Authorization mapping

- `backend/internal/authz/mapping.go` defines `Entry{Issuer, Subject, VisibleNamespaces, WorkloadNamespaces}`.
- It rejects unknown fields, duplicate `(issuer, subject)` entries, duplicate namespaces, invalid namespace names, mismatched issuers, malformed documents, and unavailable files.
- `ConcreteAuthorizer.load` reloads the provider for every authorizer call.
- Namespace visibility and workload authorization are separate checks.
- Workload authorization requires the namespace to be both visible and in the workload set.

The current mapping example is:

```yaml
entries:
  - issuer: "..."
    subject: "..."
    visibleNamespaces: ["team-a", "team-b"]
    workloadNamespaces: ["team-a"]
```

There is no `organizationId`, organization membership list, namespace owner, or cluster scope in this entry format.

### 3.3 HTTP boundary

- `backend/internal/httpapi/server.go` installs the authentication middleware for all four protected API routes.
- The namespace, Pod, Deployment, and Service handlers derive the principal from request context.
- Workload handlers call `AuthorizeWorkloadRequest` before Kubernetes adapter calls.
- Namespace discovery loads mapping and intersects it with live Kubernetes namespaces.
- Public DTOs contain allowlisted fields only.

### 3.4 Pagination and cursors

- `backend/internal/httpapi/cursor.go` stores cursors as process-local opaque records.
- Cursor records bind issuer/subject, session ID, configured cluster ID, resource, namespace, limit, and Kubernetes continuation.
- `server.go` revalidates authorization before resolving workload adapter calls.
- Deployment and Service cursor stores reject cross-resource reuse.
- The namespace route does not implement continuation state; it rejects `pageToken` as not implemented in this phase.

### 3.5 Kubernetes boundary

- `backend/internal/k8s/adapter.go` calls Kubernetes only after HTTP authorization gates.
- Namespace listing is cluster-scoped but output is filtered before HTTP serialization.
- Pod, Deployment, and Service reads are namespaced and return allowlisted summaries.
- Kubernetes RBAC remains separate and may deny an authorized application request.

### 3.6 OpenAPI

- OpenAPI is 3.1.1.
- It contains exactly four approved routes.
- The only API security scheme is the `sessionCookie` apiKey/cookie scheme.
- No Bearer, OAuth2, or OIDC API security scheme is declared.
- Namespace and workload pagination parameters are restricted to `limit` and `pageToken`.

## 4. Current tenant definition

**The current tenant/organization definition is namespace sets attached to a principal.**

More precisely, the effective authorization scope is:

```text
identity = exact (issuer, subject)
visibility scope = mapped visibleNamespaces
workload scope = mapped workloadNamespaces
cluster scope = the one server-configured Kubernetes cluster
```

This is not a formal organization model. It is a direct principal-to-namespace grant model.

## 5. Multi-organization relationship

The repository cannot represent that a principal belongs to multiple organizations. Runtime behavior cannot infer organization membership from namespace overlap. A future mapping could represent multiple organization memberships, but this MVP does not require it.

## 6. Namespace overlap analysis

The current format permits two principals to name the same namespace. This is not automatically cross-organization access because organization identity is absent. It becomes an unresolved security question only if operators use namespace names as organization IDs:

- Different organizations may reuse a namespace name after an operator typo or migration.
- One namespace may be granted to principals who are intended to belong to different organizations.
- An operator cannot tell from the mapping whether a namespace is shared, organization-owned, or misassigned.
- Namespace names alone cannot prove ownership or a tenant boundary.

The safest MVP invariant is: **a namespace grant is a direct authorization grant from the operator.** Multiple principals may intentionally receive the same grant. No organization context should be invented or inferred.

### 6.1 Shared namespace semantics

Two or more principals may be mapped to the same Kubernetes namespace in the current MVP. This is permitted by the implementation:

- Each principal is evaluated independently.
- If `team-a` appears in principal A's `visibleNamespaces`, principal A may see `team-a`.
- If `team-a` also appears in principal A's `workloadNamespaces`, principal A may list Pods, Deployments, and Services in `team-a`.
- Principal B receives no access merely because principal B can see or use another principal. Principal B requires its own exact mapping entry and the corresponding namespace grant.
- Namespace visibility does not imply workload access. It requires a separate `workloadNamespaces` entry.

Example:

```text
Principal A: visible=[team-a], workload=[team-a]
Principal B: visible=[team-a], workload=[]
```

Both can see `team-a`, but only A can list workload resources there. If both workload sets contain `team-a`, both receive workload access as independent principals.

Sharing a namespace does **not** establish or verify organization isolation. It is evidence only that the operator granted the exact principals access to that namespace. If the principals belong to different organizations, the mapping has no organization or ownership field to prevent the grant. This configuration may be intentional, but it must be treated as a security-sensitive operator decision.

## 7. Existing isolation controls

| Control | Implementation evidence | Status |
|---|---|---|
| Exact issuer/subject identity | OIDC provider and session principal | Implemented |
| Cookie-only API authentication | Authentication middleware and OpenAPI | Implemented |
| Mapping authority | File mapping provider | Implemented |
| Per-request mapping reload | Concrete authorizer load | Implemented |
| Visibility/workload separation | Separate namespace sets and authorizer checks | Implemented |
| Fail-closed malformed mapping | Provider rejects whole document | Implemented |
| Fail-closed unavailable source | Source unreadable returns unavailable | Implemented |
| Namespace response filtering | Candidate intersection with live Namespace list | Implemented |
| Per-page workload reauthorization | Workload handlers call authorizer every request | Implemented |
| Principal/session/cluster/resource cursor binding | Cursor record and resolver checks | Implemented |
| Sanitized authorization errors | Problem Details writer | Implemented |
| Kubernetes DTO allowlists | HTTP DTO structures and Kubernetes mappers | Implemented |

## 8. Identified gaps

1. No formal organization or tenant identifier exists.
2. A user cannot be modeled explicitly as a member of multiple organizations.
3. No namespace ownership or organization-namespace relationship is validated.
4. Mapping validation rejects duplicate principal entries but does not validate cross-organization namespace ownership because no organization field exists.
5. Cursor records have no organization-membership or scope fingerprint.
6. Namespace-list cursors are not implemented, even though OpenAPI reserves `pageToken`.
7. Mapping integrity, file permissions, atomic update, and backup/restore procedure remain operator-operated.
8. Runtime tests do not model overlapping organizations or explicit organization spoofing because that model does not exist.
9. There is no test for namespace ownership uniqueness or shared namespace policy.
10. The local cluster identity is configuration-derived rather than a cryptographically pinned multi-cluster identity.

11. The namespace route is not cursor-paginated. It currently rejects `pageToken` and returns the first filtered limit-sized result set. This is an implemented MVP limitation, not an organization isolation control.

## 9. Must-remain-open decisions

- Whether CLOUDMESH will ever have formal organizations.
- If organizations are introduced, whether the namespace model will remain owner-exclusive or support explicit shared namespaces.
- Whether mapping membership is one-entry-per-principal or an explicit one-entry-per-principal-per-organization structure.
- Whether revocation should be immediate for in-flight requests or require no more than request completion.
- Whether the namespace-list route will become cursor-paginated.
- Whether future cluster support requires a cluster registry and cluster-attested identity.

## 9.1 Mapping integrity findings

The runtime provider rejects malformed YAML, unknown fields, unsupported versions, missing required entries, mismatched issuers, duplicate `(issuer, subject)` entries, invalid namespace names, and duplicate namespace entries within a set. Missing files and read failures fail source authorization as unavailable.

No runtime implementation currently performs atomic file replacement or integrity signing. These controls remain operator responsibilities:

- restrict mapping file read and write permissions;
- write a complete temporary file;
- validate the complete replacement before it becomes active;
- atomically rename or replace the active file;
- never merge or activate partial documents;
- never retain stale grant state after a removed or failed mapping source.

The provider reloads the file for each authorizer call. A valid removal or changed grant is therefore reflected in the next request. A parse, read, permission, or validation failure is not a grant-removal fallback: it fails closed and prevents the Kubernetes adapter call.

## 10. Audit conclusion

The current MVP does not need a formal tenant database or entity. The namespace grant sets can be the isolation boundary as long as operators treat namespace ownership as exclusive, do not use namespace names as organization identifiers by accident, and keep overlap explicit and reviewed. There is no code-supported organization boundary to weaken or bypass today.
