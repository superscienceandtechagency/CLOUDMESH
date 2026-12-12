#!/usr/bin/env bash
set -euo pipefail

source_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
temporary_root="$(mktemp -d)"
trap 'rm -rf -- "$temporary_root"' EXIT

bin="$temporary_root/bin"
mkdir -p "$bin"
cat > "$bin/docker" <<'SH'
#!/usr/bin/env bash
set -euo pipefail
printf '%s\n' "$*" >> "$TEST_DOCKER_LOG"
case "$1" in
  info) exit 0 ;;
  ps) printf '%s\n' "${TEST_CONTAINER_NAME:-}" ;;
  run) exit 0 ;;
  inspect)
    if [[ "${TEST_LABELS:-missing}" == "missing" ]]; then
      exit 1
    fi
    printf '%s\n' "$TEST_LABELS"
    ;;
  rm) exit 0 ;;
  *) exit 2 ;;
esac
SH
cat > "$bin/openssl" <<'SH'
#!/usr/bin/env bash
set -euo pipefail
[[ "$1" == "rand" ]]
printf '%s\n' 'synthetic-secret'
SH
cat > "$bin/curl" <<'SH'
#!/usr/bin/env bash
set -euo pipefail
exit 0
SH
cat > "$bin/python3" <<'SH'
#!/usr/bin/env bash
set -euo pipefail
exit 0
SH
chmod 700 "$bin/docker" "$bin/openssl" "$bin/curl" "$bin/python3"

prepare_cleanup_fixture() {
  local fixture="$1"
  mkdir -p "$fixture/repo/scripts" "$fixture/repo/.local/cloudmesh-keycloak" \
    "$fixture/repo/.local/cloudmesh-tls" "$fixture/caller" "$fixture/bin"
  cp "$source_root/scripts/cleanup-local-keycloak.sh" "$fixture/repo/scripts/"
  cp "$bin/docker" "$fixture/bin/"
  printf 'repo keycloak data\n' > "$fixture/repo/.local/cloudmesh-keycloak/sentinel"
  printf 'repo tls data\n' > "$fixture/repo/.local/cloudmesh-tls/sentinel"
  : > "$fixture/docker.log"
}

run_cleanup() {
  local fixture="$1"
  shift
  (
    cd "$fixture/caller"
    PATH="$fixture/bin:$PATH" \
      TEST_CONTAINER_NAME="${TEST_CONTAINER_NAME:-cloudmesh-phase15-keycloak}" \
      TEST_LABELS="${TEST_LABELS:-cloudmesh-local-keycloak|phase15-local-keycloak}" \
      TEST_DOCKER_LOG="$fixture/docker.log" \
      "$fixture/repo/scripts/cleanup-local-keycloak.sh" "$@"
  )
}

prepare_setup_fixture() {
  local fixture="$1"
  mkdir -p "$fixture/repo/scripts" "$fixture/repo/.local/cloudmesh-tls" \
    "$fixture/caller" "$fixture/bin"
  cp "$source_root/scripts/start-local-keycloak.sh" "$fixture/repo/scripts/"
  for tool in docker openssl curl python3; do
    cp "$bin/$tool" "$fixture/bin/"
  done
  printf 'synthetic cert\n' > "$fixture/repo/.local/cloudmesh-tls/cloudmesh-cert.pem"
  printf 'synthetic key\n' > "$fixture/repo/.local/cloudmesh-tls/cloudmesh-key.pem"
  : > "$fixture/docker.log"
}

run_setup() {
  local fixture="$1"
  shift
  (
    cd "$fixture/caller"
    PATH="$fixture/bin:$PATH" \
      TEST_DOCKER_LOG="$fixture/docker.log" \
      "$fixture/repo/scripts/start-local-keycloak.sh" "$@"
  )
}

fixture="$temporary_root/setup-outside-repo"
prepare_setup_fixture "$fixture"
if ! run_setup "$fixture" > "$fixture/output" 2>&1; then
  cat "$fixture/output" >&2
  exit 1
fi
[[ -f "$fixture/repo/.local/cloudmesh-keycloak/admin-password" ]]
[[ -f "$fixture/repo/.local/cloudmesh-keycloak/test-user-password" ]]
[[ ! -e "$fixture/caller/.local" ]]
grep -Fq -- "--label io.cloudmesh.owner=cloudmesh-local-keycloak" "$fixture/docker.log"
grep -Fq -- "--label io.cloudmesh.lifecycle=phase15-local-keycloak" "$fixture/docker.log"
grep -Fq -- "-v $fixture/repo/.local/cloudmesh-tls:/opt/keycloak/certs:ro" "$fixture/docker.log"

fixture="$temporary_root/invalid-container"
prepare_setup_fixture "$fixture"
if CLOUDMESH_KEYCLOAK_CONTAINER=unrelated \
  run_setup "$fixture" > "$fixture/output" 2>&1; then
  echo "setup accepted an unrelated container identity" >&2
  exit 1
fi
grep -Fq "container identity" "$fixture/output"
[[ ! -e "$fixture/repo/.local/cloudmesh-keycloak" ]]
[[ ! -s "$fixture/docker.log" ]]

fixture="$temporary_root/invalid-port"
prepare_setup_fixture "$fixture"
if CLOUDMESH_KEYCLOAK_PORT=70000 \
  run_setup "$fixture" > "$fixture/output" 2>&1; then
  echo "setup accepted an invalid port" >&2
  exit 1
fi
grep -Fq "CLOUDMESH_KEYCLOAK_PORT" "$fixture/output"
if [[ -e "$fixture/repo/.local/cloudmesh-keycloak" ]]; then
  echo "invalid port setup created a Keycloak directory" >&2
  cat "$fixture/output" >&2
  cat "$fixture/docker.log" >&2
  exit 1
fi
[[ ! -s "$fixture/docker.log" ]]

fixture="$temporary_root/local-symlink"
prepare_setup_fixture "$fixture"
external="$fixture/external-local"
mkdir -p "$external"
rm -rf -- "$fixture/repo/.local"
ln -s "$external" "$fixture/repo/.local"
if run_setup "$fixture" > "$fixture/output" 2>&1; then
  echo "setup accepted a symlinked repository local directory" >&2
  exit 1
fi
grep -Fq "unsafe" "$fixture/output"
[[ -L "$fixture/repo/.local" ]]
[[ ! -s "$fixture/docker.log" ]]

fixture="$temporary_root/local-file"
prepare_setup_fixture "$fixture"
rm -rf -- "$fixture/repo/.local"
printf 'not a directory\n' > "$fixture/repo/.local"
if run_setup "$fixture" > "$fixture/output" 2>&1; then
  echo "setup accepted a regular-file repository local path" >&2
  exit 1
fi
grep -Fq "unsafe" "$fixture/output"
[[ ! -s "$fixture/docker.log" ]]

fixture="$temporary_root/keycloak-symlink"
prepare_setup_fixture "$fixture"
external="$fixture/external-keycloak"
mkdir -p "$external"
ln -s "$external" "$fixture/repo/.local/cloudmesh-keycloak"
if run_setup "$fixture" > "$fixture/output" 2>&1; then
  echo "setup accepted a symlinked Keycloak path" >&2
  exit 1
fi
grep -Fq "unsafe" "$fixture/output"
[[ -L "$fixture/repo/.local/cloudmesh-keycloak" ]]
[[ ! -s "$fixture/docker.log" ]]

fixture="$temporary_root/tls-symlink"
prepare_setup_fixture "$fixture"
external="$fixture/external-tls"
mkdir -p "$external"
rm -rf -- "$fixture/repo/.local/cloudmesh-tls"
ln -s "$external" "$fixture/repo/.local/cloudmesh-tls"
if run_setup "$fixture" > "$fixture/output" 2>&1; then
  echo "setup accepted a symlinked TLS path" >&2
  exit 1
fi
grep -Fq "unsafe" "$fixture/output"
[[ -L "$fixture/repo/.local/cloudmesh-tls" ]]
[[ ! -s "$fixture/docker.log" ]]

fixture="$temporary_root/nonregular-cert"
prepare_setup_fixture "$fixture"
rm -f -- "$fixture/repo/.local/cloudmesh-tls/cloudmesh-cert.pem"
mkdir "$fixture/repo/.local/cloudmesh-tls/cloudmesh-cert.pem"
if run_setup "$fixture" > "$fixture/output" 2>&1; then
  echo "setup accepted a non-regular certificate" >&2
  exit 1
fi
grep -Fq "regular" "$fixture/output"
[[ ! -e "$fixture/repo/.local/cloudmesh-keycloak" ]]
[[ ! -s "$fixture/docker.log" ]]

fixture="$temporary_root/nonregular-key"
prepare_setup_fixture "$fixture"
rm -f -- "$fixture/repo/.local/cloudmesh-tls/cloudmesh-key.pem"
mkdir "$fixture/repo/.local/cloudmesh-tls/cloudmesh-key.pem"
if run_setup "$fixture" > "$fixture/output" 2>&1; then
  echo "setup accepted a non-regular key" >&2
  exit 1
fi
grep -Fq "regular" "$fixture/output"
[[ ! -e "$fixture/repo/.local/cloudmesh-keycloak" ]]
[[ ! -s "$fixture/docker.log" ]]

fixture="$temporary_root/no-force"
prepare_cleanup_fixture "$fixture"
if run_cleanup "$fixture" > "$fixture/output" 2>&1; then
  echo "cleanup without --force unexpectedly succeeded" >&2
  exit 1
fi
[[ -f "$fixture/repo/.local/cloudmesh-keycloak/sentinel" ]]
[[ -f "$fixture/repo/.local/cloudmesh-tls/sentinel" ]]
! grep -Fq "rm -f" "$fixture/docker.log"

fixture="$temporary_root/extra-argument"
prepare_cleanup_fixture "$fixture"
if run_cleanup "$fixture" --force unexpected > "$fixture/output" 2>&1; then
  echo "cleanup accepted an unexpected argument" >&2
  exit 1
fi
[[ -f "$fixture/repo/.local/cloudmesh-keycloak/sentinel" ]]
[[ -f "$fixture/repo/.local/cloudmesh-tls/sentinel" ]]
! grep -Fq "rm -f" "$fixture/docker.log"

fixture="$temporary_root/unrelated-container"
prepare_cleanup_fixture "$fixture"
if TEST_CONTAINER_NAME=unrelated-container \
  CLOUDMESH_KEYCLOAK_CONTAINER=unrelated-container \
  run_cleanup "$fixture" --force > "$fixture/output" 2>&1; then
  echo "cleanup accepted an unrelated container identity" >&2
  exit 1
fi
[[ -f "$fixture/repo/.local/cloudmesh-keycloak/sentinel" ]]
[[ -f "$fixture/repo/.local/cloudmesh-tls/sentinel" ]]
[[ ! -s "$fixture/docker.log" ]]

fixture="$temporary_root/missing-labels"
prepare_cleanup_fixture "$fixture"
if TEST_LABELS=missing run_cleanup "$fixture" --force > "$fixture/output" 2>&1; then
  echo "cleanup accepted a container with missing ownership labels" >&2
  exit 1
fi
grep -Fq "ownership" "$fixture/output"
[[ -f "$fixture/repo/.local/cloudmesh-keycloak/sentinel" ]]
[[ -f "$fixture/repo/.local/cloudmesh-tls/sentinel" ]]
! grep -Fq "rm -f" "$fixture/docker.log"

fixture="$temporary_root/incorrect-labels"
prepare_cleanup_fixture "$fixture"
if TEST_LABELS="unrelated-owner|phase15-local-keycloak" \
  run_cleanup "$fixture" --force > "$fixture/output" 2>&1; then
  echo "cleanup accepted incorrect ownership labels" >&2
  exit 1
fi
grep -Fq "ownership" "$fixture/output"
[[ -f "$fixture/repo/.local/cloudmesh-keycloak/sentinel" ]]
[[ -f "$fixture/repo/.local/cloudmesh-tls/sentinel" ]]
! grep -Fq "rm -f" "$fixture/docker.log"

fixture="$temporary_root/verified-cleanup"
prepare_cleanup_fixture "$fixture"
mkdir -p "$fixture/caller/.local/cloudmesh-keycloak" "$fixture/caller/.local/cloudmesh-tls"
printf 'caller keycloak data\n' > "$fixture/caller/.local/cloudmesh-keycloak/sentinel"
printf 'caller tls data\n' > "$fixture/caller/.local/cloudmesh-tls/sentinel"
if ! run_cleanup "$fixture" --force > "$fixture/output" 2>&1; then
  cat "$fixture/output" >&2
  exit 1
fi
[[ ! -e "$fixture/repo/.local/cloudmesh-keycloak" ]]
[[ ! -e "$fixture/repo/.local/cloudmesh-tls" ]]
[[ -f "$fixture/caller/.local/cloudmesh-keycloak/sentinel" ]]
[[ -f "$fixture/caller/.local/cloudmesh-tls/sentinel" ]]
grep -Fq "rm -f cloudmesh-phase15-keycloak" "$fixture/docker.log"

fixture="$temporary_root/keycloak-path-symlink"
prepare_cleanup_fixture "$fixture"
external="$fixture/external-keycloak"
mkdir -p "$external"
printf 'external data\n' > "$external/sentinel"
rm -rf -- "$fixture/repo/.local/cloudmesh-keycloak"
ln -s "$external" "$fixture/repo/.local/cloudmesh-keycloak"
if run_cleanup "$fixture" --force > "$fixture/output" 2>&1; then
  echo "cleanup accepted a symlinked Keycloak path" >&2
  exit 1
fi
[[ -L "$fixture/repo/.local/cloudmesh-keycloak" ]]
[[ -f "$external/sentinel" ]]
[[ ! -s "$fixture/docker.log" ]]

fixture="$temporary_root/local-dir-symlink"
prepare_cleanup_fixture "$fixture"
external="$fixture/external-local"
mkdir -p "$external/cloudmesh-keycloak" "$external/cloudmesh-tls"
printf 'external keycloak data\n' > "$external/cloudmesh-keycloak/sentinel"
printf 'external tls data\n' > "$external/cloudmesh-tls/sentinel"
rm -rf -- "$fixture/repo/.local"
ln -s "$external" "$fixture/repo/.local"
if run_cleanup "$fixture" --force > "$fixture/output" 2>&1; then
  echo "cleanup accepted a symlinked repository local directory" >&2
  exit 1
fi
[[ -L "$fixture/repo/.local" ]]
[[ -f "$external/cloudmesh-keycloak/sentinel" ]]
[[ -f "$external/cloudmesh-tls/sentinel" ]]
[[ ! -s "$fixture/docker.log" ]]

fixture="$temporary_root/tls-path-symlink"
prepare_cleanup_fixture "$fixture"
external="$fixture/external-tls"
mkdir -p "$external"
printf 'external data\n' > "$external/sentinel"
rm -rf -- "$fixture/repo/.local/cloudmesh-tls"
ln -s "$external" "$fixture/repo/.local/cloudmesh-tls"
if run_cleanup "$fixture" --force > "$fixture/output" 2>&1; then
  echo "cleanup accepted a symlinked TLS path" >&2
  exit 1
fi
[[ -L "$fixture/repo/.local/cloudmesh-tls" ]]
[[ -f "$external/sentinel" ]]
[[ ! -s "$fixture/docker.log" ]]

if grep -q '"webOrigins"' "$source_root/scripts/start-local-keycloak.sh"; then
  echo "start-local-keycloak.sh still configures webOrigins" >&2
  exit 1
fi
grep -Fq '"pkce.code.challenge.method": "S256"' "$source_root/scripts/start-local-keycloak.sh"
grep -Fq '"publicClient": False' "$source_root/scripts/start-local-keycloak.sh"
grep -Fq '"clientAuthenticatorType": "client-secret"' "$source_root/scripts/start-local-keycloak.sh"
grep -Fq '"standardFlowEnabled": True' "$source_root/scripts/start-local-keycloak.sh"

echo "Local Keycloak lifecycle safety tests passed."
