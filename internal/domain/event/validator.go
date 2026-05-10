package event

// ValidationResult is what a Validator returns. We surface every problem
// at once rather than bailing on the first one - much friendlier when
// you're debugging a misbehaving producer.
type ValidationResult struct {
	Valid  bool
	Errors []string
}

// Validator is a domain service. The implementation lives in infra
// (currently a JSON Schema loader), but the domain doesn't care.
type Validator interface {
	Validate(env Envelope) ValidationResult
}
