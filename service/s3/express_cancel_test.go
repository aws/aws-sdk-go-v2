package s3

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
)

type cancelingHTTPClient struct {
	cancel context.CancelFunc
	done   chan struct{}
}

func (c cancelingHTTPClient) Do(*http.Request) (*http.Response, error) {
	c.cancel()
	<-c.done
	return nil, errors.New("done")
}

func TestS3ExpressCredentialsCanceledWaitWrapsContextError(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	defer close(done)

	client := New(Options{
		Region: "us-west-2",
		Credentials: aws.CredentialsProviderFunc(func(context.Context) (aws.Credentials, error) {
			return aws.Credentials{AccessKeyID: "AKID", SecretAccessKey: "SECRET"}, nil
		}),
		HTTPClient: cancelingHTTPClient{cancel, done},
	})
	_, err := client.PutObject(ctx, &PutObjectInput{
		Bucket: aws.String("bucket--usw2-az1--x-s3"),
		Key:    aws.String("key"),
	})
	if !errors.Is(err, context.Canceled) {
		t.Errorf("expect %v, got %v", context.Canceled, err)
	}
}
