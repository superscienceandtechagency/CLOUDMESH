#!/usr/bin/env bash
set -euo pipefail

if [[ $# -ne 1 || "${1:-}" != "--force" ]]; then
  echo "Refusing cleanup without --force." >&2
  exit 1
fi

container_name="${CLOUDMESH_KEYCLOAK_CONTAINER:-cloudmesh-phase15-keycloak}"
expected_container_name="cloudmesh-phase15-keycloak"
if [[ "$container_name" != "$expected_container_name" ]]; then
  echo "Refusing cleanup: Keycloak container identity does not match the CLOUDMESH disposable local container." >&2
  exit 1
fi

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
local_dir="$repo_root/.local"
keycloak_dir="$local_dir/cloudmesh-keycloak"
tls_dir="$local_dir/cloudmesh-tls"

if [[ -L "$local_dir" || ( -e "$local_dir" && ! -d "$local_dir" ) ]]; then
  echo "Refusing cleanup: repository local directory is missing or unsafe." >&2
  exit 1
fi
for path in "$keycloak_dir" "$tls_dir"; do
  if [[ -L "$path" || ( -e "$path" && ! -d "$path" ) ]]; then
    echo "Refusing cleanup: generated Keycloak path is symlinked or unsafe." >&2
    exit 1
  fi
  resolved="$(realpath -m -- "$path")"
  if [[ "$resolved" != "$local_dir/"* ]]; then
    echo "Refusing cleanup: generated Keycloak path resolves outside repository local data." >&2
    exit 1
  fi
done

if command -v docker >/dev/null 2>&1 && docker ps -a --format '{{.Names}}' | grep -Fxq "$container_name"; then
  if ! labels="$(docker inspect --format '{{ index .Config.Labels "io.cloudmesh.owner" }}|{{ index .Config.Labels "io.cloudmesh.lifecycle" }}' "$container_name" 2>/dev/null)" ||
    [[ "$labels" != "cloudmesh-local-keycloak|phase15-local-keycloak" ]]; then
    echo "Refusing cleanup: container ownership labels are missing or incorrect." >&2
    exit 1
  fi
  docker rm -f "$container_name" >/dev/null
fi

for path in "$keycloak_dir" "$tls_dir"; do
  if [[ -d "$path" ]]; then
    rm -rf -- "$path"
  fi
done

echo "Disposable local Keycloak container, TLS, and secret files cleaned up."
