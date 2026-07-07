#!/usr/bin/env bash
set -euo pipefail
export PATH="/usr/local/go/bin:$PATH"
cd "$(dirname "$0")/.."
echo "== go version =="
go version
echo "== go env GOPROXY =="
go env GOPROXY
"$@"
