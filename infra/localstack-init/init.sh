#!/usr/bin/env bash
# Provisions the queue, DLQ, and DynamoDB table inside LocalStack.
# Runs automatically when the container reports "ready".

set -euo pipefail

# LocalStack ignores the values but the AWS CLI refuses to run without
# credentials, so default any missing ones to dummy strings.
export AWS_ACCESS_KEY_ID="${AWS_ACCESS_KEY_ID:-test}"
export AWS_SECRET_ACCESS_KEY="${AWS_SECRET_ACCESS_KEY:-test}"

REGION="${AWS_DEFAULT_REGION:-us-east-1}"
ENDPOINT="http://localhost:4566"
QUEUE_NAME="events"
DLQ_NAME="events-dlq"
TABLE="processed_events"

awscli() {
  aws --endpoint-url "$ENDPOINT" --region "$REGION" "$@"
}

echo "[init] creating DLQ ${DLQ_NAME}"
DLQ_URL=$(awscli sqs create-queue --queue-name "$DLQ_NAME" --query 'QueueUrl' --output text)
DLQ_ARN=$(awscli sqs get-queue-attributes --queue-url "$DLQ_URL" \
  --attribute-names QueueArn --query 'Attributes.QueueArn' --output text)

echo "[init] creating main queue ${QUEUE_NAME} (redrive -> ${DLQ_ARN})"
# Pass JSON inline (not via file://) so this works on Windows shells where
# /tmp paths from mktemp aren't visible to the native aws.exe binary.
ATTRS_JSON=$(cat <<JSON
{
  "RedrivePolicy": "{\"deadLetterTargetArn\":\"${DLQ_ARN}\",\"maxReceiveCount\":\"5\"}",
  "VisibilityTimeout": "60",
  "ReceiveMessageWaitTimeSeconds": "20"
}
JSON
)
awscli sqs create-queue --queue-name "$QUEUE_NAME" --attributes "$ATTRS_JSON" > /dev/null

if awscli dynamodb describe-table --table-name "$TABLE" >/dev/null 2>&1; then
  echo "[init] DynamoDB table ${TABLE} already exists, skipping"
else
  echo "[init] creating DynamoDB table ${TABLE}"
  awscli dynamodb create-table \
    --table-name "$TABLE" \
    --attribute-definitions \
        AttributeName=pk,AttributeType=S \
        AttributeName=sk,AttributeType=S \
        AttributeName=status,AttributeType=S \
        AttributeName=created_at,AttributeType=S \
    --key-schema \
        AttributeName=pk,KeyType=HASH \
        AttributeName=sk,KeyType=RANGE \
    --billing-mode PAY_PER_REQUEST \
    --global-secondary-indexes '[
      {
        "IndexName": "status_index",
        "KeySchema": [
          {"AttributeName": "status", "KeyType": "HASH"},
          {"AttributeName": "created_at", "KeyType": "RANGE"}
        ],
        "Projection": {"ProjectionType": "ALL"}
      }
    ]' > /dev/null
fi

echo "[init] done"
