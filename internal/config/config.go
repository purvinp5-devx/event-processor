package config

import (
	"errors"
	"os"
	"strconv"
	"time"
)

// Config bundles every knob the processor reads from the environment.
// Defaults are tuned for LocalStack; production overrides come from
// real env vars at deploy time.
type Config struct {
	AWSRegion         string
	AWSEndpoint       string // empty = real AWS; set for LocalStack
	QueueURL          string
	TableName         string
	ContractsDir      string
	WorkerCount       int
	MaxMessages       int32
	WaitTimeSeconds   int32
	VisibilityTimeout int32
	ShutdownGrace     time.Duration
}

func Load() (Config, error) {
	c := Config{
		AWSRegion:         get("AWS_REGION", "us-east-1"),
		AWSEndpoint:       os.Getenv("AWS_ENDPOINT_URL"),
		QueueURL:          os.Getenv("EVENTS_QUEUE_URL"),
		TableName:         get("EVENTS_TABLE", "processed_events"),
		ContractsDir:      get("CONTRACTS_DIR", "./contracts"),
		WorkerCount:       getInt("WORKER_COUNT", 4),
		MaxMessages:       int32(getInt("SQS_MAX_MESSAGES", 10)),
		WaitTimeSeconds:   int32(getInt("SQS_WAIT_SECONDS", 20)),
		VisibilityTimeout: int32(getInt("SQS_VISIBILITY_TIMEOUT", 60)),
		ShutdownGrace:     time.Duration(getInt("SHUTDOWN_GRACE_SECONDS", 15)) * time.Second,
	}

	if c.QueueURL == "" {
		return c, errors.New("EVENTS_QUEUE_URL is required")
	}
	if c.WorkerCount < 1 {
		return c, errors.New("WORKER_COUNT must be >= 1")
	}
	return c, nil
}

func get(k, fallback string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return fallback
}

func getInt(k string, fallback int) int {
	v := os.Getenv(k)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}
