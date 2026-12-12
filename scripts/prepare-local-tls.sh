#!/usr/bin/env bash
set -euo pipefail

target="${1:-.local/cloudmesh-tls}"
force="${2:-}"

mkdir -p "$target"
chmod 700 "$target"

cert="$target/cloudmesh-cert.pem"
key="$target/cloudmesh-key.pem"

if [[ -e "$cert" || -e "$key" ]]; then
  if [[ "$force" != "--force" ]]; then
    echo "TLS files already exist; pass --force to replace them." >&2
    exit 1
  fi
fi

if ! command -v openssl >/dev/null 2>&1; then
  echo "openssl is required." >&2
  exit 1
fi

openssl req -x509 -newkey rsa:2048 -nodes -days 30 \
  -keyout "$key" -out "$cert" \
  -subj "/CN=localhost" \
  -addext "subjectAltName=DNS:localhost,IP:127.0.0.1" >/dev/null 2>&1
chmod 600 "$key"
chmod 644 "$cert"
echo "TLS files prepared under $target"
