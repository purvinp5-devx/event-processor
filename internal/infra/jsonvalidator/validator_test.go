package jsonvalidator_test

import (
	"strings"
	"testing"

	"github.com/purvinp5-devx/event-processor/internal/domain/event"
	"github.com/purvinp5-devx/event-processor/internal/infra/jsonvalidator"
)

const dir = "../../../contracts"

func mustLoad(t *testing.T) *jsonvalidator.Validator {
	t.Helper()
	v, err := jsonvalidator.Load(dir)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	return v
}

func envFrom(t *testing.T, body string) event.Envelope {
	t.Helper()
	env, err := event.ParseEnvelope([]byte(body))
	if err != nil {
		t.Fatalf("parse envelope: %v", err)
	}
	return env
}

func TestValid_TransactionApproved(t *testing.T) {
	body := `{
		"event_id":"9b1d6c0e-5f9a-4cb6-8b6a-2a4f0b9e3d11",
		"event_type":"transaction.approved",
		"client_id":"c",
		"destination":"webhook://x",
		"occurred_at":"2026-05-08T10:00:00Z",
		"payload":{"transaction_id":"t","amount":1.5,"currency":"USD"}
	}`
	res := mustLoad(t).Validate(envFrom(t, body))
	if !res.Valid {
		t.Fatalf("expected valid, got errors: %v", res.Errors)
	}
}

func TestInvalid_MissingClientID(t *testing.T) {
	body := `{
		"event_id":"9b1d6c0e-5f9a-4cb6-8b6a-2a4f0b9e3d11",
		"event_type":"transaction.approved",
		"destination":"webhook://x",
		"occurred_at":"2026-05-08T10:00:00Z",
		"payload":{"transaction_id":"t","amount":1.5,"currency":"USD"}
	}`
	res := mustLoad(t).Validate(envFrom(t, body))
	if res.Valid {
		t.Fatal("missing client_id should fail validation")
	}
	if !mentions(res.Errors, "client_id") {
		t.Errorf("expected an error about client_id, got %v", res.Errors)
	}
}

func TestInvalid_AmountNotPositive(t *testing.T) {
	body := `{
		"event_id":"9b1d6c0e-5f9a-4cb6-8b6a-2a4f0b9e3d11",
		"event_type":"transaction.approved",
		"client_id":"c",
		"destination":"webhook://x",
		"occurred_at":"2026-05-08T10:00:00Z",
		"payload":{"transaction_id":"t","amount":0,"currency":"USD"}
	}`
	if mustLoad(t).Validate(envFrom(t, body)).Valid {
		t.Fatal("amount=0 should be rejected")
	}
}

func TestUnknownEventType(t *testing.T) {
	body := `{
		"event_id":"x","event_type":"nope.nope.nope","client_id":"c",
		"destination":"d","occurred_at":"2026-05-08T10:00:00Z","payload":{}
	}`
	res := mustLoad(t).Validate(envFrom(t, body))
	if res.Valid || len(res.Errors) == 0 {
		t.Fatalf("unknown type must be invalid with errors, got %#v", res)
	}
}

func mentions(errs []string, sub string) bool {
	for _, e := range errs {
		if strings.Contains(e, sub) {
			return true
		}
	}
	return false
}
