#!/usr/bin/env bash
# Sends the SAME event (same event_id) twice. The first message gets persisted;
# the second hits the conditional-write check in DynamoDB and is logged as
# "duplicate, already persisted". Useful for demoing idempotency in one click.
set -euo pipefail
cd "$(dirname "$0")/.."

file="${1:-testdata/valid-transaction-approved.json}"

# shellcheck disable=SC1091
source scripts/_env.sh

# No -regen: keep the event_id from the file so both copies collide.
exec go run ./cmd/producer -file "$file" -count 2
