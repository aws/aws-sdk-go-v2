package polly

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/polly/types"
	"github.com/aws/smithy-go"
)

func TestEventStreamOperationFailsBeforeSend(t *testing.T) {
	errCredentials := errors.New("no credentials")

	cases := map[string]struct {
		credentials aws.CredentialsProviderFunc
		input       *StartSpeechSynthesisStreamInput
		expect      func(error) bool
	}{
		"credentials error": {
			credentials: func(context.Context) (aws.Credentials, error) {
				return aws.Credentials{}, errCredentials
			},
			input: &StartSpeechSynthesisStreamInput{
				Engine:       types.EngineGenerative,
				OutputFormat: types.OutputFormatMp3,
				VoiceId:      types.VoiceIdMatthew,
			},
			expect: func(err error) bool { return errors.Is(err, errCredentials) },
		},
		"invalid input": {
			credentials: func(context.Context) (aws.Credentials, error) {
				return aws.Credentials{AccessKeyID: "AKID", SecretAccessKey: "SECRET"}, nil
			},
			input: &StartSpeechSynthesisStreamInput{},
			expect: func(err error) bool {
				var verr smithy.InvalidParamsError
				return errors.As(err, &verr)
			},
		},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			client := New(Options{Region: "us-east-1", Credentials: c.credentials})

			done := make(chan error, 1)
			go func() {
				_, err := client.StartSpeechSynthesisStream(context.Background(), c.input)
				done <- err
			}()

			select {
			case err := <-done:
				if !c.expect(err) {
					t.Errorf("unexpected error: %v", err)
				}
				var oerr *smithy.OperationError
				if !errors.As(err, &oerr) {
					t.Errorf("expect operation error, got %v", err)
				}
				if strings.Contains(err.Error(), "on metadata") {
					t.Errorf("expect error without event stream wrapping, got %v", err)
				}
			case <-time.After(10 * time.Second):
				t.Fatal("operation did not return")
			}
		})
	}
}
