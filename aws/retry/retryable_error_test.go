package retry

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/smithy-go"
)

type mockTemporaryError struct{ b bool }

func (m mockTemporaryError) Temporary() bool { return m.b }
func (m mockTemporaryError) Error() string {
	return fmt.Sprintf("mock temporary %t", m.b)
}

type mockTimeoutError struct{ b bool }

func (m mockTimeoutError) Timeout() bool { return m.b }
func (m mockTimeoutError) Error() string {
	return fmt.Sprintf("mock timeout %t", m.b)
}

type mockRetryableError struct{ b bool }

func (m mockRetryableError) RetryableError() bool { return m.b }
func (m mockRetryableError) Error() string {
	return fmt.Sprintf("mock retryable %t", m.b)
}

type mockCanceledError struct{ b bool }

func (m mockCanceledError) CanceledError() bool { return m.b }
func (m mockCanceledError) Error() string {
	return fmt.Sprintf("mock canceled %t", m.b)
}

type mockStatusCodeError struct{ code int }

func (m mockStatusCodeError) HTTPStatusCode() int { return m.code }
func (m mockStatusCodeError) Error() string {
	return fmt.Sprintf("status code error, %v", m.code)
}

type mockConnectionError struct{ err error }

func (m *mockConnectionError) ConnectionError() bool {
	return true
}
func (m *mockConnectionError) Error() string {
	return fmt.Sprintf("request error: %v", m.err)
}
func (m *mockConnectionError) Unwrap() error {
	return m.err
}

type mockErrorCodeError struct {
	code string
	err  error
}

func (m *mockErrorCodeError) ErrorCode() string { return m.code }
func (m *mockErrorCodeError) Error() string {
	return fmt.Sprintf("%v: mock error", m.code)
}
func (m *mockErrorCodeError) Unwrap() error {
	return m.err
}

// mockModeledAPIError stands in for an error that deserialized to a modeled
// error type of a service client.
type mockModeledAPIError struct {
	code string
	err  error
}

func (m *mockModeledAPIError) ErrorCode() string             { return m.code }
func (m *mockModeledAPIError) ErrorMessage() string          { return m.code }
func (m *mockModeledAPIError) ErrorFault() smithy.ErrorFault { return smithy.FaultClient }
func (m *mockModeledAPIError) Error() string {
	return fmt.Sprintf("%v: mock modeled error", m.code)
}
func (m *mockModeledAPIError) Unwrap() error { return m.err }

func TestRetryConnectionErrors(t *testing.T) {
	cases := map[string]struct {
		Err       error
		Retryable aws.Ternary
	}{
		"nested connection reset": {
			Retryable: aws.TrueTernary,
			Err: fmt.Errorf("serialization error, %w",
				fmt.Errorf("connection reset")),
		},
		"top level connection reset": {
			Retryable: aws.TrueTernary,
			Err:       fmt.Errorf("connection reset"),
		},
		"wrapped connection reset": {
			Retryable: aws.TrueTernary,
			Err:       fmt.Errorf("some error: %w", fmt.Errorf("connection reset")),
		},
		"url.Error connection refused": {
			Retryable: aws.TrueTernary,
			Err: fmt.Errorf("some error, %w", &url.Error{
				Err: fmt.Errorf("connection refused"),
			}),
		},
		"other connection refused": {
			Retryable: aws.UnknownTernary,
			Err:       fmt.Errorf("connection refused"),
		},
		"http2 GOAWAY": {
			Retryable: aws.TrueTernary,
			Err: &smithy.DeserializationError{Err: fmt.Errorf(
				"failed to decode response body, %w",
				errors.New("http2: server sent GOAWAY and closed the connection; LastStreamID=19999, ErrCode=NO_ERROR, debug=\"\""),
			)},
		},
		"deserialization error invalid character": {
			Retryable: aws.UnknownTernary,
			Err: &smithy.DeserializationError{Err: fmt.Errorf(
				"failed to decode response body, %w",
				errors.New("invalid character '<' looking for beginning of value"),
			)},
		},
		"nil error connection reset": {
			Retryable: aws.UnknownTernary,
		},
		"some other error": {
			Retryable: aws.UnknownTernary,
			Err:       fmt.Errorf("some error: %w", fmt.Errorf("something bad")),
		},
		"request send error": {
			Retryable: aws.TrueTernary,
			Err: fmt.Errorf("some error: %w", &mockConnectionError{err: &url.Error{
				Err: fmt.Errorf("another error"),
			}}),
		},
		"temporary error": {
			Retryable: aws.TrueTernary,
			Err:       &mockErrorCodeError{code: "SomeCode", err: mockTemporaryError{b: true}},
		},
		"timeout error": {
			Retryable: aws.TrueTernary,
			Err:       fmt.Errorf("some error: %w", mockTimeoutError{b: true}),
		},
		"timeout false error": {
			Retryable: aws.UnknownTernary,
			Err:       fmt.Errorf("some error: %w", mockTimeoutError{b: false}),
		},
		"net.OpError dial": {
			Retryable: aws.TrueTernary,
			Err: &net.OpError{
				Op:  "dial",
				Err: mockTimeoutError{b: false},
			},
		},
		"net.OpError nested": {
			Retryable: aws.TrueTernary,
			Err: &net.OpError{
				Op:  "read",
				Err: fmt.Errorf("some error %w", mockTimeoutError{b: true}),
			},
		},
		"net.ErrClosed": {
			Retryable: aws.TrueTernary,
			Err:       net.ErrClosed,
		},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			var r RetryableConnectionError

			retryable := r.IsErrorRetryable(c.Err)
			if e, a := c.Retryable, retryable; e != a {
				t.Errorf("expect %v retryable, got %v", e, a)
			}
		})
	}
}

func TestRetryHTTPStatusCodes(t *testing.T) {
	cases := map[string]struct {
		Err    error
		Expect aws.Ternary
	}{
		"top level": {
			Err:    &mockStatusCodeError{code: 500},
			Expect: aws.TrueTernary,
		},
		"nested": {
			Err:    fmt.Errorf("some error, %w", &mockStatusCodeError{code: 500}),
			Expect: aws.TrueTernary,
		},
		"response error": {
			Err: fmt.Errorf("some error, %w", &mockErrorCodeError{
				code: "SomeCode",
				err:  &mockStatusCodeError{code: 502},
			}),
			Expect: aws.TrueTernary,
		},
	}

	r := RetryableHTTPStatusCode{Codes: map[int]struct{}{
		500: {},
		502: {},
	}}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			if e, a := c.Expect, r.IsErrorRetryable(c.Err); e != a {
				t.Errorf("expect %v, got %v", e, a)
			}
		})
	}
}

func TestRetryErrorCodes(t *testing.T) {
	cases := map[string]struct {
		Err    error
		Expect aws.Ternary
	}{
		"retryable code": {
			Err: &MaxAttemptsError{
				Err: &mockErrorCodeError{code: "ErrorCode1"},
			},
			Expect: aws.TrueTernary,
		},
		"not retryable code": {
			Err: &MaxAttemptsError{
				Err: &mockErrorCodeError{code: "SomeErroCode"},
			},
			Expect: aws.UnknownTernary,
		},
		"other error": {
			Err:    fmt.Errorf("some other error"),
			Expect: aws.UnknownTernary,
		},
	}

	r := RetryableErrorCode{Codes: map[string]struct{}{
		"ErrorCode1": {},
		"ErrorCode2": {},
	}}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			if e, a := c.Expect, r.IsErrorRetryable(c.Err); e != a {
				t.Errorf("expect %v, got %v", e, a)
			}
		})
	}
}

func TestCanceledError(t *testing.T) {
	cases := map[string]struct {
		Err    error
		Expect aws.Ternary
	}{
		"canceled error": {
			Err: fmt.Errorf("some error, %w", &aws.RequestCanceledError{
				Err: fmt.Errorf(":("),
			}),
			Expect: aws.FalseTernary,
		},
		"canceled retryable error": {
			Err: fmt.Errorf("some error, %w", &aws.RequestCanceledError{
				Err: mockRetryableError{b: true},
			}),
			Expect: aws.FalseTernary,
		},
		"not canceled error": {
			Err:    fmt.Errorf("some error, %w", mockCanceledError{b: false}),
			Expect: aws.UnknownTernary,
		},
		"retryable error": {
			Err:    fmt.Errorf("some error, %w", mockRetryableError{b: true}),
			Expect: aws.TrueTernary,
		},
	}

	r := IsErrorRetryables{
		NoRetryCanceledError{},
		RetryableError{},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			if e, a := c.Expect, r.IsErrorRetryable(c.Err); e != a {
				t.Errorf("Expect %v retryable, got %v", e, a)
			}
		})
	}
}

func TestDNSError(t *testing.T) {
	cases := map[string]struct {
		Err    error
		Expect aws.Ternary
	}{
		"IsNotFound": {
			Err: &net.DNSError{
				IsNotFound: true,
			},
			Expect: aws.FalseTernary,
		},
		"Temporary (IsTimeout)": {
			Err: &net.DNSError{
				IsTimeout: true,
			},
			Expect: aws.TrueTernary,
		},
		"Temporary (IsTemporary)": {
			Err: &net.DNSError{
				IsTemporary: true,
			},
			Expect: aws.TrueTernary,
		},
		"Temporary() == false but it falls through": {
			Err: &net.OpError{
				Op:  "dial",
				Err: &net.DNSError{},
			},
			Expect: aws.TrueTernary,
		},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			var r RetryableConnectionError

			retryable := r.IsErrorRetryable(c.Err)
			if e, a := c.Expect, retryable; e != a {
				t.Errorf("expect %v retryable, got %v", e, a)
			}
		})
	}
}

func TestDefaultRetryables_HTTPStatusCode429(t *testing.T) {
	cases := map[string]struct {
		Err    error
		Expect aws.Ternary
	}{
		"429": {
			Err:    &mockStatusCodeError{code: 429},
			Expect: aws.TrueTernary,
		},
		"429 with unknown code": {
			Err: &mockErrorCodeError{
				code: "SomeUnmodeledError",
				err:  &mockStatusCodeError{code: 429},
			},
			Expect: aws.TrueTernary,
		},
		"429 explicitly not retryable": {
			Err: &mockExplicitRetryableError{
				err:       &mockStatusCodeError{code: 429},
				retryable: false,
			},
			Expect: aws.FalseTernary,
		},
		"429 generic API error": {
			Err: fmt.Errorf("some error, %w", &mockGenericAPIErrorWrapper{
				status: 429,
				err:    &smithy.GenericAPIError{Code: "SomeUnmodeledError"},
			}),
			Expect: aws.TrueTernary,
		},
		"429 modeled error": {
			Err: &mockModeledAPIError{
				code: "ConcurrentResourcesLimitExceededException",
				err:  &mockStatusCodeError{code: 429},
			},
			Expect: aws.UnknownTernary,
		},
		"429 modeled error explicitly retryable": {
			Err: &mockExplicitRetryableError{
				err: &mockModeledAPIError{
					code: "ModeledRetryableException",
					err:  &mockStatusCodeError{code: 429},
				},
				retryable: true,
			},
			Expect: aws.TrueTernary,
		},
		"429 modeled throttle error code": {
			Err: &mockModeledAPIError{
				code: "TooManyRequestsException",
				err:  &mockStatusCodeError{code: 429},
			},
			Expect: aws.TrueTernary,
		},
		"500 modeled error": {
			Err: &mockModeledAPIError{
				code: "InternalServerException",
				err:  &mockStatusCodeError{code: 500},
			},
			Expect: aws.TrueTernary,
		},
		"400": {
			Err:    &mockStatusCodeError{code: 400},
			Expect: aws.UnknownTernary,
		},
	}

	r := IsErrorRetryables(DefaultRetryables)
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			if e, a := c.Expect, r.IsErrorRetryable(c.Err); e != a {
				t.Errorf("expect %v, got %v", e, a)
			}
		})
	}
}

// TestRetryableHTTPStatusCode_customer429 verifies that a RetryableHTTPStatusCode
// configured with 429 still retries every 429 response, modeled or not. The
// default retryables skip modeled 429 errors, but a customer-configured
// RetryableHTTPStatusCode keeps its behavior.
func TestRetryableHTTPStatusCode_customer429(t *testing.T) {
	r := RetryableHTTPStatusCode{Codes: map[int]struct{}{429: {}}}

	cases := map[string]error{
		"429": &mockStatusCodeError{code: 429},
		"429 modeled error": &mockModeledAPIError{
			code: "ThrottledClientException",
			err:  &mockStatusCodeError{code: 429},
		},
	}

	for name, err := range cases {
		t.Run(name, func(t *testing.T) {
			if e, a := aws.TrueTernary, r.IsErrorRetryable(err); e != a {
				t.Errorf("expect %v, got %v", e, a)
			}
		})
	}
}

func TestDefaultThrottles_HTTPStatusCode429(t *testing.T) {
	cases := map[string]struct {
		Err    error
		Expect aws.Ternary
	}{
		"429": {
			Err:    &mockStatusCodeError{code: 429},
			Expect: aws.TrueTernary,
		},
		"nested 429 with unknown code": {
			Err: fmt.Errorf("some error, %w", &mockErrorCodeError{
				code: "SomeUnmodeledError",
				err:  &mockStatusCodeError{code: 429},
			}),
			Expect: aws.TrueTernary,
		},
		"429 generic API error": {
			Err: &mockGenericAPIErrorWrapper{
				status: 429,
				err:    &smithy.GenericAPIError{Code: "SomeUnmodeledError"},
			},
			Expect: aws.TrueTernary,
		},
		"429 modeled error": {
			Err: &mockModeledAPIError{
				code: "TooManyLabelsException",
				err:  &mockStatusCodeError{code: 429},
			},
			Expect: aws.UnknownTernary,
		},
		"429 modeled throttle error code": {
			Err: &mockModeledAPIError{
				code: "ThrottlingException",
				err:  &mockStatusCodeError{code: 429},
			},
			Expect: aws.TrueTernary,
		},
		"500": {
			Err:    &mockStatusCodeError{code: 500},
			Expect: aws.UnknownTernary,
		},
		"other error": {
			Err:    fmt.Errorf("some other error"),
			Expect: aws.UnknownTernary,
		},
	}

	r := IsErrorThrottles(DefaultThrottles)
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			if e, a := c.Expect, r.IsErrorThrottle(c.Err); e != a {
				t.Errorf("expect %v, got %v", e, a)
			}
		})
	}
}

// mockGenericAPIErrorWrapper carries an HTTP status code and wraps the API
// error that the response deserialized to, like smithyhttp.ResponseError.
type mockGenericAPIErrorWrapper struct {
	status int
	err    error
}

func (m *mockGenericAPIErrorWrapper) HTTPStatusCode() int { return m.status }
func (m *mockGenericAPIErrorWrapper) Error() string {
	return fmt.Sprintf("status %d: %v", m.status, m.err)
}
func (m *mockGenericAPIErrorWrapper) Unwrap() error { return m.err }

func TestDefaultRetryables_InvalidCredentials(t *testing.T) {
	cases := map[string]struct {
		Err    error
		Expect aws.Ternary
	}{
		"unmodeled ExpiredToken": {
			Err:    &smithy.GenericAPIError{Code: "ExpiredToken"},
			Expect: aws.TrueTernary,
		},
		"wrapped unmodeled ExpiredTokenException": {
			Err:    fmt.Errorf("wrapped, %w", &smithy.GenericAPIError{Code: "ExpiredTokenException"}),
			Expect: aws.TrueTernary,
		},
		"modeled ExpiredToken": {
			Err:    &mockModeledAPIError{code: "ExpiredToken"},
			Expect: aws.UnknownTernary,
		},
		"modeled ExpiredTokenException": {
			Err:    &mockModeledAPIError{code: "ExpiredTokenException"},
			Expect: aws.UnknownTernary,
		},
		"unmodeled InvalidToken": {
			Err:    &smithy.GenericAPIError{Code: "InvalidToken"},
			Expect: aws.UnknownTernary,
		},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			if e, a := c.Expect, IsErrorRetryables(DefaultRetryables).IsErrorRetryable(c.Err); e != a {
				t.Errorf("expect %v, got %v", e, a)
			}
		})
	}
}
