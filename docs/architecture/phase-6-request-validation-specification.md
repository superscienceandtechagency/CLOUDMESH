# CLOUDMESH — Phase 6 Request Validation Specification

## Status

Design-only request validation specification. This document defines validation rules and implementation guidance for the future Go implementation without creating runtime code or dependencies.

## 1. Purpose

The CloudMesh API routes must validate requests in a consistent, strict, and maintainable way before they reach Kubernetes access or repository logic. This validation layer must enforce the approved route and pagination contracts without replacing authentication or authorization.

The validation design is intentionally narrow and consistent with the approved Phase 3, Phase 4, and Phase 5 architecture.

## 2. Validation principles

1. Validate before adapter execution.
2. Reject invalid or unsupported inputs early.
3. Keep validation deterministic and context-free where possible.
4. Use strict, allowlisted patterns.
5. Avoid logging sensitive inputs.
6. Keep validation and HTTP presentation separate from application authorization.
7. Use sanitized RFC 9457 Problem Details for validation failures.
8. Do not allow a malformed request to bypass authentication or authorization.

## 3. Validation boundaries

Recommended layers:

- HTTP / transport validation
- route parameter validation
- query parameter validation
- pagination validation
- domain validation for principal and namespace logic

These layers separate API correctness from business logic and keep the authorization boundary enforceable.

## 4. Route-level validation

### 4.1 `GET /api/namespaces`

Expected query parameters:

- `limit` optional integer, range `1..200`
- `pageToken` optional opaque token

Validation:

- reject unsupported parameters
- reject duplicate limit or pageToken keys
- reject values outside the approved range
- reject malformed page token format

### 4.2 `GET /api/namespaces/{namespace}/pods`

Expected parameters:

- path: `namespace` required, validated namespace name
- query: `limit`, `pageToken`

Validation:

- `namespace` required and valid
- limit range enforced
- unsupported query params rejected
- invalid cursor rejects before adapter call

### 4.3 `GET /api/namespaces/{namespace}/deployments`

Same rules as Pods.

### 4.4 `GET /api/namespaces/{namespace}/services`

Same rules as Pods.

## 5. Namespace validation

Namespace identifiers must be validated against the approved Kubernetes namespace naming rules for the relevant release context. The validation must preserve the exact ASCII DNS-1123 label value and compare it directly before use in authorization decisions.

Rules:

- non-empty string
- maximum 63 bytes/characters in its DNS-1123 label representation
- ASCII lowercase alphanumeric start and end characters
- interior characters may be lowercase alphanumeric or hyphen
- do not lowercase, normalize Unicode, or silently rewrite client input
- reject Unicode and encoded edge-case inputs rather than inventing alternate names
- reject attempted traversal, control characters, spaces, underscores, and dots
- compare the exact validated value to the exact mapping grant and Kubernetes name

## 6. Pagination validation

### 6.1 `limit`

- required or optional depending on route contract
- integer only
- minimum 1
- maximum 200
- default 50

### 6.2 `pageToken`

- opaque string only
- exactly 43 unpadded base64url characters: `[A-Za-z0-9_-]`
- malformed token rejected as validation error
- the value must never be logged or included in validation details
- token must not become an auth or access grant
- expired or invalid token rejected as pagination failure

### 6.3 Cursor validation rules

The backend should treat cursor validation as a separate boundary:

- parse and verify token format
- verify token is associated with the current session and principal
- verify resource kind, namespace, cluster, and page size binding
- reject mismatched resource or namespace
- reject expired or revoked cursor before further processing

## 7. Invalid request handling

The following error conditions should be handled consistently:

- duplicate or conflicting query parameter keys
- unsupported parameter names
- invalid UTF-8 or malformed percent-encoding
- invalid path variable content
- invalid pagination parameters
- empty namespace or empty value input
- page size above 200
- invalid or expired pageToken

All of these should be translated to the approved RFC 9457 Problem Details format without exposing sensitive backend details.

## 8. Content-Type and encoding rules

- Accept only the formats explicitly supported by the contract
- reject unsupported content types for requests that include a body
- reject invalid or ambiguous encoding before request processing
- do not log raw payload content if it could include secrets or sensitive data

## 9. Request body rules

The approved contract routes are GET-only collection routes; there is no request body in the approved API contract. Any body on a GET should be treated as invalid and rejected.

The validation layer must therefore:

- reject any request body for the four approved GET routes
- reject unsupported request content type where a body is not expected
- treat body-bearing requests as malformed unless a separate route is later approved

## 10. Security requirements

Validation must never be used to supplant the security model. It must not:

- trust client-supplied identity
- trust client-supplied namespace or resource scope
- accept bearer-token auth for protected routes
- bypass application authorization
- silently allow invalid or empty filters
- leak sensitive inputs or backend details in validation errors

## 11. Go implementation guidance

For a future Go implementation, the validation layer should be implemented in reusable helper functions and package-level validators. A practical pattern is:

- `ValidateNamespace(value string) error`
- `ValidateLimit(value string) (int, error)`
- `ValidatePageToken(value string) error`
- `ValidateQueryParams(...) error`
- `ConvertRequest(...)` for typed route values

These functions should return domain errors that the HTTP layer converts to sanitized Problem Details.

## 12. Testing strategy

Design-time tests should cover:

- valid namespace and pagination inputs
- invalid namespace names
- limit below minimum and above maximum
- malformed pageToken cases
- unsupported query parameters
- duplicate keys or duplicate values
- invalid UTF-8/encoding edge cases
- empty input and empty values
- body rejection on GET routes
- validation error translation to Problem Details

These are future implementation tests and not current runtime verification.

## 13. Deferred decisions

The following remain deferred unless later implementation or owner approval indicates otherwise:

- final Go validation library selection
- exact validation helper packaging within the Go BFF
- any additional validation semantics beyond the approved route set
- any future API versioning or route expansion

## 14. Summary

The Phase 6 request validation specification keeps the API contract narrow, strict, and consistent with the approved architecture. It preserves the separation between transport validation, authorization, and upstream Kubernetes access while keeping the error surface safe and sanitized.
