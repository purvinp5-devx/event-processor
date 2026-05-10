package event

// Status is a value object - an event is either ready to send or
// rejected by the contract. There's no "in flight" or "delivered"
// state here on purpose; delivery is the Sender service's concern.
type Status string

const (
	StatusReady   Status = "READY_FOR_DELIVERY"
	StatusInvalid Status = "INVALID"
)

func (s Status) String() string { return string(s) }
