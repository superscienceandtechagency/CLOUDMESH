# CLOUDMESH — Phase 12 Verification Evidence

## Status

Implementation and verification complete for the approved principal-to-namespace MVP boundary.

## 1. Existing controls reused

- Exact validated `(issuer, subject)` principal from server-managed sessions.
- Server-managed YAML mapping loaded and validated for every authorization decision.
- Separate `visibleNamespaces` and `workloadNamespaces` sets.
- Workload authorization before Kubernetes adapter calls.
- Process-local opaque workload cursors bound to principal, session, cluster, resource, namespace, and limit.
- Kubernetes adapter DTO allowlists and distinct application/Kubernetes error contracts.
- Cookie-only API authentication and exactly four protected collection routes.

## 2. Implementation changes

No runtime application code or OpenAPI contract was changed.

The implementation changes are limited to focused automated test coverage and Phase 12 documentation.

## 3. Tests added or updated

### Authorization package

- `TestSharedNamespaceAndMappingRemoval`
  - Verifies separate principals can receive the same namespace grant.
  - Verifies one principal cannot inherit another principal's workload grant.
  - Verifies mapping removal fails closed with `ErrSourceUnavailable`.
- `TestDuplicateNamespaceEntriesRejectSource`
  - Rejects duplicate visible and duplicate workload namespace entries.

### HTTP API package

- `TestSharedNamespaceRequiresIndependentWorkloadGrant`
  - Verifies one principal can use a shared namespace while another only has visibility.
  - Verifies the visibility-only principal cannot call Pods, Deployments, or Services.
- `TestWorkloadCursorCannotCrossPrincipalsOrSessions`
  - Verifies cross-principal and cross-session Pod cursor reuse fails `invalid-page-token`.
- `TestMappingRemovalPreventsWorkloadContinuation`
  - Verifies revoking workload membership prevents continuation and adapter invocation.
  - Verifies deleting the mapping file fails closed and prevents adapter invocation.
- `TestNamespacePageTokenRemainsUnsupported`
  - Verifies namespace `pageToken` remains rejected and does not invoke the namespace adapter.

Existing tests continue to cover exact principal matching, duplicate principal entries, malformed mappings, Kubernetes Forbidden separation, cross-resource cursors, and adapter-call prevention.

## 4. Security requirements verified

- Multiple principals may independently map to the same namespace.
- One principal cannot inherit another principal's workload grant.
- Namespace visibility alone does not grant workload access.
- Pods, Deployments, and Services require explicit workload grants.
- Shared namespace use does not establish organization isolation.
- The exact `(issuer, subject)` remains the identity key.
- Duplicate principals and duplicate namespace entries invalidate policy.
- Missing mappings are ordinary no-access behavior.
- Malformed, removed, and unavailable mappings fail closed.
- Unauthorized requests do not invoke the Kubernetes adapter.
- Workload cursors reject cross-principal and cross-session reuse.
- Cross-resource cursor tests remain intact.
- Continuations revalidate current workload authorization.
- Namespace `pageToken` remains unsupported and the OpenAPI contract remains unchanged.

## 5. Validation commands

| Command | Result |
|---|---|
| `GOTOOLCHAIN=go1.27.4 go test ./...` | PASS |
| `GOTOOLCHAIN=go1.27.4 go test -race ./...` | PASS |
| `GOTOOLCHAIN=go1.27.4 go vet ./...` | PASS |
| `git diff --check` | PASS |
| OpenAPI 3.1.1/route/security Python validation | PASS |

OpenAPI validation confirmed:

- version `3.1.1`;
- exactly `/api/namespaces`, `/api/namespaces/{namespace}/pods`, `/api/namespaces/{namespace}/deployments`, and `/api/namespaces/{namespace}/services`;
- exactly the `sessionCookie` security scheme;
- `sessionCookie` is an apiKey cookie scheme;
- no Bearer, OAuth2, or OIDC API security scheme.

## 6. Configuration integrity

Runtime behavior:

- Missing files and read failures return source unavailable.
- YAML parse and document validation failures invalidate the full source.
- Duplicate principal entries and duplicate namespace entries invalidate the source.
- Invalid issuer and invalid namespace names invalidate the source.
- No stale grant fallback is used after mapping removal or source failure.

Atomic file replacement remains an operator responsibility. The application does not implement or claim atomic update guarantees. The documented safe operator procedure is write a complete temporary file, validate it, restrict permissions, and atomically replace the active file.

## 7. Kubernetes separation

The verification suite confirms application authorization is tested before workload adapter calls. Kubernetes Forbidden remains distinct from application authorization denial. Kubernetes credentials remain server-side and separate from OIDC and session credentials.

No real cluster was deployed or modified, and no Kubernetes RBAC permissions were changed.

## 8. Residual risks and deferred features

Residual risks:

- No formal namespace owner or organization ownership model exists.
- Shared namespaces cannot prove organization separation.
- Exact Kubernetes live-cluster RoleBindings were not deployed or verified in this task.
- Mapping integrity depends partly on restricted operator filesystem permissions and atomic replacement procedure.
- Namespace cursor pagination is absent.

Deferred features:

- Formal tenants or organizations.
- Organization membership or selector.
- Organization-scoped cursors.
- Namespace pagination.
- Multi-cluster support or cluster registry.
- Any mutation, watch, exec, logs, Secret, or detail route.
