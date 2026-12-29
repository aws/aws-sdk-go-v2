package s3

import (
	"context"
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3/internal/customizations"
	smithy "github.com/aws/smithy-go"
)

type stubCreateSession func(context.Context) error

func (f stubCreateSession) CreateSession(ctx context.Context, _ *CreateSessionInput, _ ...func(*Options)) (*CreateSessionOutput, error) {
	return nil, f(ctx)
}

func getExpressIdentity(ctx context.Context, client createSessionAPIClient) error {
	provider := newDefaultS3ExpressCredentialsProvider()
	provider.client = client
	provider.v4creds = aws.CredentialsProviderFunc(func(context.Context) (aws.Credentials, error) {
		return aws.Credentials{AccessKeyID: "AKID", SecretAccessKey: "SECRET"}, nil
	})

	var props smithy.Properties
	customizations.SetIdentityPropertiesBucket(&props, "bucket--usw2-az1--x-s3")
	resolver := &customizations.ExpressIdentityResolver{Provider: provider}
	_, err := resolver.GetIdentity(ctx, props)
	return err
}

func TestS3ExpressCredentialsCanceledWaitWrapsContextError(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	release, returned := make(chan struct{}), make(chan struct{})

	err := getExpressIdentity(ctx, stubCreateSession(func(context.Context) error {
		defer close(returned)
		cancel()
		<-release
		return errors.New("done")
	}))
	close(release)
	<-returned

	if !errors.Is(err, context.Canceled) {
		t.Errorf("expect %v, got %v", context.Canceled, err)
	}
}

func TestS3ExpressCredentialsErrorNotWrapped(t *testing.T) {
	errCreate := errors.New("create session failed")

	err := getExpressIdentity(context.Background(), stubCreateSession(func(context.Context) error {
		return errCreate
	}))

	if err == nil || errors.Is(err, errCreate) {
		t.Errorf("expect unwrapped %v, got %v", errCreate, err)
	}
}
