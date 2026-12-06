# CLOUDMESH - Phase 10 Acceptance

## Scope

Phase 10 adds the read-only Pod collection endpoint and pagination only.

## Verification Evidence

Executed:

- `GOTOOLCHAIN=go1.27.4 go test ./...` - PASS
- `GOTOOLCHAIN=go1.27.4 go test -race ./...` - PASS
- `GOTOOLCHAIN=go1.27.4 go vet ./...` - PASS
- `git diff --check` - PASS

The OpenAPI document is expected to remain `3.1.1`, retain exactly four collection routes, and retain the cookie-only `sessionCookie` security scheme.

## Implemented Acceptance Tests

The test suite includes:

- authorized and unauthorized Pod collections;
- mapping denial before adapter call;
- Kubernetes Forbidden separation;
- explicit Pod DTO field assertions;
- empty successful Pod collection;
- default and custom limits;
- above-max and invalid limit rejection;
- first and subsequent pages;
- continuation passed to Kubernetes;
- opaque cursor creation;
- cursor mismatch and expiration;
- no raw Kubernetes continuation exposure.

## Deferred Verification

No live Keycloak or real-cluster run is claimed. Docker, Kind, or other external infrastructure was not required for the passing fake-client and HTTP suite.
