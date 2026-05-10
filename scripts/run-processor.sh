#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
# shellcheck disable=SC1091
source scripts/_env.sh

mkdir -p bin
go build -p=2 -o bin/processor.exe ./cmd/processor
exec bin/processor.exe
