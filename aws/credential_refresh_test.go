package aws

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/internal/credentials/nonrecoverable"
	sdkrand "github.com/aws/aws-sdk-go-v2/internal/rand"
	"github.com/aws/aws-sdk-go-v2/internal/sdk"
)

// These tests run the credential-refresh test vectors in testdata/credential-refresh-tests.json
// against CredentialsCache.

type refreshCase struct {
	Documentation string       `json:"documentation"`
	Given         refreshGiven `json:"given"`
	Steps         []refreshStep
}

type refreshGiven struct {
	CachedCredentials               string `json:"cachedCredentials"`
	AccessKeyID                     string `json:"accessKeyId"`
	ConfiguredAdvisoryWindowSeconds *int   `json:"configuredAdvisoryWindowSeconds"`
	RefreshBackoffSeconds           *int   `json:"refreshBackoffSeconds"`
}

type refreshStep struct {
	Type                string           `json:"type"`
	Response            string           `json:"response"`
	LifetimeSeconds     *int             `json:"lifetimeSeconds"`
	Seconds             int              `json:"seconds"`
	RejectedAccessKeyID string           `json:"rejectedAccessKeyId"`
	Expected            *refreshExpected `json:"expected"`
}

type refreshExpected struct {
	Result                string `json:"result"`
	SourceContacted       bool   `json:"sourceContacted"`
	RateLimited           bool   `json:"rateLimited"`
	AdvisoryWindowSeconds *int   `json:"advisoryWindowSeconds"`
}

// The seeded credentials have a 1-hour lifetime, which maps to a 15-minute advisory window and a
// 1-minute mandatory window.
const (
	seedLifetime  = 3600 * time.Second
	seedAdvisory  = 15 * time.Minute
	seedMandatory = time.Minute
)

// fakeRefreshProvider returns the response set for the current step and counts its calls. It issues a
// new access key ID (AKID-N) on each successful fetch so the harness can tell new credentials from
// cached ones; sameCredentials re-issues the current ID to model a source returning rejected creds.
type fakeRefreshProvider struct {
	t               *testing.T
	outcome         string
	lifetimeSeconds int
	issued          int
	calls           int
}

func (p *fakeRefreshProvider) Retrieve(ctx context.Context) (Credentials, error) {
	p.calls++
	now := sdk.NowTime()
	switch p.outcome {
	case "freshCredentials":
		p.issued++
		return Credentials{
			AccessKeyID: fmt.Sprintf("AKID-%d", p.issued), SecretAccessKey: "S", CanExpire: true,
			Expires: now.Add(time.Duration(p.lifetimeSeconds) * time.Second),
		}, nil
	case "staleCredentials":
		p.issued++
		return Credentials{
			AccessKeyID: fmt.Sprintf("AKID-%d", p.issued), SecretAccessKey: "S", CanExpire: true,
			Expires: now.Add(-time.Second),
		}, nil
	case "sameCredentials":
		return Credentials{
			AccessKeyID: fmt.Sprintf("AKID-%d", p.issued), SecretAccessKey: "S", CanExpire: true,
			SessionToken: fmt.Sprintf("token-%d", p.calls), Expires: now.Add(seedLifetime),
		}, nil
	case "nonRecoverableError":
		return Credentials{}, &nonrecoverable.Failure{ActionableMessage: "non-recoverable"}
	case "error":
		return Credentials{}, errors.New("transient source error")
	default:
		p.t.Fatalf("Retrieve called with no response configured for this step")
		return Credentials{}, nil
	}
}

// UsesRefreshLifecycle makes the cache use the refresh-lifecycle path, not the legacy one.
func (p *fakeRefreshProvider) UsesRefreshLifecycle() bool { return true }

func (p *fakeRefreshProvider) ProviderSources() []CredentialSource {
	return []CredentialSource{CredentialSourceIMDS}
}

func TestCredentialRefreshVectors(t *testing.T) {
	raw, err := os.ReadFile("testdata/credential-refresh-tests.json")
	if err != nil {
		t.Fatalf("read vectors: %v", err)
	}

	var cases []refreshCase
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatalf("parse vectors: %v", err)
	}
	if len(cases) == 0 {
		t.Fatal("no test vectors loaded")
	}

	for _, tc := range cases {
		t.Run(tc.Documentation, func(t *testing.T) {
			runRefreshCase(t, tc)
		})
	}
}

func runRefreshCase(t *testing.T, tc refreshCase) {
	origNow := sdk.NowTime
	defer func() { sdk.NowTime = origNow }()

	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	sdk.NowTime = func() time.Time { return now }

	provider := &fakeRefreshProvider{t: t}
	var optFns []func(*CredentialsCacheOptions)
	if tc.Given.ConfiguredAdvisoryWindowSeconds != nil {
		seconds := *tc.Given.ConfiguredAdvisoryWindowSeconds
		optFns = append(optFns, func(o *CredentialsCacheOptions) {
			o.ExpiryWindow = time.Duration(seconds) * time.Second
		})
	}
	cache := NewCredentialsCache(provider, optFns...)
	p := cache.refresher.(*lifecycleRefresher)

	// Seed every state except "none" by fetching once, then advancing the clock into the state.
	// cachedBefore tracks the access key currently cached so steps can tell new from cached creds.
	cachedBefore := ""
	if tc.Given.CachedCredentials != "none" {
		if tc.Given.AccessKeyID != "" {
			n, err := strconv.Atoi(strings.TrimPrefix(tc.Given.AccessKeyID, "AKID-"))
			if err != nil {
				t.Fatalf("unparseable given.accessKeyId %q: %v", tc.Given.AccessKeyID, err)
			}
			provider.issued = n - 1
		}
		provider.outcome = "freshCredentials"
		provider.lifetimeSeconds = int(seedLifetime / time.Second)
		seeded, err := cache.Retrieve(context.Background())
		if err != nil {
			t.Fatalf("seeding failed: %v", err)
		}
		if tc.Given.AccessKeyID != "" && seeded.AccessKeyID != tc.Given.AccessKeyID {
			t.Fatalf("seeded cache holds %q, want %q", seeded.AccessKeyID, tc.Given.AccessKeyID)
		}
		cachedBefore = seeded.AccessKeyID
		now = now.Add(advanceForState(t, tc.Given.CachedCredentials))
		provider.calls = 0
	}

	// Pin the backoff to the value the case expects. Every backoff-sensitive case has no remaining
	// lifetime at backoff time, so the upper bound is the 90s floor and r = (want-60)/(90-60).
	if tc.Given.RefreshBackoffSeconds != nil {
		want := *tc.Given.RefreshBackoffSeconds
		origReader := sdkrand.Reader
		defer func() { sdkrand.Reader = origReader }()
		floor := int(refreshBackoffFloor / time.Second)
		span := int((refreshBackoffUpperFloor - refreshBackoffFloor) / time.Second)
		sdkrand.Reader = fixedRandReader(float64(want-floor) / float64(span))
	}

	for i, step := range tc.Steps {
		switch step.Type {
		case "advanceTime":
			now = now.Add(time.Duration(step.Seconds) * time.Second)
			continue
		case "invalidate":
			cache.InvalidateCredentials(Credentials{AccessKeyID: step.RejectedAccessKeyID})
			continue
		case "getCredentials":
		default:
			t.Fatalf("step %d: unknown step type %q", i, step.Type)
		}

		provider.outcome = step.Response
		provider.calls = 0
		if step.LifetimeSeconds != nil {
			provider.lifetimeSeconds = *step.LifetimeSeconds
		} else {
			provider.lifetimeSeconds = int(seedLifetime / time.Second)
		}

		// rateLimited means a refresh was due but the backoff skipped it, so check before Retrieve.
		preState := p.creds.Load()
		gotRateLimited := preState != nil && preState.refreshNeeded(now) && preState.rateLimited(now)

		creds, err := cache.Retrieve(context.Background())

		exp := step.Expected
		if exp == nil {
			t.Fatalf("step %d: getCredentials step has no expected block", i)
		}

		if got := provider.calls > 0; got != exp.SourceContacted {
			t.Errorf("step %d: sourceContacted = %v, want %v", i, got, exp.SourceContacted)
		}

		switch exp.Result {
		case "cachedCredentials":
			if err != nil {
				t.Errorf("step %d: expected cached credentials, got error: %v", i, err)
			} else if creds.AccessKeyID != cachedBefore {
				t.Errorf("step %d: expected cached credentials %q, got %q", i, cachedBefore, creds.AccessKeyID)
			}
		case "newCredentials":
			if err != nil {
				t.Errorf("step %d: expected new credentials, got error: %v", i, err)
			} else if creds.AccessKeyID == cachedBefore {
				t.Errorf("step %d: expected new credentials different from %q", i, cachedBefore)
			}
		case "noCredentialsError":
			if err == nil {
				t.Errorf("step %d: expected an initial-fetch error, got none", i)
			}
			var nr *nonrecoverable.Failure
			if errors.As(err, &nr) {
				t.Errorf("step %d: expected a generic no-credentials error, got non-recoverable: %v", i, err)
			}
		case "nonRecoverableError":
			var nr *nonrecoverable.Failure
			if !errors.As(err, &nr) {
				t.Errorf("step %d: expected a non-recoverable error, got %v", i, err)
			}
		default:
			t.Fatalf("step %d: unknown expected.result %q", i, exp.Result)
		}

		if err == nil {
			cachedBefore = creds.AccessKeyID
		}

		if exp.AdvisoryWindowSeconds != nil {
			e := p.creds.Load()
			want := time.Duration(*exp.AdvisoryWindowSeconds) * time.Second
			if e == nil {
				t.Errorf("step %d: no cached credentials, want advisory window %v", i, want)
			} else if e.advisoryWindow != want {
				t.Errorf("step %d: advisory window = %v, want %v", i, e.advisoryWindow, want)
			}
		}

		if gotRateLimited != exp.RateLimited {
			t.Errorf("step %d: rateLimited = %v, want %v", i, gotRateLimited, exp.RateLimited)
		}
	}
}

// advanceForState returns how far to move the clock after seeding to reach each starting state.
func advanceForState(t *testing.T, state string) time.Duration {
	switch state {
	case "valid":
		return 0
	case "advisory":
		return seedLifetime - seedAdvisory
	case "mandatory":
		return seedLifetime - seedMandatory
	case "expired":
		return seedLifetime + time.Second
	default:
		t.Fatalf("unknown given.cachedCredentials %q", state)
		return 0
	}
}

// fixedRandReader returns a reader that makes sdkrand.CryptoRandFloat64 return r for up to 64 calls.
func fixedRandReader(r float64) io.Reader {
	n := uint64(r * (1 << 53))
	b := make([]byte, 7)
	for i := 6; i >= 0; i-- {
		b[i] = byte(n)
		n >>= 8
	}
	return bytes.NewReader(bytes.Repeat(b, 64))
}

// blockingProvider is an in-scope provider whose Retrieve blocks until release is closed.
type blockingProvider struct {
	calls   atomic.Int32
	started chan struct{}
	release chan struct{}
	creds   Credentials
}

func (b *blockingProvider) Retrieve(context.Context) (Credentials, error) {
	if b.calls.Add(1) == 1 {
		close(b.started)
	}
	<-b.release
	return b.creds, nil
}

func (b *blockingProvider) UsesRefreshLifecycle() bool { return true }

func (b *blockingProvider) ProviderSources() []CredentialSource {
	return []CredentialSource{CredentialSourceIMDS}
}

// newBlockingCache returns a cache seeded with credentials that expire in expiresIn, and its blocking provider.
func newBlockingCache(t *testing.T, now time.Time, expiresIn time.Duration) (*CredentialsCache, *blockingProvider, Credentials) {
	t.Helper()
	provider := &blockingProvider{
		started: make(chan struct{}),
		release: make(chan struct{}),
		creds:   Credentials{AccessKeyID: "AKID-NEW", SecretAccessKey: "S", CanExpire: true, Expires: now.Add(time.Hour)},
	}
	cache := NewCredentialsCache(provider)
	old := Credentials{AccessKeyID: "AKID-OLD", SecretAccessKey: "S", CanExpire: true, Expires: now.Add(expiresIn)}
	cache.refresher.(*lifecycleRefresher).creds.Store(&cacheEntry{creds: old, advisoryWindow: 5 * time.Minute})
	return cache, provider, old
}

func TestCredentialsCache_ConcurrentAdvisoryCallersDoNotWait(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	origNow := sdk.NowTime
	defer func() { sdk.NowTime = origNow }()
	sdk.NowTime = func() time.Time { return now }

	cache, provider, old := newBlockingCache(t, now, 3*time.Minute)

	refresher := make(chan Credentials, 1)
	go func() {
		creds, _ := cache.Retrieve(context.Background())
		refresher <- creds
	}()
	<-provider.started

	for i := 0; i < 10; i++ {
		done := make(chan Credentials, 1)
		go func() {
			creds, _ := cache.Retrieve(context.Background())
			done <- creds
		}()
		select {
		case creds := <-done:
			if creds.AccessKeyID != old.AccessKeyID {
				t.Fatalf("expect cached creds while a refresh is in flight, got %v", creds.AccessKeyID)
			}
		case <-time.After(time.Second):
			t.Fatal("advisory caller blocked on the in-flight refresh")
		}
	}

	close(provider.release)
	if creds := <-refresher; creds.AccessKeyID != "AKID-NEW" {
		t.Fatalf("expect the refreshing caller to get the new creds, got %v", creds.AccessKeyID)
	}
	if n := provider.calls.Load(); n != 1 {
		t.Fatalf("expect 1 provider call, got %d", n)
	}
}

func TestCredentialsCache_ConcurrentMandatoryCallersShareOneRefresh(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	origNow := sdk.NowTime
	defer func() { sdk.NowTime = origNow }()
	sdk.NowTime = func() time.Time { return now }

	cache, provider, _ := newBlockingCache(t, now, 30*time.Second)

	const callers = 10
	results := make(chan Credentials, callers)
	for i := 0; i < callers; i++ {
		go func() {
			creds, _ := cache.Retrieve(context.Background())
			results <- creds
		}()
	}
	<-provider.started
	close(provider.release)

	for i := 0; i < callers; i++ {
		if creds := <-results; creds.AccessKeyID != "AKID-NEW" {
			t.Fatalf("expect every mandatory caller to wait for the new creds, got %v", creds.AccessKeyID)
		}
	}
	if n := provider.calls.Load(); n != 1 {
		t.Fatalf("expect 1 provider call, got %d", n)
	}
}

// gatedResultProvider blocks its first Retrieve until release is closed, then returns the configured
// result. It models a credential source whose refresh is in flight when Invalidate is called.
type gatedResultProvider struct {
	started chan struct{}
	release chan struct{}
	creds   Credentials
	err     error
	calls   atomic.Int32
}

func (p *gatedResultProvider) Retrieve(context.Context) (Credentials, error) {
	if p.calls.Add(1) == 1 {
		close(p.started)
		<-p.release
	}
	return p.creds, p.err
}

func (p *gatedResultProvider) UsesRefreshLifecycle() bool { return true }

func (p *gatedResultProvider) ProviderSources() []CredentialSource {
	return []CredentialSource{CredentialSourceIMDS}
}

// TestCredentialsCache_InvalidateDuringInFlightRefresh is the concurrency test 3: Invalidate arriving
// while a refresh is in flight returns without waiting for the lock, and the in-flight refresh's
// result decides the outcome - a returned rejected key or a failure is a failed refresh under
// backoff, while a different key succeeds and the rejection is ignored.
func TestCredentialsCache_InvalidateDuringInFlightRefresh(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	cases := []struct {
		name            string
		releaseCreds    Credentials
		releaseErr      error
		wantAccessKeyID string
		wantBackoff     bool
	}{
		{
			name:            "refresh returns the rejected key",
			releaseCreds:    Credentials{AccessKeyID: "AKID-1", SecretAccessKey: "S", CanExpire: true, Expires: now.Add(time.Hour)},
			wantAccessKeyID: "AKID-1",
			wantBackoff:     true,
		},
		{
			name:            "refresh returns a different key",
			releaseCreds:    Credentials{AccessKeyID: "AKID-2", SecretAccessKey: "S", CanExpire: true, Expires: now.Add(time.Hour)},
			wantAccessKeyID: "AKID-2",
			wantBackoff:     false,
		},
		{
			name:            "refresh fails",
			releaseErr:      errors.New("refresh failed"),
			wantAccessKeyID: "AKID-1",
			wantBackoff:     true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			origNow := sdk.NowTime
			defer func() { sdk.NowTime = origNow }()
			sdk.NowTime = func() time.Time { return now }

			provider := &gatedResultProvider{
				started: make(chan struct{}),
				release: make(chan struct{}),
				creds:   tc.releaseCreds,
				err:     tc.releaseErr,
			}
			cache := NewCredentialsCache(provider)
			p := cache.refresher.(*lifecycleRefresher)
			// Seed expired AKID-1 so the next Retrieve triggers a mandatory refresh that blocks.
			p.creds.Store(&cacheEntry{
				creds:          Credentials{AccessKeyID: "AKID-1", SecretAccessKey: "S", CanExpire: true, Expires: now.Add(-time.Second)},
				advisoryWindow: 5 * time.Minute,
			})

			result := make(chan Credentials, 1)
			go func() {
				creds, _ := cache.Retrieve(context.Background())
				result <- creds
			}()
			<-provider.started // the refresh is now in flight, blocked in Retrieve

			// Invalidate must not wait for the in-flight refresh to finish.
			done := make(chan struct{})
			go func() {
				cache.InvalidateCredentials(Credentials{AccessKeyID: "AKID-1"})
				close(done)
			}()
			select {
			case <-done:
			case <-time.After(time.Second):
				t.Fatal("InvalidateCredentials blocked while a refresh was in flight")
			}

			close(provider.release) // let the refresh complete
			got := <-result

			if got.AccessKeyID != tc.wantAccessKeyID {
				t.Errorf("refreshing caller got %q, want %q", got.AccessKeyID, tc.wantAccessKeyID)
			}
			if gotBackoff := !p.creds.Load().nextRefreshAllowedAt.IsZero(); gotBackoff != tc.wantBackoff {
				t.Errorf("backoff set = %v, want %v", gotBackoff, tc.wantBackoff)
			}
		})
	}
}

// recoverableProvider always fails with the given error.
type recoverableProvider struct {
	err error
}

func (p *recoverableProvider) Retrieve(context.Context) (Credentials, error) {
	return Credentials{}, p.err
}

func (p *recoverableProvider) UsesRefreshLifecycle() bool { return true }

func (p *recoverableProvider) ProviderSources() []CredentialSource {
	return []CredentialSource{CredentialSourceSSO}
}

// TestCredentialsCache_RecoverableWhileValid covers the nonrecoverable.RecoverableWhileValid
// classification: a recoverable failed refresh while valid cached credentials remain, and a
// non-recoverable error once none do.
func TestCredentialsCache_RecoverableWhileValid(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	origNow := sdk.NowTime
	defer func() { sdk.NowTime = origNow }()
	sdk.NowTime = func() time.Time { return now }

	newCache := func() (*CredentialsCache, *lifecycleRefresher) {
		provider := &recoverableProvider{
			err: &nonrecoverable.RecoverableWhileValid{ActionableMessage: "run `aws sso login`"},
		}
		cache := NewCredentialsCache(provider)
		return cache, cache.refresher.(*lifecycleRefresher)
	}

	t.Run("valid cached credentials are served under a backoff", func(t *testing.T) {
		cache, p := newCache()
		// Still valid (expire in 10m) but inside the 15m advisory window, so a refresh is attempted.
		p.creds.Store(&cacheEntry{
			creds:          Credentials{AccessKeyID: "AKID-1", SecretAccessKey: "S", CanExpire: true, Expires: now.Add(10 * time.Minute)},
			advisoryWindow: 15 * time.Minute,
		})

		creds, err := cache.Retrieve(context.Background())
		if err != nil {
			t.Fatalf("expected cached credentials, got error: %v", err)
		}
		if creds.AccessKeyID != "AKID-1" {
			t.Errorf("expected cached AKID-1, got %q", creds.AccessKeyID)
		}
		if p.creds.Load().nextRefreshAllowedAt.IsZero() {
			t.Error("expected a refresh backoff to be set")
		}
	})

	t.Run("expired cached credentials raise a non-recoverable error", func(t *testing.T) {
		cache, p := newCache()
		p.creds.Store(&cacheEntry{
			creds:          Credentials{AccessKeyID: "AKID-1", SecretAccessKey: "S", CanExpire: true, Expires: now.Add(-time.Second)},
			advisoryWindow: 15 * time.Minute,
		})

		_, err := cache.Retrieve(context.Background())
		var nr *nonrecoverable.Failure
		if !errors.As(err, &nr) {
			t.Fatalf("expected a non-recoverable failure, got %v", err)
		}
	})
}

// fixedProvider returns the same credentials (or error) on every Retrieve and uses the refresh
// lifecycle.
type fixedProvider struct {
	creds Credentials
	err   error
	calls int32
}

func (p *fixedProvider) Retrieve(context.Context) (Credentials, error) {
	atomic.AddInt32(&p.calls, 1)
	return p.creds, p.err
}

func (p *fixedProvider) UsesRefreshLifecycle() bool { return true }

// TestCredentialsCache_NoExpirationInvalidation covers SEP revision 10: invalidation applies to
// credentials obtained without an expiration, routing them through the mandatory refresh and failure
// handling, while the "a refresh without an expiration is a failed refresh" rule still keys off what
// the source originally returned (obtainedWithoutExpiration), not the expiration invalidation set.
func TestCredentialsCache_NoExpirationInvalidation(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	origNow := sdk.NowTime
	defer func() { sdk.NowTime = origNow }()
	sdk.NowTime = func() time.Time { return now }

	// seedNoExpiration stores AKID-1 obtained without an expiration.
	seedNoExpiration := func(p *lifecycleRefresher) {
		p.creds.Store(&cacheEntry{
			creds:                     Credentials{AccessKeyID: "AKID-1", SecretAccessKey: "S", CanExpire: false},
			obtainedWithoutExpiration: true,
		})
	}

	t.Run("invalidated no-expiration creds are mandatory-refreshed and a no-expiration replacement is accepted", func(t *testing.T) {
		provider := &fixedProvider{creds: Credentials{AccessKeyID: "AKID-2", SecretAccessKey: "S", CanExpire: false}}
		cache := NewCredentialsCache(provider)
		p := cache.refresher.(*lifecycleRefresher)
		seedNoExpiration(p)

		cache.InvalidateCredentials(Credentials{AccessKeyID: "AKID-1"})

		got, err := cache.Retrieve(context.Background())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if atomic.LoadInt32(&provider.calls) != 1 {
			t.Fatalf("expected the source to be contacted once, got %d calls", provider.calls)
		}
		if got.AccessKeyID != "AKID-2" {
			t.Errorf("expected the no-expiration replacement AKID-2, got %q", got.AccessKeyID)
		}
		entry := p.creds.Load()
		if entry.creds.CanExpire || !entry.obtainedWithoutExpiration {
			t.Errorf("replacement should be tracked as obtained without an expiration, got CanExpire=%v obtainedWithoutExpiration=%v",
				entry.creds.CanExpire, entry.obtainedWithoutExpiration)
		}
		if p.invalidatedAccessKeyIDs != nil {
			t.Errorf("a successful refresh should clear recorded rejections, got %v", p.invalidatedAccessKeyIDs)
		}
	})

	t.Run("a refresh returning the same rejected no-expiration key is a failed refresh with a 60-90s backoff", func(t *testing.T) {
		provider := &fixedProvider{creds: Credentials{AccessKeyID: "AKID-1", SecretAccessKey: "S", CanExpire: false}}
		cache := NewCredentialsCache(provider)
		p := cache.refresher.(*lifecycleRefresher)
		seedNoExpiration(p)

		cache.InvalidateCredentials(Credentials{AccessKeyID: "AKID-1"})

		got, err := cache.Retrieve(context.Background())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.AccessKeyID != "AKID-1" {
			t.Errorf("expected the rejected creds to be kept, got %q", got.AccessKeyID)
		}
		entry := p.creds.Load()
		backoff := entry.nextRefreshAllowedAt.Sub(now)
		if backoff < refreshBackoffFloor || backoff >= refreshBackoffUpperFloor {
			t.Errorf("expected a 60-90s backoff for rejected creds, got %v", backoff)
		}
		if _, rejected := p.invalidatedAccessKeyIDs["AKID-1"]; !rejected {
			t.Errorf("a failed refresh should keep the rejected key recorded, got %v", p.invalidatedAccessKeyIDs)
		}
	})

	t.Run("without invalidation a refresh without an expiration still fails when the cached creds were obtained with one", func(t *testing.T) {
		provider := &fixedProvider{creds: Credentials{AccessKeyID: "AKID-2", SecretAccessKey: "S", CanExpire: false}}
		cache := NewCredentialsCache(provider)
		p := cache.refresher.(*lifecycleRefresher)
		// Seed AKID-1 obtained WITH an expiration, already expired so the next retrieve refreshes it.
		p.creds.Store(&cacheEntry{
			creds:          Credentials{AccessKeyID: "AKID-1", SecretAccessKey: "S", CanExpire: true, Expires: now.Add(-time.Second)},
			advisoryWindow: 15 * time.Minute,
		})

		got, err := cache.Retrieve(context.Background())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.AccessKeyID != "AKID-1" {
			t.Errorf("expected the cached creds to be kept after a failed refresh, got %q", got.AccessKeyID)
		}
		if p.creds.Load().nextRefreshAllowedAt.IsZero() {
			t.Error("expected a refresh backoff to be set")
		}
	})
}
