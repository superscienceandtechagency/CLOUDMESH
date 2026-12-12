# CLOUDMESH — Phase 14 Authorization and RBAC Review

## 1. Application authorization

The implementation authorizes exact `(issuer, subject)` principals against a server-managed file mapping:

- visibleNamespaces controls namespace-name visibility;
- workloadNamespaces controls workload access;
- workload namespace must be visible and granted;
- mapping reload occurs on every authorizer call;
- malformed or unavailable source fails closed;
- Kubernetes adapter calls occur only after application checks.

## 2. Existing controls

| Control | Evidence | Status |
|---|---|---|
| Exact principal identity | session Principal and authorizer lookup | Verified |
| No email/username authorization | no profile claim lookup | Verified |
| Mapping authority | `FileMappingProvider` | Verified |
| Duplicate principal rejection | provider validation | Verified |
| Duplicate namespace rejection | set validation | Verified |
| Unknown field rejection | YAML KnownFields | Verified |
| Missing mapping source | source unavailable | Verified |
| Malformed mapping | invalid configuration | Verified |
| Per-request reload | `ConcreteAuthorizer.load` | Verified |
| Per-page reauthorization | workload handlers call authorizer | Verified |
| Cross-principal cursor | record principal/session checks | Verified |
| Cross-resource cursor | record resource check | Verified |
| Cross-namespace cursor | record namespace check | Verified |
| Cross-limit cursor | record limit check | Verified |
| Namespace filtering | visible set intersected with live namespaces | Verified |

## 3. Kubernetes separation

Application authorization is not Kubernetes impersonation or Kubernetes RBAC.

The Kubernetes adapter uses server-side client-go credentials and exposes only:

- Namespaces List;
- Pods namespaced List;
- Deployments namespaced List;
- Services namespaced List.

No adapter method permits Secret reads, mutations, watch, exec, logs, port-forward, or proxy operations.

## 4. Kubernetes configuration

The kubeconfig configuration requires:

- absolute kubeconfig path;
- exact context;
- exact cluster ID;
- HTTPS Kubernetes server;
- verified TLS (`Insecure` false);
- bounded request timeout.

## 5. Findings

### S-09 Application authorization bypass

**Severity:** Critical.

**Existing control:** middleware plus handler authorizer before adapter.

**Missing control:** none confirmed in implementation.

**Required test:** maintain adapter-call-count assertions for missing session, malformed mapping, unavailable source, unauthorized namespace, and revoked continuation.

**Status:** RESOLVED.

### S-10 Mapping file integrity

**Severity:** High.

**Existing control:** strict document validation and fresh load.

**Gap:** no file mode, ownership, regular-file, or symlink checks.

**Impact:** a writable or replaced policy file could broaden grants; atomic replacement remains operator responsibility.

**Required test:** reject world-writable or wrong-owner mapping file, regular-file/symlink mismatch, and partial replacement.

**Status:** DEFERRED.

### S-11 Production Kubernetes RBAC

**Severity:** High.

**Existing control:** adapter interface and test-only least-privilege evidence.

**Gap:** no production RBAC manifest or live-cluster binding evidence exists.

**Required test:** live cluster verify Namespace List, granted workload List, denied workload List, Secret denial, mutation/watch/exec/log denial.

**Status:** BLOCKING for live-cluster trust; DEFERRED for current local audit.

## 6. Implemented verification update

Mapping loading now rejects symlinks and group/other-writable modes. `TestMappingFileRejectsSymlinksAndUnsafePermissions` verifies this behavior.

Application authorization, shared namespace grants, cursor isolation, revocation, and mapping removal remain covered by existing and newly added HTTP tests.
