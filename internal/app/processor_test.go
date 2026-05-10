package app_test

import (
	"context"
	"errors"
	"testing"

	"github.com/purvinp5-devx/event-processor/internal/app"
	"github.com/purvinp5-devx/event-processor/internal/domain/event"
)

// Tiny fakes. The application layer is small enough that hand-rolling
// these reads cleaner than pulling in a mocking library.

type fakeValidator struct {
	result event.ValidationResult
}

func (f *fakeValidator) Validate(_ event.Envelope) event.ValidationResult { return f.result }

type fakeRepo struct {
	saved []*event.Event
	err   error
}

func (f *fakeRepo) Save(_ context.Context, ev *event.Event) error {
	if f.err != nil {
		return f.err
	}
	f.saved = append(f.saved, ev)
	return nil
}

const validBody = `{
	"event_id":"e-1",
	"event_type":"transaction.approved",
	"client_id":"c-1",
	"destination":"webhook://x",
	"occurred_at":"2026-05-08T10:00:00Z",
	"payload":{"transaction_id":"t","amount":1.5,"currency":"USD"}
}`

func TestHandle_Valid_PersistsReady(t *testing.T) {
	v := &fakeValidator{result: event.ValidationResult{Valid: true}}
	r := &fakeRepo{}
	uc := app.NewProcessMessage(v, r, nil)

	if err := uc.Handle(context.Background(), []byte(validBody)); err != nil {
		t.Fatalf("handle: %v", err)
	}
	if len(r.saved) != 1 {
		t.Fatalf("want 1 saved, got %d", len(r.saved))
	}
	if !r.saved[0].IsReady() {
		t.Errorf("expected READY, got %s", r.saved[0].Status())
	}
}

func TestHandle_Invalid_PersistsRejected(t *testing.T) {
	v := &fakeValidator{result: event.ValidationResult{Errors: []string{"client_id missing"}}}
	r := &fakeRepo{}
	uc := app.NewProcessMessage(v, r, nil)

	if err := uc.Handle(context.Background(), []byte(validBody)); err != nil {
		t.Fatalf("handle: %v", err)
	}
	got := r.saved[0]
	if got.Status() != event.StatusInvalid {
		t.Errorf("want INVALID, got %s", got.Status())
	}
	if len(got.ValidationErrors()) == 0 {
		t.Error("expected validation_errors on the saved event")
	}
}

func TestHandle_BadEnvelope_StillPersistsRejected(t *testing.T) {
	v := &fakeValidator{result: event.ValidationResult{Valid: true}} // unused
	r := &fakeRepo{}
	uc := app.NewProcessMessage(v, r, nil)

	if err := uc.Handle(context.Background(), []byte("not json")); err != nil {
		t.Fatalf("handle: %v", err)
	}
	if len(r.saved) != 1 || r.saved[0].Status() != event.StatusInvalid {
		t.Fatalf("expected one INVALID record, got %v", r.saved)
	}
}

func TestHandle_Duplicate_NoError(t *testing.T) {
	v := &fakeValidator{result: event.ValidationResult{Valid: true}}
	r := &fakeRepo{err: event.ErrAlreadyPersisted}
	uc := app.NewProcessMessage(v, r, nil)

	if err := uc.Handle(context.Background(), []byte(validBody)); err != nil {
		t.Fatalf("duplicate should be a no-op, got: %v", err)
	}
}

func TestHandle_PersistFailure_ReturnsError(t *testing.T) {
	v := &fakeValidator{result: event.ValidationResult{Valid: true}}
	r := &fakeRepo{err: errors.New("dynamo down")}
	uc := app.NewProcessMessage(v, r, nil)

	err := uc.Handle(context.Background(), []byte(validBody))
	if err == nil {
		t.Fatal("expected error so the inbound adapter doesn't ack")
	}
}
