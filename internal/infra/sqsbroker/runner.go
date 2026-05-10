// Package sqsbroker is the inbound adapter. It pulls bytes off SQS,
// hands them to the application use case, and either acks the message
// or leaves it alone based on what the use case returned.
//
// One goroutine reads from SQS and pushes onto a buffered channel.
// N worker goroutines drain that channel. Splitting receive from work
// means a slow downstream call never blocks the next poll.
package sqsbroker

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
)

// Handler is the per-message callback. The application's ProcessMessage
// satisfies this interface. The broker deliberately doesn't import the
// app package so it stays a real adapter, not just a wrapper.
type Handler interface {
	Handle(ctx context.Context, body []byte) error
}

type Settings struct {
	QueueURL          string
	Workers           int
	MaxMessages       int32
	WaitTimeSeconds   int32
	VisibilityTimeout int32
}

type Runner struct {
	client   *sqs.Client
	handler  Handler
	settings Settings
	log      *slog.Logger
}

func New(client *sqs.Client, handler Handler, s Settings, log *slog.Logger) *Runner {
	if log == nil {
		log = slog.Default()
	}
	if s.Workers < 1 {
		s.Workers = 1
	}
	return &Runner{client: client, handler: handler, settings: s, log: log}
}

// Run blocks until ctx is cancelled. On cancellation the receive loop
// stops, in-flight messages get a chance to finish, and Run returns
// once all workers have exited.
func (r *Runner) Run(ctx context.Context) error {
	jobs := make(chan sqsMessage, r.settings.Workers)
	var wg sync.WaitGroup

	for i := 0; i < r.settings.Workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for m := range jobs {
				r.handle(ctx, m)
			}
		}()
	}

	go r.receive(ctx, jobs)

	wg.Wait()
	return nil
}

type sqsMessage struct {
	id            string
	receiptHandle string
	body          []byte
}

func (r *Runner) receive(ctx context.Context, jobs chan<- sqsMessage) {
	defer close(jobs)

	for {
		if ctx.Err() != nil {
			return
		}
		out, err := r.client.ReceiveMessage(ctx, &sqs.ReceiveMessageInput{
			QueueUrl:              aws.String(r.settings.QueueURL),
			MaxNumberOfMessages:   r.settings.MaxMessages,
			WaitTimeSeconds:       r.settings.WaitTimeSeconds,
			VisibilityTimeout:     r.settings.VisibilityTimeout,
			MessageAttributeNames: []string{"All"},
		})
		if err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return
			}
			r.log.Error("sqs receive failed", "err", err)
			// Back off a bit so we don't hot-loop when the queue is
			// unreachable.
			select {
			case <-time.After(2 * time.Second):
			case <-ctx.Done():
				return
			}
			continue
		}

		for _, m := range out.Messages {
			select {
			case jobs <- sqsMessage{
				id:            aws.ToString(m.MessageId),
				receiptHandle: aws.ToString(m.ReceiptHandle),
				body:          []byte(aws.ToString(m.Body)),
			}:
			case <-ctx.Done():
				return
			}
		}
	}
}

func (r *Runner) handle(ctx context.Context, m sqsMessage) {
	log := r.log.With("sqs_message_id", m.id)

	if err := r.handler.Handle(ctx, m.body); err != nil {
		// The use case already logged the "why". Don't delete the SQS
		// message - it'll come back after the visibility timeout, and
		// once the receive count crosses the redrive threshold the
		// message lands in the DLQ.
		log.Warn("handler returned error, leaving message on queue")
		return
	}

	if err := r.delete(ctx, m.receiptHandle); err != nil {
		// Worst case here is a duplicate delivery, which the persist
		// layer handles via ErrAlreadyPersisted. Not worth surfacing
		// as a hard error.
		log.Warn("sqs delete failed", "err", err)
	}
}

func (r *Runner) delete(ctx context.Context, receiptHandle string) error {
	_, err := r.client.DeleteMessage(ctx, &sqs.DeleteMessageInput{
		QueueUrl:      aws.String(r.settings.QueueURL),
		ReceiptHandle: aws.String(receiptHandle),
	})
	return err
}
