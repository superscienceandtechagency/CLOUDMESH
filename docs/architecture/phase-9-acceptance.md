# CLOUDMESH - Phase 9 Acceptance

## Scope

Phase 9 verifies namespace visibility and reusable workload authorization behavior. It does not add workload HTTP collection handlers.

## Acceptance Matrix

| Criterion | Evidence |
|---|---|
| Mapping provider validates strict YAML and reloads per request | Existing provider tests and package suite |
| Exact issuer and subject matching is enforced | Authorization package tests |
| Missing and malformed mappings fail closed | HTTP and provider tests |
| Mapping failure prevents adapter calls | HTTP call-count test |
| Unmapped principals receive an empty namespace collection | HTTP test |
| Authorized namespaces are filtered to cluster-visible names | HTTP namespace test |
| Kubernetes Forbidden remains separate from application denial | HTTP translation test |
| Cookie-only session authentication remains unchanged | HTTP authentication tests |
| No Phase 10 workload handlers are introduced | HTTP route audit |

## Verification Evidence

Executed from repository root:

- `GOTOOLCHAIN=go1.27.4 go test ./...` - PASS
- `GOTOOLCHAIN=go1.27.4 go test -race ./...` - PASS
- `GOTOOLCHAIN=go1.27.4 go vet ./...` - PASS
- `git diff --check` - PASS
- OpenAPI parsed as `3.1.1` with exactly the four approved GET paths and only the `sessionCookie` API security scheme.

## Remaining Limitations

No live Keycloak or real-cluster run is claimed. Existing fake-adapter and unit tests verify application behavior; Kubernetes real-cluster evidence remains separate from Phase 9.
