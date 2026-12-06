# CLOUDMESH — Phase 8 Real-Cluster Verification Matrix

## Status

Verification plan updated with actual kind and restricted-identity evidence. It does not verify application authorization runtime.

## 1. Evidence distinction

There are two independent boundaries:

- Kubernetes RBAC verifies what the backend Kubernetes identity may do.
- CLOUDMESH application authorization verifies what the authenticated `(issuer, subject)` principal may request.

Passing Kubernetes read tests does not prove application authorization. Passing application authorization tests does not prove Kubernetes RBAC.

## 2. Approved read tests

| Test | Request | Restricted identity expectation | Evidence |
|---|---|---|---|
| Namespace collection | CoreV1 Namespaces List | Allowed if the namespace-list permission is granted | Recorded object names only as approved, no kubeconfig |
| Pod collection | CoreV1 Pods List in authorized namespace | Allowed | Adapter returns mapped Pod summaries |
| Deployment collection | AppsV1 Deployments List in authorized namespace | Allowed | Adapter returns mapped Deployment summaries |
| Service collection | CoreV1 Services List in authorized namespace | Allowed | Adapter returns mapped Service summaries |
| Unauthorized workload namespace | List in a namespace outside grant | Kubernetes RBAC should deny if no Role exists; adapter must receive no unrelated application authorization | Separate app authorization and RBAC evidence |

## 3. Denied-operation matrix

Prefer `kubectl auth can-i` for denied authorization checks. Do not mutate resources merely to prove denial.

| Operation | Safe verification method | Expected result |
|---|---|---|
| Read Secret | `kubectl auth can-i get secrets -n <ns>` and optionally `list secrets` | `no` for both where applicable |
| Create resources | `kubectl auth can-i create pods/deployments/services -n <ns>` | `no` |
| Update resources | `kubectl auth can-i update ...` | `no` |
| Patch resources | `kubectl auth can-i patch ...` | `no` |
| Delete resources | `kubectl auth can-i delete ...` | `no` |
| Watch resources | `kubectl auth can-i watch ...` | `no` |
| Pod exec | `kubectl auth can-i create pods/exec -n <ns>` | `no` |
| Pod logs | `kubectl auth can-i get pods/log -n <ns>` | `no` |
| Port-forward | `kubectl auth can-i create pods/portforward -n <ns>` | `no` |
| Object get on Pod/Deployment/Service | `kubectl auth can-i get pods/deployments/services -n <ns>` | `no` unless separately required; collection `list` alone must not imply get |

## 4. Namespace authorization cases

These are application-layer tests, not Kubernetes RBAC tests:

| Case | Expected application result |
|---|---|
| Valid session and workload grant | Permit requested namespace and then adapter call |
| Missing workload grant | Deny before adapter call |
| Unauthorized namespace | Deny before adapter call |
| Mapping-source unavailable | Fail closed and do not call adapter |
| Mapping malformed or duplicate principal entry | Fail closed |
| Missing or revoked session | Reject authentication before authorization |
| Revocation on a subsequent page | Deny continuation and do not call adapter |
| Changed namespace visibility scope | Reject namespace continuation if scope mismatch |

## 5. Pagination cases

For later adapter/API integration:

- cursor expiry rejects continuation
- cursor principal mismatch rejects continuation
- cursor namespace/resource/cluster/query/limit mismatch rejects continuation
- revoked workload grant denies before next adapter call
- mapping-source outage denies before next adapter call

These cases require application authorization runtime and are not verifiable by fake-client or Kubernetes RBAC tests alone.

## 6. Evidence capture

Capture only safe evidence:

- test name and timestamp
- Kubernetes API server identity from explicitly configured server metadata
- test service-account identity name
- authorized namespace name
- denied/allowed verb and resource result
- adapter result category, not raw upstream Status
- no kubeconfig contents
- no bearer tokens
- no certificates or private keys
- no Secret values
- no pod logs or environment data

## 7. Adapter evidence

For approved reads, capture only allowlisted summaries:

- namespace name
- Pod name, namespace, phase, regular-container counts
- Deployment name, namespace, replica counts
- Service name, namespace, type, allowlisted port fields

Do not capture raw Kubernetes objects or disallowed metadata.

## 8. Cleanup verification

After evidence collection:

- delete the disposable cluster or test namespaces
- remove the external temporary kubeconfig
- verify no kind cluster or test context remains
- confirm no repository credential file was created

## 9. Actual execution results

| Area | Actual result | Evidence |
|---|---|---|
| Namespace list by restricted identity | PASS | `can-i yes`; actual API exit 0 |
| Allowed Pod list | PASS | `can-i yes`; actual API exit 0 |
| Allowed Deployment list | PASS | `can-i yes`; actual API exit 0 |
| Allowed Service list | PASS | `can-i yes`; actual API exit 0 |
| Denied namespace Pod list | PASS | `can-i no`; actual API Forbidden; adapter returned `kubernetes-permission-denied` |
| Secret list | PASS for denial | `can-i no`; actual API Forbidden |
| Create, update, patch, delete, watch, get | PASS for denial | Restricted `can-i` returned `no` |
| Actual Go adapter four reads | PASS | Opt-in real-cluster Go test passed |
| Actual Go adapter denied namespace | PASS | Opt-in test observed typed PermissionDenied |
| Kubernetes TLS/context | PASS | Restricted kubeconfig used HTTPS and exact kind cluster/context configuration |
| Application authorization | NOT VERIFIED | No application authorization runtime was exercised through a user principal/session in this cluster test |

## 10. Not verified until application integration

The following are not verified by this matrix:

- real Kubernetes API connectivity
- real TLS trust behavior
- real backend credential rejection
- real Secret denial
- real mutation denial
- real watch denial
- real namespace isolation
- real application authorization cases
