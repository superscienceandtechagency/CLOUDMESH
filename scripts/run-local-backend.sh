#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."

"$(dirname "$0")/check-local-go.sh"
"$(dirname "$0")/check-local-env.sh"

export GOTOOLCHAIN="go$(tr -d '[:space:]' < .go-version)"
exec go run ./backend/cmd/cloudmesh-bff
