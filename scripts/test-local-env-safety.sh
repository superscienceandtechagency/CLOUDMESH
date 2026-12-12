#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

if grep -q '^CLOUDMESH_OIDC_CLIENT_ID=' "$repo_root/.env.example"; then
  echo ".env.example unexpectedly documents the unused OIDC client ID variable" >&2
  exit 1
fi
for name in \
  CLOUDMESH_MODE CLOUDMESH_HTTP_ADDR CLOUDMESH_APP_ORIGIN \
  CLOUDMESH_HTTPS_CERT CLOUDMESH_HTTPS_KEY \
  CLOUDMESH_OIDC_ISSUER CLOUDMESH_OIDC_CA_FILE \
  CLOUDMESH_OIDC_CLIENT_SECRET CLOUDMESH_OIDC_CALLBACK_URL \
  CLOUDMESH_OIDC_POST_LOGOUT_URL CLOUDMESH_OIDC_ALGORITHMS \
  CLOUDMESH_OIDC_JWKS_MAX_AGE CLOUDMESH_SESSION_IDLE_TIMEOUT \
  CLOUDMESH_SESSION_ABSOLUTE_TIMEOUT CLOUDMESH_TRANSACTION_TTL \
  CLOUDMESH_CLOCK_SKEW CLOUDMESH_KUBECONFIG CLOUDMESH_KUBE_CONTEXT \
  CLOUDMESH_KUBE_CLUSTER_ID CLOUDMESH_KUBE_REQUEST_TIMEOUT \
  CLOUDMESH_REQUEST_TIMEOUT CLOUDMESH_SHUTDOWN_TIMEOUT \
  CLOUDMESH_LOG_LEVEL CLOUDMESH_AUTHORIZATION_MAPPING_FILE; do
  if ! grep -q "^${name}=" "$repo_root/.env.example"; then
    echo ".env.example is missing $name" >&2
    exit 1
  fi
done

touch "$tmp/cert.pem" "$tmp/key.pem" "$tmp/oidc-ca.pem" "$tmp/mapping.yaml"

export CLOUDMESH_MODE=development
export CLOUDMESH_HTTP_ADDR=127.0.0.1:8080
export CLOUDMESH_APP_ORIGIN=https://localhost:8443
export CLOUDMESH_HTTPS_CERT="$tmp/cert.pem"
export CLOUDMESH_HTTPS_KEY="$tmp/key.pem"
export CLOUDMESH_OIDC_ISSUER=https://localhost:8443/realms/cloudmesh-local
export CLOUDMESH_OIDC_CA_FILE="$tmp/oidc-ca.pem"
export CLOUDMESH_OIDC_CLIENT_SECRET=placeholder
export CLOUDMESH_OIDC_CALLBACK_URL=https://localhost:8443/auth/oidc/callback
export CLOUDMESH_OIDC_POST_LOGOUT_URL=https://localhost:8443/
export CLOUDMESH_OIDC_ALGORITHMS=RS256
export CLOUDMESH_AUTHORIZATION_MAPPING_FILE="$tmp/mapping.yaml"

chmod 0640 "$tmp/mapping.yaml"
if "$repo_root/scripts/check-local-env.sh" >/dev/null 2>&1; then
  echo "group-writable authorization mapping was accepted" >&2
  exit 1
fi

chmod 0600 "$tmp/mapping.yaml"
"$repo_root/scripts/check-local-env.sh" >/dev/null
echo "local environment permission checks passed"
