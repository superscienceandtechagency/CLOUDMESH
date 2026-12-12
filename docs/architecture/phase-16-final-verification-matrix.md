# CLOUDMESH — Phase 16 Final Verification Matrix

**Status:** Baseline audit results recorded 2026-12-11. Rows marked “after correction” are acceptance gates, not claims that those checks have passed.

## 1. Automated local checks

| Requirement | Command/test | Preconditions | Expected result | Current audit result | External dependency |
|---|---|---|---|---|---|
| Compile all Go packages | `GOTOOLCHAIN=go1.27.4 go build ./...` | Go toolchain/dependencies | Exit 0 | PASS | No |
| Unit and HTTP suite | `GOTOOLCHAIN=go1.27.4 go test -count=1 ./...` | Go toolchain/dependencies | All packages pass | PASS; uncached run observed | No |
| Race suite | `GOTOOLCHAIN=go1.27.4 go test -race -count=1 ./...` | Race-capable Go toolchain | All packages pass | PASS; uncached run observed | No |
| Static analysis | `GOTOOLCHAIN=go1.27.4 go vet ./...` | Go toolchain/dependencies | Exit 0 | PASS | No |
| Module integrity | `GOTOOLCHAIN=go1.27.4 go mod verify` | Downloaded modules | All modules verified | PASS | No |
| Formatting | `gofmt -l` for all Go files under `backend/` | Go toolchain | No paths printed | PASS | No |
| Shell syntax | `for f in scripts/*.sh; do bash -n "$f" || exit 1; done` | Bash | Each script parses | PASS; nine scripts checked individually | No |
| Whitespace/conflict checks | `git diff --check` | Git worktree | Exit 0 | PASS | No |
| OpenAPI YAML and invariants | Parse `docs/architecture/openapi.yaml`; assert version, exact four GET paths, global cookie scheme and cookie name | PyYAML | OpenAPI 3.1.1, four paths, only cookie `sessionCookie` | PASS for targeted structural check | No |
| Formal OpenAPI structural validation | Run an OpenAPI 3.1-aware validator when available | Validator installed | No schema/reference errors | NOT VERIFIED; `openapi_spec_validator`, Redocly, and swagger-cli unavailable | Tooling |

The repository README's `bash -n scripts/*.sh` form is not a reliable per-file loop. The current audit instead invoked `bash -n` once per script.

## 2. Required behavior regressions after correction

| Boundary | Test/evidence required | Preconditions | Expected result | Current status | External dependency |
|---|---|---|---|---|---|
| PKCE verifier | Provider token-endpoint test asserts `code_verifier` exactly matches the transaction verifier | Local HTTP token test server | Missing/wrong verifier prevents token/session creation | PASS; provider and HTTP callback tests observed | No |
| Actual login-to-callback binding | HTTP test uses state and pre-auth cookie produced by the same login request | Existing fake provider/HTTP harness | Valid callback creates only opaque session; replay/foreign binding fails | Partial tests exist; current named login/callback test uses a separately pre-created transaction | No |
| OIDC required claims | Signed-token tests for required `iat`, multi-audience `azp`, expiry, nonce, issuer, subject, signature | Existing provider fixtures | Invalid tokens do not create a session | PASS; focused and full Go suites observed | No |
| Cookie-only API auth | Existing `TestBearerOnlyRejected`, `TestMissingSessionRejected`, `TestValidCookieAccess` | HTTP test harness | No session/Bearer-only request rejected; valid cookie accepted | PASS in current Go suite | No |
| Authorization before adapter | Existing mapping/denial tests and adapter-call counters | Mapping fixtures/fake adapter | Denied/malformed/outage requests make zero Kubernetes calls | PASS in current Go suite | No |
| Four route behavior | `TestFourRoutesReportKubernetesUpstreamFailure` plus route auth/DTO/Forbidden tests | Fake provider/adapter | Only approved collection behavior; sanitized failures | PASS in current Go suite | No |
| Workload continuation | Existing cross-principal/session/resource/namespace/limit tests and revocation tests | Fake adapter with continuation | Cursor remains opaque, scoped, and reauthorized on every page | PASS in current Go suite | No |
| Namespace continuation | Test both pages, visibility filtering, scope change, revocation, and cross-principal reuse if pagination is implemented | Existing mapping/adapter harness | Behavior agrees with the final OpenAPI/Phase 3 decision | NOT ACCEPTED; current runtime rejects all namespace tokens | No |
| Problem Details/error mapping | Assert `application/problem+json`, stable codes, sanitized details, no empty-success fallback; test rate-limit/not-found taxonomy | Fake adapter errors | Errors match accepted contract | Partial; current tests pass but documented error-class drift remains | No |
| Session lifetime | Test configured absolute timeout versus cookie `Max-Age` | Test config with non-default timeout | Cookie expiry and server session expiry agree | PASS; non-default timeout assertion observed | No |
| Graceful shutdown | Start test HTTP server, trigger cancellation, observe bounded shutdown and surfaced error behavior | Local test listener | Clean bounded shutdown without hidden failure | PASS; cancellation and timeout fallback tests observed | No |
| Readiness | Test dependency absence and documented meaning of readiness | Injected dependencies | 503 when required wiring absent; no claim of live health unless probed | Partial; missing-dependency test exists; readiness does not probe live dependencies | No |
| Mapping file checks | Test safe 0600 and unsafe 0640/0644/0777 through both preflight and runtime | Temporary local mapping files | Preflight agrees with runtime rejection | PASS; runtime tests and new preflight fixture observed | No |
| Script cleanup safety | Automated dry-run/unit checks for path/cluster ownership and no active-context mutation | Disposable script test harness | Refuse unowned cluster or arbitrary kubeconfig deletion | PASS; isolated fake-tool safety suite observed | Docker/kind only for integration |

## 3. Optional/local external verification

| Test | Preconditions | Steps | Expected result | Current audit result | External dependency |
|---|---|---|---|---|---|
| Local Keycloak discovery and callback | Disposable Keycloak, synthetic realm/client, trusted local TLS, safe test credentials | Start local issuer; run actual BFF; complete login/callback; verify cookie and logout | BFF discovers issuer with TLS verification, sends PKCE verifier, validates token, creates/revokes session | NOT RUN in this audit. Phase 15 documents a direct Keycloak code/PKCE exchange, not the actual BFF callback | Docker/Keycloak |
| Local Keycloak negative cases | Same isolated environment | Invalid state/nonce, expiry, replay, invalid claims, outage | No session and sanitized failure | Unit/HTTP cases partly automated; live cases NOT RUN | Docker/Keycloak |
| Disposable kind adapter/RBAC | New isolated kind cluster, explicitly scoped kubeconfig, least-privilege test identity | List namespaces and allowed workloads; verify denied namespace and prohibited operations | Approved reads succeed; Secret/mutation/watch/exec/log remain denied | Historical Phase 15 evidence documents PASS; not re-executed. `TestRealClusterAdapter` is opt-in and was disabled | Docker, kind, kubectl |
| Full browser-to-Kubernetes | Frontend plus local Keycloak and disposable kind | Login, session-cookie API calls, namespace/workload pagination, logout/reuse | End-to-end flow works with only cookie visible to browser | DOCUMENTED/DEFERRED; no frontend exists | Frontend, browser, Keycloak, kind |
| Production/live RBAC | Not authorized in Phase 16 | None | Out of scope | NOT RUN; do not run | Production infrastructure prohibited |

## 4. Contract/security inventory

| Invariant | Audit result | Closure evidence required |
|---|---|---|
| OpenAPI version is 3.1.1 | PASS | Repeat parser/validator check |
| Exactly four approved `/api` collection routes | PASS | Compare runtime route declarations and OpenAPI paths |
| API security only uses `sessionCookie` in cookie | PASS | Assert scheme name/type/location/cookie name; no Bearer/OAuth2/OIDC scheme |
| No PostgreSQL/Redis dependency | PASS | Re-scan `go.mod`, runtime packages, and local infrastructure |
| No tenant/organization runtime model | PASS by design | Keep Phase 12 limitation explicit |
| No Secret content or prohibited Kubernetes operations | PASS by source/adapter boundary | Re-scan adapter methods and DTO allowlists |
| Application authorization before adapter | PASS in current tests/source | Preserve call-count tests for all protected routes/pages |
| Application denial distinct from Kubernetes Forbidden | PASS | Retain distinct Problem Details codes |
| Namespace pagination behavior | PASS WITH LIMITATIONS | Runtime, scoped cursors, filtering, and expired-continuation handling observed; live Kubernetes continuation not run | Retain live-cluster verification deferred |
| No secrets in committed files | No high-confidence format match found | Repeat secret scanner if available; inspect staged files before any later publication |

## 5. Evidence handling

- Retain command exit status, package test output, and exact test names.
- Record historical Keycloak/kind runs as historical; do not relabel them as executed in the Phase 16 audit.
- Never record client secrets, passwords, authorization codes, tokens, cookies, PKCE verifiers, kubeconfig contents, private keys, or raw provider/Kubernetes errors.
- Keep manual, unit, HTTP integration, fake-client adapter, disposable-cluster, and live-Keycloak evidence separate.
