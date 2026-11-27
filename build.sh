#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$ROOT"
export GOCACHE="${GOCACHE_DIR:-${GOCACHE:-$ROOT/.cache/go-build}}"

go run ./scripts/build --target native
./rqdata --help
