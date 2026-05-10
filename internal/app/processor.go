// Package app holds the application services. There's only one right
// now: ProcessMessage.
//
// This layer knows about the domain ports (event.Validator,
// event.Repository) and the raw bytes its caller hands in. It doesn't
// know about SQS or DynamoDB, which is the point.
package app

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/purvinp5-devx/event-processor/internal/domain/event"
)

// ProcessMessage is the use case. Take a message body, parse it, validate
// it, build the right aggregate, persist it.
//
// Contract with the inbound adapter:
//   - nil return    → ack the source message
//   - non-nil error → leave it on the queue so it can be redelivered
type ProcessMessage struct {
	validator event.Validator
	repo      event.Repository
	log       *slog.Logger
}

func NewProcessMessage(v event.Validator, r event.Repository, log *slog.Logger) *ProcessMessage {
	if log == nil {
		log = slog.Default()
	}
	return &ProcessMessage{validator: v, repo: r, log: log}
}

func (u *ProcessMessage) Handle(ctx context.Context, raw []byte) error {
	env, err := event.ParseEnvelope(raw)
	if err != nil {
		// Body unparseable. Still record it - we don't want bad messages
		// to be invisible. If this save also fails the adapter leaves
		// the message on the queue and SQS will retry.
		u.log.Warn("envelope parse failed", "err", err)
		ev := event.Reject(env, []string{"envelope parse: " + err.Error()})
		return u.persist(ctx, ev)
	}

	res := u.validator.Validate(env)

	var ev *event.Event
	if res.Valid {
		ev = event.ReadyFor(env)
	} else {
		ev = event.Reject(env, res.Errors)
	}
	return u.persist(ctx, ev)
}

func (u *ProcessMessage) persist(ctx context.Context, ev *event.Event) error {
	switch err := u.repo.Save(ctx, ev); {
	case err == nil:
		ev.MarkPersisted(time.Now())
		u.log.Info("persisted",
			"event_id", ev.Envelope().ID(),
			"event_type", ev.Envelope().Type(),
			"client_id", ev.Envelope().ClientID(),
			"status", ev.Status(),
			"errors", len(ev.ValidationErrors()),
		)
		return nil
	case errors.Is(err, event.ErrAlreadyPersisted):
		// Same event_id came in twice. The row is already there, ack and
		// move on.
		u.log.Info("duplicate, already persisted",
			"event_id", ev.Envelope().ID(),
		)
		return nil
	default:
		u.log.Error("persist failed",
			"event_id", ev.Envelope().ID(),
			"err", err,
		)
		return err
	}
}
