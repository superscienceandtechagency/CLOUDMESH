#!/usr/bin/env bash
set -euo pipefail

if [[ $# -ne 1 || "$1" != "--force" ]]; then
  echo "Refusing cleanup without --force." >&2
  exit 1
fi

repo_root="$(cd "$(dirname "$0")/.." && pwd -P)"
local_dir="$repo_root/.local"
state_dir="$local_dir/cloudmesh-kind"
ownership_file="$state_dir/ownership"
admin_kubeconfig="$state_dir/kind-admin.kubeconfig"
reader_kubeconfig="$state_dir/reader.kubeconfig"

for command in kind docker; do
  if ! command -v "$command" >/dev/null 2>&1; then
    echo "Missing prerequisite: $command" >&2
    exit 1
  fi
done

if [[ -L "$local_dir" || -L "$state_dir" || ! -d "$state_dir" ]]; then
  echo "Refusing cleanup: generated local Kind state directory is missing or unsafe." >&2
  exit 1
fi
if [[ -L "$ownership_file" || ! -f "$ownership_file" ||
  -L "$admin_kubeconfig" || ! -f "$admin_kubeconfig" ||
  -L "$reader_kubeconfig" || ! -f "$reader_kubeconfig" ]]; then
  echo "Refusing cleanup: generated ownership metadata or kubeconfig is missing or unsafe." >&2
  exit 1
fi

shopt -s nullglob dotglob
state_entries=("$state_dir"/*)
for entry in "${state_entries[@]}"; do
  if [[ "$entry" != "$ownership_file" &&
    "$entry" != "$admin_kubeconfig" &&
    "$entry" != "$reader_kubeconfig" ]]; then
    echo "Refusing cleanup: unexpected files exist in generated local Kind state." >&2
    exit 1
  fi
done

mapfile -t ownership < "$ownership_file"
if [[ ${#ownership[@]} -ne 3 || "${ownership[0]}" != "cloudmesh-kind-owner-v1" ]]; then
  echo "Refusing cleanup: ownership metadata is malformed." >&2
  exit 1
fi
cluster_name="${ownership[1]}"
container_id="${ownership[2]}"
if [[ ! "$cluster_name" =~ ^cloudmesh-phase16-[a-f0-9]{12}$ || ! "$container_id" =~ ^[a-f0-9]{64}$ ]]; then
  echo "Refusing cleanup: ownership metadata does not identify a generated CLOUDMESH Kind cluster." >&2
  exit 1
fi

if ! clusters="$(kind get clusters 2>/dev/null)"; then
  echo "Unable to verify local Kind cluster identities." >&2
  exit 1
fi
if grep -Fxq "$cluster_name" <<< "$clusters"; then
  actual_id="$(docker inspect --format '{{.Id}}' "$container_id" 2>/dev/null)" || {
    echo "Refusing cleanup: generated Kind container identity could not be verified." >&2
    exit 1
  }
  actual_cluster="$(docker inspect --format '{{ index .Config.Labels "io.x-k8s.kind.cluster" }}' "$container_id" 2>/dev/null)" || {
    echo "Refusing cleanup: generated Kind cluster label could not be verified." >&2
    exit 1
  }
  if [[ "$actual_id" != "$container_id" || "$actual_cluster" != "$cluster_name" ]]; then
    echo "Refusing cleanup: local Kind cluster identity does not match CLOUDMESH ownership metadata." >&2
    exit 1
  fi
  kind delete cluster --name "$cluster_name" --kubeconfig "$admin_kubeconfig"
fi

rm -f -- "$admin_kubeconfig" "$reader_kubeconfig" "$ownership_file"
rmdir -- "$state_dir"
echo "Verified disposable CLOUDMESH Kind cluster and generated kubeconfigs cleaned up."
