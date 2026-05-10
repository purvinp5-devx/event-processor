# Architecture

Runtime, layered code, and the DynamoDB shape the future Sender reads
from.

## Code shape

One Go binary, three layers, deps point inward only.

```
domain/event/        Aggregate, value objects, ports.
                     Pure Go, no third-party imports.
       ▲
app/                 The use case: ProcessMessage. Calls domain ports.
                     Doesn't know about SQS or DynamoDB.
       ▲
infra/               Adapters that satisfy the ports:
                       sqsbroker      drives the use case
                       dynamostore    event.Repository
                       jsonvalidator  event.Validator
                       awsbase        AWS SDK setup
```

`cmd/processor/main.go` is the composition root - the only file that
imports every layer at once.

### Aggregate

`event.Event` can't be built in an inconsistent state: no public field
setter, no zero-value constructor. Two factories - `ReadyFor(env)`
gives a `READY_FOR_DELIVERY` event, `Reject(env, errors)` gives an
`INVALID` one with the errors attached. `Reject` won't let you build a
record without at least one error string.

### Ports

Two outbound ports in the domain. `event.Validator` answers "does this
envelope satisfy its contract", `event.Repository` answers "save this
and tell me if it was already there". The application depends on
those abstractions and nothing else.

## One message, end to end

1. Worker pulls a message off the in-memory channel.
2. `event.ParseEnvelope(raw)` extracts routing fields.
3. `validator.Validate(env)` runs the schema for `event.Type()`
   against the original bytes.
4. Use case builds `ReadyFor(env)` or `Reject(env, errs)`.
5. `repo.Save(ctx, ev)` writes the row conditionally on `(pk, sk)`.
6. Use case returns `nil` (success or duplicate) or an error.
7. Broker deletes the SQS message iff the use case returned `nil`.

## Failure handling

- Body unparseable → row under `CLIENT#unknown` with a synthetic sk,
  then ack. Garbage isn't lost, just quarantined.
- Schema rejects → row with `status=INVALID` and the errors, ack.
- Unknown `event_type` → same, error names the missing schema.
- DynamoDB error → use case returns it, broker doesn't ack, visibility
  timeout brings the message back.
- >5 failed receives → SQS hands the message to `events-dlq`. The
  processor doesn't need to know.
- Duplicate `event_id` → conditional write fails,
  `ErrAlreadyPersisted`, treated as success.
- Process killed mid-handle → message reappears after the timeout.
  No transactional drop.

## Data model

Table `processed_events`, composite primary key.

- `pk` (HASH, string): `CLIENT#<client_id>`. Co-locates per-client
  rows so the Sender can list "what's pending for client X" without
  scanning the whole table.
- `sk` (RANGE, string): `EVENT#<occurred_at>#<event_id>`. Sortable
  oldest-first; the `event_id` suffix makes it unique when two events
  share an `occurred_at` to the nanosecond.

Other attributes are the obvious ones: `event_id`, `event_type`,
`client_id`, `destination`, `status`, `payload` (stored as a Map so
it stays queryable), `validation_errors` (only when INVALID),
`occurred_at`, `created_at`.

One GSI: `status_index`. HASH `status`, RANGE `created_at`. Created
so the Sender can ask "give me the next batch of deliverable events"
without a table scan.

## Future Sender query

```text
Query status_index
  KeyCondition: status = "READY_FOR_DELIVERY"
                AND created_at BETWEEN :since AND :until
  Limit: N
```

Single-partition, bounded latency, natural ordering. After delivery
the Sender either flips `status=DELIVERED` (and the row leaves the
GSI partition) or writes a sibling `DELIVERY#<ts>#<event_id>` row
under the same `pk` for audit. The processor doesn't take a position.

## Scaling

Horizontally: more processor pods against the same queue. SQS gives
each message to one consumer at a time; idempotency covers the
at-least-once redelivery.

Vertically per pod: bump `WORKER_COUNT` and `SQS_MAX_MESSAGES`.

For autoscaling, target `ApproximateAgeOfOldestMessage`. It catches
"workers are too slow" without being noisy about brief spikes.
