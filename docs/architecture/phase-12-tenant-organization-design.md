# CLOUDMESH — Phase 12 Tenant / Organization Boundary Design

## Status

Implementation-ready design. No runtime code is changed by this document.

## 1. Objective

Define the safest tenant/organization boundary consistent with the single-cluster MVP and prevent organization identifiers, namespaces, cursors, or configuration mistakes from crossing scopes.

## 2. Recommended MVP model

### Decision

Do not add a tenant database, active-organization API parameter, or organization selector to the current MVP. Use the following direct model:

```text
Exact (issuer, subject)
  -> visible namespace set
  -> workload namespace set
  -> server-configured cluster identity
```

Treat every namespace grant as an operator-authorized, explicit scope. Namespace visibility and workload authorization remain separate.

### Why this is sufficient

- The approved MVP has one trusted cluster.
- The existing mapping is already keyed to an exact OIDC identity.
- Kubernetes namespaces provide one resource namespace boundary.
- There is no existing organization user flow or organization UI.
- No database or policy engine is needed.
- Adding organization IDs to requests would create spoofing and cross-context risks without a demonstrated need.

### Enforced operator invariant

For the MVP, each workload namespace must have one clear organizational owner. If a namespace is intentionally shared, share it only by explicitly granting the exact same namespace to both principals or their future organization membership. Namespace names must never be assumed to encode ownership.

This invariant is operational and must be represented in mapping review and tests. It is not satisfied merely by the absence of a duplicate grant.

### 2.1 Shared namespace authorization

The MVP permits one Kubernetes namespace to appear in the namespace sets of multiple principals. This is an explicit principal-to-principal grant list, not an organization membership or a tenant boundary.

For each request:

1. Resolve the exact principal.
2. Load that principal's entry.
3. For namespace visibility, require exact membership in `visibleNamespaces`.
4. For workload access, require exact membership in `workloadNamespaces` and require the namespace to pass visibility validation.
5. Return no grant implication between principals. Seeing one namespace for one principal does not create access for another principal.

Namespace sharing has no inherited relationship: a grant to principal A does not grant principal B access. Both principals must have independently configured entries. Namespace sharing also does not prove that principals belong to the same organization.

## 3. Organization model for future expansion

Formal organizations are deferred. If a later product requirement requires them, add an organization layer around the existing principal mapping without using client input:

```yaml
version: 2
entries:
  - issuer: "..."
    subject: "..."
    organizations:
      - organizationId: "org-a"
        visibleNamespaces: ["team-a"]
        workloadNamespaces: ["team-a"]
```

The suggested relationship is:

```text
(issuer, subject) -> organization memberships
organization membership -> namespace grants
namespace grant -> cluster + namespace
```

The organization ID is server-managed, opaque, unique within the mapping source, and never accepted from the browser.

Before implementing version 2:

- Migrate the version 1 model into explicit organization memberships.
- Add an organization ownership registry or validated namespace-owner table if overlap is permitted.
- Decide whether union-of-memberships or one active membership is the authorization semantic.
- Add organization scope to cursors and session context if one active membership is selected.
- Keep at least one server-configured cluster and no client-selected cluster.

## 4. Identity-to-membership relationship

Organization membership belongs to the exact `(issuer, subject)` pair.

The application must not derive membership from:

- email
- username
- display name
- Keycloak roles
- organization ID in a request
- cookie contents
- namespace name

The issuer and subject must be exact and already validated before mapping lookup.

## 5. Organization-to-namespace relationship

Two namespace policies are possible:

### Recommended MVP: namespace as direct principal grant

```text
(issuer, subject) -> namespace sets
```

The operator owns the namespace assignment and may grant it to zero or more principals.

### Future organizations: explicit membership grant

```text
(issuer, subject) -> organization -> namespace sets
```

One namespace grant must be checked against both organization membership and namespace authorization. An organization membership alone must not grant Kubernetes access.

If organization names or IDs are user-controllable in any future route, the server must map them to server-side memberships and reject unknown or mismatched values.

## 6. Request authorization flow

```mermaid
flowchart TD
  A[HTTP protected request] --> B[Reject Authorization header]
  B --> C[Resolve opaque session cookie]
  C --> D[Validate principal and session]
  D --> E[Validate route, namespace, query, cursor]
  E --> F[Load and validate current mapping]
  F --> G{Identity grant valid?}
  G -->|No| H[Authorization denied]
  G -->|Yes| I[Verify namespace visibility/workload grant]
  I --> J{Grant valid?}
  J -->|No| H
  J -->|Yes| K[Verify configured cluster context]
  K --> L[Call Kubernetes adapter]
  L --> M[Allowlist DTO fields]
  M --> N[Return collection]
```

Namespace discovery additionally filters Kubernetes Namespace results against visible candidates before constructing any response.

## 7. No active organization selector

CLOUDMESH must not accept an organization ID as a query parameter, path segment, header, or body field. The active scope is implicit for MVP:

- session principal;
- principal's namespace sets;
- server-configured cluster.

An active-organization selector may be reconsidered only after organization membership and namespace ownership have been designed and tested. It must be represented server-side and validated against membership; it must never be a direct authorization credential.

## 8. Multiple organizations

The MVP has no formal multiple-organization behavior.

If organization support is introduced, the preferred initial behavior is:

- derive the union of namespace grants across current memberships;
- require every namespace result to be authorized by at least one membership;
- avoid exposing organization labels in the public API unless explicitly required;
- never infer membership from namespace overlap;
- include a membership-scope fingerprint in cursor records.

An active organization may be selected later only when product requirements demonstrate that union semantics are insufficient.

## 9. Namespace existence disclosure

Namespace discovery must:

1. Load and validate mapping.
2. Obtain the principal's visible candidate set.
3. Call cluster namespace listing only after authorization succeeds.
4. Intersect live namespace names with candidates.
5. Return only matching names.

It must not return unauthorized candidate names, total namespace counts, Kubernetes API errors, or mapping contents. Workload authorization errors must remain generic and must not reveal namespace existence.

## 10. Pagination and cursor isolation

For each cursor, the server should bind:

- exact principal issuer;
- exact principal subject;
- session ID;
- configured cluster ID;
- resource kind;
- namespace;
- effective query;
- limit;
- organization/membership scope version, if organizations are later introduced;
- authorization/mapping scope fingerprint, if one is introduced.

The cursor may contain only an opaque random server key. Kubernetes continuation tokens stay server-side.

Every continuation must re-run:

- session validation;
- principal validation;
- mapping load and validation;
- namespace authorization;
- cursor scope matching;
- cluster context validation.

No cursor may grant authorization. Cross-user, cross-session, cross-cluster, cross-resource, cross-namespace, and cross-scope reuse must fail `invalid-page-token`.

For namespace pagination, the cursor must also bind the complete visibility-scope fingerprint and ensure that live namespace filtering is reapplied.

### Namespace pagination gap

The current implementation does not implement namespace cursor pagination. `GET /api/namespaces` accepts `limit` but rejects any `pageToken` as not implemented. This is not a cross-user cursor gap today because no namespace cursor is issued or stored. The OpenAPI pageToken description remains unchanged and must not be interpreted as implemented namespace continuation. If namespace pagination is added later, it must use the scope fingerprint requirements above and must not change the route or security scheme.

## 11. Revocation behavior

Membership revocation or namespace grant removal takes effect on the next request because mapping is loaded fresh.

Required behavior:

- new requests deny or stop at the grant;
- an existing cursor fails when scope or grant is rechecked;
- an authorization outage denies rather than using stale grants;
- an unmapped principal gets no access;
- existing sessions remain authenticated but lose authorization if revocation is mapping-only;
- full session revocation denies both authentication and authorization.

No cache of grants or organization membership may survive a mapping update.

## 12. Malformed and unavailable mappings

Fail-close rules:

| State | Behavior |
|---|---|
| Missing entry | Valid source, no grant, empty namespace response or workload denial |
| Missing file/read error | `authorization-source-unavailable`, no adapter call |
| YAML/JSON parse error | `authorization-source-unavailable`, no adapter call |
| Unknown field | Invalid source; no adapter call |
| Duplicate identity | Invalid source; no adapter call |
| Duplicate namespace | Invalid source; no adapter call |
| Invalid namespace name | Invalid source; no adapter call |
| Workload namespace absent from visibility set | Invalid workload policy or deny; recommended whole-source validation |
| Authorization-source outage | Deny; no adapter call |

Duplicate entries must invalidate the whole source rather than merge or choose one.

## 13. Configuration tampering

Operator-controlled file protections should include:

- restricted file path and permissions;
- atomic replacement;
- whole-document validation before activation;
- environment-independent policy authority;
- no application or browser write endpoint;
- change review and audit logging;
- no mapping contents in logs or Problem Details.

The runtime must never silently fall back to the previous mapping after a malformed or unreadable update.

## 14. Kubernetes RBAC

Application authorization does not imply Kubernetes permission. The adapter credentials must use the minimum required read-only permissions for the approved routes.

The backend must treat Kubernetes Forbidden as:

- `kubernetes-permission-denied`

and not expose it as an application authorization decision. Kubernetes credential rejection, timeout, unavailable cluster, and unexpected errors remain distinct.

## 15. Future multi-cluster safeguards

Before clusters are added:

- assign a stable opaque server-managed cluster ID;
- pin each ID to a configured credential source and kubeconfig/identity;
- bind organization, namespace, and cursor scope to cluster ID;
- never accept cluster ID from a client;
- validate cluster-scoped namespace and workload resources independently;
- reject ambiguous namespace names across cluster IDs;
- define cluster membership in the mapping or separate server-managed source;
- retain Kubernetes RBAC independence and per-request authorization.
