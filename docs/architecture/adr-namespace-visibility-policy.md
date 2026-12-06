# ADR: Namespace Visibility Policy

**Status:** Accepted by the user

## Context

The Phase 1 architecture allows namespace names to be visible while limiting workload data to explicitly authorized namespaces. The owner selected a validated OIDC `(issuer, subject)` pair as the principal key and approved server-managed configuration as the mapping authority.

## Decision

Users may see only namespace names permitted by the backend namespace authorization policy. The server-managed mapping is keyed by the exact validated OIDC `(issuer, subject)` pair and contains namespace visibility candidates and separate workload grants.

## Authorization boundaries

- Namespace-name visibility does not grant permission to read Pods, Deployments, or Services.
- Workload requests require separate backend namespace authorization.
- Cluster authorization must occur for every protected request.
- The backend must complete all applicable authorization checks before calling the Kubernetes adapter.
- Client input cannot grant or alter trusted cluster or namespace permissions.
- Mapping configuration is authoritative and is checked on every request; the initial design does not cache authorization decisions.
- An authorized local operator administers grants. A missing workload grant denies access. If the mapping configuration cannot be read or validated, the request fails closed and does not call the Kubernetes adapter.
- Namespace discovery derives candidate names from the mapping, lists Kubernetes Namespaces, and intersects the results before constructing the response. A candidate that does not currently exist is omitted. If there are no visible candidates, the API returns an empty collection without exposing other namespace names.
- The Namespace list operation uses the cluster-scoped Kubernetes `list` verb. Its unfiltered result is backend-only and must never be returned directly.
- Every pagination request repeats session and current mapping checks. A continuation cursor is not an authorization credential; revocation blocks subsequent pages.

## Unresolved implementation details

- Configuration serialization format, integrity protections, filesystem location/permissions, and atomic operator update procedure.
- The operational procedure that keeps namespaced Kubernetes RoleBindings synchronized with the union of workload grants.
- Configuration validation implementation and operator-facing diagnostics that do not expose mapping contents.
- Cursor storage implementation and lifecycle; the Phase 3 contract specifies an in-memory opaque cursor with a ten-minute expiry.

These details do not change the approved source, identity key, fail-closed behavior, or authorization boundary.

## Unchanged constraints

- The MVP uses one trusted, server-configured local Kubernetes cluster.
- The initial REST + OpenAPI contract has no explicit API versioning.
- Access remains read-only for Namespaces, Pods, Deployments, and Services.
- Kubernetes Secret content access and resource mutations remain prohibited.
- Development and testing remain local-only; production deployment is out of scope.
- The project roadmap remains exactly 16 phases.
