package s3shared

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	awsmiddleware "github.com/aws/aws-sdk-go-v2/aws/middleware"
	"github.com/aws/smithy-go/middleware"
	smithyhttp "github.com/aws/smithy-go/transport/http"
)

type apiErrorWithIDs struct {
	requestID, hostID string
}

func (e *apiErrorWithIDs) Error() string { return "api error" }

func (e *apiErrorWithIDs) ServiceRequestID() string { return e.requestID }

func (e *apiErrorWithIDs) ServiceHostID() string { return e.hostID }

type errorResponseHandler struct {
	requestID, hostID string
	err               error
}

func (h *errorResponseHandler) HandleDeserialize(
	ctx context.Context, in middleware.DeserializeInput,
) (
	middleware.DeserializeOutput, middleware.Metadata, error,
) {
	resp := &smithyhttp.Response{Response: &http.Response{StatusCode: 400, Body: io.NopCloser(strings.NewReader(""))}}

	var metadata middleware.Metadata
	if h.requestID != "" {
		awsmiddleware.SetRequestIDMetadata(&metadata, h.requestID)
	}
	if h.hostID != "" {
		SetHostIDMetadata(&metadata, h.hostID)
	}

	return middleware.DeserializeOutput{RawResponse: resp}, metadata, h.err
}

func TestErrorWrapperIDs(t *testing.T) {
	cases := map[string]struct {
		handler                   errorResponseHandler
		expectRequestID, expectID string
	}{
		"from the metadata": {
			handler:         errorResponseHandler{requestID: "req", hostID: "host", err: errors.New("api error")},
			expectRequestID: "req",
			expectID:        "host",
		},
		"from the error": {
			handler:         errorResponseHandler{err: &apiErrorWithIDs{requestID: "err-req", hostID: "err-host"}},
			expectRequestID: "err-req",
			expectID:        "err-host",
		},
		"metadata wins over the error": {
			handler:         errorResponseHandler{requestID: "req", hostID: "host", err: &apiErrorWithIDs{requestID: "err-req", hostID: "err-host"}},
			expectRequestID: "req",
			expectID:        "host",
		},
		"none": {
			handler: errorResponseHandler{err: errors.New("api error")},
		},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			_, _, err := (&errorWrapper{}).HandleDeserialize(context.Background(), middleware.DeserializeInput{}, &c.handler)

			var re *ResponseError
			if !errors.As(err, &re) {
				t.Fatalf("expect *ResponseError, got %T", err)
			}
			if actual := re.ServiceRequestID(); actual != c.expectRequestID {
				t.Errorf("expect request id %q, got %q", c.expectRequestID, actual)
			}
			if actual := re.ServiceHostID(); actual != c.expectID {
				t.Errorf("expect host id %q, got %q", c.expectID, actual)
			}
		})
	}
}
