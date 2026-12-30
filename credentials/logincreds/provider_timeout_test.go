package logincreds

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/credentials/internal/attempttimeout"
	"github.com/aws/aws-sdk-go-v2/service/signin"
)

func TestRetrieve_UnansweredRefreshTimesOut(t *testing.T) {
	defer func(d time.Duration) { attempttimeout.Timeout = d }(attempttimeout.Timeout)
	attempttimeout.Timeout = 100 * time.Millisecond

	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body)
		select {
		case <-r.Context().Done():
		case <-release:
		}
	}))
	defer server.Close()
	defer close(release)

	token, _ := mockToken()
	token.AccessToken.ExpiresAt = time.Now().Add(-time.Hour)
	defer mockOpenFile(token, nil)()

	client := signin.New(signin.Options{Region: "us-east-1", BaseEndpoint: &server.URL})

	done := make(chan error, 1)
	go func() {
		_, err := New(client, "login-session").Retrieve(context.Background())
		done <- err
	}()

	select {
	case err := <-done:
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("expect deadline exceeded, got %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("retrieve did not return")
	}
}
