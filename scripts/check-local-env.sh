#!/usr/bin/env bash
set -euo pipefail

required=(
  CLOUDMESH_MODE
  CLOUDMESH_HTTP_ADDR
  CLOUDMESH_APP_ORIGIN
  CLOUDMESH_HTTPS_CERT
  CLOUDMESH_HTTPS_KEY
  CLOUDMESH_OIDC_ISSUER
  CLOUDMESH_OIDC_CA_FILE
  CLOUDMESH_OIDC_CLIENT_SECRET
  CLOUDMESH_OIDC_CALLBACK_URL
  CLOUDMESH_OIDC_POST_LOGOUT_URL
  CLOUDMESH_OIDC_ALGORITHMS
  CLOUDMESH_AUTHORIZATION_MAPPING_FILE
)

missing=0
for name in "${required[@]}"; do
  if [[ -z "${!name:-}" ]]; then
    echo "Missing environment variable: $name" >&2
    missing=1
  fi
done

if (( missing )); then
  exit 1
fi

if [[ ! -f "${CLOUDMESH_HTTPS_CERT}" || ! -f "${CLOUDMESH_HTTPS_KEY}" ]]; then
  echo "Configured TLS certificate or key file is missing." >&2
  exit 1
fi

if [[ ! -f "${CLOUDMESH_OIDC_CA_FILE}" ]]; then
  echo "Configured OIDC CA bundle is missing." >&2
  exit 1
fi

if [[ ! -f "${CLOUDMESH_AUTHORIZATION_MAPPING_FILE}" ]]; then
  echo "Configured authorization mapping file is missing." >&2
  exit 1
fi

if ! mapping_mode="$(stat -c '%a' "${CLOUDMESH_AUTHORIZATION_MAPPING_FILE}" 2>/dev/null)"; then
  echo "Could not inspect authorization mapping file permissions." >&2
  exit 1
fi

if (( (8#$mapping_mode & 077) != 0 )); then
  echo "Authorization mapping file must not grant group or other permissions." >&2
  exit 1
fi

echo "Local environment prerequisite check passed."
