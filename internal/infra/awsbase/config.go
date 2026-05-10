// Package awsbase keeps the AWS SDK boilerplate in one place so each
// cmd/ entry point doesn't have to repeat it.
package awsbase

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
)

// Load returns an aws.Config wired for either real AWS or LocalStack.
//
// Pass an empty endpoint to use real AWS - the SDK pulls credentials
// from its normal chain. Pass a URL to point at LocalStack and we
// inject static "test/test" credentials, because the SDK won't talk to
// anything without a credentials provider even though LocalStack itself
// doesn't actually look at them.
func Load(ctx context.Context, region, endpoint string) (aws.Config, error) {
	opts := []func(*awsconfig.LoadOptions) error{
		awsconfig.WithRegion(region),
	}
	if endpoint != "" {
		opts = append(opts, awsconfig.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider("test", "test", ""),
		))
	}
	return awsconfig.LoadDefaultConfig(ctx, opts...)
}

// EndpointPtr returns a non-nil pointer when endpoint is set. The AWS
// SDK v2 uses *string for BaseEndpoint, so this saves a couple of lines
// at every call site.
func EndpointPtr(endpoint string) *string {
	if endpoint == "" {
		return nil
	}
	return &endpoint
}
