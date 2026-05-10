package event

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// Envelope is the value object for one message off the wire.
//
// It holds the parsed routing data plus the original bytes. The
// validator runs JSON Schema against the raw shape rather than a
// re-encoded version, because re-encoding can change number formatting
// or hide additionalProperties violations - exactly the producer bugs
// we want to catch, not paper over.
type Envelope struct {
	id          string
	eventType   string
	clientID    string
	destination string
	occurredAt  time.Time
	payload     map[string]any
	raw         []byte
}

func (e Envelope) ID() string             { return e.id }
func (e Envelope) Type() string           { return e.eventType }
func (e Envelope) ClientID() string       { return e.clientID }
func (e Envelope) Destination() string    { return e.destination }
func (e Envelope) OccurredAt() time.Time  { return e.occurredAt }
func (e Envelope) Payload() map[string]any { return e.payload }
func (e Envelope) Raw() []byte            { return e.raw }

// HasRouting tells you if we got the bare-minimum routing fields out of
// the wire bytes. The repo uses this to decide whether to key a row to a
// real client or fall back to CLIENT#unknown.
func (e Envelope) HasRouting() bool {
	return e.id != "" && e.clientID != "" && e.eventType != ""
}

// ParseEnvelope tries to read an envelope from raw bytes. It does NOT
// validate against a schema - that's a separate step. All this guarantees
// is that you get back something with the routing fields filled in (when
// the input had them) and the raw bytes preserved.
//
// Non-JSON input returns ErrEnvelopeUnreadable.
func ParseEnvelope(raw []byte) (Envelope, error) {
	if len(strings.TrimSpace(string(raw))) == 0 {
		return Envelope{}, fmt.Errorf("%w: empty body", ErrEnvelopeUnreadable)
	}

	var wire struct {
		EventID     string          `json:"event_id"`
		EventType   string          `json:"event_type"`
		ClientID    string          `json:"client_id"`
		Destination string          `json:"destination"`
		OccurredAt  time.Time       `json:"occurred_at"`
		Payload     json.RawMessage `json:"payload"`
	}
	if err := json.Unmarshal(raw, &wire); err != nil {
		return Envelope{}, fmt.Errorf("%w: %v", ErrEnvelopeUnreadable, err)
	}

	var payload map[string]any
	if len(wire.Payload) > 0 {
		// Best-effort; if the payload isn't a JSON object the schema
		// step will catch it. We just lose the structured map.
		_ = json.Unmarshal(wire.Payload, &payload)
	}

	return Envelope{
		id:          wire.EventID,
		eventType:   wire.EventType,
		clientID:    wire.ClientID,
		destination: wire.Destination,
		occurredAt:  wire.OccurredAt,
		payload:     payload,
		raw:         raw,
	}, nil
}
