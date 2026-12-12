# CLOUDMESH — Phase 16 Final Closure Plan

**Status:** Implementation-ready plan; audit only. No runtime code, configuration, dependencies, infrastructure, or GitHub state is changed by this plan.

## 1. Goal

Complete local-only verification and reconcile the repository with its approved contracts before claiming final project closure. Preserve the Go BFF, cookie-only session authentication, exact `(issuer, subject)` identity, server-managed mapping, single configured cluster, four read-only collection routes, no-database MVP, and no-production boundary.

The current source is not ready for final closure. Implementation should address the prioritized findings below, then rerun the verification matrix. No step authorizes production deployment, frontend implementation, database introduction, route/security-scheme expansion, commit, push, or remote project closure.

## 2. Required work, ordered by dependency and risk

### Task 1 — Restore PKCE exchange and prove the real BFF callback path

**Finding:** F-01; high/blocking.

1. Pass the transaction's stored verifier through the OAuth2 library's PKCE verifier option during code exchange.
2. Add a provider test with a local token endpoint that asserts the exact `code_verifier` is in the token request and fails when omitted or wrong.
3. Strengthen the HTTP callback test so it obtains state and the browser-binding cookie from the same `/auth/login` response/transaction instead of pre-creating an unrelated transaction.
4. Assert callback failure, provider rejection, and invalid token do not create a session.
5. Keep tokens out of HTTP responses, cookies, logs, and test output.

**Exit:** focused regression test fails before the correction, passes after it, and all Go suites pass. A live Keycloak run is separate evidence; do not claim BFF/Keycloak verification from direct token-endpoint checks.

### Task 2 — Enforce applicable OIDC claim requirements

**Finding:** F-02; medium.

1. Represent presence of required claims explicitly so a missing `iat` is rejected, not confused with epoch zero.
2. Require and compare `azp` when `aud` contains multiple audiences; retain rejection of any supplied mismatched `azp`.
3. Add negative signed-token/provider tests for missing `iat`, multiple audiences without `azp`, wrong `azp`, and valid single-audience behavior.
4. Preserve exact issuer, subject, nonce, signature, audience, expiry, and bounded time validation.

**Exit:** malformed claims cannot create a principal/session; no weaker validation fallback is added.

### Task 3 — Make disposable local TLS verifiable end to end

**Finding:** F-03; local integration blocker.

1. Define a local-only trust procedure for the generated localhost certificate/CA that works with the Go OIDC discovery client and Keycloak setup helper.
2. Replace certificate-verification bypasses in local setup calls with explicit trust of that local certificate/CA. Do not disable TLS verification in the BFF.
3. Document how the trust bundle is supplied, how to verify it, and how to remove it safely. Do not install system-wide trust without an explicit user action.
4. Verify the configured issuer and callback are the exact local HTTPS endpoints.
5. Exercise discovery and the actual Go BFF callback against disposable Keycloak only when the environment is available; redact all credentials and tokens.

**Exit:** a clean local setup can reach discovery and exchange through the BFF with certificate verification enabled. If unavailable, report as deferred rather than weakening verification.

### Task 4 — Make kind setup/cleanup safe for user state

**Finding:** F-04; high/destructive-workflow risk.

1. Give the workflow an isolated kubeconfig path and pass it explicitly to all kubectl operations instead of changing the user's current context.
2. Restrict cleanup to a verifiably generated CLOUDMESH test cluster and generated kubeconfig. Require explicit confirmation/force for deletion, including environment-variable overrides.
3. Validate resolved cleanup paths and refuse arbitrary, root, home, or user kubeconfig locations.
4. Add safe behavior when setup partially fails and document recovery without deleting unrelated clusters.
5. Verify cleanup against a disposable test fixture; never run it against a user-managed cluster during implementation.

**Exit:** no default or customized command silently switches the caller's active kubectl context or deletes an unowned cluster/file.

### Task 5 — Reconcile namespace pagination with its approved contract

**Finding:** F-05; medium/API contract blocker.

Phase 3 and OpenAPI specify `limit`, `pageToken`, and `nextPageToken` for all four collection routes; Phase 12 explicitly defers namespace continuation while leaving that contract unchanged. This conflict must be resolved, not documented away.

**Recommended path:** implement namespace continuation on the existing route using opaque server-side cursors. Bind cursor scope to the authenticated principal/session, configured cluster, effective page limit, and a visibility-scope fingerprint; reload current mapping and reapply live namespace filtering on every page. Never reveal unauthorized names/counts through page boundaries or continuation behavior.

If namespace pagination is intentionally still deferred, obtain an explicit contract decision and update the Phase 3/OpenAPI descriptions and response schema to match. Do not continue advertising a cursor that runtime always rejects. No route or security scheme change is needed for either path.

**Exit:** runtime, OpenAPI, Phase 3, Phase 12, tests, and README describe the same behavior; cross-principal/scope reuse and mapping revocation are tested.

### Task 6 — Align remaining configuration and error behavior

**Findings:** F-06 through F-08; medium.

1. Make `check-local-env.sh` reject every nonzero group/other permission bit, matching runtime mapping validation.
2. Derive cookie `Max-Age` from the configured absolute session timeout, or make that timeout non-configurable and document the fixed contract. Prefer keeping the existing supported config and aligning the cookie.
3. Map Kubernetes `NotFound` and `RateLimited` to the stable documented Problem Details classes, or amend the accepted error taxonomy with an explicit compatibility decision.
4. Add focused tests for mode checking, cookie lifetime under a non-default timeout, and typed Kubernetes error translation.

### Task 7 — Verify lifecycle/readiness semantics

**Finding:** F-09; medium.

1. Add an HTTP-server lifecycle test for signal/cancellation-driven shutdown and bounded timeout behavior.
2. Do not discard shutdown errors silently; expose a sanitized operational failure and define the timeout fallback without hanging the process indefinitely.
3. Keep readiness explicitly scoped to what it checks. If it only verifies dependency wiring, document that it does not prove mapping readability or live cluster connectivity.
4. Add tests for readiness with no adapter, failed startup initialization, and runtime mapping removal/outage where appropriate.

### Task 8 — Reconcile documentation and acceptance claims

Update only directly related existing documents after corrections:

- Root README: remove the false Phase 1 untracked note; remove/refresh machine-specific Node/npm claims; state Node is not required without a frontend; explain verified TLS trust and safe kind cleanup.
- Phase 3/OpenAPI/Phase 12: reconcile namespace pagination and error taxonomy.
- Phase 8 acceptance/evidence: resolve the contradictory cluster-availability statements and retain the correct distinction between documented evidence and current execution.
- Phase 15 backend lifecycle, developer workflow, local environment, implementation plan, acceptance criteria, and verification evidence: update historical pre-implementation findings, identify what was actually tested, and state that full BFF/Keycloak flow is not verified until run.
- Phase 16 limitations: retain frontend, production, multi-cluster, formal tenant, process-local storage, and external verification limitations.

Do not rewrite historical records as if old runs occurred in the current audit.

### Task 9 — Final local verification and publication gate

Run the mandatory commands in [`phase-16-final-verification-matrix.md`](phase-16-final-verification-matrix.md), then:

1. confirm exactly four approved API collection routes and cookie-only `sessionCookie`;
2. confirm no database/Redis dependency, unapproved API route, prohibited Kubernetes operation, or secret artifact;
3. inspect all diffs and ensure only authorized Phase 16 corrections are present;
4. record which opt-in Keycloak/kind/manual tests ran versus were deferred;
5. leave all changes unstaged/uncommitted/unpublished unless separately authorized.

## 3. Acceptance criteria

Phase 16 local closure may be recommended only when:

- PKCE verifier is sent and callback tests prove the same transaction is consumed end to end;
- required OIDC claims fail closed;
- local OIDC TLS is verified, or live integration is clearly marked NOT VERIFIED without an insecure workaround;
- kind setup/cleanup cannot alter unowned user context, cluster, or kubeconfig;
- namespace pagination contract and runtime are reconciled;
- configuration, session cookie, error mapping, and shutdown behavior match their documented contracts;
- all mandatory local checks pass and evidence is current;
- Phase 8/15 and README statements match implementation and observed evidence;
- deferred browser/frontend, production, live-RBAC, and distributed-state limitations remain explicit.

## 4. Explicit non-goals

- Adding a React/TypeScript/Vite frontend or browser UI.
- Adding PostgreSQL, Redis, a tenant/organization model, a policy engine, or multi-cluster registry.
- Adding routes, API security schemes, mutations, watches, exec, logs, Secret access, or deployment infrastructure.
- Modifying a production or user-managed Kubernetes cluster.
- Committing, pushing, merging, publishing, or closing GitHub work items.
- Claiming production readiness.

## 5. Current recommendation

**READY FOR IMPLEMENTATION.** The implementation plan is actionable within the approved architecture. Final closure remains **NOT READY** until the high-severity authentication and cleanup findings and the API contract mismatch are resolved and verified.
