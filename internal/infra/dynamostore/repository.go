// Package dynamostore implements event.Repository against DynamoDB.
//
// Layout: one table, composite key (pk, sk). pk co-locates rows by
// client, sk sorts them by occurrence. A status_index GSI turns the
// future Sender service's "what's deliverable right now" query into a
// single-partition lookup rather than a full table scan.
package dynamostore

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/google/uuid"

	"github.com/purvinp5-devx/event-processor/internal/domain/event"
)

type Repository struct {
	client *dynamodb.Client
	table  string
}

func New(client *dynamodb.Client, table string) *Repository {
	return &Repository{client: client, table: table}
}

func (r *Repository) Save(ctx context.Context, ev *event.Event) error {
	it := toItem(ev)

	values, err := attributevalue.MarshalMap(it)
	if err != nil {
		return fmt.Errorf("marshal item: %w", err)
	}

	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName:           aws.String(r.table),
		Item:                values,
		ConditionExpression: aws.String("attribute_not_exists(pk) AND attribute_not_exists(sk)"),
	})
	if err != nil {
		var ccfe *types.ConditionalCheckFailedException
		if errors.As(err, &ccfe) {
			return event.ErrAlreadyPersisted
		}
		return fmt.Errorf("dynamodb put: %w", err)
	}
	return nil
}

// toItem maps a domain Event onto the persistence DTO.
//
// When the envelope has no client_id (the producer sent garbage and we
// couldn't even parse the routing) we file the row under CLIENT#unknown
// with a random sk so bad messages don't pile up against a single key.
// We can't dedupe these (the producer gave us nothing to dedupe on),
// but in practice they're rare so a duplicate row doesn't matter much.
func toItem(ev *event.Event) item {
	env := ev.Envelope()
	createdAt := ev.CreatedAt()
	if createdAt.IsZero() {
		createdAt = time.Now().UTC()
	}

	var pk, sk string
	if env.HasRouting() {
		pk = "CLIENT#" + env.ClientID()
		sk = "EVENT#" + env.OccurredAt().UTC().Format(time.RFC3339Nano) + "#" + env.ID()
	} else {
		pk = "CLIENT#unknown"
		sk = "EVENT#" + createdAt.UTC().Format(time.RFC3339Nano) + "#" + uuid.NewString()
	}

	return item{
		PK:               pk,
		SK:               sk,
		EventID:          env.ID(),
		EventType:        env.Type(),
		ClientID:         env.ClientID(),
		Destination:      env.Destination(),
		Status:           ev.Status().String(),
		Payload:          env.Payload(),
		ValidationErrors: ev.ValidationErrors(),
		OccurredAt:       env.OccurredAt().UTC().Format(time.RFC3339Nano),
		CreatedAt:        createdAt.UTC().Format(time.RFC3339Nano),
	}
}
