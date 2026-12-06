# CLOUDMESH

CLOUDMESH is a Kubernetes Management Platform for Super Science & Tech Agency.

## Project status

- Development, execution, and testing are local-only. Production deployment is out of scope.
- The approved architecture is documented in [the Phase 1 architecture specification](docs/architecture/phase-1-architecture-specification.md).
- The approved project roadmap contains exactly 16 phases.
- The Phase 1 specification is currently untracked and must be reviewed and explicitly authorized for staging separately.

## Local toolchain

- The root `.nvmrc` records Node.js `24.21.0`.
- The root `.go-version` records Go `1.27.4`; this file documents the selected toolchain target but does not select or activate it by itself.
- On the currently audited WSL workstation, Node.js `v24.21.0` and its bundled npm `11.19.0` are available through the existing Linux nvm installation. The current WSL `PATH` resolves `npm` from the Windows installation (`npm 11.17.0`, paired with Node.js `v24.19.0`), rather than the Linux nvm installation (`Node.js v24.21.0` with bundled npm `11.19.0`). This mismatch has not been fixed.
- Go `1.27.4` was verified with `GOTOOLCHAIN=go1.27.4 go version` on the audited workstation.

## Development status

The Phase 7 backend foundation and authentication/session design are implemented under `backend/`. Phase 9 namespace visibility and reusable workload authorization enforcement are implemented. The Phase 10 authorized Pod collection route and Phase 11 authorized Deployment and Service collection routes are implemented with sanitized summaries and process-local pagination. The PostgreSQL runtime and further workload detail or mutation handlers remain out of scope.

Run the backend with:

```sh
GOTOOLCHAIN=go1.27.4 go run ./backend/cmd/cloudmesh-bff
```

Configure the placeholder values in `.env.example` through environment variables. Never place real OIDC client secrets or TLS private keys in repository files.

Run tests with:

```sh
GOTOOLCHAIN=go1.27.4 go test ./...
GOTOOLCHAIN=go1.27.4 go test -race ./...
GOTOOLCHAIN=go1.27.4 go vet ./...
```

Run tests with:

```sh
GOTOOLCHAIN=go1.27.4 go test ./...
GOTOOLCHAIN=go1.27.4 go test -race ./...
GOTOOLCHAIN=go1.27.4 go vet ./...
```

## Contribution expectations

- Keep each change focused on its authorized task or phase, and review the relevant architecture requirements before implementation.
- Verify changes with checks appropriate to the files and functionality that actually exist. Report changed files, checks run, results, and unresolved issues accurately.
- Do not commit or push without explicit authorization.
- Preserve the approved 16-phase roadmap and the local-only, no-production-deployment constraint.
