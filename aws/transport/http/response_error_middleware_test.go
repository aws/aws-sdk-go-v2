package http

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

type apiErrorWithRequestID struct {
	id string
}

func (e *apiErrorWithRequestID) Error() string { return "api error" }

func (e *apiErrorWithRequestID) ServiceRequestID() string { return e.id }

type wrappedError struct {
	err error
}

func (e *wrappedError) Error() string { return "wrapped: " + e.err.Error() }

func (e *wrappedError) Unwrap() error { return e.err }

type errorResponseHandler struct {
	headerRequestID string
	err             error
}

func (h *errorResponseHandler) HandleDeserialize(
	ctx context.Context, in middleware.DeserializeInput,
) (
	middleware.DeserializeOutput, middleware.Metadata, error,
) {
	resp := &smithyhttp.Response{Response: &http.Response{
		StatusCode: 400,
		Body:       io.NopCloser(strings.NewReader("")),
	}}

	var metadata middleware.Metadata
	if h.headerRequestID != "" {
		awsmiddleware.SetRequestIDMetadata(&metadata, h.headerRequestID)
	}

	return middleware.DeserializeOutput{RawResponse: resp}, metadata, h.err
}

func TestResponseErrorWrapperRequestID(t *testing.T) {
	cases := map[string]struct {
		headerRequestID string
		err             error
		expect          string
	}{
		"header": {
			headerRequestID: "from-header",
			err:             errors.New("api error"),
			expect:          "from-header",
		},
		"error without a request id": {
			err: errors.New("api error"),
		},
		"error reports a request id": {
			err:    &apiErrorWithRequestID{id: "from-error"},
			expect: "from-error",
		},
		"wrapped error reports a request id": {
			err:    &wrappedError{err: &apiErrorWithRequestID{id: "from-error"}},
			expect: "from-error",
		},
		"header wins over the error": {
			headerRequestID: "from-header",
			err:             &apiErrorWithRequestID{id: "from-error"},
			expect:          "from-header",
		},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			_, _, err := (&ResponseErrorWrapper{}).HandleDeserialize(
				context.Background(),
				middleware.DeserializeInput{},
				&errorResponseHandler{headerRequestID: c.headerRequestID, err: c.err},
			)

			var re interface{ ServiceRequestID() string }
			if !errors.As(err, &re) {
				t.Fatalf("expect error with ServiceRequestID, got %T", err)
			}
			if actual := re.ServiceRequestID(); actual != c.expect {
				t.Errorf("expect request id %q, got %q", c.expect, actual)
			}
		})
	}
}
