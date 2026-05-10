# Tiltfile. `tilt up` brings the stack online and serves a UI at
# http://localhost:10350.
#
# UI groups:
#   infra      LocalStack container + the SQS/DynamoDB init script
#   app        the Go processor (auto-restarts on file changes)
#   producers  manual buttons that publish sample events
#   ops        scan the DynamoDB table, run the test suite

# 1. LocalStack via the existing compose file.
docker_compose('infra/docker-compose.yml')
dc_resource('localstack', labels=['infra'])

# 2. Provision the queues + table once LocalStack is up.
local_resource(
    'infra-init',
    cmd='bash infra/localstack-init/init.sh',
    resource_deps=['localstack'],
    labels=['infra'],
)

# 3. Run the processor as a long-lived local process. Tilt restarts it when
#    any of the deps change, which is much faster than baking a container
#    image for every iteration.
local_resource(
    'processor',
    serve_cmd='bash scripts/run-processor.sh',
    deps=[
        'cmd/processor',
        'internal',
        'contracts',
    ],
    resource_deps=['infra-init'],
    labels=['app'],
)

# 4. Producer triggers. These don't auto-run; they sit as buttons in the
#    UI. Click one to push an event onto the queue.
def producer(name, file, label_extra=None):
    local_resource(
        name,
        cmd='bash scripts/produce.sh ' + file,
        resource_deps=['processor'],
        labels=['producers'] + ([label_extra] if label_extra else []),
        trigger_mode=TRIGGER_MODE_MANUAL,
        auto_init=False,
    )

producer('send-valid-approved',     'testdata/valid-transaction-approved.json')
producer('send-valid-declined',     'testdata/valid-transaction-declined.json')
producer('send-monitoring-alert',   'testdata/valid-monitoring-alert.json')
producer('send-invalid',            'testdata/invalid-missing-client.json')

# Fires the SAME event_id twice in one click so the dedupe path is observable.
local_resource(
    'send-duplicate',
    cmd='bash scripts/produce-duplicate.sh testdata/valid-transaction-approved.json',
    resource_deps=['processor'],
    labels=['producers'],
    trigger_mode=TRIGGER_MODE_MANUAL,
    auto_init=False,
)

# 5. Ops button: scan the DynamoDB table on demand.
local_resource(
    'scan-events',
    cmd='bash scripts/scan-events.sh',
    resource_deps=['infra-init'],
    labels=['ops'],
    trigger_mode=TRIGGER_MODE_MANUAL,
    auto_init=False,
)

# 6. Tests as a manual button. Handy when iterating.
local_resource(
    'go-test',
    cmd='go test ./... -count=1',
    deps=['cmd', 'internal', 'contracts'],
    labels=['ops'],
    trigger_mode=TRIGGER_MODE_MANUAL,
    auto_init=False,
)
