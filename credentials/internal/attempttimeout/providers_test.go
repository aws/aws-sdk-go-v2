package attempttimeout_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials/endpointcreds"
	"github.com/aws/aws-sdk-go-v2/credentials/internal/attempttimeout"
	"github.com/aws/aws-sdk-go-v2/credentials/ssocreds"
	"github.com/aws/aws-sdk-go-v2/credentials/stscreds"
	"github.com/aws/aws-sdk-go-v2/service/sso"
	"github.com/aws/aws-sdk-go-v2/service/ssooidc"
	"github.com/aws/aws-sdk-go-v2/service/sts"
)

type identityToken string

func (t identityToken) GetIdentityToken() ([]byte, error) { return []byte(t), nil }

func TestUnansweredRequestTimesOut(t *testing.T) {
	defer func(d time.Duration) { attempttimeout.Timeout = d }(attempttimeout.Timeout)
	attempttimeout.Timeout = 100 * time.Millisecond

	var requests atomic.Int32
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		io.Copy(io.Discard, r.Body)
		select {
		case <-r.Context().Done():
		case <-release:
		}
	}))
	defer server.Close()
	defer close(release)

	creds := aws.CredentialsProviderFunc(func(context.Context) (aws.Credentials, error) {
		return aws.Credentials{AccessKeyID: "key", SecretAccessKey: "secret"}, nil
	})
	stsClient := sts.New(sts.Options{Region: "us-east-1", BaseEndpoint: &server.URL, Credentials: creds})

	tokenFile := filepath.Join(t.TempDir(), "token.json")
	if err := os.WriteFile(tokenFile, []byte(`{"accessToken":"token","expiresAt":"2000-01-01T00:00:00Z",`+
		`"clientId":"id","clientSecret":"secret","refreshToken":"refresh"}`), 0600); err != nil {
		t.Fatal(err)
	}
	validTokenFile := filepath.Join(t.TempDir(), "token.json")
	if err := os.WriteFile(validTokenFile, []byte(`{"accessToken":"token","expiresAt":"2999-01-01T00:00:00Z"}`), 0600); err != nil {
		t.Fatal(err)
	}

	cases := map[string]func(context.Context) error{
		"assume role": func(ctx context.Context) error {
			_, err := stscreds.NewAssumeRoleProvider(stsClient, "arn").Retrieve(ctx)
			return err
		},
		"web identity": func(ctx context.Context) error {
			_, err := stscreds.NewWebIdentityRoleProvider(stsClient, "arn", identityToken("token")).Retrieve(ctx)
			return err
		},
		"sso role credentials": func(ctx context.Context) error {
			client := sso.New(sso.Options{Region: "us-east-1", BaseEndpoint: &server.URL})
			_, err := ssocreds.New(client, "account", "role", "url", func(o *ssocreds.Options) {
				o.CachedTokenFilepath = validTokenFile
			}).Retrieve(ctx)
			return err
		},
		"sso token": func(ctx context.Context) error {
			client := ssooidc.New(ssooidc.Options{Region: "us-east-1", BaseEndpoint: &server.URL})
			_, err := ssocreds.NewSSOTokenProvider(client, tokenFile).RetrieveBearerToken(ctx)
			return err
		},
		"container": func(ctx context.Context) error {
			_, err := endpointcreds.New(server.URL).Retrieve(ctx)
			return err
		},
	}

	for name, retrieve := range cases {
		t.Run(name, func(t *testing.T) {
			before := requests.Load()
			done := make(chan error, 1)
			go func() { done <- retrieve(context.Background()) }()

			select {
			case err := <-done:
				if !errors.Is(err, context.DeadlineExceeded) {
					t.Errorf("expect deadline exceeded, got %v", err)
				}
			case <-time.After(5 * time.Second):
				t.Fatal("retrieve did not return")
			}
			if n := requests.Load() - before; n != 1 {
				t.Errorf("expect 1 request, got %d", n)
			}
		})
	}
}

func TestCallerDeadlineIsKept(t *testing.T) {
	defer func(d time.Duration) { attempttimeout.Timeout = d }(attempttimeout.Timeout)
	attempttimeout.Timeout = time.Millisecond

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(50 * time.Millisecond)
		io.WriteString(w, `{"AccessKeyId":"key","SecretAccessKey":"secret"}`)
	}))
	defer server.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if _, err := endpointcreds.New(server.URL).Retrieve(ctx); err != nil {
		t.Fatal(err)
	}
}
