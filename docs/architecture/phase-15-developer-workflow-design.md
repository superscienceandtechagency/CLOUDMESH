# CLOUDMESH — Phase 15 Developer Workflow Design

## 1. Prerequisites

Required for Go verification:

- Go `1.27.4` or compatible GOTOOLCHAIN resolution;
- repository dependencies available;
- approved environment for optional Kubernetes tests.

Required for full external integration:

- local HTTPS certificates;
- local Keycloak instance;
- local Keycloak realm/client configuration;
- authorization mapping file;
- disposable local Kubernetes cluster;
- restricted kubeconfig external to repository.

## 2. Backend build and test

```sh
GOTOOLCHAIN=go1.27.4 go test ./...
GOTOOLCHAIN=go1.27.4 go vet ./...
GOTOOLCHAIN=go1.27.4 go run ./backend/cmd/cloudmesh-bff
```

No frontend commands are available.

## 3. Environment setup

Export only non-secret placeholders in shell or a local ignored environment file. Copy real secrets from a secure local source.

Never commit:

- OIDC client secret;
- TLS private key;
- kubeconfig credentials;
- bearer/client certificates;
- authorization subject or identity data that is not synthetic.

## 4. Mapping setup

Create an external absolute mapping file:

- version `1`;
- exact configured issuer;
- exact synthetic subjects;
- unique namespace names;
- no duplicate identity entries;
- restricted permissions;
- atomic operator replacement.

## 5. Kubernetes setup

For disposable verification:

1. verify Docker;
2. install/use kind only if authorized;
3. create one isolated cluster;
4. create two namespaces;
5. create least-privilege identities;
6. create harmless sample workloads;
7. export external kubeconfig;
8. run opt-in test;
9. delete cluster and external kubeconfig.

Do not use a production or shared kubeconfig.

## 6. Troubleshooting matrix

| Symptom | Likely cause | Safe action |
|---|---|---|
| configuration rejected | missing/unsafe environment | inspect variable names, not secrets |
| OIDC discovery failed | issuer unavailable/invalid | verify local issuer and TLS |
| callback invalid | state/binding/expiry | restart login transaction |
| session unavailable | store capacity/process failure | restart local process and re-login |
| mapping unavailable | missing/unreadable/unsafe file | repair externally and retry |
| Kubernetes unavailable | kubeconfig/API unavailable | verify external restricted cluster |
| Kubernetes Forbidden | RBAC mismatch | inspect test-only permissions |

## 7. Shutdown and cleanup

- stop backend with SIGINT/SIGTERM;
- revoke in-process sessions by process exit;
- remove external mapping/test data;
- delete disposable cluster;
- remove temporary kubeconfig and certificates;
- clear shell exports when no longer needed.

## 8. Documentation gaps

The README duplicates test commands and provides no complete external dependency startup sequence. It does not provide repeatable Keycloak or disposable Kubernetes setup instructions.

`.env.example` contains placeholders but does not include a safe command that loads and starts all dependencies.

## 9. Implementation status

The scripts and README workflow are implemented. Live Keycloak and kind evidence is retained in `phase-15-verification-evidence.md`.

## 10. Phase 16 reconciliation

The README and scripts now distinguish Go-only backend work from optional Node/frontend work. Local OIDC trust uses an explicit CA bundle, Kind setup uses an isolated generated kubeconfig, cleanup requires `--force` and ownership metadata, and mapping preflight matches runtime permission restrictions.

Automated Keycloak/Kind/Browser execution remains separate from the automated Go and shell safety suites.
