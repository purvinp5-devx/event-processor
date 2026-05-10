package dynamostore

// item is the persistence DTO. Exists so the domain Event aggregate
// doesn't need to carry `dynamodbav` tags - the domain has no business
// knowing its rows live in DynamoDB. Field order roughly matches the
// column order you'd want when scanning the table from the AWS console.
type item struct {
	PK               string         `dynamodbav:"pk"`
	SK               string         `dynamodbav:"sk"`
	EventID          string         `dynamodbav:"event_id"`
	EventType        string         `dynamodbav:"event_type"`
	ClientID         string         `dynamodbav:"client_id"`
	Destination      string         `dynamodbav:"destination"`
	Status           string         `dynamodbav:"status"`
	Payload          map[string]any `dynamodbav:"payload,omitempty"`
	ValidationErrors []string       `dynamodbav:"validation_errors,omitempty"`
	OccurredAt       string         `dynamodbav:"occurred_at"`
	CreatedAt        string         `dynamodbav:"created_at"`
}
