# CLOUDMESH — Phase 5 Authorization Implementation Readiness

**Status:** Design-only implementation readiness specification for the approved Phase 5 scope. This document defines the implementation-ready boundary for the Phase 5 authorization components and the exact Phase 7 integration points. It does not assert that runtime authorization code exists or has been executed.

## 1. Scope determination

### 1.1 Repository reality check

The current repository state does not contain the Phase 7 Go backend foundation or any application runtime foundation. The repository shows only architectural documentation, the MIT license, and local toolchain metadata files. There is no Go module, no application source tree, no API server, no HTTP router, no session store implementation, and no Kubernetes adapter implementation in the repository.

Because the runtime foundation is absent, Phase 5 is permitted to define the implementation-ready authorization components and interfaces, but it is not permitted to create a parallel runtime architecture, duplicate the backend foundation, or implement authorization code against an unbuilt server stack.

### 1.2 Approved scope boundary

Phase 5 may define and document:

- principal representation
- mapping model and validation rules
- authorization service interfaces
- mapping provider interface
- fail-closed authorization flow
- request and pagination authorization checks
- DTO allowlist and error translation requirements
- integration contracts for Phase 7
- deterministic unit-test specifications for the future implementation

Phase 5 may not implement or assume:

- a full Go backend server
- a separate HTTP framework or router
- a second authn system or duplicate session implementation
- a database or policy engine
- production infrastructure, Kubernetes manifests, or deployment files
- a live Kubernetes cluster or live Keycloak runtime
- any runtime behavior that would bypass the Phase 7 backend foundation

### 1.3 Conclusion

The correct Phase 5 posture is: specification and interface readiness, not runtime implementation. The implementation itself belongs to Phase 7 when the Go backend foundation is established.

## 2. Approved architecture constraints to preserve

The implementation-ready design must preserve the approved Phase 1–4 decisions:

- exact validated `(issuer, subject)` principal key
- server-managed OIDC session authentication only
- no client-presented bearer tokens for protected APIs
- no Keycloak role-based authorization for the MVP
- no Keycloak role claims used as access grants
- namespace visibility and workload authorization remain separate
- workload grants are uniform for Pods, Deployments, and Services
- mapping is authoritative and checked on every request
- fail-closed behavior on missing or invalid mapping
- authorization before adapter execution
- separate application authorization and Kubernetes RBAC
- four approved GET routes only
- existing pagination contract and RFC 9457 Problem Details
- read-only single-cluster local MVP

## 3. Implementation-ready component model

The component boundaries below are the contract for a future Phase 7 Go implementation. They are intentionally narrow and do not create a parallel application architecture.

### 3.1 Package layout recommendation

A future implementation should fit within a minimal backend package design such as:

- `internal/auth/session` — session and principal extraction
- `internal/auth/oidc` — OIDC validation integration, if implemented in Phase 7
- `internal/authz/principal` — principal value object and validation
- `internal/authz/mapping` — mapping model, parser, validation, provider, reload logic
- `internal/authz/authorize` — namespace visibility and workload authorization service
- `internal/authz/pagination` — cursor validation and reauthorization
- `internal/api/errors` — sanitized Problem Details translation
- `internal/k8s/adapter` — Kubernetes adapter boundary behind authorization enforcement

This package outline is a compatibility design only. It does not create implementation files or runtime code in this repository.

### 3.2 Interface boundaries

The Phase 7 implementation should adopt the following interfaces, expressed in Go-like pseudocode for clarity and contract definition.

```go
package authz

type Principal struct {
    Issuer  string
    Subject string
}

func (p Principal) Valid() bool

func ParsePrincipalFromSession(session SessionContext) (Principal, error)

type NamespaceMapping struct {
    Issuer             string
    Subject            string
    VisibleNamespaces  []string
    WorkloadNamespaces []string
}

type MappingProvider interface {
    Load() ([]NamespaceMapping, error)
    Reload() ([]NamespaceMapping, error)
    Snapshot() ([]NamespaceMapping, error)
}

type MappingValidator interface {
    Validate([]NamespaceMapping) error
}

type Authorizer interface {
    ResolvePrincipal(session SessionContext) (Principal, error)
    VisibleNamespaces(ctx context.Context, principal Principal) ([]string, error)
    HasWorkloadAccess(ctx context.Context, principal Principal, namespace string) (bool, error)
    AuthorizeWorkloadRequest(ctx context.Context, principal Principal, namespace string) error
}

type PaginationAuthorizer interface {
    ValidateCursor(ctx context.Context, principal Principal, cursor string, resource string, namespace string, limit int) error
    ReauthorizePage(ctx context.Context, principal Principal, resource string, namespace string, limit int, cursor string) error
}
```

These interfaces remain implementation-ready but are not active code in the repository.

## 4. Principal representation

### 4.1 Principal value object

The Phase 7 principal model must be based solely on the validated session and the exact OIDC pair `(issuer, subject)`.

```go
type Principal struct {
    Issuer  string
    Subject string
}
```

Rules:

- reject empty issuer and empty subject
- reject values not attributable to the validated OIDC session
- never accept `email`, `username`, or display names as identity keys
- never accept client-supplied identity from headers or request data
- never use role claims as authorization grants

### 4.2 Identity extraction contract

This is the exact contract for a future implementation:

```go
func ParsePrincipalFromSession(session SessionContext) (Principal, error)
```

The function must:

- read only from server-side authenticated session context
- validate both issuer and subject
- return an error for missing or malformed identity
- refuse fallback behavior when identity cannot be established

## 5. Mapping model and configuration

### 5.1 Recommended configuration model

The simplest compatible representation is a local operator-managed YAML or JSON file stored outside the repository and read by the server at startup or reload. This avoids introducing a database or policy engine for MVP authorization.

Conceptual schema:

```yaml
version: 1
entries:
  - issuer: "https://localhost:8443/realms/cloudmesh-local"
    subject: "user-123"
    visibleNamespaces:
      - "team-a"
      - "team-b"
    workloadNamespaces:
      - "team-a"
```

The actual file format may be YAML or JSON, but it must preserve:

- exact issuer
- exact subject
- separate visible namespace set
- separate workload namespace grant set

### 5.2 Validation rules

The validator must reject the mapping if:

- required fields are missing
- issuer is empty or does not match the configured issuer
- subject is empty
- duplicate identities exist for the same `(issuer, subject)`
- a namespace name is invalid
- data is structurally malformed
- visible and workload grant sets cannot be parsed as arrays of namespace names

The validator must not silently merge duplicate records. Duplicate identity records are a fail-closed condition.

### 5.3 Mapping lifecycle rules

- The mapping is authoritative.
- Mapping is loaded on demand or at request time, depending on the final Phase 7 design, but must be current and trusted.
- Authorization decisions must not be cached.
- The mapping source must be replaced atomically.
- A failed update must preserve the last known-good mapping.
- A mapping-source error denies all protected requests until the mapping is restored.

## 6. Mapping provider and fail-closed behavior

### 6.1 Provider contract

```go
type MappingProvider interface {
    Load() ([]NamespaceMapping, error)
    Reload() ([]NamespaceMapping, error)
    Snapshot() ([]NamespaceMapping, error)
}
```

### 6.2 Fail-closed behavior

The provider must fail closed when:

- the config file is missing
- the config file is unreadable
- parsing fails
- validation fails
- duplicate identity entries exist
- mapping source is unavailable

The effect is mandatory:

- deny the request
- do not call the Kubernetes adapter
- do not return a broad or default access result
- do not expose the internal error detail

## 7. Namespace visibility authorization

### 7.1 Rules

The namespace visibility service must:

- resolve the principal from the session
- load the current mapping
- find the mapping entry for the current `(issuer, subject)`
- return the exact intersection between visible namespace candidates and actual existing namespaces
- return an empty collection for an unknown principal or empty mapping
- never return namespaces from outside the mapping

### 7.2 Contract sketch

```go
func (a *Authorizer) VisibleNamespaces(ctx context.Context, principal Principal) ([]string, error)
```

Behavior:

- if principal invalid, return error
- if mapping unavailable, return error
- if no entry exists, return empty slice and no adapter call
- if cluster list is required, do it before response assembly and filter before serialization

## 8. Workload authorization

### 8.1 Rules

For Pods, Deployments, and Services, the authorization service must perform the following steps:

1. validate session
2. resolve principal from session context
3. load current mapping
4. determine if request namespace is in workload grant set
5. deny before adapter invocation if unauthorized
6. allow the adapter call only for the exact namespace and resource type that passed authorization
7. convert upstream objects to allowlisted DTOs before serialization

### 8.2 Contract sketch

```go
func (a *Authorizer) HasWorkloadAccess(ctx context.Context, principal Principal, namespace string) (bool, error)
func (a *Authorizer) AuthorizeWorkloadRequest(ctx context.Context, principal Principal, namespace string) error
```

The authorization service must enforce that:

- `namespace` must be a valid Kubernetes namespace name
- the namespace must be within the authorized workload grant set
- request path parameters cannot grant access
- no resource type outside the approved scope is authorized
- no secret access, mutation, watch, logs, or exec path is introduced
- no unauthorized request reaches the adapter layer

## 9. Authorization-before-adapter enforcement

This is mandatory, not optional.

A future Phase 7 implementation must enforce this sequence:

- session validation
- principal resolution
- mapping load and validation
- visibility/workload authorization
- adapter invocation only after authorization success

This must be enforced in a single boundary so correctness is not left to individual handlers.

Pseudo-flow:

```go
func HandleListPods(ctx context.Context, session SessionContext, namespace string) ([]PodDTO, error) {
    principal, err := authz.ResolvePrincipal(session)
    if err != nil {
        return nil, authErr(err)
    }

    if err := authz.AuthorizeWorkloadRequest(ctx, principal, namespace); err != nil {
        return nil, authErr(err)
    }

    return adapter.ListPods(ctx, namespace)
}
```

The adapter must never itself decide authorization.

## 10. Pagination reauthorization

### 10.1 Required behavior

Pagination reauthorization is required for every page.

Absolute rules:

- cursor is not an authorization credential
- cursor must be bound to principal, resource type, namespace, cluster, limit, and authorization context
- cursor must be rejected if it is expired, invalid, or associated with a different principal or namespace
- if mapping is revoked or invalidated, continuation is denied
- a request with an invalid or stale cursor is rejected and must not continue to the adapter

### 10.2 Contract sketch

```go
func (a *Authorizer) ValidateCursor(ctx context.Context, principal Principal, cursor string, resource string, namespace string, limit int) error
func (a *Authorizer) ReauthorizePage(ctx context.Context, principal Principal, resource string, namespace string, limit int, cursor string) error
```

The Phase 7 implementation must ensure the page authorization check occurs before the next page is returned.

## 11. Error translation and security controls

### 11.1 Safe error translation

Application authorization errors, mapping failures, invalid pagination, and Kubernetes RBAC failures must be converted to sanitized RFC 9457 Problem Details payloads.

Rules:

- no raw token, cookie, secret, kubeconfig, or upstream response dump
- no namespace existence leak to unauthorized users
- no raw Kubernetes object data in HTTP responses
- no fallback to permissive responses
- Application authorization denial remains distinct from Kubernetes RBAC denial

### 11.2 Error contract boundary

```go
type ErrorTranslator interface {
    Translate(err error) ProblemDetails
}
```

Phase 7 must keep this translation separate from adapter error translation to preserve the approved Phase 3 and OpenAPI contract.

## 12. Test specifications for future implementation

Because the actual project runtime foundation is not present, these are implementation-ready unit-test specifications rather than executable tests in this repository.

### 12.1 Required deterministic unit tests

- valid principal from authenticated session
- missing principal denied
- malformed principal denied
- valid mapping loads and authorizes
- missing mapping denies before adapter call
- duplicate identity in mapping fails closed
- malformed mapping fails closed
- mapping source unavailable denies
- empty visible namespace set returns empty collection
- unauthorized workload namespace denied
- authorized workload namespace allowed
- authorization denial occurs before adapter invocation
- revocation of mapping denies subsequent requests
- pagination cursor invalidation denies continuation
- Kubernetes RBAC Forbidden remains distinct from application authorization denial

### 12.2 Deterministic testing approach

- fake session context for valid and invalid identity cases
- fake mapping provider returning success, malformed, duplicate, and unavailable states
- fake adapter that records whether it was invoked
- strict assertions that adapter calls do not happen on denial paths
- no live Kubernetes cluster required for unit tests

## 13. Phase 7 integration requirements

Phase 7 must integrate these components into the real Go BFF foundation as follows:

1. Session middleware resolves and validates the authenticated session.
2. Principal resolver extracts `(issuer, subject)` from the session.
3. Mapping provider loads the validated authority file and updates atomically.
4. Authorization service checks visibility and workload grants before adapter invocation.
5. Pagination service reauthorizes every cursor-driven page.
6. Error translator converts failures to sanitized RFC 9457 responses.
7. Kubernetes adapter executes only approved read-only list operations.
8. DTO mapper applies explicit field allowlists before serialization.

These are integration requirements, not implementation claims.

## 14. Security limitations and constraints

This design does not authorize any of the following:

- Keycloak role-based authorization
- a database-backed policy engine
- wildcard Kubernetes permissions
- Secret reads or Secret exposure
- mutation, watch, exec, or logs
- public or production deployment
- any authorization cache
- any bearer-token authentication for protected APIs

These limitations remain part of the approved architecture and must be preserved in the Phase 7 implementation.

## 15. Implementation decision for this repository

### 15.1 Decision

This repository is not ready for a real Phase 5 implementation because the required runtime foundation does not exist.

### 15.2 Therefore

The correct action in this repository is to complete the implementation-ready specification and contracts without writing runtime code.

This means:

- no new production code
- no duplicate backend structure
- no mock infrastructure that masquerades as a real backend
- no runtime server or dependency installation
- no claim that implementation is complete

## 16. Phase 5 implementation readiness result

This repository is ready for implementation planning and interface specification, but not for runtime authorization code execution.

The actual runtime implementation belongs to Phase 7, when the Go backend foundation exists and the Phase 5 contract can be enforced in a real application flow.

## 17. Validation summary

The repository state was checked as part of this task:

- `git diff --check` passed
- `git status --short` showed the existing tracked README modification and untracked local files
- no files were staged, committed, or pushed

This phase did not implement runtime code or alter the application foundation. It only defined the implementation-ready authorization-component contract for a future backend foundation.
