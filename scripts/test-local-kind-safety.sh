#!/usr/bin/env bash
set -euo pipefail

source_root="$(cd "$(dirname "$0")/.." && pwd -P)"
temporary_root="$(mktemp -d)"
trap 'rm -rf -- "$temporary_root"' EXIT

bin="$temporary_root/bin"
mkdir -p "$bin"
cat > "$bin/kind" <<'SH'
#!/usr/bin/env bash
set -euo pipefail
if [[ "$1" == "get" && "$2" == "clusters" ]]; then
  printf '%s\n' "$TEST_CLUSTER_NAME"
elif [[ "$1" == "delete" && "$2" == "cluster" ]]; then
  printf '%s\n' "$*" >> "$TEST_DELETE_LOG"
else
  exit 2
fi
SH
cat > "$bin/docker" <<'SH'
#!/usr/bin/env bash
set -euo pipefail
if [[ "$1" != "inspect" || "$4" != "$TEST_CONTAINER_ID" ]]; then
  exit 2
fi
case "$3" in
  "{{.Id}}") printf '%s\n' "$TEST_CONTAINER_ID" ;;
  *io.x-k8s.kind.cluster*) printf '%s\n' "$TEST_CLUSTER_NAME" ;;
  *) exit 2 ;;
esac
SH
chmod 700 "$bin/kind" "$bin/docker"

cluster_name="cloudmesh-phase16-a1b2c3d4e5f6"
container_id="0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

prepare_fixture() {
  local fixture="$1"
  local state_dir="$fixture/repo/.local/cloudmesh-kind"
  mkdir -p "$fixture/repo/scripts" "$state_dir" "$fixture/bin"
  cp "$source_root/scripts/cleanup-local-kind.sh" "$fixture/repo/scripts/"
  cp "$bin/kind" "$fixture/bin/"
  cp "$bin/docker" "$fixture/bin/"
  printf 'cloudmesh-kind-owner-v1\n%s\n%s\n' "$cluster_name" "$container_id" > "$state_dir/ownership"
  printf 'generated admin kubeconfig\n' > "$state_dir/kind-admin.kubeconfig"
  printf 'generated reader kubeconfig\n' > "$state_dir/reader.kubeconfig"
  printf 'user data\n' > "$fixture/repo/.local/unrelated-data"
  : > "$fixture/delete.log"
}

run_cleanup() {
  local fixture="$1"
  shift
  PATH="$fixture/bin:$PATH" \
    TEST_CLUSTER_NAME="$cluster_name" \
    TEST_CONTAINER_ID="${TEST_CONTAINER_ID_OVERRIDE:-$container_id}" \
    TEST_DELETE_LOG="$fixture/delete.log" \
    "$fixture/repo/scripts/cleanup-local-kind.sh" "$@"
}

fixture="$temporary_root/no-force"
prepare_fixture "$fixture"
printf 'user kubeconfig\n' > "$fixture/user-kubeconfig"
if CLOUDMESH_KIND_CLUSTER=unrelated CLOUDMESH_KIND_KUBECONFIG="$fixture/user-kubeconfig" \
  run_cleanup "$fixture" > "$fixture/output" 2>&1; then
  echo "cleanup without --force unexpectedly succeeded" >&2
  exit 1
fi
[[ -f "$fixture/repo/.local/cloudmesh-kind/kind-admin.kubeconfig" ]]
[[ -f "$fixture/repo/.local/cloudmesh-kind/reader.kubeconfig" ]]
[[ -f "$fixture/user-kubeconfig" ]]
[[ ! -s "$fixture/delete.log" ]]

fixture="$temporary_root/identity-mismatch"
prepare_fixture "$fixture"
if TEST_CONTAINER_ID_OVERRIDE=ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff \
  run_cleanup "$fixture" --force > "$fixture/output" 2>&1; then
  echo "cleanup accepted a mismatched cluster identity" >&2
  exit 1
fi
[[ -f "$fixture/repo/.local/cloudmesh-kind/kind-admin.kubeconfig" ]]
[[ -f "$fixture/repo/.local/cloudmesh-kind/reader.kubeconfig" ]]
[[ ! -s "$fixture/delete.log" ]]

fixture="$temporary_root/unexpected-state"
prepare_fixture "$fixture"
printf 'unrelated data\n' > "$fixture/repo/.local/cloudmesh-kind/keep-me"
if run_cleanup "$fixture" --force > "$fixture/output" 2>&1; then
  echo "cleanup accepted unrelated generated-state contents" >&2
  exit 1
fi
[[ -f "$fixture/repo/.local/cloudmesh-kind/keep-me" ]]
[[ ! -s "$fixture/delete.log" ]]

fixture="$temporary_root/valid"
prepare_fixture "$fixture"
printf 'user kubeconfig\n' > "$fixture/user-kubeconfig"
if ! CLOUDMESH_KIND_CLUSTER=unrelated CLOUDMESH_KIND_KUBECONFIG="$fixture/user-kubeconfig" \
  run_cleanup "$fixture" --force > "$fixture/output" 2>&1; then
  cat "$fixture/output" >&2
  exit 1
fi
grep -Fq "delete cluster --name $cluster_name --kubeconfig $fixture/repo/.local/cloudmesh-kind/kind-admin.kubeconfig" "$fixture/delete.log"
[[ ! -e "$fixture/repo/.local/cloudmesh-kind/kind-admin.kubeconfig" ]]
[[ ! -e "$fixture/repo/.local/cloudmesh-kind/reader.kubeconfig" ]]
[[ ! -e "$fixture/repo/.local/cloudmesh-kind/ownership" ]]
[[ -f "$fixture/repo/.local/unrelated-data" ]]
[[ -f "$fixture/user-kubeconfig" ]]

fixture="$temporary_root/setup"
setup_repo="$fixture/repo"
setup_bin="$fixture/bin"
mkdir -p "$setup_repo/scripts" "$setup_bin"
cp "$source_root/scripts/setup-local-kind.sh" "$setup_repo/scripts/"
cat > "$setup_bin/openssl" <<'SH'
#!/usr/bin/env bash
set -euo pipefail
[[ "$1" == "rand" && "$2" == "-hex" && "$3" == "6" ]]
printf '%s\n' 'a1b2c3d4e5f6'
SH
cat > "$setup_bin/kind" <<'SH'
#!/usr/bin/env bash
set -euo pipefail
if [[ "$1" == "get" && "$2" == "clusters" ]]; then
  exit 0
fi
if [[ "$1" == "create" && "$2" == "cluster" ]]; then
  while (($#)); do
    if [[ "$1" == "--kubeconfig" ]]; then
      shift
      : > "$1"
      exit 0
    fi
    shift
  done
fi
exit 2
SH
cat > "$setup_bin/docker" <<'SH'
#!/usr/bin/env bash
set -euo pipefail
if [[ "$1" == "info" ]]; then
  exit 0
fi
if [[ "$1" == "inspect" && "$3" == "{{.Id}}" && "$4" == "${TEST_CLUSTER_NAME}-control-plane" ]]; then
  printf '%s\n' "$TEST_CONTAINER_ID"
  exit 0
fi
if [[ "$1" == "inspect" && "$4" == "$TEST_CONTAINER_ID" && "$3" == *io.x-k8s.kind.cluster* ]]; then
  printf '%s\n' "$TEST_CLUSTER_NAME"
  exit 0
fi
exit 2
SH
cat > "$setup_bin/kubectl" <<'SH'
#!/usr/bin/env bash
set -euo pipefail
printf '%s\n' "$*" >> "$TEST_KUBECTL_LOG"
if [[ "$*" == *" config view "* ]]; then
  printf '%s\n' '{"clusters":[{"cluster":{"server":"https://127.0.0.1:6443","certificate-authority-data":"Y2E="}}]}'
elif [[ "$*" == *" create token "* ]]; then
  printf '%s\n' 'synthetic-test-token'
fi
SH
chmod 700 "$setup_bin/openssl" "$setup_bin/kind" "$setup_bin/docker" "$setup_bin/kubectl"
TEST_CLUSTER_NAME="cloudmesh-phase16-a1b2c3d4e5f6"
TEST_CONTAINER_ID="$container_id"
TEST_KUBECTL_LOG="$fixture/kubectl.log"
printf 'user kubeconfig\n' > "$fixture/user-kubeconfig"
if ! PATH="$setup_bin:$PATH" \
  TEST_CLUSTER_NAME="$TEST_CLUSTER_NAME" \
  TEST_CONTAINER_ID="$TEST_CONTAINER_ID" \
  TEST_KUBECTL_LOG="$TEST_KUBECTL_LOG" \
  CLOUDMESH_KIND_CLUSTER=unrelated \
  CLOUDMESH_KIND_KUBECONFIG="$fixture/user-kubeconfig" \
  "$setup_repo/scripts/setup-local-kind.sh" > "$fixture/output" 2>&1; then
  cat "$fixture/output" >&2
  exit 1
fi
admin_kubeconfig="$setup_repo/.local/cloudmesh-kind/kind-admin.kubeconfig"
reader_kubeconfig="$setup_repo/.local/cloudmesh-kind/reader.kubeconfig"
[[ -f "$admin_kubeconfig" && "$(stat -c '%a' "$admin_kubeconfig")" == "600" ]]
[[ -f "$reader_kubeconfig" && "$(stat -c '%a' "$reader_kubeconfig")" == "600" ]]
[[ -f "$fixture/user-kubeconfig" ]]
grep -Fq "$TEST_CLUSTER_NAME" "$setup_repo/.local/cloudmesh-kind/ownership"
while IFS= read -r call; do
  [[ "$call" == "--kubeconfig $admin_kubeconfig --context kind-$TEST_CLUSTER_NAME "* ]]
done < "$TEST_KUBECTL_LOG"
grep -Fq 'Disposable Kind cluster ready: cloudmesh-phase16-a1b2c3d4e5f6' "$fixture/output"

echo "Local kind cleanup safety tests passed."
