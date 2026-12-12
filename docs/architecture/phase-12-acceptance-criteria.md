# CLOUDMESH — Phase 12 Acceptance Criteria

## 1. Audit acceptance

Phase 12 is accepted only if the audit documents:

- the current absence or presence of a formal tenant/organization model;
- exact OIDC identity behavior;
- direct principal-to-namespace mapping behavior;
- overlap and spoofing risks;
- cursor and revocation behavior;
- namespace-existence disclosure controls;
- future multi-cluster risks;
- all repository evidence and unresolved decisions.

## 2. Boundary model acceptance

For the MVP, implementation-ready design must satisfy:

1. No formal tenant database or policy engine is introduced.
2. No organization or cluster identifier is accepted from an API request.
3. Namespace names are not treated as organization identity.
4. `(issuer, subject)` remains the exact identity key.
5. Server-managed mapping remains authoritative.
6. Namespace visibility remains separate from workload authorization.
7. Namespace overlap is explicit in operator policy and not inferred across organizations.
8. No active organization selector is added without a demonstrated requirement.

If organizations are later implemented:

1. Membership is derived only from the exact principal.
2. Organization membership is server-managed.
3. Organization membership and namespace grants are both checked.
4. A client cannot select or spoof organization context.
5. Cursor scope includes organization/membership generation.
6. Source validation rejects duplicate identities, memberships, namespace ownership conflicts, and malformed policy.

## 3. Authorization acceptance

Every protected request must:

1. reject client Bearer authorization;
2. resolve a valid server session;
3. derive the exact principal;
4. validate request scope and pagination;
5. load and validate mapping fresh;
6. evaluate namespace/workload authorization;
7. revalidate authorization on each page;
8. call Kubernetes only after all checks pass.

Malformed or unavailable mapping must fail closed. Missing principal mapping is ordinary no-access. Kubernetes errors remain distinct from application authorization failures.

## 4. Namespace acceptance

The namespace route must:

1. derive candidate names from mapping;
2. list Kubernetes Namespaces only after authorization source success;
3. intersect live names with visible candidates;
4. omit nonexistent, unauthorized, and inaccessible candidates;
5. never expose raw namespace lists or counts;
6. return only allowlisted namespace DTO fields.

The current namespace route may reject `pageToken` only while this Phase leaves namespace cursor implementation unchanged.

Namespace pagination is not implemented. Phase 12 acceptance must not claim namespace cursor isolation or namespace continuation support. Future implementation must retain the same route and cookie security and add cursor binding before enabling continuation.

## 5. Workload acceptance

Pods, Deployments, and Services must require explicit workload grants. Visibility alone must not authorize workload reads.

Every page must reauthorize and validate:

- session;
- principal;
- mapping;
- namespace;
- cursor;
- cluster;
- limit/resource binding.

No cursor may be an authorization credential.

## 6. Revocation acceptance

The following must be true:

- mapping removal denies the next request;
- grant removal denies an existing continuation;
- source outage denies rather than using stale policy;
- organization or membership revocation denies continuation if formal organizations exist;
- session revocation still denies authentication.

## 7. Configuration acceptance

The mapping source must:

- be versioned;
- use only exact known fields;
- require exact configured issuer;
- reject duplicate principals;
- reject duplicate namespace entries;
- reject invalid namespace names;
- validate every document before use;
- fail closed on read/parse/validation/outage;
- not expose mapping contents in HTTP or logs.

The operator update mechanism must use atomic replacement and restricted file permissions.

Duplicate `(issuer, subject)` entries and duplicate namespace entries within a set invalidate the complete source. A namespace shared across distinct principal entries is permitted only as independent principal grants; it is not interpreted as organization membership or organization isolation.

An atomic replacement must expose a complete file rather than a partially written file. Read failure, parse failure, validation failure, permission failure, or interrupted replacement must prevent authorization from using stale policy.

## 8. Kubernetes acceptance

The Kubernetes adapter must remain:

- read-only;
- behind application authorization;
- independent from application authorization;
- unable to expose Secrets or raw Kubernetes objects;
- free of mutation, watch, exec, logs, and detail operations.

Future cluster support must never accept a cluster ID from a protected API request.

## 9. OpenAPI acceptance

Validation must confirm:

- OpenAPI `3.1.1`;
- exactly four routes:
  - `GET /api/namespaces`;
  - `GET /api/namespaces/{namespace}/pods`;
  - `GET /api/namespaces/{namespace}/deployments`;
  - `GET /api/namespaces/{namespace}/services`;
- the only security scheme is `sessionCookie`;
- `sessionCookie` is type `apiKey` and in `cookie`;
- no Bearer, OAuth2, or OIDC scheme exists.

## 10. Verification acceptance

At minimum:

```bash
GOTOOLCHAIN=go1.27.4 go test ./...
GOTOOLCHAIN=go1.27.4 go test -race ./...
GOTOOLCHAIN=go1.27.4 go vet ./...
git diff --check
```

No live Keycloak or real-cluster acceptance claim is valid unless those suites execute and evidence is retained.

## 11. Documentation acceptance

The deliverables must clearly distinguish:

- implemented behavior;
- proposed behavior;
- unresolved decisions;
- operator dependencies;
- future multi-cluster safeguards.

## 12. Phase 12 status

Phase 12 is ready for implementation only if no unresolved item contradicts:

- exact `(issuer, subject)`;
- server-managed authorization;
- namespace/workload separation;
- no client-selected tenant or cluster;
- per-request and per-page authorization;
- fail-closed source behavior;
- exactly four read-only collection routes.

## 13. Implemented verification status

- Shared namespace behavior is verified by independent principal and HTTP tests.
- Cross-principal/session cursor reuse is verified.
- Mapping removal and unavailable mapping behavior are verified to prevent adapter calls.
- Namespace `pageToken` rejection is verified.
- No formal organization or tenant runtime behavior was added.
- No OpenAPI or runtime application code behavior was changed.
