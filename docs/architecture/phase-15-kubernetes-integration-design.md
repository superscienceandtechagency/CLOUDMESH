# CLOUDMESH — Phase 15 Kubernetes Integration Design

## 1. Initialization

The local verification environment should use:

- absolute external kubeconfig;
- exact context;
- exact cluster ID equal to kubeconfig cluster name;
- HTTPS server;
- TLS verification enabled;
- bounded request timeout;
- restricted test identity.

The BFF must initialize client-go only after configuration validation.

## 2. Permission boundary

Minimum test permissions:

- Namespace `list`;
- Pod `list` in authorized namespace;
- Deployment `list` in authorized namespace;
- Service `list` in authorized namespace.

No Secret, mutation, watch, exec, logs, port-forward, proxy, wildcard, or cluster-wide workload permission.

## 3. Verification sequence

1. create an isolated test cluster or use an existing isolated local cluster;
2. create two test namespaces;
3. create harmless Pod, Deployment, and Service fixtures;
4. create restricted test identity and RoleBindings;
5. configure external kubeconfig/context/cluster ID;
6. initialize adapter;
7. verify namespace discovery;
8. verify allowed workload lists;
9. verify denied workload list;
10. verify Forbidden classification;
11. stop or isolate API endpoint and verify unavailable behavior;
12. delete cluster or external identity after evidence collection.

## 4. Application integration

Before adapter invocation, verify:

- session is valid;
- principal is exact `(issuer, subject)`;
- mapping source is valid;
- requested namespace is in workload grant;
- cursor binding is valid;
- cluster context is configured.

## 5. Pagination

Verify:

- default limit 50;
- maximum limit 200;
- continuation propagation;
- cursor expiration;
- cross-principal/session/resource/namespace/limit rejection;
- reauthorization on each continuation.

Namespace pagination remains unsupported and must not be enabled.

## 6. Sanitized failures

Expected classes:

- application authorization: `authorization-denied`;
- mapping outage: `authorization-source-unavailable`;
- Kubernetes Forbidden: `kubernetes-permission-denied`;
- credential rejection: `kubernetes-credentials-rejected`;
- timeout: `upstream-timeout`;
- unavailable cluster: `cluster-unavailable`.

## 7. External evidence

No live cluster verification is claimed during audit-only work. Full evidence requires later opt-in execution and a retained sanitized command/result record.

## 8. Executed evidence

A disposable kind Kubernetes cluster was created and deleted. The Go real-cluster adapter test passed. Restricted-RBAC checks confirmed Namespace/allowed workload List and denied workload/Secret/mutation/watch/exec/log negative permissions.
