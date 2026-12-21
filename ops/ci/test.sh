#!/usr/bin/env bash
set -euo pipefail
REPO_ROOT=$(cd "$(dirname "$0")/../.." && pwd)

cd "$REPO_ROOT/platform/core"
go test -count=1 ./...
go vet ./...

cd "$REPO_ROOT"
if ! command -v tlc >/dev/null 2>&1; then
  echo "ERROR: tlc is not installed" >&2
  exit 1
fi
tlc -config platform/specs/RiskKernel.cfg platform/specs/RiskKernel.tla
