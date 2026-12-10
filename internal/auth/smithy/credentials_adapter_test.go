package smithy

import (
	"context"
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/smithy-go"
)

// fakeInvalidatingProvider records InvalidateCredentials calls.
type fakeInvalidatingProvider struct {
	invalidated []aws.Credentials
}

func (p *fakeInvalidatingProvider) Retrieve(context.Context) (aws.Credentials, error) {
	return aws.Credentials{}, nil
}

func (p *fakeInvalidatingProvider) InvalidateCredentials(c aws.Credentials) {
	p.invalidated = append(p.invalidated, c)
}

// modeledError is a concrete, operation-modeled API error (not a GenericAPIError).
type modeledError struct{ code string }

func (e *modeledError) Error() string                 { return e.code }
func (e *modeledError) ErrorCode() string             { return e.code }
func (e *modeledError) ErrorMessage() string          { return "" }
func (e *modeledError) ErrorFault() smithy.ErrorFault { return smithy.FaultClient }

func TestCredentialsProviderAdapter_InvalidateIdentity(t *testing.T) {
	const akid = "AKID"
	id := &CredentialsAdapter{Credentials: aws.Credentials{AccessKeyID: akid}}

	cases := map[string]struct {
		err            error
		wantInvalidate bool
	}{
		"unmodeled ExpiredToken invalidates": {
			err:            &smithy.GenericAPIError{Code: "ExpiredToken"},
			wantInvalidate: true,
		},
		"unmodeled ExpiredTokenException invalidates": {
			err:            &smithy.GenericAPIError{Code: "ExpiredTokenException"},
			wantInvalidate: true,
		},
		"unmodeled InvalidToken is not a trigger": {
			err:            &smithy.GenericAPIError{Code: "InvalidToken"},
			wantInvalidate: false,
		},
		"wrapped unmodeled error invalidates": {
			err: &smithy.OperationError{
				ServiceID: "S", OperationName: "O",
				Err: &smithy.GenericAPIError{Code: "ExpiredTokenException"},
			},
			wantInvalidate: true,
		},
		"modeled ExpiredTokenException is skipped": {
			err:            &modeledError{code: "ExpiredTokenException"},
			wantInvalidate: false,
		},
		"AccessDenied is not a trigger": {
			err:            &smithy.GenericAPIError{Code: "AccessDenied"},
			wantInvalidate: false,
		},
		"non-API error is ignored": {
			err:            errors.New("boom"),
			wantInvalidate: false,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			p := &fakeInvalidatingProvider{}
			adapter := &CredentialsProviderAdapter{Provider: p}
			adapter.InvalidateIdentity(context.Background(), id, tc.err)

			if got := len(p.invalidated) == 1; got != tc.wantInvalidate {
				t.Fatalf("invalidated = %v, want %v", got, tc.wantInvalidate)
			}
			if tc.wantInvalidate && p.invalidated[0].AccessKeyID != akid {
				t.Errorf("invalidated AKID = %q, want %q", p.invalidated[0].AccessKeyID, akid)
			}
		})
	}
}
