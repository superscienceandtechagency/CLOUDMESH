#!/usr/bin/env bash
set -euo pipefail

container_name="${CLOUDMESH_KEYCLOAK_CONTAINER:-cloudmesh-phase15-keycloak}"

if ! command -v docker >/dev/null 2>&1; then
  echo "Docker is unavailable." >&2
  exit 1
fi

if docker ps -a --format '{{.Names}}' | grep -Fxq "$container_name"; then
  docker rm -f "$container_name" >/dev/null
fi

echo "Local Keycloak container stopped."
