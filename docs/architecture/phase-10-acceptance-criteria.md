# CLOUDMESH - Phase 10 Acceptance Criteria

## Implementation Acceptance

Phase 10 is ready to accept only after all applicable criteria below are verified:

1. `GET /api/namespaces/{namespace}/pods` exists and no other Pod route exists.
2. Authentication exclusively uses the server-managed session cookie.
3. The exact `(issuer, subject)` principal is used for authorization.
4. Current mapping is reloaded and checked before every Pod request and page.
5. Unauthorized, unmapped, malformed-mapping, and unavailable-mapping requests stop before the adapter.
6. Kubernetes summaries are mapped to the explicit Pod DTO allowlist.
7. Default and maximum pagination limits are enforced.
8. Public cursors are opaque, bound, expiring, and reauthorize every page.
9. Kubernetes errors remain distinct from application authorization failures.
10. Failures use sanitized RFC 9457 Problem Details and never become successful empty responses.
11. The existing OpenAPI 3.1.1 contract remains intact.
12. Exactly the four approved collection routes remain in OpenAPI.
13. Cookie-only `sessionCookie` security remains the only protected API scheme.
14. No Deployment or Service HTTP implementation is added.
15. No mutation, watch, exec, logs, Secret, or proxy operation is added.

## Verification Acceptance

No acceptance claim is valid without executed evidence for:

- `GOTOOLCHAIN=go1.27.4 go test ./...`;
- `GOTOOLCHAIN=go1.27.4 go test -race ./...`;
- `GOTOOLCHAIN=go1.27.4 go vet ./...`;
- `git diff --check`;
- OpenAPI syntax and invariant checks.

Live Keycloak or real-cluster behavior must not be claimed unless the corresponding suite is actually executed and evidence is retained.

## Audit Status

The audit and implementation are complete for the scoped Pod API. Existing Phase 9 authorization components, the Phase 8 Pod adapter, and explicit HTTP DTO conversion are integrated.
