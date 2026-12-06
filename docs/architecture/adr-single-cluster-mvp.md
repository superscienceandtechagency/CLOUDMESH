# ADR: Single-Cluster MVP

**Status:** Accepted by the user for the MVP

## Context

The Phase 1 architecture requires server-side cluster authorization on every protected request and separate namespace authorization for workload requests. It does not specify MVP cluster cardinality.

## Decision

The MVP uses one trusted local Kubernetes cluster selected through server-side configuration. Client input does not grant or change trusted cluster access or namespace permissions. The API contract will reflect this server-selected cluster context; this ADR does not define endpoints or schemas.

For every protected request, the backend authorizes access to the configured cluster. For workload requests, it separately authorizes the requested namespace and calls the Kubernetes adapter only after all applicable authorization checks succeed.

## Security boundaries

- Kubernetes credentials remain server-side and separate from Keycloak/OIDC tokens.
- Kubernetes access remains read-only for Namespaces, Pods, Deployments, and Services.
- The MVP does not retrieve or expose Kubernetes Secret content and does not create, update, patch, or delete Kubernetes resources.
- API responses use allowlisted fields and do not return raw Kubernetes objects.
- One configured cluster does not imply unrestricted access for every user or to every namespace.

## Scope and consequences

This decision applies to local development and testing only. Production deployment is out of scope. The MVP does not introduce a cluster registry.

The local Kubernetes credential source remains undecided. The authoritative namespace mapping direction is server-managed configuration keyed by the exact validated OIDC `(issuer, subject)` pair; see the [Namespace Visibility Policy ADR](./adr-namespace-visibility-policy.md).

## Future consideration

Multi-cluster support may be reconsidered within the existing 16-phase roadmap if a concrete requirement emerges. Reconsideration does not authorize adding a phase or introducing a registry now.
