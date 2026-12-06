# CLOUDMESH — Phase 9 Implementation Plan

## Status

Runtime implementation and verification evidence are implemented for namespace visibility and workload authorization enforcement. Pod, Deployment, and Service HTTP handlers remain deferred to later phases.

## 1. Implementation sequence for the next runtime prompt

1. Add typed authorization errors and mapping-provider errors.
2. Add the local YAML mapping provider and validator.
3. Add mapping reload on every protected request.
4. Add concrete principal resolution from session context.
5. Add concrete authorizer methods.
6. Add namespace visibility service that intersects mapping candidates with adapter names.
7. Replace the `/api/namespaces` stub with a handler and DTO.
8. Add workload handlers for Pods, Deployments, and Services.
9. Add pagination reauthorization if the runtime pagination layer is present.
10. Add deny-before-adapter tests and HTTP Problem Details tests.
11. Run tests and update Phase 9 acceptance documentation.

Do not implement namespace DTO/route behavior under Phase 9 and then start Phase 10/11 separate work without the roadmap boundary; the namespace route is the Phase 9 objective.

## 2. Package boundaries

Future package layout:

- `internal/authz/principal`
- `internal/authz/mapping`
- `internal/authz/authorizer`
- `internal/httpapi/handlers`
- `internal/k8s` unchanged at the adapter boundary
- `internal/problem` shared translation

Avoid HTTP packages reading YAML or SQL directly.

## 3. Mapping provider interfaces

```go
type MappingProvider interface {
    Load(ctx context.Context) ([]Entry, error)
}

type Authorizer interface {
    VisibleNamespaces(ctx context.Context, principal Principal) ([]string, error)
    AuthorizeWorkloadRequest(ctx context.Context, principal Principal, namespace string) error
}
```

The provider must not cache authorization decisions. It may cache only file read bytes for operational reasons if it never weakens per-request reload validation; the safest proposal is no cache.

## 4. Principal resolution

Only the server-side session is trusted. The resolver must reject missing/empty issuer or subject and must never accept headers or request fields.

## 5. Namespace handler flow

- session middleware
- principal resolution
- limit/cursor validation
- mapping load and validation
- candidate extraction
- adapter `ListNamespaces`
- exact intersection
- DTO response

## 6. Workload handler flow

- session middleware
- principal resolution
- namespace/query/cursor validation
- mapping load and validation
- workload grant check
- adapter read
- DTO response

## 7. Error translation

Typed authorization and mapping errors are translated centrally. Kubernetes adapter errors remain separate and map to existing Kubernetes Problem Details codes.

## 8. Test-first implementation

Implement unit tests before handlers where practical:

- provider validation
- duplicate identity
- no mapping entry
- workload deny
- namespace filtering
- adapter call gate
- HTTP authorization errors

## 9. Scope exclusions

Do not implement:

- PostgreSQL authorization
- Keycloak role authorization
- authorization cache
- browser Bearer authentication
- Pod/Deployment/Service HTTP DTO work beyond this Phase 9 workload authorization boundary
- Kubernetes mutation or forbidden operations
- new routes or OpenAPI changes

The exact DTO handlers for Pods/Deployments/Services are Phase 10/11; Phase 9 only authorizes requested workload scopes and no public workload handlers belong in this design milestone.

## 10. Validation

The implementation prompt must run:

- `gofmt`
- `go vet ./...`
- `go test ./...`
- `go test -race ./...`
- OpenAPI route/security check
- `git diff --check`

## 11. Deferred decisions

- exact local mapping file location
- reload watcher versus read per request
- HTTP status mappings for authorization codes
- unauthenticated `WWW-Authenticate`
- pagination runtime implementation details
- PostgreSQL persistence
