package event

import "context"

// Repository is the only thing the application calls when it wants to
// store an event. Table/row/idempotency mechanics belong to the
// implementation - the domain just knows "save this aggregate".
type Repository interface {
	// Save persists the event. It MUST be idempotent on the event's
	// identity (event_id + occurred_at + client_id is the usual key).
	// A second Save of the same event has to return ErrAlreadyPersisted,
	// not write a duplicate row.
	Save(ctx context.Context, e *Event) error
}
