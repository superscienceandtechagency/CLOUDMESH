# CLOUDMESH — Phase 8 RBAC Audit

## Status

Audit complete for the current repository. The RBAC prerequisite remains PARTIAL. This document distinguishes approved architecture, proposed permissions, and unverified local-cluster behavior.

## 1. Executive result

- Phase 1 and Phase 3 establish a proposal for least-privilege collection `list` permissions.
- Phase 5 repeats and preserves the same operational boundary.
- No RBAC manifest, service account, Role, ClusterRole, binding, or real-cluster test evidence exists.
- Therefore no Kubernetes permission row should be marked APPROVED solely by documentation.
- The adapter source uses only the four collection `List` operations required by the architecture.

## 2. Permission matrix

| API group | Resource | Verb | Scope | Reason | Related adapter operation | Evidence | Status |
|---|---|---|---|---|---|---|---|
| `""` core | `namespaces` | `list` | Cluster | Namespace discovery and existence intersection | `ListNamespaces` | Phase 1 §7, Phase 3 §3, Phase 5 | PROPOSED |
| `""` core | `pods` | `list` | Namespaced; granted union only | Read workload collections | `ListPods` | Phase 1 §7, Phase 3 §3 | PROPOSED |
| `apps` | `deployments` | `list` | Namespaced; granted union only | Read workload collections | `ListDeployments` | Phase 1 §7, Phase 3 §3 | PROPOSED |
| `""` core | `services` | `list` | Namespaced; granted union only | Read workload collections | `ListServices` | Phase 1 §7, Phase 3 §3 | PROPOSED |
| `""` core | `secrets` | None | No access | Secret content is prohibited | No adapter method | Phase 1/3/5/6 | NOT REQUIRED |
| `""` and `apps` | Approved/other workloads | `get` | No scope | Collection routes do not require object-level reads | No adapter method | Phase 1 and Phase 3 | NOT REQUIRED |
| `""` and `apps` | Approved/other workloads | `watch` | No scope | Watch is prohibited | No adapter method | Approved Phase 1/3/5 boundaries | NOT REQUIRED |
| `""` and `apps` | Workloads/resources | Mutate verbs | No scope | Mutations are prohibited | No adapter method | Approved Phase 1/3/5 boundaries | NOT REQUIRED |
| `*` | `*` | `*` | No scope | Wildcards would violate least privilege | None | Phase 1/5/8 | NOT REQUIRED |

## 3. Namespace discovery decision

Cluster-scoped `list` on core `namespaces` is the proposed technical permission for the architecture's namespace-list algorithm. No object `get` is required.

This permission remains PROPOSED until an owner-approved manifest and real-cluster test establish it. The backend must still intersect namespace names with the principal mapping and must never expose the unfiltered cluster list.

If namespace discovery is changed to a narrower mechanism requiring one or more namespace-specific `get` calls, it must be reviewed separately. It must not broaden permissions or become an implicit fallback.

## 4. Workload scope

Pods, Deployments, and Services require namespaced `list` permissions only in namespaces that are union members of the server-managed workload grants.

The adapter does not decide namespace authorization. Its namespace argument is not a credential or a grant.

Application authorization remains a separate enforcement layer and must run before adapter calls, including every pagination page.

## 5. Service identity boundary

The adapter is configured with one backend Kubernetes identity. The identity is selected by kubeconfig context and is not browser-controlled.

A least-privilege service identity should have:

- cluster-scoped Namespace `list` only if namespace discovery remains cluster-wide
- namespaced list permissions for Pod, Deployment, and Service in the approved workload namespace union
- no Secret permissions
- no mutation, watch, subresource, exec, logs, or port-forward permissions
- no wildcard resources or verbs

The actual Kubernetes identity and bindings remain UNVERIFIED.

## 6. Adapter consistency audit

The source in `backend/internal/k8s/adapter.go` performs exactly:

- CoreV1 Namespaces List
- CoreV1 Pods(namespace) List
- AppsV1 Deployments(namespace) List
- CoreV1 Services(namespace) List

It uses no Secret, mutation, watch, exec, log, proxy, port-forward, or arbitrary subresource call.

Namespace validation uses the approved DNS-1123 label shape and 63-character limit. Context and cluster selection come only from validated server configuration. The kubeconfig path must be absolute, the selected context and cluster must exist, and the Kubernetes server must use HTTPS. Insecure TLS configuration is rejected.

Request timeouts are bounded and context cancellation is propagated. Errors are classified without public raw upstream details. Genuine empty collections return empty slices only after a successful list.

## 7. Finding: timeout parsing

The environment loader previously parsed malformed timeout values with a silent fallback. It now rejects malformed timeout input explicitly, using `ConfigFromEnvironment() (Config, error)`.

Impact: no silent use of an unintended timeout was allowed; the correction removes an avoidable fail-open configuration behavior.

## 8. Finding: cluster identity

`CLOUDMESH_KUBE_CLUSTER_ID` is currently validated against the selected kubeconfig cluster name. It is an operator-configured exact identity, not a browser-supplied target cluster. This is safer than accepting any context. If a stable logical cluster ID is later intended to differ from the kubeconfig cluster name, an explicit mapping is required.

## 9. Discrepancies

No blocking adapter/RBAC contradiction was found.

Known limitation: real RBAC bindings and real-cluster denial evidence do not exist. The fake-client suite proves interface behavior only and must not be used as evidence of Kubernetes enforcement.

## 10. Test-only real-cluster evidence

Disposable cluster `cloudmesh-phase8-test` was created with kind v0.33.0 using the kind node image reported by Kubernetes as v1.37.0.

Test-only RBAC granted:

- Cluster-scoped `list` on `namespaces`.
- Namespaced `list` on Pods and Services in `cloudmesh-phase8-allowed`.
- Namespaced `list` on Deployments in `cloudmesh-phase8-allowed`.

A restricted ServiceAccount `cloudmesh-phase8-reader` in `cloudmesh-phase8-allowed` produced:

- `yes` for Namespace `list`.
- `yes` for Pod, Deployment, and Service `list` in the allowed namespace.
- `no` for Pod, Deployment, and Service `list` in `cloudmesh-phase8-denied`.
- `no` for Secret `list`, Pod create, Deployment update, Service patch, Pod delete, Pod watch, and Pod get.

Actual restricted-identity API reads returned exit 0 for Namespace, allowed Pod, allowed Deployment, and allowed Service lists. Actual `get pods` in the denied namespace and `get secrets` in the allowed namespace returned Kubernetes Forbidden responses.

The actual Go adapter passed an opt-in real-cluster test for all four reads and returned `kubernetes-permission-denied` classification for the denied namespace Pod list.

These permissions are TEST-ONLY and do not promote the proposed production RBAC matrix to approved status.

## 11. Status summary

- Approved by existing architecture: prohibited Secret/mutation/watch/subresource behavior and separate application authorization.
- Proposed: exact list permissions and namespace scope.
- Unverified: deployed manifests, bindings, real identity, and real-cluster behavior.
