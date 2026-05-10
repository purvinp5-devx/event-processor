package event

import "time"

// Event is the aggregate root.
//
// Two ways to build one: ReadyFor for a successful validation, Reject
// when validation failed. Both keep the original envelope so the
// persistence layer has the routing/payload fields.
//
// Invariants:
//   - status is always Ready or Invalid (no zero-value escapes)
//   - an Invalid event carries at least one error string
//   - persistedAt is set iff the event was actually written
type Event struct {
	envelope    Envelope
	status      Status
	errors      []string
	createdAt   time.Time
	persistedAt time.Time
}

// ReadyFor builds an event that passed validation.
func ReadyFor(env Envelope) *Event {
	return &Event{
		envelope:  env,
		status:    StatusReady,
		createdAt: time.Now().UTC(),
	}
}

// Reject builds an event that failed validation. If the caller forgot
// to pass any errors we put in a placeholder - an INVALID row with no
// reason is useless to ops, so we'd rather have a generic message than
// nothing.
func Reject(env Envelope, errs []string) *Event {
	if len(errs) == 0 {
		errs = []string{"validation failed (no detail given)"}
	}
	return &Event{
		envelope:  env,
		status:    StatusInvalid,
		errors:    append([]string(nil), errs...),
		createdAt: time.Now().UTC(),
	}
}

func (e *Event) Envelope() Envelope { return e.envelope }
func (e *Event) Status() Status     { return e.status }

// ValidationErrors returns a copy. Don't want callers mutating the
// aggregate's internal slice.
func (e *Event) ValidationErrors() []string {
	if len(e.errors) == 0 {
		return nil
	}
	return append([]string(nil), e.errors...)
}

func (e *Event) CreatedAt() time.Time   { return e.createdAt }
func (e *Event) PersistedAt() time.Time { return e.persistedAt }

// MarkPersisted is called by the repo once the row is safely stored.
// Mostly there to make the lifecycle explicit; the timestamp is handy
// in tests.
func (e *Event) MarkPersisted(at time.Time) {
	if e.persistedAt.IsZero() {
		e.persistedAt = at.UTC()
	}
}

// IsReady saves callers from reaching into the Status enum directly.
func (e *Event) IsReady() bool { return e.status == StatusReady }
