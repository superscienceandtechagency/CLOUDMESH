#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "$0")/.." && pwd -P)"
local_dir="$repo_root/.local"
state_dir="$local_dir/cloudmesh-kind"
admin_kubeconfig="$state_dir/kind-admin.kubeconfig"
reader_kubeconfig="$state_dir/reader.kubeconfig"
ownership_file="$state_dir/ownership"
context_name="cloudmesh-phase16-context"
setup_complete=0
cluster_name=""

report_incomplete_setup() {
  local status=$?
  if (( status != 0 && setup_complete == 0 )) && [[ -n "$cluster_name" ]]; then
    echo "Setup incomplete for generated cluster $cluster_name; no automatic deletion was attempted." >&2
    echo "Review the generated state under $state_dir before any recovery action." >&2
  fi
}
trap report_incomplete_setup EXIT

for command in docker kind kubectl openssl python3; do
  if ! command -v "$command" >/dev/null 2>&1; then
    echo "Missing prerequisite: $command" >&2
    exit 1
  fi
done

docker info >/dev/null 2>&1 || {
  echo "Docker daemon is unavailable." >&2
  exit 1
}

if [[ -L "$local_dir" || ( -e "$local_dir" && ! -d "$local_dir" ) ]]; then
  echo "Refusing setup: .local is not a real directory." >&2
  exit 1
fi
mkdir -p "$local_dir"
if [[ -e "$state_dir" || -L "$state_dir" ]]; then
  echo "Refusing to overwrite existing local Kind state: $state_dir" >&2
  exit 1
fi

cluster_name="cloudmesh-phase16-$(openssl rand -hex 6)"
if kind get clusters 2>/dev/null | grep -Fxq "$cluster_name"; then
  echo "Refusing to reuse an existing Kind cluster name." >&2
  exit 1
fi

mkdir -m 700 "$state_dir"
kind create cluster --name "$cluster_name" --kubeconfig "$admin_kubeconfig" --wait 120s >/dev/null
if [[ -L "$admin_kubeconfig" || ! -f "$admin_kubeconfig" ]]; then
  echo "Kind did not create the expected dedicated kubeconfig." >&2
  exit 1
fi
chmod 600 "$admin_kubeconfig"

container_id="$(docker inspect --format '{{.Id}}' "${cluster_name}-control-plane" 2>/dev/null)" || {
  echo "Unable to verify the generated Kind control-plane container." >&2
  exit 1
}
container_cluster="$(docker inspect --format '{{ index .Config.Labels "io.x-k8s.kind.cluster" }}' "$container_id" 2>/dev/null)" || {
  echo "Unable to verify the generated Kind cluster label." >&2
  exit 1
}
if [[ "$container_cluster" != "$cluster_name" || ! "$container_id" =~ ^[a-f0-9]{64}$ ]]; then
  echo "Generated Kind control-plane identity did not match the requested cluster." >&2
  exit 1
fi
printf 'cloudmesh-kind-owner-v1\n%s\n%s\n' "$cluster_name" "$container_id" > "$ownership_file"
chmod 600 "$ownership_file"

kube() {
  kubectl --kubeconfig "$admin_kubeconfig" --context "kind-$cluster_name" "$@"
}

kube create namespace cloudmesh-phase8-allowed >/dev/null
kube create namespace cloudmesh-phase8-denied >/dev/null

kube -n cloudmesh-phase8-allowed create serviceaccount cloudmesh-reader >/dev/null
kube create clusterrole cloudmesh-namespace-list --verb=list --resource=namespaces >/dev/null
kube create clusterrolebinding cloudmesh-phase16-namespace-list \
  --clusterrole=cloudmesh-namespace-list \
  --serviceaccount=cloudmesh-phase8-allowed:cloudmesh-reader >/dev/null

kube -n cloudmesh-phase8-allowed apply -f - >/dev/null <<'YAML'
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: cloudmesh-core-workload-list
rules:
  - apiGroups: [""]
    resources: ["pods", "services"]
    verbs: ["list"]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: cloudmesh-reader-core-workloads
subjects:
  - kind: ServiceAccount
    name: cloudmesh-reader
    namespace: cloudmesh-phase8-allowed
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: Role
  name: cloudmesh-core-workload-list
---
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: cloudmesh-app-workload-list
rules:
  - apiGroups: ["apps"]
    resources: ["deployments"]
    verbs: ["list"]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: cloudmesh-reader-app-workloads
subjects:
  - kind: ServiceAccount
    name: cloudmesh-reader
    namespace: cloudmesh-phase8-allowed
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: Role
  name: cloudmesh-app-workload-list
YAML

kube -n cloudmesh-phase8-allowed run app --image=registry.k8s.io/pause:3.10 >/dev/null
kube -n cloudmesh-phase8-allowed create deployment app --image=registry.k8s.io/pause:3.10 >/dev/null
kube -n cloudmesh-phase8-allowed expose pod app --port=80 >/dev/null
kube -n cloudmesh-phase8-denied run app-denied --image=registry.k8s.io/pause:3.10 >/dev/null

server="$(kube config view --raw --minify -o json | python3 -c 'import json,sys; print(json.load(sys.stdin)["clusters"][0]["cluster"]["server"])')"
ca="$(kube config view --raw --minify -o json | python3 -c 'import json,sys; print(json.load(sys.stdin)["clusters"][0]["cluster"]["certificate-authority-data"])')"
token="$(kube -n cloudmesh-phase8-allowed create token cloudmesh-reader)"

python3 - "$reader_kubeconfig" "$cluster_name" "$server" "$ca" "$token" "$context_name" <<'PY'
import sys
from pathlib import Path

path = Path(sys.argv[1])
cluster_name, server, ca, token, context_name = sys.argv[2:]
path.write_text(
    "apiVersion: v1\n"
    "kind: Config\n"
    "clusters:\n"
    f"- name: {cluster_name}\n"
    "  cluster:\n"
    f"    server: {server}\n"
    f"    certificate-authority-data: {ca}\n"
    "contexts:\n"
    f"- name: {context_name}\n"
    "  context:\n"
    f"    cluster: {cluster_name}\n"
    "    user: cloudmesh-reader\n"
    f"current-context: {context_name}\n"
    "users:\n"
    "- name: cloudmesh-reader\n"
    "  user:\n"
    f"    token: {token}\n",
    encoding="utf-8",
)
path.chmod(0o600)
PY

setup_complete=1
echo "Disposable Kind cluster ready: $cluster_name"
echo "Restricted kubeconfig: $reader_kubeconfig"
echo "Kubernetes context: $context_name"
echo "CLOUDMESH_KUBE_CLUSTER_ID: $cluster_name"
