# ADR — Phase 7 Local Session Storage and Logout CSRF

## Status

Accepted implementation decision: process-local in-memory storage is implemented.

## Context

CLOUDMESH is a local-only MVP that requires server-managed sessions, replay-safe OIDC login transactions, logout invalidation, cookie security, and CSRF protection. Phase 4 deferred the session store, session timeout, transaction TTL, CSRF mechanism, and exact logout method.

## Decision

Use an in-memory, process-local session and transaction store for the initial implementation. Use 15-minute idle expiration and 8-hour absolute expiration. Use a 5-minute login transaction TTL. Implement logout as `POST /auth/logout` with a session-bound CSRF token and exact `Origin` validation.

## Alternatives considered

- PostgreSQL-backed sessions: rejected for the initial MVP because Phase 6 found no concrete persistence need and it would increase failure and security surface.
- Shared external cache: rejected as unnecessary infrastructure for local, single-process operation.
- Logout by GET or cookie deletion only: rejected because unsafe logout and client-only invalidation do not meet logout or CSRF requirements.
- CSRF by `SameSite=Lax` alone: rejected because it is defense-in-depth, not a complete unsafe-request control.

## Consequences

- Sessions and login transactions disappear on process restart.
- Horizontal process replication is not supported initially.
- Logout and revocation are reliable within the running process.
- PostgreSQL remains reserved for separately justified metadata.
- Every unsafe logout request requires CSRF and exact Origin checks.

## Security implications

The browser receives only an opaque session cookie. Session and CSRF values remain server-side. A store outage fails closed. Configuration-generation changes invalidate old sessions.

## Deferred

Durable or shared session storage and production scaling require a separate approved architecture change.

## Scope

This ADR does not select an unauthenticated API HTTP status or `WWW-Authenticate` challenge. It does not add any protected collection API route or change `openapi.yaml`.
