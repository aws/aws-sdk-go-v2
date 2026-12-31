package transfermanager

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	s3testing "github.com/aws/aws-sdk-go-v2/feature/s3/transfermanager/internal/testing"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

func readUpper(r io.Reader, p []byte) (int, error) {
	n, err := r.Read(p)
	copy(p, bytes.ToUpper(p[:n]))
	return n, err
}

type upperOSFile struct{ *os.File }

func (r upperOSFile) Read(p []byte) (int, error) { return readUpper(r.File, p) }

type upperBytesReader struct{ *bytes.Reader }

func (r upperBytesReader) Read(p []byte) (int, error) { return readUpper(r.Reader, p) }

type upperStringsReader struct{ *strings.Reader }

func (r upperStringsReader) Read(p []byte) (int, error) { return readUpper(r.Reader, p) }

// A caller can embed a standard type and override Read to transform the data,
// e.g. to encrypt it. The embedded type still promotes ReadAt, Seek and WriteTo,
// so consuming the Body through any of those would upload different content.
func TestUploadObjectUsesCallerRead(t *testing.T) {
	const data = "abcdefghijklm"

	bodies := map[string]func(*testing.T) io.Reader{
		"os.File": func(t *testing.T) io.Reader {
			path := filepath.Join(t.TempDir(), "body")
			if err := os.WriteFile(path, []byte(data), 0600); err != nil {
				t.Fatal(err)
			}
			f, err := os.Open(path)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { f.Close() })
			return upperOSFile{f}
		},
		"bytes.Reader": func(*testing.T) io.Reader {
			return upperBytesReader{bytes.NewReader([]byte(data))}
		},
		"strings.Reader": func(*testing.T) io.Reader {
			return upperStringsReader{strings.NewReader(data)}
		},
	}
	thresholds := map[string]int64{
		"single part": 16,
		"multipart":   6,
	}

	for bodyName, newBody := range bodies {
		for thresholdName, threshold := range thresholds {
			t.Run(bodyName+"/"+thresholdName, func(t *testing.T) {
				var uploaded bytes.Buffer
				c, _, _ := s3testing.NewUploadLoggingClient(nil)
				c.PutObjectFn = func(_ *s3testing.TransferManagerLoggingClient, in *s3.PutObjectInput) (*s3.PutObjectOutput, error) {
					_, err := uploaded.ReadFrom(in.Body)
					return &s3.PutObjectOutput{}, err
				}
				c.UploadPartFn = func(_ context.Context, _ *s3testing.TransferManagerLoggingClient, in *s3.UploadPartInput) (*s3.UploadPartOutput, error) {
					_, err := uploaded.ReadFrom(in.Body)
					return &s3.UploadPartOutput{ETag: aws.String("etag")}, err
				}

				mgr := New(c, func(o *Options) {
					o.PartSizeBytes = 4
					o.MultipartUploadThreshold = threshold
					o.Concurrency = 1
				})
				_, err := mgr.UploadObject(context.Background(), &UploadObjectInput{
					Bucket: aws.String("Bucket"),
					Key:    aws.String("Key"),
					Body:   newBody(t),
				})
				if err != nil {
					t.Fatal(err)
				}

				if e, a := strings.ToUpper(data), uploaded.String(); e != a {
					t.Errorf("expect %q uploaded, got %q", e, a)
				}
			})
		}
	}
}
