# Event Processor

The bracketed bit from the Pismo Go brief:

```
Producers  →  [ Event Processor ]  →  Sender  →  Clients
```

Reads events off SQS, validates against a JSON Schema picked by
`event_type`, writes the result to DynamoDB. A future Sender service
queries the table for what's deliverable.

To run it: `go mod tidy && tilt up`. Details in [RUNBOOK.md](./RUNBOOK.md).
The "why" lives in [ARCHITECTURE.md](./ARCHITECTURE.md).

## Code layout

DDD-ish + ports & adapters. Three layers, deps point inward.

```
internal/
├── domain/event/      aggregate, value objects, ports
├── app/               the use case (ProcessMessage)
└── infra/             adapters that satisfy the ports
    ├── awsbase/         shared AWS SDK setup
    ├── sqsbroker/       inbound: SQS receive loop + workers
    ├── dynamostore/     outbound: event.Repository on DynamoDB
    └── jsonvalidator/   outbound: event.Validator from JSON Schemas
```

`cmd/processor/main.go` is the composition root - the only file that
imports all three layers. Delete `infra/` and the domain + app still
compile and test. That's basically the whole reason for the split.

## No events lost

The processor never deletes the SQS message before DynamoDB confirms.
If the save fails, the use case returns an error, the broker skips the
delete, and the message comes back after the visibility timeout (60s).
After 5 failed receives the redrive policy hands it to `events-dlq`.

Validation failures get persisted too, with `status=INVALID`. A row I
can grep beats a silent drop.

## Idempotency

SQS is at-least-once. Duplicates will happen. The DynamoDB write is
conditional on `(pk, sk)` not existing, where `sk` includes the
`event_id`. A duplicate hits the condition, the SDK returns
`ConditionalCheckFailedException`, the repo maps that to
`event.ErrAlreadyPersisted`, and the use case treats it as success.
One row per logical event no matter how often the queue redelivers.

## Adding a new event type

Drop a schema in, restart, done.

```bash
$EDITOR contracts/inventory.adjusted.schema.json
```

No Go code changes. The validator finds it by filename.

## Event format

```json
{
  "event_id": "uuid",
  "event_type": "transaction.approved",
  "client_id": "client-001",
  "destination": "webhook://client-001/payments",
  "occurred_at": "2026-05-08T10:30:00Z",
  "payload": { ... }
}
```

Schemas under `contracts/`. Sample valid + invalid bodies under
`testdata/`.

## Why these picks

**SQS** because long polling, visibility timeouts, and DLQs come as
primitives. Kafka would be more flexible for replay or fanout but it's
a lot more ops to demo locally and the problem here is single-consumer.

**DynamoDB** because the Sender needs fast lookups of deliverable
events without a full scan. A GSI on `status` + `created_at` turns
that into a bounded single-partition query.

## Configuration

Env-driven so the same binary runs on LocalStack and real AWS. The
Tiltfile sets these for you.

| Var                      | Default              |
|--------------------------|----------------------|
| `EVENTS_QUEUE_URL`       | (required)           |
| `EVENTS_TABLE`           | `processed_events`   |
| `AWS_REGION`             | `us-east-1`          |
| `AWS_ENDPOINT_URL`       | (empty = real AWS)   |
| `CONTRACTS_DIR`          | `./contracts`        |
| `WORKER_COUNT`           | `4`                  |
| `SQS_MAX_MESSAGES`       | `10`                 |
| `SQS_WAIT_SECONDS`       | `20`                 |
| `SQS_VISIBILITY_TIMEOUT` | `60`                 |

## Tests

```bash
go test ./...
```

Covers aggregate invariants, the use case against fakes, the JSON
Schema validator against the real `contracts/` files, and the
DynamoDB `toItem` mapping in isolation. No LocalStack integration
test in the suite - out of scope for the brief.

## Left out on purpose

- **Metrics**: half-wired Prometheus is worse than none. First
  counters I'd add are `events_received`, `events_invalid_total`,
  `persist_errors_total`, and a worker-queue-depth gauge.
- **Batched DynamoDB writes**: one event per message keeps ack logic
  trivial. Worth doing once there's real throughput pressure.
- **Hot-reload schemas**: rolling the pod beats a bad schema crashing
  live traffic.
- **Multi-region**: single-region for now. Global Tables when needed.
