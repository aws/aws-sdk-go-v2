package kitchensinktest

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"sync/atomic"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/internal/sdk"
	smithyendpoints "github.com/aws/smithy-go/endpoints"
)

type serverEndpointResolver struct{ url string }

func (r *serverEndpointResolver) ResolveEndpoint(ctx context.Context, params EndpointParameters) (smithyendpoints.Endpoint, error) {
	u, err := url.Parse(r.url)
	if err != nil {
		return smithyendpoints.Endpoint{}, err
	}
	return smithyendpoints.Endpoint{URI: *u}, nil
}

func TestResponseCutOffRetry(t *testing.T) {
	defer sdk.TestingUseNopSleep()()

	cases := map[string]struct {
		status int
		body   string
		length int // Content-Length, the reply is cut off if the body is shorter

		expectRequests int32
	}{
		"cut off": {
			status:         200,
			body:           `{"item":`,
			length:         100,
			expectRequests: 3,
		},
		"cut off before the first byte": {
			status:         200,
			length:         100,
			expectRequests: 3,
		},
		"cut off error": {
			status:         400,
			body:           `{"__type":`,
			length:         100,
			expectRequests: 3,
		},
		"complete but malformed": {
			status:         200,
			body:           `{"item":`,
			length:         8,
			expectRequests: 1,
		},
		"complete but malformed error": {
			status:         400,
			body:           `{"__type":`,
			length:         10,
			expectRequests: 1,
		},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			var requests atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests.Add(1)
				w.Header().Set("Content-Length", strconv.Itoa(c.length))
				w.WriteHeader(c.status)
				io.WriteString(w, c.body)
			}))
			defer server.Close()

			svc := New(Options{
				Region: "us-east-1",
				Credentials: aws.CredentialsProviderFunc(func(context.Context) (aws.Credentials, error) {
					return aws.Credentials{AccessKeyID: "AKID", SecretAccessKey: "SECRET"}, nil
				}),
				EndpointResolverV2: &serverEndpointResolver{url: server.URL},
			})

			_, err := svc.GetItem(context.Background(), nil)
			if err == nil {
				t.Fatal("expect error, got none")
			}
			if c.expectRequests > 1 && !errors.Is(err, io.ErrUnexpectedEOF) {
				t.Errorf("expect %v, got %v", io.ErrUnexpectedEOF, err)
			}
			if e, a := c.expectRequests, requests.Load(); e != a {
				t.Errorf("expect %d requests, got %d: %v", e, a, err)
			}
		})
	}
}
