#!/usr/bin/env bash
# usage: scripts/produce.sh <path-to-event.json> [extra producer flags]
set -euo pipefail
cd "$(dirname "$0")/.."

if [[ $# -lt 1 ]]; then
  echo "usage: $0 <event.json> [flags]" >&2
  exit 64
fi

# shellcheck disable=SC1091
source scripts/_env.sh

file="$1"; shift
exec go run ./cmd/producer -file "$file" -regen "$@"
