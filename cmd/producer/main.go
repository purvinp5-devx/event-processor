// producer is a small CLI that pushes a JSON event onto SQS. It only
// exists so the evaluator can drive the processor without writing a real
// producer service.
//
//	go run ./cmd/producer -file testdata/valid-transaction-approved.json
//	cat foo.json | go run ./cmd/producer
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/google/uuid"
)

func main() {
	var (
		file     = flag.String("file", "", "event JSON file (empty = stdin)")
		count    = flag.Int("count", 1, "send N copies")
		regen    = flag.Bool("regen", false, "regenerate event_id + occurred_at on each copy")
		queueURL = flag.String("queue", os.Getenv("EVENTS_QUEUE_URL"), "SQS queue URL ($EVENTS_QUEUE_URL)")
		endpoint = flag.String("endpoint", os.Getenv("AWS_ENDPOINT_URL"), "AWS endpoint override (LocalStack)")
		region   = flag.String("region", or(os.Getenv("AWS_REGION"), "us-east-1"), "AWS region")
	)
	flag.Parse()

	if *queueURL == "" {
		log.Fatal("queue URL required (-queue or EVENTS_QUEUE_URL)")
	}

	body, err := readBody(*file)
	if err != nil {
		log.Fatalf("read event: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	opts := []func(*awsconfig.LoadOptions) error{awsconfig.WithRegion(*region)}
	if *endpoint != "" {
		opts = append(opts, awsconfig.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider("test", "test", ""),
		))
	}
	awsCfg, err := awsconfig.LoadDefaultConfig(ctx, opts...)
	if err != nil {
		log.Fatalf("aws config: %v", err)
	}

	client := sqs.NewFromConfig(awsCfg, func(o *sqs.Options) {
		if *endpoint != "" {
			o.BaseEndpoint = endpoint
		}
	})

	for i := 0; i < *count; i++ {
		out := body
		if *regen {
			out, err = withFreshIDs(body)
			if err != nil {
				log.Fatalf("regen ids: %v", err)
			}
		}
		if _, err := client.SendMessage(ctx, &sqs.SendMessageInput{
			QueueUrl:    queueURL,
			MessageBody: aws.String(string(out)),
		}); err != nil {
			log.Fatalf("send %d: %v", i, err)
		}
		fmt.Printf("sent %d/%d\n", i+1, *count)
	}
}

func readBody(path string) ([]byte, error) {
	if path == "" {
		return io.ReadAll(os.Stdin)
	}
	return os.ReadFile(path)
}

func withFreshIDs(in []byte) ([]byte, error) {
	var m map[string]any
	if err := json.Unmarshal(in, &m); err != nil {
		return nil, err
	}
	m["event_id"] = uuid.NewString()
	m["occurred_at"] = time.Now().UTC().Format(time.RFC3339)
	return json.Marshal(m)
}

// or returns a if it's non-empty, else b. Cheap "default" helper for flag
// defaults that fall back to a constant when the env var is missing.
func or(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
