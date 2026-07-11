#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
export CGO_ENABLED=0
echo "==> go vet"; go vet ./...
echo "==> go build"; go build ./...
if [[ "${1:-}" == "--test" ]]; then
  shift
  echo "==> go test"; go test "$@" ./...
fi
echo "OK"
