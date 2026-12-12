# CLOUDMESH — Phase 15 Backend Lifecycle Review

## 1. Build

Build and run command:

```sh
GOTOOLCHAIN=go1.27.4 go run ./backend/cmd/cloudmesh-bff
```

The package uses standard Go modules. There is no Makefile or binary packaging workflow.

## 2. Startup sequence

Current `main` sequence:

1. load and validate application configuration;
2. create OS interrupt context;
3. initialize OIDC provider/discovery;
4. create process-local session, transaction, logger, and authorizer;
5. conditionally initialize Kubernetes config/adapter;
6. create HTTP server;
7. start HTTPS listener;
8. begin graceful shutdown goroutine.

## 3. Configuration prerequisite

Required validated values include:

- local/test mode;
- HTTP address;
- HTTPS certificate/key in local mode;
- HTTPS local app origin;
- HTTPS local OIDC issuer/callback/post-logout URLs;
- OIDC signing algorithms;
- client secret;
- absolute authorization mapping path;
- session, transaction, clock, and request durations.

## 4. Mapping startup behavior

The mapping provider is created but its file is not loaded during startup. The first protected authorization decision validates and reads it.

This preserves per-request reload but means mapping syntax can be absent until runtime.

## 5. Kubernetes startup behavior

Kubernetes initialization is conditional on at least one Kubernetes environment variable. The current code:

- ignores `ConfigFromEnvironment` errors;
- ignores `NewAdapter` errors;
- leaves the adapter nil for startup after local initialization failure.

HTTP protected handlers then report authorization-source unavailable or adapter unavailable. Startup itself may remain live.

## 6. OIDC startup behavior

OIDC discovery is mandatory at startup. Discovery failure terminates the process with a generic log message.

The provider uses bounded JWKS cache configuration. Runtime callback and token exchange failures do not create sessions.

## 7. HTTP lifecycle

The server uses:

- HTTPS;
- read header/read/write/idle timeouts;
- a signal-aware shutdown context;
- `ListenAndServeTLS`;
- graceful shutdown with bounded shutdown timeout.

## 8. Readiness and liveness

`/health/live` and `/health/ready` are currently basic routes. Kubernetes initialization failure does not necessarily prevent readiness success because readiness does not yet validate all dependencies.

## 9. Logging

Logging initialization creates a stdout logger. HTTP events contain route/status/duration/correlation metadata but no secret fields in the reviewed implementation.

## 10. Startup failure findings

| Failure | Current behavior | Risk |
|---|---|---|
| Invalid core config | process exit | Good fail-fast |
| OIDC discovery failure | process exit | Good fail-close |
| Missing mapping file | startup succeeds; request fails closed | Operator visibility gap |
| Invalid mapping file | startup succeeds; request fails closed | Operator visibility gap |
| Invalid kubeconfig | startup may continue with nil adapter | No startup fail-fast |
| Kubernetes unavailable | protected requests fail through adapter | Kubernetes adapter boundary retained |
| TLS certificate/key failure | HTTPS listen failure/exit | Fail-close |

## 11. Implementation-ready improvements

Future implementation should:

- expose a startup readiness check that reports dependency state without secret details;
- validate mapping configuration at startup and retain the per-request reload requirement;
- avoid silent Kubernetes config/adapter initialization failures;
- distinguish startup unavailable from runtime unavailable;
- not weaken fail-close behavior.

## 12. Operational blockers

The backend can build and run only with valid local core configuration and HTTPS files. Missing Keycloak discovery prevents startup. Missing Kubernetes configuration prevents protected Kubernetes calls or leaves the adapter unavailable.

No repeatable repository workflow currently assembles these dependencies. Full live integration remains a future executed verification task.

## 13. Implementation status

Implemented:

- startup authorization mapping validation;
- startup Kubernetes partial-config rejection;
- readiness 503 for missing authorizer/adapter;
- `TestReadyFailsWhenDependenciesAreUnavailable`;
- `TestFourRoutesReportKubernetesUpstreamFailure`.

## 14. Phase 16 reconciliation

The Phase 16 implementation pass added:

- exact PKCE `code_verifier` exchange and transaction-bound callback tests;
- required `iat` and applicable `azp` claim validation tests;
- explicit local OIDC CA trust;
- cookie `Max-Age` derived from the configured absolute session timeout;
- Kubernetes `NotFound`, `RateLimited`, and expired continuation typed mappings;
- bounded shutdown fallback and lifecycle tests.

Readiness remains wiring-oriented and does not prove live mapping or cluster connectivity. Live Keycloak and live Kind execution remain explicitly deferred.
