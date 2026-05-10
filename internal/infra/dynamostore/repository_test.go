package dynamostore

import (
	"strings"
	"testing"
	"time"

	"github.com/purvinp5-devx/event-processor/internal/domain/event"
)

// These tests cover the toItem mapping in isolation. They don't talk to
// DynamoDB. The repository's Save path is exercised end-to-end via the
// Tilt setup; spinning up a fake DDB client just to assert PutItem was
// called isn't worth the dependency.

func makeEnv(t *testing.T, body string) event.Envelope {
	t.Helper()
	env, err := event.ParseEnvelope([]byte(body))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	return env
}

func TestToItem_KeysAndStatus(t *testing.T) {
	body := `{
		"event_id":"e-1",
		"event_type":"transaction.approved",
		"client_id":"c-1",
		"destination":"webhook://x",
		"occurred_at":"2026-05-08T10:00:00Z",
		"payload":{"k":"v"}
	}`
	ev := event.ReadyFor(makeEnv(t, body))
	it := toItem(ev)

	if it.PK != "CLIENT#c-1" {
		t.Errorf("pk = %q", it.PK)
	}
	if !strings.HasPrefix(it.SK, "EVENT#2026-05-08T10:00:00Z") {
		t.Errorf("sk = %q", it.SK)
	}
	if !strings.HasSuffix(it.SK, "#e-1") {
		t.Errorf("sk should end with #e-1, got %q", it.SK)
	}
	if it.Status != string(event.StatusReady) {
		t.Errorf("status = %s", it.Status)
	}
	if it.Payload["k"] != "v" {
		t.Errorf("payload not preserved: %v", it.Payload)
	}
}

func TestToItem_UnknownClientGetsSyntheticKey(t *testing.T) {
	// envelope with no routing: what happens when the producer sent garbage
	env, _ := event.ParseEnvelope([]byte(`{"foo":"bar"}`))
	ev := event.Reject(env, []string{"missing required fields"})

	it := toItem(ev)
	if it.PK != "CLIENT#unknown" {
		t.Errorf("expected CLIENT#unknown, got %q", it.PK)
	}
	if !strings.HasPrefix(it.SK, "EVENT#") {
		t.Errorf("sk should start with EVENT#, got %q", it.SK)
	}
	if len(it.ValidationErrors) == 0 {
		t.Error("expected validation_errors on rejected event")
	}
}

func TestToItem_CreatedAtPropagates(t *testing.T) {
	body := `{
		"event_id":"e-1","event_type":"t","client_id":"c-1",
		"destination":"d","occurred_at":"2026-05-08T10:00:00Z","payload":{}
	}`
	ev := event.ReadyFor(makeEnv(t, body))
	it := toItem(ev)

	parsed, err := time.Parse(time.RFC3339Nano, it.CreatedAt)
	if err != nil {
		t.Fatalf("created_at not RFC3339Nano: %q (%v)", it.CreatedAt, err)
	}
	if time.Since(parsed) > time.Minute {
		t.Errorf("created_at suspiciously old: %s", parsed)
	}
}
