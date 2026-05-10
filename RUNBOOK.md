# Runbook

Running locally with Tilt + LocalStack. For the "why", see
ARCHITECTURE.md.

## Prereqs

- Docker with `docker compose`
- Go 1.22+
- AWS CLI v2 (the init script and scan helper shell out to it)
- Tilt — https://docs.tilt.dev/install.html

No AWS account or credentials needed. LocalStack runs in Docker.

On Windows: use a WSL2 shell. The bash scripts and Tilt resources
assume POSIX.

## Run it

```bash
go mod tidy   # first time only
tilt up
```

Tilt blocks the terminal and opens its UI on http://localhost:10350,
grouped into four labels:

- **infra** — LocalStack + the one-off provisioning script
- **app** — the Go processor, auto-restarts on file changes
- **producers** — buttons that publish sample events
- **ops** — scan DynamoDB, run the test suite

What gets provisioned lives in `infra/localstack-init/init.sh` -
two SQS queues (`events` + `events-dlq`, redrive after 5 receives)
and the `processed_events` DynamoDB table with the `status_index` GSI.

## Try it

1. Click `send-valid-approved` under `producers`.
2. Watch the `processor` logs - message arrives, validates, persists
   as `status=READY_FOR_DELIVERY`.
3. Click `scan-events` under `ops` - you should see the row.
4. Click `send-invalid` - row lands with `status=INVALID` and a
   `validation_errors` list.
5. Click `send-valid-approved` again. Logs say
   `duplicate, already persisted`. The conditional write keeps
   duplicates out of the table.

## Poking by hand

```bash
# list queues
aws --endpoint-url http://localhost:4566 --region us-east-1 sqs list-queues

# DLQ depth
aws --endpoint-url http://localhost:4566 --region us-east-1 \
  sqs get-queue-attributes \
  --queue-url http://localhost:4566/000000000000/events-dlq \
  --attribute-names ApproximateNumberOfMessages

# scan the table
bash scripts/scan-events.sh

# ready-to-send events via the GSI
aws --endpoint-url http://localhost:4566 --region us-east-1 \
  dynamodb query --table-name processed_events \
  --index-name status_index \
  --key-condition-expression "#s = :s" \
  --expression-attribute-names '{"#s":"status"}' \
  --expression-attribute-values '{":s":{"S":"READY_FOR_DELIVERY"}}'
```

## Tearing down

```bash
# Ctrl-C the Tilt terminal. LocalStack keeps running.
docker compose -f infra/docker-compose.yml down -v

# or
make clean
```

## When things go wrong

- **`tilt up` exits with "no Tiltfile found"** - wrong directory.
- **`localstack` stays red** - Docker not running, or port 4566 is
  taken. `docker ps` and `lsof -i :4566`.
- **`infra-init` fails with "Could not connect to the endpoint URL"**
  - LocalStack hasn't booted yet. Click `infra-init` to retry.
- **`processor` keeps restarting** - usually `EVENTS_QUEUE_URL`
  empty, which means `scripts/_env.sh` couldn't talk to LocalStack.
  Re-run `infra-init`.
- **Producer errors "queue does not exist"** - same root cause.
- **Validation never fires** - check `CONTRACTS_DIR` (default
  `./contracts`). Startup logs a `load contracts` error if the files
  aren't there.

## Without Tilt

The Makefile has the same wiring:

```bash
make localstack-up
make infra-init
make run-processor      # foreground

# elsewhere:
make produce-valid
make produce-invalid
make scan-events
make test

make clean
```
