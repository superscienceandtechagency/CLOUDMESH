# CLOUDMESH — Phase 12 Security Gap Review

## Status

Focused follow-up review of the six Phase 12 documents. No runtime code or OpenAPI changes were made.

## 1. Shared namespaces

**Finding:** The current mapping permits the same Kubernetes namespace name in multiple principal entries.

**Resolution:**

- Shared namespaces are permitted as independent operator-managed grants.
- Each principal must have the namespace in its own entry.
- Namespace visibility and workload authorization are separate. Visibility never grants workload access.
- Workload access requires the namespace in `workloadNamespaces`.
- Sharing a namespace does not establish organization membership or organization isolation.
- Namespace names are not organization identifiers.

**Classification:** RESOLVED for documentation. Runtime tests do not currently provide explicit organization-sharing semantics, because no organization entity exists.

## 2. MVP isolation claim

**Finding:** The previous design could be read as implying tenant isolation.

**Resolution:**

- The implemented boundary is exact-principal-to-namespace authorization.
- It is not verified organization-level isolation.
- There is no formal organization entity, namespace owner, membership model, or organization conflict validation.
- The MVP can isolate namespaces by direct mapping grants. It cannot prove that namespaces are exclusive or owner-assigned across organizations.
- Kubernetes RBAC remains independent and must not replace application authorization.

**Classification:** RESOLVED.

## 3. Namespace pagination

**Finding:** `GET /api/namespaces` does not implement namespace cursors.

Repository evidence:

- The namespace handler rejects every nonempty `pageToken`.
- The namespace implementation has no namespace cursor create or resolve path.
- No namespace cursor test is present in the tagged HTTP suite.

**Security implications:**

- No namespace cursor exists to reuse across users or organizations today.
- A namespace `pageToken` is rejected before the adapter call.
- The route can disclose only the first filtered `limit` namespace candidates, and it does not return an unfiltered namespace list.

**Classification:** DOCUMENTED/DEFERRED. Namespace pagination must not be enabled without cursor scope binding and scope reauthorization.

## 4. Mapping integrity

**Finding:** Runtime validation is strict for malformed files, duplicate identity entries, duplicate namespace entries, invalid issuer, invalid namespace names, unknown fields, and source read failures.

**Requirements:**

- `os.ReadFile` failures are authorization-source unavailable.
- Parse or validation failures invalidate the whole document.
- Duplicate `(issuer, subject)` entries invalidate the source.
- Duplicate namespace entries invalidate a set.
- A namespace shared across separate principal entries is permitted as independent grants.
- Operator updates must write a complete file, validate it, restrict permissions, and atomically rename it over the active path.
- The runtime must not merge duplicate entries or silently activate partial policy.
- No last-known-good authorization fallback may survive a failed or removed mapping.

**Classification:** RESOLVED as design requirements. Atomic replacement itself remains an operator procedure without runtime evidence.

## 5. Threat model classification

| Issue | Classification |
|---|---|
| Cross-principal namespace access | RESOLVED for the MVP definition; organization isolation remains unavailable |
| Organization identifier spoofing | DOCUMENTED/DEFERRED; no organization input exists in the current API |
| OIDC identity confusion | RESOLVED by exact `(issuer, subject)` matching and configured issuer validation |
| Duplicate/conflicting mapping entries | RESOLVED in runtime validation |
| Shared namespace ambiguity | DOCUMENTED/DEFERRED; explicit sharing is permitted, organization isolation is not implemented |
| Mapping removal/reconfiguration | RESOLVED in per-request design, subject to verification for live file replacement |
| Source outage | RESOLVED by fail-closed provider behavior |
| Namespace pagination | DOCUMENTED/DEFERRED; no namespace cursor exists |
| Cursor reuse across workload resources | RESOLVED for workload cursors where existing tests cover resource binding |
| Namespace existence disclosure | RESOLVED in namespace filtering design; Kubernetes failure and log sanitization require verification |
| Kubernetes RBAC over-privilege | BLOCKING for production trust claim, but not blocking MVP implementation; exact RBAC remains deployment/operator responsibility |
| Organization/multi-cluster support | DOCUMENTED/DEFERRED; outside the MVP |

## 6. Future organization boundary

Outside the current MVP:

- Organization identity must be server-managed.
- Membership must derive only from exact `(issuer, subject)`.
- The mapping must define organization-to-namespace ownership or explicit sharing.
- Organization membership alone must not grant workload access.
- An active organization selector is not permitted until it is derived and validated server-side.
- Organization scope must be bound to cursors and rematerialized on every continuation.
- Revocation and mapping changes must invalidate current scope immediately at the next authorization check.

## 7. Future multi-cluster boundary

Outside the current MVP:

- Add a stable opaque server-managed cluster ID.
- Pin cluster IDs to credentials and Kubernetes configuration.
- Never accept cluster ID from protected API requests.
- Bind namespace, organization, and workload scope to cluster identity.
- Bind cluster ID and mapping scope into cursors.
- Preserve read-only Kubernetes RBAC and application-level authorization.
- Do not infer cross-cluster namespace identity from namespace names alone.

## 8. Material unresolved decisions

- Whether explicit organization ownership is required by future product scope.
- Whether namespace sharing should be prohibited or represented by organization/shared-policy semantics.
- Whether namespace visibility pagination will be implemented.
- How operator changes are signed or attested; filesystem permissions and atomic updates remain operational controls.
- Exact Kubernetes RBAC permissions and live-cluster RoleBindings.

## 9. Implementation verification update

Focused automated tests now cover shared namespaces, independent principal workload grants, cross-principal/session cursor reuse, mapping removal, source failure, and unsupported namespace `pageToken` input.

The implementation remains unchanged. The added tests verify existing runtime behavior and prevent future regressions.
