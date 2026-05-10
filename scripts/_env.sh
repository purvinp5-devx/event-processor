# Sourced by the other scripts. Sets the env vars the processor and producer
# expect when talking to LocalStack.
#
# Override anything by exporting it before sourcing.

: "${AWS_REGION:=us-east-1}"
: "${AWS_ENDPOINT_URL:=http://localhost:4566}"
: "${EVENTS_TABLE:=processed_events}"
: "${QUEUE_NAME:=events}"

# LocalStack ignores credential values but the AWS CLI refuses to run
# without any, so default to dummy strings if the shell hasn't set them.
: "${AWS_ACCESS_KEY_ID:=test}"
: "${AWS_SECRET_ACCESS_KEY:=test}"
export AWS_ACCESS_KEY_ID AWS_SECRET_ACCESS_KEY

# Look up the queue URL from LocalStack so we don't hardcode it.
EVENTS_QUEUE_URL=${EVENTS_QUEUE_URL:-$(aws --endpoint-url "$AWS_ENDPOINT_URL" --region "$AWS_REGION" \
  sqs get-queue-url --queue-name "$QUEUE_NAME" --query QueueUrl --output text)}

export AWS_REGION AWS_ENDPOINT_URL EVENTS_TABLE EVENTS_QUEUE_URL
