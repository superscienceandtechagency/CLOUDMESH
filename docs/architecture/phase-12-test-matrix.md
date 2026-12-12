# CLOUDMESH — Phase 12 Test Matrix

## 1. Authentication and identity

| Case | Expected |
|---|---|
| Missing session cookie | `session-invalid`; no authorizer or adapter call |
| Bearer-only protected request | `session-invalid`; no authorizer or adapter call |
| Expired or revoked session | `session-invalid`; no authorizer or adapter call |
| Valid cookie with exact `(issuer, subject)` | Continue only to route authorization |
| Email/username/display-name used as identity | No authorization; no adapter call |
| Subject from wrong issuer | No authorization; no adapter call |
| Missing or malformed issuer/subject | Authentication/authorization denied before adapter |

## 2. Principal and namespace mapping

| Case | Expected |
|---|---|
| Principal has one namespace | Only that namespace visible/granted as configured |
| Principal has multiple namespaces | Each namespace independently authorized |
| Principal unmapped | Namespace collection empty; workloads denied |
| Visible but no workload grant | Namespace may be visible; workload denied |
| Same namespace mapped to two principals | Each principal is authorized independently; one grant does not imply the other's grant |
| Namespace visible to two principals but workload grant only to one | Visibility can be shared; workload access exists only for the workload-granted principal |
| Namespace visible/workload granted to two principals | Both receive independent workload access |
| Shared namespace across principals with future organization values | Sharing does not establish same-organization identity |
| Workload namespace not visible | Denied; source should reject if this invariant is enforced |
| Namespace belongs to another principal | Workload denied; no existence leak |
| Namespace intentionally shared | Allowed only through explicit grants |
| Namespace accidentally shared across organizations | Future formal model must reject or require explicit shared policy |

## 3. Mapping source failures

| Case | Expected |
|---|---|
| Missing mapping file | `authorization-source-unavailable`; no adapter call |
| Unreadable mapping file | `authorization-source-unavailable`; no adapter call |
| Malformed YAML | `authorization-source-unavailable`; no adapter call |
| Unknown field | Source invalid; no adapter call |
| Duplicate `(issuer, subject)` | Source invalid; no adapter call |
| Duplicate namespace in set | Source invalid; no adapter call |
| Same namespace in different principal entries | Valid shared namespace grant; no cross-principal or organization inference |
| Partial or truncated replacement file | Source invalid/unavailable; no adapter call |
| Mapping file removed after a valid load | Current request fails closed; no stale mapping |
| Invalid issuer | Source invalid; no adapter call |
| Invalid namespace name | Source invalid; no adapter call |
| Mapping revoked or changed between requests | Mapping reload takes effect immediately |
| Source restored after outage | Valid source is reevaluated; no stale fallback |

## 4. Organization model negative tests

These tests apply if formal organization support is implemented.

| Case | Expected |
|---|---|
| User belongs to one organization | Authorized namespaces for that organization |
| User belongs to multiple organizations | Union or active organization follows approved semantic |
| Unknown organization membership | Organization grant denied |
| Organization ID supplied in query/header/body | Rejected or ignored; cannot alter membership |
| Organization ID mismatched to session | Denied |
| Namespace shared across organizations | Allowed only by explicit shared policy |
| Organization namespace overlap ungoverned | Whole source invalid |
| Organization membership revoked | Existing cursor denied on continuation |
| Duplicate organization membership | Whole source invalid |
| Organization source unavailable | Fail closed; no adapter call |

## 5. Workload routes

For Pods, Deployments, and Services:

| Case | Expected |
|---|---|
| Authorized namespace | Adapter called once after authorization |
| Unauthorized namespace | `authorization-denied`; no adapter call |
| Unmapped principal | `authorization-denied`; no adapter call |
| Malformed source | `authorization-source-unavailable`; no adapter call |
| Kubernetes Forbidden after app authorization | `kubernetes-permission-denied` |
| Kubernetes credential rejection | `kubernetes-credentials-rejected` |
| Kubernetes timeout/unavailability | Existing sanitized upstream code |
| Grant revoked between pages | Continuation denied; no adapter call |
| Mapping outage between pages | Source unavailable; no adapter call |

## 6. Namespace visibility

| Case | Expected |
|---|---|
| One visible existing namespace | Only it is returned |
| Multiple visible existing namespaces | Only existing candidates are returned |
| Visible candidate does not exist | Omitted without existence leak |
| No visible candidates | `items: []`, adapter call still after successful source load |
| Mapping outage | `authorization-source-unavailable`; no adapter call |
| Unauthorized namespace input | Generic authorization denial |
| Namespace DTO fields | Only `name` |

## 7. Cursor isolation

| Case | Expected |
|---|---|
| Cursor reused by same request | Success while valid and authorized |
| Cursor reused by another user | `invalid-page-token` |
| Cursor reused by another session | `invalid-page-token` |
| Cursor reused in another cluster | `invalid-page-token` |
| Deployment cursor used for Service | `invalid-page-token` |
| Pod cursor used for Deployment | `invalid-page-token` |
| Namespace cursor used for workload | `invalid-page-token` |
| Cursor used with another namespace | `invalid-page-token` |
| Cursor used with another limit | `invalid-page-token` |
| Cursor used with another organization scope | `invalid-page-token` if organizations exist |
| Expired or tampered cursor | `invalid-page-token` stable code |
| Grant revoked | Authorization denial, not cursor success |
| Mapping scope changed | Cursor scope mismatch or reauthorization failure |

## 8. Query and pagination

| Case | Expected |
|---|---|
| Default limit | 50 |
| Maximum limit | 200 |
| Limit 0 or >200 | `invalid-request` |
| Duplicate limit/pageToken | `invalid-request` |
| Unsupported parameter | `invalid-request` |
| Malformed cursor | `invalid-page-token` |
| Repeated key with conflicting values | Rejected |

## 9. DTO and disclosure

| Case | Expected |
|---|---|
| Pod response | Only allowlisted Pod fields |
| Deployment response | Only allowlisted Deployment fields |
| Service response | Only allowlisted Service fields |
| Namespace response | Only `name` |
| Problem Details | Stable code, sanitized title/detail, no mapping or object data |
| Correlation/log output | Correlation/status/route only; no secrets or subjects |

## 10. OpenAPI and route contract

Every validation run must prove:

- OpenAPI version is `3.1.1`.
- exactly four approved routes exist;
- every protected route declares `sessionCookie`;
- exactly one security scheme exists;
- scheme is type `apiKey`, in `cookie`;
- no Bearer, OAuth2, or OIDC scheme exists;
- no mutation, watch, exec, logs, Secret, or detail route exists.

## 11. Kubernetes boundary

| Case | Expected |
|---|---|
| App unauthorized | Adapter call count remains zero |
| App authorized, Kubernetes Forbidden | Kubernetes permission problem |
| App authorized, Kubernetes unavailable | Cluster-unavailable/upstream problem |
| Namespace list by backend | Filtered before DTO |
| Secret read attempted | No route or adapter method |
| Mutation/watch/exec/log attempted | No route or adapter method |

## 12. Baseline validation

Required commands:

```bash
GOTOOLCHAIN=go1.27.4 go test ./...
GOTOOLCHAIN=go1.27.4 go test -race ./...
GOTOOLCHAIN=go1.27.4 go vet ./...
git diff --check
```

## 13. Added Phase 12 verification coverage

The following named tests provide focused Phase 12 evidence:

- `TestSharedNamespaceAndMappingRemoval`
- `TestDuplicateNamespaceEntriesRejectSource`
- `TestSharedNamespaceRequiresIndependentWorkloadGrant`
- `TestWorkloadCursorCannotCrossPrincipalsOrSessions`
- `TestMappingRemovalPreventsWorkloadContinuation`
- `TestNamespacePageTokenRemainsUnsupported`

Existing suites also provide exact principal matching, duplicate-principal rejection, cross-resource cursor rejection, mapping-failure adapter prevention, and Kubernetes RBAC-denial separation.
