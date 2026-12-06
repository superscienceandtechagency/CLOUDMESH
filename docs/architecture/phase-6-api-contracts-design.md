# CLOUDMESH — Phase 6 API Contracts Design

## Status

Design-only specification for Phase 6. This document does not implement runtime HTTP handlers, database access, or Kubernetes integration.

## 1. Context and scope

Phase 6 defines the API contract and data foundation needed to support the approved CLOUDMESH MVP. The scope is intentionally narrow and remains consistent with the Phase 1 architecture, Phase 3 REST API contract, Phase 4 OIDC design, and Phase 5 authorization design.

This Phase 6 design preserves the following approved constraints:

- React + TypeScript + Vite frontend
- Go BFF backend
- direct Kubernetes access through the backend and `client-go`
- OIDC Authorization Code Flow with PKCE `S256`
- opaque server-managed session cookie
- exact validated `(issuer, subject)` identity
- server-managed namespace authorization mapping as the authoritative application authorization source
- no role-based authorization for the MVP
- single trusted local Kubernetes cluster
- read-only MVP
- four approved GET routes only
- OpenAPI 3.1.1
- RFC 9457 Problem Details
- no public or production deployment

## 2. Objective

The API design goal is to finalize the contract boundary and provide the data foundation required for later implementation phases without changing the approved user-facing surface or the architectural boundaries already approved.

The contract must:

- remain stable and backwards compatible with the approved API scope
- specify validation and error semantics precisely
- keep the Kubernetes adapter boundary separate from the HTTP contract
- keep metadata persistence limited to justified information only
- preserve the distinction between namespace visibility and workload authorization
- keep pagination and error handling consistent across all routes

## 3. Existing approved API contract

The approved routes remain exactly:

1. `GET /api/namespaces`
2. `GET /api/namespaces/{namespace}/pods`
3. `GET /api/namespaces/{namespace}/deployments`
4. `GET /api/namespaces/{namespace}/services`

These routes remain the only collection routes in scope. No new HTTP route is introduced as part of this design.

## 4. Contract decisions

### 4.1 Route behavior

Each route retains the following semantics:

- authenticated session required
- exact validated principal required
- current application authorization revalidated per request
- current mapping state checked per request and per page
- adapter call occurs only after authorization succeeds
- sanitized RFC 9457 Problem Details for all failures

### 4.2 Response envelope

Each collection response uses this shape:

```json
{
  "items": [
    { "...": "..." }
  ],
  "nextPageToken": "opaque-token"
}
```

The `nextPageToken` field is optional and present only when there is another page. `items` is always present and may be empty.

### 4.3 Pagination contract

Pagination remains:

- default limit: 50
- maximum limit: 200
- `pageToken` is opaque
- cursor expires after 10 minutes
- cursor not treated as an authentication or authorization credential
- all page requests revalidate authentication and authorization
- invalid or expired cursor does not produce a silent success with an empty list

### 4.4 Authentication and security scheme

The OpenAPI contract remains cookie-only for protected API access. The documentation should clearly state:

- the protected API uses the opaque `__Host-cloudmesh_session` cookie
- OIDC tokens and bearer tokens do not authenticate protected API routes
- browser JavaScript never receives access tokens or refresh tokens
- no API-level OAuth2 or HTTP Bearer security scheme is introduced

## 5. Request validation design

The Phase 6 validation design is implementation-ready and follows Go-friendly patterns without requiring a runtime implementation in this repository.

### 5.1 Validation layers

Validation should occur in layers:

1. HTTP transport validation
2. route parameter validation
3. pagination validation
4. authorization validation
5. upstream-domain validation

This separates transport correctness from authorization correctness.

### 5.2 Allowed parameter patterns

- `namespace` must be a valid Kubernetes namespace name
- `limit` must be an integer in the inclusive range `[1, 200]`
- `pageToken` must be a valid opaque server-generated string with the approved length and format
- unsupported or duplicate query parameters are rejected consistently
- malformed encodings and invalid UTF-8 inputs are rejected with sanitized validation errors

### 5.3 Validation rules

The backend should reject inputs that:

- fail required parameter checks
- exceed the permitted size limits
- use unsupported parameter names
- contain duplicate conflicting query parameters
- violate the approved namespace pattern
- are unparseable or malformed

Validation errors use the approved RFC 9457 Problem Details response. Validation failures are distinct from authentication and authorization failures.

### 5.4 Sensitive input handling

Validation must not log:

- cookies
- tokens
- Kubeconfig values
- namespace grants
- raw mapping payloads
- raw upstream Kubernetes errors

## 6. Response and error contract

The API retains the following error semantics:

- authentication failure: sanitized denial
- authorization failure: sanitized denial
- validation failure: structured Problem Details with input context only as allowed by the contract
- upstream Kubernetes failure: sanitized failure without raw backend diagnostics
- database failure: sanitized failure without exposing connection or query details

The standard response format remains `application/problem+json` for failures.

## 7. Route-specific behavior

### 7.1 `GET /api/namespaces`

Purpose:

- return only the intersection of:
  - server-managed visible namespace candidates for the current principal
  - actual existing namespaces in the trusted Kubernetes cluster

Constraints:

- no workload grant implied by namespace visibility
- no raw Kubernetes namespace list exposure
- empty result permitted when no visible namespaces exist

### 7.2 `GET /api/namespaces/{namespace}/pods`

Purpose:

- return Pods for an authorized namespace only

Constraints:

- namespace authorization checked before adapter call
- no raw object dump
- no Secret or sensitive field exposure
- no `watch` or other disallowed operations

### 7.3 `GET /api/namespaces/{namespace}/deployments`

Purpose:

- return Deployments for an authorized namespace only

Constraints:

- same as Pods
- allowlisted DTO only
- no raw Kubernetes object leakage

### 7.4 `GET /api/namespaces/{namespace}/services`

Purpose:

- return Services for an authorized namespace only

Constraints:

- same authorization and DTO rules
- no Secret or credential exposure
- no raw cluster-private metadata

## 8. OpenAPI maintainability

The design keeps OpenAPI as the single source of truth for the machine-readable API contract. Maintainability should include:

- strict schema validation for all route parameters and responses
- a minimal number of schemas and shared component definitions
- consistent naming conventions for DTOs and collections
- explicit documentation of `default` and `Problem` responses
- no silent relaxation of authentication or authorization semantics

The existing OpenAPI file remains the canonical contract for the approved routes. This Phase 6 design does not add routes or alter authentication semantics.

## 9. Alternatives considered

### Option A: Add a versioned route prefix

Rejected because the current approved architecture explicitly preserves no explicit API version prefix for the MVP.

### Option B: Introduce a bearer-token security scheme for the API

Rejected because the approved design requires cookie-only protected API authentication and server-side OIDC tokens.

### Option C: Expand the route list with detail routes or admin endpoints

Rejected because additional routes are not approved and would expand scope beyond the established phase boundaries.

### Option D: Use raw Kubernetes objects in API responses

Rejected because the contract requires explicit allowlisting and the exclusion of raw sensitive data.

## 10. Risks and deferred decisions

The following are outside this Phase 6 scope and remain deferred unless explicitly approved elsewhere:

- final session-store implementation choice
- exact Keycloak runtime configuration details
- exact Kubernetes RBAC manifest details beyond the approved minimal read-only policy
- final audit/retention design for metadata
- exact local configuration location for server-managed mapping management
- production deployment posture

## 11. Traceability to previous phases

- Phase 1: architecture and security boundary
- Phase 3: API contract and route approval
- Phase 4: OIDC and session boundary
- Phase 5: authorization and mapping policy
- Phase 6: validation, metadata abstraction, and migration design

This Phase 6 design adds structure to the contract and metadata model without moving into implementation or exceeding the approved phase boundaries.

## 12. Implementation guidance for later phases

The later runtime implementation should:

- validate all route parameters and pagination values before any adapter call
- revalidate session and mapping before adapter invocation
- perform authorization checks before Kubernetes access
- keep `Problem Details` translation centralized
- use a repository boundary for PostgreSQL access only where metadata persistence is required
- keep Kubernetes data separate from application metadata

## 13. Test strategy

Design-phase validation can verify OpenAPI structure, route inventory, security schemes, stable problem schemas, and documentation cross-consistency. It can also check SQL and migration text statically, but cannot prove runtime behavior.

Later implementation tests must cover invalid and duplicate parameters, cursor binding and expiry, authorization revalidation, duplicate mapping constraints, repository behavior, transaction rollback, database outage, SQL injection resistance, and redaction. PostgreSQL-backed schema and repository tests require an isolated PostgreSQL test database.

Runtime session, Kubernetes, OIDC, and database implementation tests remain deferred until their later phases and must not be claimed as passed by this design milestone.

## 14. Summary

The Phase 6 contract and data design preserve the approved four-route API, cookie-only authentication, RFC 9457 failures, server-managed authorization, and minimal metadata boundaries. PostgreSQL remains conditional and is not introduced into the critical authorization path by this design. No implementation code or migration was added. This is design readiness only, not runtime implementation or runtime security verification.
