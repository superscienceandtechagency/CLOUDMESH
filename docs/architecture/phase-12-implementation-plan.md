# CLOUDMESH — Phase 12 Implementation Plan

## Status

Design phase. This plan describes implementation tasks for a later implementation session; it makes no runtime code changes in this audit.

## 1. Goal

If organization support becomes a requirement, implement the smallest server-managed model that preserves exact `(issuer, subject)` identity, fail-closed authorization, and the four-route API contract.

The MVP recommendation remains no formal organization entity.

## 2. Implementation sequence

### Task 1: Decide and document MVP scope

**Files:** add or update architecture ADR and mapping documentation.

Steps:

1. Record whether namespace grants are exclusive or intentionally shared.
2. Record that no organization parameter is accepted.
3. Record that namespace name is not organization identity.
4. Keep version 1 mapping format for the MVP.

Verification:

- Architecture review confirms no API or database organization entity is introduced.
- OpenAPI remains unchanged.

### Task 2: Add mapping invariants

**Files:** `backend/internal/authz/mapping.go`, `backend/internal/authz/mapping_test.go`.

Steps:

1. Preserve exact identity, issuer, subject, namespace set validation, and duplicate rejection.
2. Add optional validation that every workload namespace is in the visible namespace set if that invariant is accepted.
3. Add an explicit namespace-ownership policy only if the formal organization model is selected.
4. Keep source-load behavior fresh and fail-closed.

Verification:

- Valid mapping reload passes.
- Malformed, duplicate, missing, and mismatched source fails.
- Workload namespace cannot imply visibility unless visibility and workload policy require it.
- Shared namespace and duplicate namespace tests prove independent principal grants.
- Mapping removal and source outage between pages deny without stale fallback.

Atomic replacement procedure:

1. Operator writes a complete file to a temporary path in the same directory.
2. Operator validates `version`, known fields, exact issuer, duplicate principals, duplicate namespaces, and DNS-1123 namespace names.
3. Operator restricts file permissions and atomically renames the complete file to the active path.
4. The provider reloads and validates the active file before every authorization decision.
5. Any read, parse, permission, validation, or replace failure leaves no partial or stale authorization active.

The implementation must not create a last-known-good fallback after an invalid or unreadable update. The application runtime must not write mapping files.

### Task 3: Introduce organization context only as internal state

**Files:** mapping types, authorizer interface, HTTP context types, cursor record.

Steps:

1. Do not change public routes or query parameters.
2. If formal organizations are selected, add organization memberships to server-managed mapping.
3. Derive membership only from exact principal matching.
4. Store an internal membership/scope fingerprint alongside authorization decisions.
5. Do not place organization names or IDs in cookies or request bodies.

Verification:

- Multiple memberships can be represented.
- Unknown organization membership denies.
- Client organization fields are rejected or ignored and cannot grant access.

### Task 4: Rework authorization without weakening per-request checks

**Files:** `backend/internal/authz`, workload and namespace HTTP handlers.

Steps:

1. Preserve session resolution before authorizer.
2. Load and validate the complete mapping before any adapter call.
3. Check membership, organization-to-namespace grant, and workload grant where organizations exist.
4. Use namespace grants union semantics unless an active organization is separately approved.
5. Keep mapping no-entry behavior distinct from source failure.

Verification:

- Positive, negative, malformed, unavailable, revoked, and overlap tests pass.
- Every denial leaves adapter call count unchanged.

### Task 5: Bind cursor scope to authorization scope

**Files:** `backend/internal/httpapi/cursor.go`, workload handlers, namespace pagination implementation if introduced.

Steps:

1. Add organization/membership scope fingerprint only for formal organization support.
2. Bind principal, session, cluster, resource, namespace, effective query, limit, and scope.
3. Reauthorize before resolving continuation.
4. Reject cursor mismatch as `invalid-page-token`.
5. Keep Kubernetes continuation tokens server-side.

Verification:

- Cross-organization, cross-session, cross-principal, cross-resource, cross-namespace, cross-limit, and cross-cluster reuse fails.
- Revocation between pages fails.

### Task 6: Add namespace pagination binding if enabled

**Files:** namespace handler and cursor store.

Steps:

1. Replace the current not-implemented pageToken behavior only if pagination is required.
This task is deferred; the current namespace route must continue to reject `pageToken` and must not be changed as part of MVP implementation.
2. Bind the visibility-scope fingerprint.
3. Filter Kubernetes Namespace results before public pagination boundary.
4. Reapply mapping and visibility on every page.

Verification:

- Unauthorized and nonexistent namespaces never appear.
- Visibility revocation invalidates the continuation.
- Namespace cursor cannot be reused in workload routes or vice versa.

### Task 7: Add threat regression tests

**Files:** `backend/internal/authz/mapping_test.go`, `backend/internal/httpapi/server_test.go`, Kubernetes adapter tests.

Steps:

1. Add overlapping namespace, duplicate organization, missing membership, organization spoof, and cursor-scope tests.
2. Add source outage and revocation-between-pages tests.
3. Assert no adapter calls on authorization failures.
4. Assert explicit DTO and sanitized Problem Details behavior.

Verification:

- The test matrix in this Phase is fully green.

### Task 8: Validate contracts and baseline

Run:

- `GOTOOLCHAIN=go1.27.4 go test ./...`
- `GOTOOLCHAIN=go1.27.4 go test -race ./...`
- `GOTOOLCHAIN=go1.27.4 go vet ./...`
- `git diff --check`

Validate:

- OpenAPI 3.1.1.
- exactly four approved routes.
- cookie-only `sessionCookie`.
- no Bearer/OAuth2/OIDC API security scheme.
- no mutation, watch, exec, logs, Secret, or detail routes.

## 3. Future cluster work

Do not begin cluster support from this plan. When needed:

- add stable server-managed cluster IDs;
- bind cluster ID and credentials to authorizer and cursor records;
- explicitly validate organization-to-cluster and namespace-to-cluster policy;
- retain zero client cluster selection.
