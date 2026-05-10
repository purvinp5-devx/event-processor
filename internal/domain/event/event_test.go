package event_test

import (
	"testing"

	"github.com/purvinp5-devx/event-processor/internal/domain/event"
)

func TestParseEnvelope_OK(t *testing.T) {
	body := []byte(`{
		"event_id":"e-1",
		"event_type":"transaction.approved",
		"client_id":"c-1",
		"destination":"webhook://x",
		"occurred_at":"2026-05-08T10:00:00Z",
		"payload":{"k":"v"}
	}`)
	env, err := event.ParseEnvelope(body)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if env.ID() != "e-1" || env.ClientID() != "c-1" || env.Type() != "transaction.approved" {
		t.Fatalf("routing not parsed: %+v", env)
	}
	if !env.HasRouting() {
		t.Fatal("expected HasRouting true")
	}
	if string(env.Raw()) == "" {
		t.Fatal("raw bytes should be preserved")
	}
}

func TestParseEnvelope_EmptyBody(t *testing.T) {
	_, err := event.ParseEnvelope([]byte("   "))
	if err == nil {
		t.Fatal("expected error for empty body")
	}
}

func TestParseEnvelope_NotJSON(t *testing.T) {
	_, err := event.ParseEnvelope([]byte("not json"))
	if err == nil {
		t.Fatal("expected error for non-json")
	}
}

func TestReadyFor_Status(t *testing.T) {
	env, _ := event.ParseEnvelope([]byte(`{"event_id":"x","client_id":"c","event_type":"t"}`))
	ev := event.ReadyFor(env)
	if !ev.IsReady() {
		t.Fatal("ReadyFor should produce a ready event")
	}
	if ev.Status() != event.StatusReady {
		t.Errorf("status = %s", ev.Status())
	}
	if len(ev.ValidationErrors()) != 0 {
		t.Errorf("ready event should have no errors")
	}
}

func TestReject_AlwaysHasReason(t *testing.T) {
	env, _ := event.ParseEnvelope([]byte(`{"event_id":"x","client_id":"c","event_type":"t"}`))

	// Caller passes a real reason; keep it.
	withReason := event.Reject(env, []string{"missing field"})
	if got := withReason.ValidationErrors(); len(got) != 1 || got[0] != "missing field" {
		t.Errorf("errors not kept verbatim: %v", got)
	}

	// Caller forgets to pass one; invariant says we still have at least one.
	silent := event.Reject(env, nil)
	if len(silent.ValidationErrors()) == 0 {
		t.Error("invariant violated: invalid event has no error message")
	}
}

func TestValidationErrors_DefensiveCopy(t *testing.T) {
	env, _ := event.ParseEnvelope([]byte(`{"event_id":"x","client_id":"c","event_type":"t"}`))
	ev := event.Reject(env, []string{"a", "b"})

	got := ev.ValidationErrors()
	got[0] = "MUTATED"

	if ev.ValidationErrors()[0] == "MUTATED" {
		t.Fatal("aggregate's internal state was mutated through returned slice")
	}
}
