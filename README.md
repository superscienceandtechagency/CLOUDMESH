# CLOUDMESH

CLOUDMESH is a Kubernetes Management Platform for Super Science & Tech Agency.

## Project status

- Development, execution, and testing are local-only. Production deployment is out of scope.
- The approved architecture is documented in [the Phase 1 architecture specification](docs/architecture/phase-1-architecture-specification.md).
- The approved project roadmap contains exactly 16 phases.
- Frontend implementation, production deployment, database and distributed-session infrastructure remain out of scope.

## Local toolchain

- The root `.go-version` records Go `1.27.4`; this file documents the selected toolchain target but does not select or activate it by itself.
- Go `1.27.4` was verified with `GOTOOLCHAIN=go1.27.4 go version` on the audited workstation.
- Node.js is not required by the current repository because no frontend package manifest exists.

## Development status

The Phase 7 backend foundation and authentication/session design are implemented under `backend/`. Phase 9 namespace visibility and reusable workload authorization enforcement are implemented. The Phase 10 authorized Pod collection route and Phase 11 authorized Deployment and Service collection routes are implemented with sanitized summaries and process-local pagination. The PostgreSQL runtime and further workload detail or mutation handlers remain out of scope.

No React/TypeScript/Vite frontend source or package manifest currently exists.

## Local backend workflow

Prerequisites:

- Go `1.27.4`;
- OpenSSL for disposable local TLS;
- Docker, kind, and kubectl only for optional disposable Keycloak/Kubernetes verification;
- a local authorization mapping file;
- local OIDC or Keycloak configuration for external authentication integration.

Verify Go and shell scripts:

```sh
./scripts/check-local-go.sh
bash -n scripts/*.sh
```

Prepare disposable TLS files outside source control:

```sh
./scripts/prepare-local-tls.sh
```

Copy placeholders from `.env.example` and export them in the shell or a local ignored environment file. The test scripts require configuration but never print secret values.

Check the exported environment and start the backend:

```sh
./scripts/check-local-env.sh
./scripts/run-local-backend.sh
```

Stop the backend with `Ctrl-C` or `SIGTERM`.

Run backend verification:

```sh
GOTOOLCHAIN=go1.27.4 go test ./...
GOTOOLCHAIN=go1.27.4 go test -race ./...
GOTOOLCHAIN=go1.27.4 go vet ./...
GOTOOLCHAIN=go1.27.4 go mod verify
git diff --check
```

## Optional disposable Keycloak workflow

The Phase 15 Keycloak workflow uses a disposable HTTPS Keycloak container on `127.0.0.1:8444` and a synthetic realm/user:

```sh
./scripts/start-local-keycloak.sh
./scripts/stop-local-keycloak.sh
./scripts/cleanup-local-keycloak.sh --force
```

The script does not print or persist client secrets into repository files. Secret and password files are written under the ignored `.local/cloudmesh-keycloak/` directory. OIDC discovery and code exchange use the configured explicit local CA bundle; verification does not disable TLS hostname or certificate validation.

Live browser E2E verification is not claimed by the absence of a frontend.

## Optional disposable Kubernetes workflow

The Phase 15 kind workflow creates only a disposable cluster with restricted test identities:

```sh
./scripts/setup-local-kind.sh
CLOUDMESH_RUN_REAL_K8S_TESTS=1 \
GOTOOLCHAIN=go1.27.4 go test ./backend/internal/k8s -run TestRealClusterAdapter -v
./scripts/cleanup-local-kind.sh --force
```

Do not run these scripts against a production or user-managed cluster. Cleanup deletes only the named disposable kind cluster and external kubeconfig path.

## Contribution expectations

- Keep each change focused on its authorized task or phase, and review the relevant architecture requirements before implementation.
- Verify changes with checks appropriate to the files and functionality that actually exist. Report changed files, checks run, results, and unresolved issues accurately.
- Do not commit or push without explicit authorization.
- Preserve the approved 16-phase roadmap and the local-only, no-production-deployment constraint.
