# CLOUDMESH — Phase 15 Verification Evidence

## 1. Final implementation summary

Phase 15 added:

- local prerequisite, environment, TLS, and backend launch scripts;
- disposable Keycloak start/stop/cleanup scripts;
- disposable kind setup/cleanup scripts;
- startup mapping validation;
- explicit Kubernetes initialization failure when partial Kubernetes configuration is present;
- readiness failure for missing authorizer or Kubernetes adapter;
- HTTP tests for readiness and Kubernetes upstream failure;
- developer documentation and evidence.

No frontend was created.

## 2. Exact environment

- OS: Linux/WSL environment;
- Go: `1.27.4`;
- Docker: available;
- kind: available;
- kubectl: available;
- Keycloak: `quay.io/keycloak/keycloak:26.2.5`;
- kind node Kubernetes: `v1.37.0`.

No production credentials or cluster were used.

## 3. Local scripts

| Script | Evidence |
|---|---|
| `scripts/check-local-go.sh` | PASS; reported Go 1.27.4 |
| `scripts/check-local-env.sh` | Implemented; fails on missing required environment/files |
| `scripts/run-local-backend.sh` | Implemented; validates Go and environment before `go run` |
| `scripts/prepare-local-tls.sh` | PASS; generated disposable local TLS files |
| `scripts/setup-local-kind.sh` | PASS; created `cloudmesh-phase15-test` |
| `scripts/cleanup-local-kind.sh` | PASS; deleted cluster and `/tmp` kubeconfig |
| `scripts/start-local-keycloak.sh` | PASS; created HTTPS local realm/client |
| `scripts/stop-local-keycloak.sh` | PASS; removed named container |
| `scripts/cleanup-local-keycloak.sh --force` | PASS; removed disposable secrets/TLS |
| `bash -n scripts/*.sh` | PASS |

## 4. Live Keycloak evidence

Executed:

- disposable TLS preparation;
- Keycloak 26.2.5 container startup;
- HTTPS issuer/realm discovery;
- synthetic `cloudmesh-local` realm;
- confidential `cloudmesh-bff-local` client;
- redirect URI `https://localhost:8443/auth/oidc/callback`;
- Authorization Code Flow with S256 PKCE;
- synthetic local user login;
- authorization-code token exchange.

Result:

```text
LIVE_KEYCLOAK_AUTHORIZATION_CODE_PKCE_PASS
state_returned=verified
nonce_claim=verified
issuer_claim=verified
audience_claim=verified
subject_present=verified
tokens_not_printed=yes
```

The disposable container and secret/TLS directories were cleaned. The live browser callback against the BFF was not executed because no frontend/browser host exists.

## 5. Disposable Kubernetes evidence

Executed Go adapter test:

```text
CLOUDMESH_RUN_REAL_K8S_TESTS=1 ... go test ./backend/internal/k8s -run TestRealClusterAdapter -v
PASS
```

The restricted identity returned:

| Permission | Result |
|---|---|
| Namespace list | yes |
| Pod list in allowed namespace | yes |
| Deployment list in allowed namespace | yes |
| Service list in allowed namespace | yes |
| Pod list in denied namespace | no |
| Secret list | no |
| Pod create | no |
| Pod watch | no |
| Pod exec | no |
| Pod logs | no |

The cluster and external kubeconfig were deleted after evidence collection.

## 6. HTTP integration evidence

Named tests:

- `TestReadyFailsWhenDependenciesAreUnavailable`
- `TestFourRoutesReportKubernetesUpstreamFailure`
- existing four-route authorization, pagination, cursor, mapping, and logout suites

The Kubernetes upstream test verified all four approved routes return `cluster-unavailable` after application authorization and preserve distinct HTTP Problem Details.

## 7. Runtime lifecycle evidence

Implemented:

- startup mapping load and validation;
- partial Kubernetes environment configuration fails startup;
- `/health/ready` returns 503 when authorizer or adapter dependencies are unavailable;
- `/health/ready` returns 200 only with both dependencies.

No production cluster, database, Redis, or frontend was introduced.

## 8. Validation commands

The final validation commands are:

```text
GOTOOLCHAIN=go1.27.4 go test ./...
GOTOOLCHAIN=go1.27.4 go test -race ./...
GOTOOLCHAIN=go1.27.4 go vet ./...
GOTOOLCHAIN=go1.27.4 go mod verify
git diff --check
```

OpenAPI validation must confirm:

- version 3.1.1;
- exactly four approved routes;
- only cookie `sessionCookie` security.

## 9. Deferred items

- browser-to-BFF frontend integration;
- complete callback session creation through a live browser/BFF host;
- production cluster RBAC;
- live external identity provider beyond the disposable local Keycloak;
- production deployment.

## 10. Security evidence

No test or script printed:

- OIDC tokens;
- client secrets;
- user passwords;
- session cookies;
- kubeconfig credentials;
- private TLS key contents.

Kubernetes negative checks confirmed no Secret, mutation, watch, exec, or logs permission.

## 11. Phase 16 implementation follow-up

Observed in the Phase 16 implementation run:

- exact stored PKCE verifier exchange and required OIDC claim regressions;
- explicit local OIDC CA trust support;
- isolated Kind setup/cleanup safety fixture;
- opaque namespace cursor pagination and live visibility filtering;
- expired upstream namespace continuation classification;
- mapping-preflight permission checks matching runtime restrictions;
- session cookie `Max-Age` derived from configured absolute timeout;
- Kubernetes `NotFound`, `RateLimited`, and expired continuation Problem Details mapping;
- bounded graceful shutdown fallback and readiness dependency tests.

These entries are automated local evidence only. No live Keycloak callback, live Kind cluster, browser frontend, or production/Kubernetes user-cluster verification was added during this implementation pass.
