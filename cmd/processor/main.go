// processor is the composition root. Everything else is wiring.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/sqs"

	"github.com/purvinp5-devx/event-processor/internal/app"
	"github.com/purvinp5-devx/event-processor/internal/config"
	"github.com/purvinp5-devx/event-processor/internal/infra/awsbase"
	"github.com/purvinp5-devx/event-processor/internal/infra/dynamostore"
	"github.com/purvinp5-devx/event-processor/internal/infra/jsonvalidator"
	"github.com/purvinp5-devx/event-processor/internal/infra/sqsbroker"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(log)

	if err := run(log); err != nil {
		log.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	awsCfg, err := awsbase.Load(ctx, cfg.AWSRegion, cfg.AWSEndpoint)
	if err != nil {
		return err
	}

	// LocalStack needs the endpoint forced on every client; real AWS doesn't.
	sqsClient := sqs.NewFromConfig(awsCfg, func(o *sqs.Options) {
		o.BaseEndpoint = awsbase.EndpointPtr(cfg.AWSEndpoint)
	})
	dynamoClient := dynamodb.NewFromConfig(awsCfg, func(o *dynamodb.Options) {
		o.BaseEndpoint = awsbase.EndpointPtr(cfg.AWSEndpoint)
	})

	validator, err := jsonvalidator.Load(cfg.ContractsDir)
	if err != nil {
		return err
	}

	repo := dynamostore.New(dynamoClient, cfg.TableName)
	useCase := app.NewProcessMessage(validator, repo, log)

	runner := sqsbroker.New(sqsClient, useCase, sqsbroker.Settings{
		QueueURL:          cfg.QueueURL,
		Workers:           cfg.WorkerCount,
		MaxMessages:       cfg.MaxMessages,
		WaitTimeSeconds:   cfg.WaitTimeSeconds,
		VisibilityTimeout: cfg.VisibilityTimeout,
	}, log)

	log.Info("processor starting",
		"queue", cfg.QueueURL,
		"table", cfg.TableName,
		"workers", cfg.WorkerCount,
		"endpoint", cfg.AWSEndpoint,
	)

	if err := runner.Run(ctx); err != nil {
		return err
	}
	log.Info("bye")
	return nil
}
