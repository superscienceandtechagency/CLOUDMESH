# ADR: API Error Contract

**Status:** Accepted

## Context

CLOUDMESH uses REST + OpenAPI for its API contract. The initial local-development MVP has no explicit API versioning. The API needs to distinguish documented failure conditions while returning safe, sanitized errors.

## Decision

- Use RFC 9457 Problem Details as the error-response approach.
- Browser navigation initiates login through the existing Go BFF-managed OIDC flow. Unauthenticated API requests return a machine-readable error using RFC 9457 Problem Details.
- Protected API credential acceptance is defined by the session-only authentication boundary in Phase 1, §4. This ADR defines the error representation and browser/API response distinction; it does not select an HTTP status code or `WWW-Authenticate` challenge scheme.
- Classify errors using a broad category together with a stable machine-readable error identifier.
- The Phase 3 REST API Contract defines the initial stable Problem Details `code` values and corresponding `type` URNs; operation failures remain explicit and sanitized.
- Keep authentication failure, authorization failure, Kubernetes permission denial, timeout, and cluster unavailability distinguishable.
- Do not represent failures as successful empty results.
- Do not expose stack traces, tokens, credentials, kubeconfig data, sensitive resource fields, or Kubernetes Secret content in error responses or logs.

## Consequences

The shared error approach provides a consistent basis for describing API failures while allowing documented conditions to remain distinguishable. Error responses and logs must remain sanitized.

## Explicitly unresolved details

The following details remain undecided:

- HTTP status codes.
- The unauthenticated `WWW-Authenticate` challenge and status; both are deferred and must not be inferred from the Problem Details representation.
- HTTP status mappings for operation-specific errors.
- Retry behavior.

The initial status-independent API taxonomy and schemas are maintained in the [Phase 3 REST API Contract](./phase-3-rest-api-contract-proposal.md).
