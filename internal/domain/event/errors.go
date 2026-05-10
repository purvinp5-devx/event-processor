package event

import "errors"

// ErrAlreadyPersisted is what Repository.Save returns when the same
// event has already been written. From the caller's perspective it's
// not really an error (duplicates are expected with at-least-once
// delivery) but it has to surface so the caller knows the row is safe
// to consider stored.
var ErrAlreadyPersisted = errors.New("event already persisted")

// ErrEnvelopeUnreadable is returned by ParseEnvelope when the bytes
// don't decode as an envelope at all. Callers usually still want to
// record it somewhere so the bad message doesn't just vanish.
var ErrEnvelopeUnreadable = errors.New("envelope unreadable")
