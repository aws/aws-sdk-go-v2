package customizations_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/smithy-go"
	smithyhttp "github.com/aws/smithy-go/transport/http"
)

// An empty object key must fail serialization rather than send a request to
// the bucket path ("/bucket/"). A nil key must fail validation.
func TestEmptyObjectKey(t *testing.T) {
	ctx := context.Background()
	ops := map[string]func(*s3.Client, *string) error{
		"GetObject": func(c *s3.Client, k *string) error {
			_, err := c.GetObject(ctx, &s3.GetObjectInput{Bucket: aws.String("bucket"), Key: k})
			return err
		},
		"HeadObject": func(c *s3.Client, k *string) error {
			_, err := c.HeadObject(ctx, &s3.HeadObjectInput{Bucket: aws.String("bucket"), Key: k})
			return err
		},
		"DeleteObject": func(c *s3.Client, k *string) error {
			_, err := c.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: aws.String("bucket"), Key: k})
			return err
		},
	}

	for name, op := range ops {
		t.Run(name, func(t *testing.T) {
			var sent []string
			client := s3.New(s3.Options{
				Region:      "us-east-1",
				Credentials: aws.AnonymousCredentials{},
				HTTPClient: smithyhttp.ClientDoFunc(func(r *http.Request) (*http.Response, error) {
					sent = append(sent, r.URL.EscapedPath())
					return &http.Response{
						StatusCode: 200,
						Header:     http.Header{},
						Body:       io.NopCloser(strings.NewReader("")),
					}, nil
				}),
			})

			err := op(client, aws.String(""))
			var serr *smithy.SerializationError
			if !errors.As(err, &serr) {
				t.Errorf("empty key: expect SerializationError, got %v", err)
			} else if !strings.Contains(err.Error(), "input member Key must not be empty") {
				t.Errorf("empty key: unexpected error %v", err)
			}

			err = op(client, nil)
			var ierr smithy.InvalidParamsError
			if !errors.As(err, &ierr) {
				t.Errorf("nil key: expect InvalidParamsError, got %v", err)
			}

			if len(sent) != 0 {
				t.Fatalf("expect no requests sent, got %v", sent)
			}

			if err := op(client, aws.String("dir/a b.txt")); err != nil {
				t.Fatalf("non-empty key: expect no error, got %v", err)
			}
			if len(sent) != 1 || sent[0] != "/dir/a%20b.txt" {
				t.Errorf("non-empty key: unexpected request path %v", sent)
			}
		})
	}
}
