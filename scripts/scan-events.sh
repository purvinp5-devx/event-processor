#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
# shellcheck disable=SC1091
source scripts/_env.sh
aws --endpoint-url "$AWS_ENDPOINT_URL" --region "$AWS_REGION" \
  dynamodb scan --table-name "$EVENTS_TABLE" --output json
