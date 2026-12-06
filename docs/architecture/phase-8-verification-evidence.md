# CLOUDMESH — Phase 8 Verification Evidence

## 1. Environment

- OS: Linux x86_64
- Go: 1.27.4
- kind: v0.33.0
- Docker: 29.1.3
- kind node: Kubernetes v1.37.0
- Cluster: `cloudmesh-phase8-test`
- Node: `cloudmesh-phase8-test-control-plane`, Ready
- Kind binary SHA-256: `aee6151561422756b764a4ae28e7f44cda5af5aeead3cc9985112b1de8d8e0d`

## 2. Test fixtures

- Namespace: `cloudmesh-phase8-allowed`
- Unauthorized namespace: `cloudmesh-phase8-denied`
- ServiceAccount: `cloudmesh-phase8-allowed/cloudmesh-phase8-reader`
- Pod fixture: `cloudmesh-pod-fixture`
- Deployment fixture: `cloudmesh-deployment-fixture`
- Service fixture: `cloudmesh-service-fixture`

No Secret fixture or Secret value was used.

## 3. Test-only RBAC

A test-only ClusterRole granted cluster-scoped Namespace `list`.
A test-only namespaced Role granted Pod and Service `list` plus Deployment `list` in `cloudmesh-phase8-allowed`.
No workload Role existed in `cloudmesh-phase8-denied`.
No Secret, mutation, watch, exec, logs, port-forward, subresource, or wildcard permission was granted.

## 4. Authorization evidence

The restricted identity returned:

- Namespace list: `yes`
- Allowed Pod list: `yes`
- Allowed Deployment list: `yes`
- Allowed Service list: `yes`
- Denied namespace Pod list: `no`
- Denied namespace Deployment list: `no`
- Denied namespace Service list: `no`
- Secret list: `no`
- Pod create: `no`
- Deployment update: `no`
- Service patch: `no`
- Pod delete: `no`
- Pod watch: `no`
- Pod get: `no`

Actual restricted-identity API requests returned exit 0 for all allowed reads and Forbidden for denied namespace Pods and Secrets.

## 5. Actual Go adapter evidence

Command:

```sh
CLOUDMESH_RUN_REAL_K8S_TESTS=1 \
CLOUDMESH_KUBECONFIG=/tmp/cloudmesh-phase8-test-kubeconfig \
CLOUDMESH_KUBE_CONTEXT=cloudmesh-phase8-reader-context \
CLOUDMESH_KUBE_CLUSTER_ID=kind-cloudmesh-phase8-test \
CLOUDMESH_KUBE_REQUEST_TIMEOUT=10s \
GOTOOLCHAIN=go1.27.4 go test -v ./backend/internal/k8s -run TestRealClusterAdapter
```

Result: PASS.

The test verified:

- namespace collection
- Pod collection in the allowed namespace
- Deployment collection in the allowed namespace
- Service collection in the allowed namespace
- Forbidden denial for Pod collection in the unauthorized namespace

## 6. Automated tests

- `go test ./...`: PASS
- `go test -race ./...`: PASS
- `go vet ./...`: PASS
- Kubernetes package coverage: 69.6%
- `git diff --check`: PASS

## 7. Application authorization boundary

Application authorization runtime was not exercised through a live OIDC principal/session in this cluster test. Kubernetes RBAC evidence does not prove missing-grant, mapping-source, session, or pagination reauthorization behavior.

## 8. Cleanup

Cleanup completed:

- `kind delete cluster --name cloudmesh-phase8-test` deleted the disposable node.
- `/tmp/cloudmesh-phase8-test-kubeconfig` was removed.
- No kind cluster or test context remains.

Kind removal is optional:

```sh
rm -f ~/.local/bin/kind
```

The binary checksum is retained above for reproducibility.
