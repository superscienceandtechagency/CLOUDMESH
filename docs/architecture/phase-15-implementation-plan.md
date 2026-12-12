# CLOUDMESH — Phase 15 Implementation Plan

## Status

Implementation-ready plan for the next verification phase. This audit creates no runtime changes.

## Task 1: Add developer environment documentation

**Files:**
- create/update `README.md`;
- optional root `.env.example` comments.

**Steps:**
1. document exact Go prerequisites;
2. document HTTPS, Keycloak, mapping, and kubeconfig setup;
3. remove duplicate test commands;
4. mark frontend as absent;
5. provide safe cleanup and secret handling instructions.

**Verification:** follow the document from a clean shell and stop at the first missing external dependency.

## Task 2: Improve startup dependency reporting

**Files:**
- `backend/cmd/cloudmesh-bff/main.go`;
- startup tests if added.

**Steps:**
1. preserve config and OIDC startup fail-fast;
2. validate and reject unsafe Kubernetes configuration explicitly;
3. load/validate mapping once at startup while preserving per-request reload;
4. distinguish dependency readiness without exposing secrets;
5. do not weaken protected-request fail-close behavior.

**Verification:** invalid config, OIDC, mapping, and Kubernetes cases have deterministic startup or readiness results.

## Task 3: Add repeatable local Keycloak setup

**Files:**
- operator documentation or local-only scripts outside runtime;
- no production deployment manifest.

**Steps:**
1. create disposable realm/client;
2. configure exact HTTPS callback;
3. enable PKCE S256;
4. add synthetic test users;
5. keep client secret outside repository;
6. run positive and negative callback tests.

**Verification:** sanitized HTTP/OIDC evidence.

## Task 4: Add repeatable local Kubernetes setup

**Files:**
- opt-in test scripts/configuration if approved;
- existing `real_cluster_test.go`.

**Steps:**
1. create disposable cluster;
2. create allowed/denied namespaces;
3. create restricted identities;
4. create harmless fixtures;
5. run opt-in adapter suite;
6. remove cluster and credentials.

**Verification:** allowed reads succeed; denied and prohibited operations fail.

## Task 5: Add full HTTP integration harness

**Files:**
- `backend/internal/httpapi/server_test.go`;
- test helpers.

**Steps:**
1. reuse fake provider/store/adapter;
2. cover startup-ready and route dependency states;
3. assert no adapter call before auth/authz;
4. collect sanitized status/body/calls.

**Verification:** full suite passes with race detector.

## Task 6: Document frontend absence

**Files:**
- README and developer workflow.

**Steps:**
1. state no frontend implementation exists;
2. do not add frontend scope;
3. list browser integration prerequisites for a later phase.

**Verification:** repository scans confirm no package manifest or source files.

## Task 7: Finalize verification evidence

**Files:**
- add `phase-15-verification-evidence.md` in implementation phase.

**Steps:**
1. record automated/unit/HTTP evidence;
2. record live external evidence only if executed;
3. mark unavailable evidence as NOT VERIFIED;
4. retain no secrets.

**Verification:** acceptance criteria map to commands and test names.

## Implementation status

Completed:

- local scripts and README workflow;
- readiness and Kubernetes-upstream integration tests;
- startup mapping and Kubernetes initialization checks;
- live disposable Keycloak evidence;
- live disposable kind evidence;
- verification evidence and cleanup.

## Phase 16 reconciliation

Implementation of the local backend and verification workflow is complete for the available environment. Live browser callback, live Keycloak callback, live disposable Kind, and live external RBAC remain deferred. No frontend or production infrastructure was created.
