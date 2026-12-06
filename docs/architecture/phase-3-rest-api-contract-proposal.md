# CLOUDMESH Phase 3 — REST API Contract

**Status:** FINAL ARCHITECTURE CONTRACT — no application implementation is asserted.
**OpenAPI:** [openapi.yaml](./openapi.yaml) is the machine-readable contract.

This document records owner-approved Phase 3 decisions and the API behavior needed to implement them. It does not claim that authentication, authorization, Kubernetes access, RBAC, or runtime contract validation has been implemented.

## 1. Approved scope and constraints

- Go BFF; REST + OpenAPI; no explicit API version prefix initially.
- One trusted Kubernetes cluster selected only by server-side configuration.
- Exactly four collection routes:
  - `GET /api/namespaces`
  - `GET /api/namespaces/{namespace}/pods`
  - `GET /api/namespaces/{namespace}/deployments`
  - `GET /api/namespaces/{namespace}/services`
- No object-detail route, mutation, watch, exec, logs, or Secret-content access.
- Protected API requests accept only the valid server-managed session cookie `__Host-cloudmesh_session`. OIDC tokens remain server-side; browser JavaScript receives none. Client Bearer tokens do not authenticate.
- Identity key is the exact validated OIDC `(issuer, subject)` pair. Do not substitute email, username, display name, client claims, headers, or request parameters.
- Authentication and applicable application authorization complete before any Kubernetes adapter call.
- Namespace-name visibility and workload authorization are separate.
- RFC 9457 Problem Details is the error representation. Unauthenticated status and `WWW-Authenticate` challenge remain **DEFERRED**.
- Exactly 16 project phases; no production deployment.

Route approval does not approve any unlisted operation or permit implementation beyond the project’s separately authorized phase.

## 2. Identity, mapping, and authorization contract

The server-managed mapping authority is configuration administered by an authorized local operator. The logical mapping is:

`validated (issuer, subject) -> visible namespace candidates + separate workload namespace grants`

The mapping source is authoritative and is checked on every request; authorization decisions are not cached. A mapping read, parse, integrity, or validation failure fails closed and prevents the adapter call. A missing workload grant denies workload access. A principal with no visible namespace candidates receives an empty namespace collection.

For `GET /api/namespaces`, the service obtains the current visible candidate names, lists Namespace resources from the single trusted cluster, intersects by exact name, and exposes only the intersection. Nonexistent candidates are omitted. The unfiltered Kubernetes list is backend-only and must never be serialized. A nonempty namespace mapping does not authorize workload access.

For each workload collection request, the application service checks the authenticated principal’s current workload grant for the requested namespace before the adapter call. A client-supplied path parameter identifies the requested namespace but cannot grant access. Recheck session, cluster access, and current namespace authorization on every page. If a grant is missing, revoked, or cannot be established because configuration is unavailable, do not call the adapter.

The configuration serialization format, integrity mechanism, path/permissions, and atomic operator update procedure remain implementation details. The operator procedure must keep the workload-grant union and Kubernetes namespace RoleBindings consistent. A mapping grant never overrides Kubernetes RBAC.

## 3. Routes and Kubernetes operations

All routes require the session-cookie security scheme described in the OpenAPI document. GET requests have no request body. Success is `200` with `application/json`; failures use sanitized `application/problem+json`. The `default` Problem Details response deliberately does not choose an unauthenticated status or challenge.

| Method and path | Application authorization | Adapter operation | Minimum Kubernetes verb and scope |
|---|---|---|---|
| `GET /api/namespaces` | Valid session; trusted cluster; current namespace-visibility mapping. | `CoreV1().Namespaces().List(ctx, options)`; intersect names with mapping before response. | `list` on cluster-scoped `namespaces`. |
| `GET /api/namespaces/{namespace}/pods` | Valid session; trusted cluster; current workload grant for exact namespace. | `CoreV1().Pods(namespace).List(ctx, options)` | `list` on `pods` in granted namespaces. |
| `GET /api/namespaces/{namespace}/deployments` | Same, with independent current namespace authorization. | `AppsV1().Deployments(namespace).List(ctx, options)` | `list` on `deployments` in granted namespaces. |
| `GET /api/namespaces/{namespace}/services` | Same, with independent current namespace authorization. | `CoreV1().Services(namespace).List(ctx, options)` | `list` on `services` in granted namespaces. |

These are the proposed client-go calls and minimum verbs for the contract. Kubernetes defines `list` as retrieving a collection, distinct from `get` for one object. No object-level `get` is justified solely by these collection routes. The namespace list permission is cluster-scoped and lets the backend observe all Namespace names; the application must filter before returning any result. Workload `list` permissions should be bound only in namespaces in the union of configured workload grants. No wildcard verbs/resources, `watch`, mutation, or Secret permissions are included. The exact RBAC manifests and live authorization behavior are not tested or implemented.

## 4. DTOs and field allowlists

DTO mapping is explicit and occurs before HTTP serialization. Kubernetes types do not cross into handlers or appear in API responses. Required fields are always emitted with the normalization below; there are no nullable fields.

| DTO | Fields | Source and normalization |
|---|---|---|
| `NamespaceSummary` | `name` | `metadata.name`, only after visibility intersection. No labels, annotations, UID, status, or timestamps. |
| `PodSummary` | `name`, `namespace`, `phase`, `readyContainers`, `totalContainers` | Metadata name/namespace; phase is one of `Pending`, `Running`, `Succeeded`, `Failed`, `Unknown`, with absent/unrecognized phase mapped to `Unknown`; container counts include regular `spec.containers` only, and absent status yields zero ready containers. |
| `DeploymentSummary` | `name`, `namespace`, `desiredReplicas`, `readyReplicas`, `availableReplicas`, `updatedReplicas` | Metadata name/namespace; desired replicas defaults to Kubernetes’ value of 1 if omitted; absent status counts normalize to zero. |
| `ServiceSummary` | `name`, `namespace`, `type`, `ports` | Service type is `ClusterIP`, `NodePort`, `LoadBalancer`, `ExternalName`, or `Other`; missing type defaults to `ClusterIP`, unrecognized types map to `Other`; ports is an array, possibly empty. |
| `ServicePortSummary` | required `port`, required `protocol`, optional `name` | Port is 1–65535; protocol is `TCP`, `UDP`, or `SCTP`, with absent protocol defaulted to `TCP`; omit empty port names. Do not include targetPort. |

Explicit exclusions: Secret data or references; environment values; container configuration; Pod templates; selectors; raw conditions/messages; raw labels/annotations; service-account names; node names/IPs; Pod IPs; ClusterIPs; external IPs; load-balancer ingress; NodePorts; kubeconfig, credentials, or raw upstream diagnostics. Add fields only through a separately justified contract change.

## 5. Pagination

- All four collection endpoints accept optional `limit` (default `50`, minimum `1`, maximum `200`) and optional opaque `pageToken`.
- A limit above 200 or an invalid cursor produces an explicit Problem Details error; no silent cap or empty-success fallback.
- Responses contain required `items`; `nextPageToken` is omitted when no further authorized result is available. A valid collection with no items is a successful `200`.
- Cursor lifetime is at most 10 minutes. The initial local design uses a bounded, process-local cursor store keyed by 32 cryptographically random bytes encoded as unpadded base64url (43 characters). Store only continuation state and binding data—not authorization grants. Expired entries are removed; process restart invalidates cursors. The underlying Kubernetes continuation may expire sooner.
- Bind cursor state to the validated principal pair, configured cluster, resource kind, namespace when applicable, effective query, and page size. Namespace-list cursors also bind to the visibility-scope fingerprint.
- Do not log cursor values or upstream Kubernetes continuation tokens.
- Revalidate session and current mapping on every page. If the mapping scope changed, the requested workload grant is absent, or its source is unavailable, do not invoke Kubernetes and do not continue the cursor.
- Workload collection cursors hold the Kubernetes continuation token server-side and pass it to the next client-go `List` call. Kubernetes may reject an expired continuation token before the CLOUDMESH maximum TTL; report an explicit cursor/upstream failure, never an empty success.
- Namespace listing filters the current Namespace list before applying the public page boundary. Continue internally across Kubernetes list pages until the response contains `limit` visible candidates, an additional visible candidate is found, or the upstream list is exhausted. Only issue `nextPageToken` when more *visible* candidates exist; do not reveal whether unauthorized Namespace names remain. The list is recomputed on each page, so cross-page results are not promised to be a snapshot.
- Authorization is evaluated before any page’s adapter operation. A cursor is not a credential and does not restore revoked grants.

## 6. Problem Details and error classifications

Use RFC 9457 `application/problem+json`. Stable `code` values and corresponding `type` URNs are defined in the OpenAPI schema. The `status` member is optional; when present it must equal the actual HTTP status. Clients branch on `code`, not `detail`. Details are sanitized and must not expose tokens, cookies, session identifiers, mapping contents, Kubernetes credentials, raw upstream bodies, internal addresses, certificates, stack traces, or Secret content.

The stable error classes are:

| Code | Meaning |
|---|---|
| `session-invalid` | Missing, invalid, expired, or revoked server session; one generic public class. |
| `session-store-unavailable` | Session could not be verified because the session store failed; fail closed. |
| `authorization-denied` | Application authorization denied, including missing namespace grant. |
| `authorization-source-unavailable` | Current authorization mapping could not be read/validated; fail closed before adapter. |
| `kubernetes-permission-denied` | Kubernetes RBAC denied the backend identity; distinct from application denial. |
| `kubernetes-credentials-rejected` | Backend Kubernetes credentials rejected; never classify as browser-session failure. |
| `upstream-timeout` | A Kubernetes operation exceeded its deadline. |
| `cluster-unavailable` | Trusted cluster dependency unavailable. |
| `invalid-request` | Invalid namespace or query input, including out-of-range limit. |
| `invalid-page-token` | Malformed, expired, scope-mismatched, or upstream-expired cursor. |
| `internal-error` | Unexpected failure, with diagnostics kept internal. |

Operation failures remain explicit; they are never converted to an empty collection. No HTTP status mapping is specified except success `200`; all errors use the OpenAPI `default` response until status decisions are approved. Unauthenticated status and `WWW-Authenticate` are **DEFERRED**. API errors do not redirect to HTML login. Retry behavior, `Retry-After`, and correlation IDs remain **DEFERRED**.

## 7. Component boundaries

Dependency direction:

`HTTP middleware -> HTTP handlers -> application services / authorization policy -> Kubernetes adapter -> domain summaries -> explicit API DTO mapping -> HTTP response / Problem Details translation`

- Middleware validates the server-managed session and supplies a trusted principal derived from the validated ID Token `(issuer, subject)`.
- Handlers parse and validate HTTP route/query input; they do not call client-go.
- Application services enforce cluster and resource-specific authorization before adapter calls.
- The adapter encapsulates client-go and only performs the four approved collection reads.
- The adapter maps raw Kubernetes types into internal domain summaries.
- DTO mapping applies the explicit field allowlists.
- The HTTP boundary translates typed failures into stable, sanitized Problem Details.

No client-controlled cluster or identity input is trusted. UI hiding is not authorization. Backend Kubernetes RBAC is not a substitute for application policy.

## 8. OpenAPI and validation

OpenAPI version is `3.1.1`. The specification is [openapi.yaml](./openapi.yaml). It declares the server-managed cookie as an OpenAPI `apiKey` located in `cookie`, named `__Host-cloudmesh_session`. This documents cookie transport only; it is not an HTTP challenge and does not permit Bearer authentication. Cookie runtime requirements are `Secure`, `HttpOnly`, `SameSite=Lax`, host-only, `Path=/`.

The document includes only the four approved GET routes, success `200`, and a status-neutral `default` Problem Details response. It has no request bodies, OAuth/Bearer schemes, unapproved route, or authentication challenge. Static TypeScript type generation, if later adopted, does not provide runtime response validation.

**Validation evidence is reported with the Phase 3 completion report.** The repository has no OpenAPI tooling or application dependencies. Any available system validator used for this contract is a validation aid, not a project dependency or runtime control. Go/TypeScript code generation is not selected for Phase 3.

The local contract check uses the installed PyYAML 6.0.3 and `jsonschema` 4.19.2 packages against the official OpenAPI 3.1 JSON Schema (2022-10-07). The repository declares Go 1.27.3 and Node.js 24.21.0, but neither `go` nor `node` is available in the inspected environment. Candidate `oapi-codegen` documentation supports OpenAPI 3.0/3.1 and requires Go 1.25+ to build/install; `openapi-typescript` documents OpenAPI 3.0/3.1 support and recommends Node.js 20+. These candidates were not selected, installed, or run. Static TypeScript generation would produce types, not runtime response validation.

## 9. Security verification criteria

Future implementation tests must verify:

- Invalid OIDC issuer/subject/signature/audience/time/nonce cannot create a principal or session; identity remains exact `(issuer, subject)`.
- Missing/revoked grants, mapping-source outage, session-store outage, and invalid sessions fail closed with no adapter call.
- Each workload route authorizes the exact requested namespace before its adapter operation.
- Every pagination request performs fresh session and mapping checks; a revoked grant or changed namespace visibility scope blocks continuation.
- Namespace output is the mapping/existence intersection; no unauthorized names or counts are disclosed through page tokens.
- Only the documented DTO allowlists serialize; no raw Kubernetes object, Secret/configuration field, or disallowed topology appears.
- Kubernetes RBAC denial and backend credential rejection remain distinct from application/session failures.
- Errors use `application/problem+json`, stable codes, sanitized details, and never successful empty responses for failures.
- Browser JavaScript receives no OIDC token; API errors never redirect to HTML login.
- No extra routes, watches, mutations, exec, logs, or Secret access exist.

No runtime tests are claimed as run; no application implementation or test harness exists in the inspected repository.
