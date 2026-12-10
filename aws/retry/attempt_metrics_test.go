package retry

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/aws/ratelimit"
	"github.com/aws/aws-sdk-go-v2/internal/sdk"
	"github.com/aws/smithy-go/metrics"
	"github.com/aws/smithy-go/middleware"
)

// recordingMeter records the Int64Counter instruments it creates and the
// values added to them.
type recordingMeter struct {
	metrics.NopMeter

	mu       sync.Mutex
	counters map[string]*recordingCounter
}

func (m *recordingMeter) Int64Counter(name string, _ ...metrics.InstrumentOption) (metrics.Int64Counter, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.counters == nil {
		m.counters = map[string]*recordingCounter{}
	}
	if c, ok := m.counters[name]; ok {
		return c, nil
	}
	c := &recordingCounter{}
	m.counters[name] = c
	return c, nil
}

func (m *recordingMeter) count(name string) (int64, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.counters[name]
	if !ok {
		return 0, false
	}
	return c.total(), true
}

type recordingCounter struct {
	mu    sync.Mutex
	value int64
}

func (c *recordingCounter) Add(_ context.Context, v int64, _ ...metrics.RecordMetricOption) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.value += v
}

func (c *recordingCounter) total() int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.value
}

// failingHandler fails the first len(errs) attempts with errs in order, then
// succeeds.
func failingHandler(errs ...error) middleware.FinalizeHandler {
	attempt := 0
	return middleware.FinalizeHandlerFunc(func(ctx context.Context, in middleware.FinalizeInput) (
		out middleware.FinalizeOutput, metadata middleware.Metadata, err error,
	) {
		defer func() { attempt++ }()
		if attempt < len(errs) {
			return out, metadata, errs[attempt]
		}
		return out, metadata, nil
	})
}

func TestAttemptMiddleware_throttleMetrics(t *testing.T) {
	restoreSleep := sdk.TestingUseNopSleep()
	defer restoreSleep()

	throttled := errorCodeImplementer{errorCode: "RequestLimitExceeded"}
	timeout := errorCodeImplementer{errorCode: "RequestTimeout"}
	custom := errorCodeImplementer{errorCode: "CustomSlowDown"}

	cases := map[string]struct {
		Retryer         aws.Retryer
		Errs            []error
		ExpectAttempts  int64
		ExpectErrors    int64
		ExpectThrottles int64
		ExpectNoCounter bool
	}{
		"disabled by default": {
			Retryer:         NewStandard(),
			Errs:            []error{throttled, throttled},
			ExpectAttempts:  3,
			ExpectErrors:    2,
			ExpectNoCounter: true,
		},
		"counts throttled attempts that were retried": {
			Retryer: NewStandard(func(o *StandardOptions) {
				o.RecordThrottleMetrics = true
			}),
			Errs:            []error{throttled, throttled},
			ExpectAttempts:  3,
			ExpectErrors:    2,
			ExpectThrottles: 2,
		},
		"does not count non-throttle errors": {
			Retryer: NewStandard(func(o *StandardOptions) {
				o.RecordThrottleMetrics = true
			}),
			Errs:            []error{timeout, throttled},
			ExpectAttempts:  3,
			ExpectErrors:    2,
			ExpectThrottles: 1,
		},
		"uses the retryer's throttle checks": {
			Retryer: NewStandard(func(o *StandardOptions) {
				o.RecordThrottleMetrics = true
				o.Throttles = append(o.Throttles, ThrottleErrorCode{Codes: map[string]struct{}{"CustomSlowDown": {}}})
				o.Retryables = append(o.Retryables, RetryableErrorCode{Codes: map[string]struct{}{"CustomSlowDown": {}}})
			}),
			Errs:            []error{custom},
			ExpectAttempts:  2,
			ExpectErrors:    1,
			ExpectThrottles: 1,
		},
		"counts terminal throttled attempts": {
			Retryer: NewStandard(func(o *StandardOptions) {
				o.RecordThrottleMetrics = true
				o.MaxAttempts = 2
			}),
			Errs:            []error{throttled, throttled, throttled},
			ExpectAttempts:  2,
			ExpectErrors:    2,
			ExpectThrottles: 2,
		},
		"enabled through a wrapping retryer": {
			Retryer: AddWithMaxAttempts(NewStandard(func(o *StandardOptions) {
				o.RecordThrottleMetrics = true
			}), 5),
			Errs:            []error{throttled, throttled},
			ExpectAttempts:  3,
			ExpectErrors:    2,
			ExpectThrottles: 2,
		},
		"enabled through adaptive mode": {
			Retryer: NewAdaptiveMode(func(o *AdaptiveModeOptions) {
				o.StandardOptions = append(o.StandardOptions, func(so *StandardOptions) {
					so.RecordThrottleMetrics = true
				})
			}),
			Errs:            []error{throttled},
			ExpectAttempts:  2,
			ExpectErrors:    1,
			ExpectThrottles: 1,
		},
		"a custom retryer without the option creates nothing": {
			Retryer:         aws.NopRetryer{},
			Errs:            []error{throttled},
			ExpectAttempts:  1,
			ExpectErrors:    1,
			ExpectNoCounter: true,
		},
	}

	for name, tt := range cases {
		t.Run(name, func(t *testing.T) {
			if s, ok := tt.Retryer.(*Standard); ok {
				s.options.RateLimiter = ratelimit.None
			}
			meter := &recordingMeter{}
			am := NewAttemptMiddleware(tt.Retryer, func(i interface{}) interface{} { return i }, func(m *Attempt) {
				m.OperationMeter = meter
			})
			_, _, err := am.HandleFinalize(context.Background(), middleware.FinalizeInput{}, failingHandler(tt.Errs...))
			if int64(len(tt.Errs)) < tt.ExpectAttempts && err != nil {
				t.Fatalf("expect no error, got %v", err)
			}

			if got, _ := meter.count("client.call.attempts"); got != tt.ExpectAttempts {
				t.Errorf("expect %d attempts, got %d", tt.ExpectAttempts, got)
			}
			if got, _ := meter.count("client.call.errors"); got != tt.ExpectErrors {
				t.Errorf("expect %d errors, got %d", tt.ExpectErrors, got)
			}
			got, ok := meter.count("client.call.throttles")
			if tt.ExpectNoCounter {
				if ok {
					t.Errorf("expect no client.call.throttles instrument, got one with %d", got)
				}
				return
			}
			if !ok {
				t.Fatalf("expect a client.call.throttles instrument")
			}
			if got != tt.ExpectThrottles {
				t.Errorf("expect %d throttles, got %d", tt.ExpectThrottles, got)
			}
		})
	}
}

func TestGetThrottleMetrics(t *testing.T) {
	if v := getThrottleMetrics(NewStandard()); v != nil {
		t.Errorf("expect nil when disabled, got %v", v)
	}
	enabled := NewStandard(func(o *StandardOptions) { o.RecordThrottleMetrics = true })
	for name, r := range map[string]aws.Retryer{
		"standard":          enabled,
		"with error codes":  AddWithErrorCodes(enabled, "X"),
		"with max attempts": AddWithMaxAttempts(enabled, 2),
		"with max backoff":  AddWithMaxBackoffDelay(enabled, 0),
		"with long polling": AddWithLongPolling(enabled),
		"wrapped as V2":     wrapAsRetryerV2(retryerV1Only{enabled}),
		"nested wrapper":    AddWithMaxAttempts(AddWithLongPolling(enabled), 2),
	} {
		v := getThrottleMetrics(r)
		if v == nil {
			t.Errorf("%s: expect a throttle check", name)
			continue
		}
		if !v.IsErrorThrottle(errorCodeImplementer{errorCode: "Throttling"}).Bool() {
			t.Errorf("%s: expect Throttling to be a throttle", name)
		}
		if v.IsErrorThrottle(errors.New("boom")).Bool() {
			t.Errorf("%s: expect a plain error not to be a throttle", name)
		}
	}
}

// retryerV1Only hides the RetryerV2 methods of the wrapped retryer.
type retryerV1Only struct {
	aws.Retryer
}

func (r retryerV1Only) throttleMetrics() IsErrorThrottle {
	return getThrottleMetrics(r.Retryer)
}
