# CLOUDMESH — Phase 16 Known Limitations

**Audit date:** 2026-12-11
**Purpose:** Record limits that remain after the final audit; this file does not convert deferred work into implementation or acceptance.

## 1. Current implementation boundaries

- **No frontend:** There is no React/TypeScript/Vite source, `package.json`, Vite config, or browser client. Browser-based E2E verification, UI rendering, frontend cookie handling, pagination, and logout CSRF wiring are deferred.
- **One server-configured cluster:** Cluster choice is not client-controlled. No cluster registry or multi-cluster boundary exists.
- **No formal tenant/organization model:** Namespace overlap across principal mappings is not organizational isolation. No organization membership, selector, or tenant identifier is accepted.
- **No database or Redis:** Authorization mapping is operator-managed YAML; sessions, login transactions, and workload cursors are process-local. Restart invalidates active sessions, transactions, and cursors. Horizontal replication and distributed revocation are unsupported.
- **Read-only API:** Only Namespace, Pod, Deployment, and Service collection reads are in scope. Mutations, watches, exec, logs, Secret access, details, and proxies remain prohibited.
- **No production deployment/readiness claim:** Production infrastructure, production RBAC, external identity providers, operational recovery, and deployment readiness are OUT OF SCOPE.

## 2. Integration evidence limits

- The Phase 15 record documents a disposable Keycloak Authorization Code + PKCE exchange, but explicitly does not exercise the authorization callback through the Go BFF or a real browser. The Go provider PKCE verifier and claim checks now have automated coverage, but live BFF/Keycloak remains deferred.
- The Phase 15 record documents a disposable kind adapter/RBAC run. This audit did not start or modify a cluster. The repository test `TestRealClusterAdapter` is opt-in and was not enabled.
- Fake-client and HTTP tests do not prove live TLS trust, Keycloak client behavior, Kubernetes RBAC, real API-server failures, or full browser-to-Kubernetes behavior.
- No dedicated graceful-shutdown integration test was found.
- The `/health/ready` handler tests dependency wiring presence only; it does not prove that the authorization file remains readable or that the Kubernetes API is reachable.
- The current local TLS preparation creates a self-signed certificate. A clean trust path for the Go OIDC client is not documented, and the Keycloak helper disables certificate validation for its local administrative API calls. Live integration must remain deferred until TLS is verifiable without bypassing certificate checks.

## 3. Contract and implementation gaps

- Namespace pagination is implemented with opaque scoped cursors and live visibility filtering. Its continuation behavior has fake-adapter and HTTP coverage; live Kubernetes continuation remains deferred.
- OIDC code exchange now sends the stored PKCE verifier and required claim checks are covered; live Keycloak callback verification remains deferred.
- OIDC claim validation does not require `iat` and does not require `azp` for multiple audiences. These must be corrected before authentication security can be accepted.
- The mapping-file preflight permission test can pass modes that runtime rejects.
- The kind cleanup script can target an environment-selected cluster/file and the setup script modifies the user's active kubectl context. This is a workflow safety gap, not an approved destructive cleanup behavior.
- The session cookie has a fixed eight-hour `Max-Age` even though absolute session timeout is configurable.
- Kubernetes `NotFound` and `RateLimited` adapter classes now map to stable HTTP Problem Details classes and have HTTP regression coverage.
- Shutdown errors are ignored; bounded graceful shutdown is not proven by a dedicated test.

These are tracked for correction in [`phase-16-final-closure-plan.md`](phase-16-final-closure-plan.md); they must not be described as accepted limitations that need no action.

## 4. Documentation and publication limits

- Phase 8 acceptance and verification evidence conflict about whether a real local cluster was available. The separate evidence file describes a successful run, while the acceptance document later says it was unavailable/deferred.
- Several Phase 15 documents retain pre-implementation findings or workflow gaps that conflict with current scripts, startup validation, and readiness behavior.
- README incorrectly describes the tracked Phase 1 architecture document as untracked and contains environment-specific Node/npm claims that do not match the audited environment.
- Phase 2 has no dedicated phase document or acceptance/evidence record. Phase 3/4 have design documents but no separate acceptance files.
- The Phase 6 acceptance framing does not cleanly map to the original Phase 1 roadmap goal of reviewing Kubernetes RBAC.
- There is no `.github/workflows/` directory. GitHub issue/PR lists were empty, but project-board state could not be read because the available token lacks `read:project`.
- Local `main` equals published `origin/main` at the Phase 11 commit, while Phase 12–15 source, tests, scripts, and documents remain uncommitted locally. Therefore the current local implementation is not published.
- No formal OpenAPI 3.1 validator, ShellCheck, or Gitleaks tool was available in the audited environment. Targeted structural checks passed; formal OpenAPI validation and comprehensive secret scanning remain unverified.

## 5. Reassessment triggers

Reopen architecture decisions only if separately approved requirements emerge for:

- a browser frontend or full browser automation;
- organization/tenant membership and isolation;
- multiple clusters or cluster selection;
- durable/shared sessions, transactions, or cursors;
- PostgreSQL/Redis or durable audit retention;
- production deployment or production RBAC;
- additional API operations or security schemes.

Until then, retain the current local-only, single-cluster, no-database, read-only scope and do not infer production readiness from successful local tests.
