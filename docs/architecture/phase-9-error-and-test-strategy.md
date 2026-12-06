# CLOUDMESH — Phase 9 Error and Test Strategy

## Status

Newly proposed error taxonomy and future test plan.

## 1. Problem Details boundary

Protected API failures use `application/problem+json`. Details remain sanitized and must not include mapping contents, namespace existence, tokens, session IDs, credentials, or upstream diagnostics.

## 2. Stable authorization codes

| Code | Meaning | Adapter call |
|---|---|---|
| `session-invalid` | Missing, expired, revoked, or invalid session | No |
| `session-store-unavailable` | Session could not be resolved | No |
| `authorization-denied` | Missing grant or unauthorized namespace | No |
| `authorization-source-unavailable` | Mapping unreadable, unavailable, malformed, or duplicate | No |
| `invalid-request` | Invalid namespace/query/pagination input | No, unless transport validation only |
| `invalid-page-token` | Malformed, expired, or scope-mismatched cursor | No |
| `kubernetes-permission-denied` | Backend Kubernetes RBAC denied authorized request | Already authorized, but adapter attempted |
| `kubernetes-credentials-rejected` | Backend Kubernetes credentials rejected | Already authorized, but adapter attempted |
| `upstream-timeout` | Kubernetes call timed out | Already authorized, but adapter attempted |
| `cluster-unavailable` | Kubernetes dependency unavailable | Already authorized, but adapter attempted |
| `internal-error` | Unexpected server failure | Usually no; upstream unexpected after authorization has no successful empty fallback |

Do not invent a `WWW-Authenticate` challenge. Preserve the deferred status/challenge decision.

## 3. Unit tests

- valid `(issuer, subject)` with one visible namespace
- valid principal with multiple visible namespaces
- unknown principal with no mapping
- malformed mapping
- duplicate `(issuer, subject)` entry
- duplicate namespace within an entry
- missing workload grant
- unauthorized namespace
- mapping unreadable and parse failure
- namespace exact comparison and invalid Unicode rejection
- nonexistent namespace omitted
- mapping reload freshness
- application denial prevents adapter invocation
- Kubernetes Forbidden remains separate after application authorization
- session failure prevents authorizer and adapter

## 4. Integration tests

- HTTP session middleware plus namespace handler
- HTTP workload handlers plus fake authorizer and fake adapter
- no adapter call for app denial
- actual fake adapter call for app success
- namespace filtering of an unrestricted fake Namespace list
- cursor reauthorization on every page
- mapping-source failure on every request
- RFC 9457 code and content type assertions

## 5. Fake adapter and source rules

Fakes must record calls and return deterministic summaries or typed errors. A fake adapter must not masquerade as real Kubernetes RBAC evidence.

Fake mapping sources must cover:

- success
- missing entry
- malformed source
- duplicate identity
- unreadable source
- source changing between requests

## 6. Security assertions

- no raw Kubernetes objects in responses
- no mapping contents in logs or errors
- no namespace existence leak through denial details
- no Bearer authentication accepted
- no Role claim used for authorization
- no adapter call after session/mapping/workload denial
- no successful empty collection for an upstream failure

## 7. Test distinction

Automated tests verify application and fake-adapter behavior. They do not verify real Kubernetes RBAC. Real-cluster evidence is already recorded under Phase 8 acceptance and remains separate.
