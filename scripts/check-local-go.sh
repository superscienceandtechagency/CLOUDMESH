#!/usr/bin/env bash
set -euo pipefail

if ! command -v go >/dev/null 2>&1; then
  echo "Go is not available in PATH." >&2
  exit 1
fi

if [[ -z "${GOTOOLCHAIN:-}" && -f .go-version ]]; then
  export GOTOOLCHAIN="go$(tr -d '[:space:]' < .go-version)"
fi

actual="$(GOTOOLCHAIN="${GOTOOLCHAIN:-auto}" go version 2>/dev/null)" || {
  echo "Go toolchain verification failed." >&2
  exit 1
}
echo "$actual"
