SHELL := /usr/bin/env bash

# Same flows as the Tiltfile, callable from a plain shell. Useful when you
# don't have Tilt installed or want to script things from CI.

.PHONY: localstack-up localstack-down infra-init run-processor produce-valid produce-invalid produce-alert test scan-events clean

localstack-up:
	docker compose -f infra/docker-compose.yml up -d
	@echo "waiting for localstack..."
	@for i in $$(seq 1 30); do \
	  if curl -fsS http://localhost:4566/_localstack/health >/dev/null 2>&1; then echo "ready"; exit 0; fi; \
	  sleep 1; \
	done; echo "localstack not ready" && exit 1

localstack-down:
	docker compose -f infra/docker-compose.yml down -v

infra-init:
	bash infra/localstack-init/init.sh

run-processor:
	bash scripts/run-processor.sh

produce-valid:
	bash scripts/produce.sh testdata/valid-transaction-approved.json

produce-invalid:
	bash scripts/produce.sh testdata/invalid-missing-client.json

produce-alert:
	bash scripts/produce.sh testdata/valid-monitoring-alert.json

scan-events:
	bash scripts/scan-events.sh

test:
	go test ./... -count=1

clean: localstack-down
	@echo "cleaned"
