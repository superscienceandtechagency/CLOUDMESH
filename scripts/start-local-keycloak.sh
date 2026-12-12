#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
local_dir="$repo_root/.local"
keycloak_dir="$local_dir/cloudmesh-keycloak"
tls_dir="$local_dir/cloudmesh-tls"
cert="$tls_dir/cloudmesh-cert.pem"
key="$tls_dir/cloudmesh-key.pem"

container_name="${CLOUDMESH_KEYCLOAK_CONTAINER:-cloudmesh-phase15-keycloak}"
expected_container_name="cloudmesh-phase15-keycloak"
if [[ "$container_name" != "$expected_container_name" ]]; then
  echo "Refusing setup: Keycloak container identity does not match the CLOUDMESH disposable local container." >&2
  exit 1
fi

port="${CLOUDMESH_KEYCLOAK_PORT:-8444}"
if [[ ! "$port" =~ ^[0-9]+$ ]] || (( 10#$port < 1 || 10#$port > 65535)); then
  echo "Refusing setup: CLOUDMESH_KEYCLOAK_PORT must be an integer from 1 through 65535." >&2
  exit 1
fi

for command in docker openssl curl python3 realpath; do
  if ! command -v "$command" >/dev/null 2>&1; then
    echo "Missing prerequisite: $command" >&2
    exit 1
  fi
done

image="${CLOUDMESH_KEYCLOAK_IMAGE:-quay.io/keycloak/keycloak:26.2.5}"

if [[ -L "$local_dir" || ( -e "$local_dir" && ! -d "$local_dir" ) ]]; then
  echo "Refusing setup: repository local directory is symlinked or unsafe." >&2
  exit 1
fi
for path in "$keycloak_dir" "$tls_dir"; do
  if [[ -L "$path" || ( -e "$path" && ! -d "$path" ) ]]; then
    echo "Refusing setup: generated Keycloak path is symlinked or unsafe." >&2
    exit 1
  fi
  resolved="$(realpath -m -- "$path")"
  if [[ "$resolved" != "$local_dir/"* ]]; then
    echo "Refusing setup: generated Keycloak path resolves outside repository local data." >&2
    exit 1
  fi
done

if [[ -L "$cert" || -L "$key" || ! -f "$cert" || ! -f "$key" ]]; then
  echo "Refusing setup: TLS certificate and key must be regular files." >&2
  exit 1
fi
for path in "$cert" "$key"; do
  resolved="$(realpath -m -- "$path")"
  if [[ "$resolved" != "$tls_dir/"* ]]; then
    echo "Refusing setup: TLS path resolves outside repository local data." >&2
    exit 1
  fi
done

docker info >/dev/null 2>&1 || {
  echo "Docker daemon is unavailable." >&2
  exit 1
}

mkdir -p "$local_dir" "$keycloak_dir"
chmod 700 "$keycloak_dir"
umask 077

if docker ps -a --format '{{.Names}}' | grep -Fxq "$container_name"; then
  echo "Refusing to overwrite existing Keycloak container: $container_name" >&2
  exit 1
fi

admin_password="${KEYCLOAK_ADMIN_PASSWORD:-}"
if [[ -z "$admin_password" ]]; then
  admin_password="$(openssl rand -base64 32)"
fi
user_password="$(openssl rand -base64 24)"

admin_password_file="$keycloak_dir/admin-password"
user_password_file="$keycloak_dir/test-user-password"
printf '%s' "$admin_password" > "$admin_password_file"
printf '%s' "$user_password" > "$user_password_file"
chmod 600 "$admin_password_file" "$user_password_file"

docker run -d --name "$container_name" \
  --label "io.cloudmesh.owner=cloudmesh-local-keycloak" \
  --label "io.cloudmesh.lifecycle=phase15-local-keycloak" \
  -p "127.0.0.1:${port}:8443" \
  -v "$tls_dir:/opt/keycloak/certs:ro" \
  -e KC_BOOTSTRAP_ADMIN_USERNAME=admin \
  -e KC_BOOTSTRAP_ADMIN_PASSWORD="$admin_password" \
  -e KC_HTTPS_CERTIFICATE_FILE=/opt/keycloak/certs/cloudmesh-cert.pem \
  -e KC_HTTPS_CERTIFICATE_KEY_FILE=/opt/keycloak/certs/cloudmesh-key.pem \
  -e KC_HOSTNAME_STRICT=false \
  "$image" start-dev >/dev/null

echo "Waiting for local Keycloak HTTPS readiness..."
ready=0
for _ in $(seq 1 180); do
  if curl --fail --silent --show-error --cacert "$cert" "https://localhost:${port}/realms/master/.well-known/openid-configuration" >/dev/null 2>&1; then
    ready=1
    break
  fi
  sleep 1
done

if (( ! ready)); then
  echo "Local Keycloak did not become ready; container logs are available with Docker." >&2
  exit 1
fi

issuer="https://localhost:${port}"
python3 - "$issuer" "$admin_password_file" "$user_password_file" "$keycloak_dir" "$cert" <<'PY'
import json
import secrets
import ssl
import sys
import urllib.parse
import urllib.request
import urllib.error
from pathlib import Path

issuer, admin_file, user_file, local_dir, ca_file = sys.argv[1:]
base = issuer

def request(method, path, data=None, token=None):
    body = None
    headers = {"Accept": "application/json"}
    if data is not None:
        body = json.dumps(data).encode("utf-8")
        headers["Content-Type"] = "application/json"
    if token:
        headers["Authorization"] = "Bearer " + token
    req = urllib.request.Request(base + path, data=body, headers=headers, method=method)
    try:
        with urllib.request.urlopen(req, context=ssl_context(ca_file)) as response:
            raw = response.read()
            return response.status, raw
    except urllib.error.HTTPError as exc:
        raw = exc.read()
        raise RuntimeError(f"Keycloak API failure: HTTP {exc.code}") from None

def ssl_context(ca_path):
    return ssl.create_default_context(cafile=ca_path)

admin_password = Path(admin_file).read_text(encoding="utf-8")
form = urllib.parse.urlencode({
    "grant_type": "password",
    "client_id": "admin-cli",
    "username": "admin",
    "password": admin_password,
}).encode("utf-8")
req = urllib.request.Request(
    base + "/realms/master/protocol/openid-connect/token",
    data=form,
    headers={"Content-Type": "application/x-www-form-urlencoded"},
    method="POST",
)
with urllib.request.urlopen(req, context=ssl_context(ca_file)) as response:
    token = json.loads(response.read().decode("utf-8"))["access_token"]

realm = {
    "realm": "cloudmesh-local",
    "enabled": True,
    "loginWithEmailAllowed": False,
    "registrationAllowed": False,
    "resetPasswordAllowed": False,
}
request("POST", "/admin/realms", realm, token)

client_secret = secrets.token_urlsafe(32)
client = {
    "clientId": "cloudmesh-bff-local",
    "name": "CLOUDMESH Local BFF",
    "enabled": True,
    "protocol": "openid-connect",
    "publicClient": False,
    "standardFlowEnabled": True,
    "directAccessGrantsEnabled": False,
    "implicitFlowEnabled": False,
    "serviceAccountsEnabled": False,
    "clientAuthenticatorType": "client-secret",
    "secret": client_secret,
    "redirectUris": ["https://localhost:8443/auth/oidc/callback"],
    "attributes": {
        "pkce.code.challenge.method": "S256",
        "post.logout.redirect.uris": "https://localhost:8443/",
    },
}
request("POST", "/admin/realms/cloudmesh-local/clients", client, token)

user_password = Path(user_file).read_text(encoding="utf-8")
test_user = {
    "username": "cloudmesh-test",
    "enabled": True,
    "email": "cloudmesh-test@example.invalid",
    "firstName": "CLOUDMESH",
    "lastName": "Test",
    "emailVerified": True,
    "requiredActions": [],
    "credentials": [{
        "type": "password",
        "value": user_password,
        "temporary": False,
    }],
}
request("POST", "/admin/realms/cloudmesh-local/users", test_user, token)

secret_file = Path(local_dir) / "client-secret"
secret_file.write_text(client_secret, encoding="utf-8")
secret_file.chmod(0o600)
PY

echo "Local Keycloak realm/client setup complete."
echo "Issuer: https://localhost:${port}/realms/cloudmesh-local"
echo "Secret and test password files are under $keycloak_dir."
