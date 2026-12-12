# CLOUDMESH — Phase 12 Threat Model

## Scope

This model covers the current principal-to-namespace MVP and deferred organization and multi-cluster designs. A tenant or organization boundary is not claimed as implemented.

## T1. Shared namespace access across principals

- **Threat scenario:** The same namespace is mapped to principals that are intended to represent different organizations or access contexts.
- **Security impact:** Application authorization is granted to each independently mapped principal, so a namespace grant can be reused across organizational assumptions.
- **Existing control:** Workload access requires that namespace in the principal's exact `workloadNamespaces` set; visibility and workload are separate.
- **Residual risk:** The system has no organization owner or membership model and cannot detect whether shared access is unauthorized.
- **Required verification:** Test two principals with shared visibility and workload; test one with visibility only; test one with no grant. Confirm adapter calls occur only for explicit workload grants.
- **Status:** **DOCUMENTED/DEFERRED**. Shared namespace access is permitted in the MVP. Organization isolation is not implemented.

## T2. Cross-organization namespace/workload access

- **Threat scenario:** A principal requests a namespace or workload resource owned or used by another organization.
- **Security impact:** Without formal organization ownership, CLOUDMESH cannot prove that the namespace belongs to only one organization.
- **Existing control:** Exact principal mapping and separate workload grant checks prevent access absent an explicit grant.
- **Residual risk:** Accidental or malicious operator sharing is not detectable.
- **Required verification:** Negative tests for unmapped namespaces and missing workload grants on Pods, Deployments, and Services; verify zero adapter calls.
- **Status:** **BLOCKING** only if CLOUDMESH is claimed to provide organization-level isolation. The MVP does not make that claim.

## T3. Organization identifier spoofing

- **Threat scenario:** A future organization, tenant, or cluster ID is supplied by query, header, path, or body.
- **Security impact:** Client-selected scope could cross or replace a server-side authorization decision.
- **Existing control:** The current API has no organization or cluster input and rejects protected Authorization headers.
- **Residual risk:** Future route additions could reintroduce this risk.
- **Required verification:** Unsupported organization/cluster fields must be rejected or ignored and cannot alter grants or selected cluster state.
- **Status:** **DOCUMENTED/DEFERRED** for the MVP; no current implementation is exposed.

## T4. OIDC identity confusion

- **Threat scenario:** Email, username, display name, issuer, or subject is substituted or mismatched to reuse a mapping.
- **Security impact:** Authorization could attach to a different account or provider identity.
- **Existing control:** Exact validated `(issuer, subject)` matching; profile claims are excluded; issuer is pinned.
- **Residual risk:** An operator can misconfigure subject values or issuer mappings; malformed source validation catches issuer mismatch.
- **Required verification:** Wrong issuer, wrong subject, missing subject, same email/different subject, duplicate subject across issuers, and lookalike values.
- **Status:** **RESOLVED** for the current identity model.

## T5. Duplicate or conflicting mapping entries

- **Threat scenario:** Duplicate principals or duplicate namespace entries are merged, and one entry overrides or broadens another.
- **Security impact:** Privileges could become nondeterministic or exceed the operator's intended policy.
- **Existing control:** The provider rejects duplicate `(issuer, subject)` entries and duplicate namespaces within each set. Unknown fields and malformed values reject the document.
- **Residual risk:** Future organization fields, ownership records, or namespace overlap rules need their own validation.
- **Required verification:** Duplicate principal, duplicate visible namespace, duplicate workload namespace, mixed valid/invalid entries, unknown fields, and workload namespace outside visibility.
- **Status:** **RESOLVED** for existing v1 fields.

## T6. Stale authorization after grant removal

- **Threat scenario:** A namespace grant or membership is removed while sessions or cursors remain active.
- **Security impact:** A removed grant could continue to authorize data access.
- **Existing control:** The authorizer reloads and validates mapping for every protected workload request and continuation; workload cursors are not authorization credentials.
- **Residual risk:** Namespace route continuation is absent; a future namespace cursor must reapply scope. Existing in-flight Kubernetes calls cannot be revoked mid-request.
- **Required verification:** Remove a workload grant between pages, remove visibility, fail the source, and reuse the old cursor. Verify no adapter call.
- **Status:** **RESOLVED** for workload pages under the implemented design; namespace pagination is **DOCUMENTED/DEFERRED**.

## T7. Configuration-source outage or partial replacement

- **Threat scenario:** The mapping file is unreadable, invalid, truncated, or being replaced.
- **Security impact:** A stale, partial, or empty mapping could inadvertently grant or retain access.
- **Existing control:** Read, parse, and validation failures return unavailable/invalid source and prevent adapter calls. The provider reads the complete file and does not merge malformed entries.
- **Residual risk:** No runtime atomic-write helper or cryptographic integrity attestation exists; operator filesystem procedure is not enforced by the application.
- **Required verification:** Missing file, permission denied, cancellation, malformed YAML, partial/truncated file, unknown field, duplicate entry, invalid issuer/namespace, and restore of a valid file.
- **Status:** **BLOCKING** if atomic operator procedure or file permissions cannot be enforced; otherwise **RESOLVED** by fail-closed runtime behavior.

## T8. Cursor reuse across principals, sessions, organizations, or resources

- **Threat scenario:** An issued continuation token is reused by another principal, session, namespace, resource, organization, cluster, or limit.
- **Security impact:** The cursor could expose or continue a protected Kubernetes result page outside its scope.
- **Existing control:** Workload cursor records bind principal, session, cluster, resource, namespace, and limit. Opaque values remain server-side. Cross-resource and mismatch tests exist.
- **Residual risk:** No organization or membership-generation field exists. Namespace cursors do not exist.
- **Required verification:** Cross-user, cross-session, cross-cluster, cross-resource, cross-namespace, cross-limit, expired/tampered cursor, and revocation-between-pages tests.
- **Status:** **RESOLVED** for existing workload cursors; organization and namespace cursor requirements are **DOCUMENTED/DEFERRED**.

## T9. Namespace existence disclosure

- **Threat scenario:** A list or error reveals that an unauthorized namespace exists.
- **Security impact:** Attackers could enumerate cluster topology or confirm namespace names.
- **Existing control:** Namespace discovery intersects the principal's visible candidates with live Kubernetes names and omits other results. Workload denials use sanitized authorization problems.
- **Residual risk:** Kubernetes or internal failures must remain sanitized. Candidate names and namespace lists must not enter logs or cursors.
- **Required verification:** Existing, nonexistent, and unauthorized candidate names; Kubernetes Forbidden/unavailable; DTO field leakage; log/message review.
- **Status:** **RESOLVED** for current namespace filtering design; verification is required.

## T10. Configuration and namespace tampering

- **Threat scenario:** An operator or compromised process writes broad namespace grants or changes issuer/subject entries.
- **Security impact:** Application authorization could be expanded to protected resources.
- **Existing control:** Exact issuer validation, strict namespace names, unknown-field rejection, read-only application mapping surface, and fail-close.
- **Residual risk:** There is no cryptographic source signature or application-managed integrity mechanism.
- **Required verification:** Permission failure, unknown fields, invalid issuer, invalid namespace, duplicate entries, workload namespace outside visibility, and atomic replacement.
- **Status:** **DOCUMENTED/DEFERRED** integrity is operator-enforced; not blocking the MVP if restricted deployment and review are documented, but blocking any claim of tamper-resistant authorization.

## T11. Kubernetes RBAC exceeding application authorization

- **Threat scenario:** Backend Kubernetes credentials can read broader namespaces or operations than application authorization permits.
- **Security impact:** A handler or future adapter bypass could expose resources or mutate/execute/log/secret data.
- **Existing control:** Application authorization precedes adapter calls; the adapter exposes only approved read collection methods and HTTP DTOs are allowlisted.
- **Residual risk:** Exact live-cluster RoleBindings and credential scope are deployment-dependent and not proved by unit tests.
- **Required verification:** Kubernetes Forbidden tests and live-cluster negative tests for unauthorized namespaces, Secrets, mutations, watch, exec, logs, and other route surfaces.
- **Status:** **BLOCKING** for a claim of least-privilege Kubernetes isolation; **DOCUMENTED/DEFERRED** for runtime MVP behavior.

## T12. DTO, error, and log leakage

- **Threat scenario:** Raw Kubernetes objects, mapping values, sessions, subjects, or upstream diagnostics appear in HTTP or logs.
- **Security impact:** Sensitive topology or authorization data could be disclosed.
- **Existing control:** Explicit Pod, Deployment, Service, and Namespace DTOs; RFC 9457 Problem Details; route/status/correlation logging.
- **Residual risk:** New fields or future organization identifiers can accidentally cross boundaries.
- **Required verification:** DTO suites for excluded fields and Problem/log payload review for subjects, namespace counts, raw objects, tokens, and internal details.
- **Status:** **RESOLVED** for existing DTO surfaces with continued verification.

## T13. Namespace shared by organizations

- **Threat scenario:** Multiple organizations deliberately or accidentally use the same namespace, so workload access is interpreted as organization isolation.
- **Security impact:** A shared namespace cannot be attributed to one organization and may enable cross-organization assumptions.
- **Existing control:** Multiple principals may independently share the exact namespace. Visibility and workload lists are explicit.
- **Residual risk:** The model cannot validate organization ownership or represent an explicit shared-namespace policy.
- **Required verification:** Two-principal shared visibility; shared workload grant; visibility-only sharing; organization-spoof field attempt.
- **Status:** **DOCUMENTED/DEFERRED**. Sharing is permitted but does not establish organization isolation.

## T14. Future multi-cluster namespace confusion

- **Threat scenario:** The same namespace name refers to different resources across clusters.
- **Security impact:** Cursors or namespace grants could cross cluster boundaries.
- **Existing control:** One server-configured cluster ID is the MVP context. Cursors bind it.
- **Residual risk:** Future clusters have no registry, cluster membership mapping, or per-cluster namespace ownership model.
- **Required verification:** Cross-cluster cursor, cluster credential mismatch, same-name namespace in two clusters, organization-to-cluster mismatch, and client-selected cluster field.
- **Status:** **DOCUMENTED/DEFERRED** outside the MVP.

## Summary status

The current implementation provides principal-to-namespace authorization and fail-closed mapping behavior, not organization-level isolation. Organization and multi-cluster support remain outside the MVP. Shared namespace grants are permitted only as explicit independent principal grants.
