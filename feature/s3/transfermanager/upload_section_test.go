package transfermanager

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	s3testing "github.com/aws/aws-sdk-go-v2/feature/s3/transfermanager/internal/testing"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type upperFile struct{ *os.File }

func (f upperFile) Read(p []byte) (int, error) {
	n, err := f.File.Read(p)
	copy(p, bytes.ToUpper(p[:n]))
	return n, err
}

func testFile(t *testing.T, data string) *os.File {
	t.Helper()
	path := filepath.Join(t.TempDir(), "body")
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { f.Close() })
	return f
}

func TestUploadObjectSectionReader(t *testing.T) {
	const data = "abcdefghijklm"
	cases := map[string]struct {
		body     func(*testing.T) io.ReadSeeker
		offset   int64
		parts    []string
		sections bool
	}{
		"file": {
			body:     func(t *testing.T) io.ReadSeeker { return testFile(t, data) },
			parts:    []string{"abcd", "efgh", "ijkl", "m"},
			sections: true,
		},
		"file at offset": {
			body:     func(t *testing.T) io.ReadSeeker { return testFile(t, data) },
			offset:   3,
			parts:    []string{"defg", "hijk", "lm"},
			sections: true,
		},
		"bytes reader": {
			body:     func(*testing.T) io.ReadSeeker { return bytes.NewReader([]byte(data)) },
			parts:    []string{"abcd", "efgh", "ijkl", "m"},
			sections: true,
		},
		"strings reader": {
			body:     func(*testing.T) io.ReadSeeker { return strings.NewReader(data) },
			parts:    []string{"abcd", "efgh", "ijkl", "m"},
			sections: true,
		},
		"embedded file with Read override": {
			body:  func(t *testing.T) io.ReadSeeker { return upperFile{testFile(t, data)} },
			parts: []string{"ABCD", "EFGH", "IJKL", "M"},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			body := tc.body(t)
			if _, err := body.Seek(tc.offset, io.SeekStart); err != nil {
				t.Fatal(err)
			}

			c, _, _ := s3testing.NewUploadLoggingClient(nil)
			var parts []string
			c.UploadPartFn = func(_ context.Context, _ *s3testing.TransferManagerLoggingClient, in *s3.UploadPartInput) (*s3.UploadPartOutput, error) {
				if _, ok := in.Body.(*partSection); ok != tc.sections {
					t.Errorf("expect section reader %t, got %T", tc.sections, in.Body)
				}
				b, err := io.ReadAll(in.Body)
				parts = append(parts, string(b))
				return &s3.UploadPartOutput{ETag: aws.String("etag")}, err
			}

			mgr := New(c, func(o *Options) {
				o.PartSizeBytes = 4
				o.MultipartUploadThreshold = 6
				o.Concurrency = 1
			})
			_, err := mgr.UploadObject(context.Background(), &UploadObjectInput{
				Bucket: aws.String("Bucket"),
				Key:    aws.String("Key"),
				Body:   body,
			})
			if err != nil {
				t.Fatal(err)
			}

			if !slices.Equal(tc.parts, parts) {
				t.Errorf("expect parts %q, got %q", tc.parts, parts)
			}
			pos, err := body.Seek(0, io.SeekCurrent)
			if err != nil {
				t.Fatal(err)
			}
			if pos != int64(len(data)) {
				t.Errorf("expect body position %d, got %d", len(data), pos)
			}
		})
	}
}

func TestUploadObjectSectionReaderGrowingFile(t *testing.T) {
	f := testFile(t, "abcdefgh")
	c, _, _ := s3testing.NewUploadLoggingClient(nil)
	c.CreateMultipartUploadFn = func(*s3testing.TransferManagerLoggingClient, *s3.CreateMultipartUploadInput) (*s3.CreateMultipartUploadOutput, error) {
		_, err := f.WriteAt([]byte("ijklm"), 8)
		return &s3.CreateMultipartUploadOutput{UploadId: aws.String("id")}, err
	}
	var uploaded bytes.Buffer
	c.UploadPartFn = func(_ context.Context, _ *s3testing.TransferManagerLoggingClient, in *s3.UploadPartInput) (*s3.UploadPartOutput, error) {
		_, err := uploaded.ReadFrom(in.Body)
		return &s3.UploadPartOutput{ETag: aws.String("etag")}, err
	}
	var objectSize int64
	c.CompleteMultipartUploadFn = func(_ context.Context, _ *s3testing.TransferManagerLoggingClient, in *s3.CompleteMultipartUploadInput) (*s3.CompleteMultipartUploadOutput, error) {
		objectSize = aws.ToInt64(in.MpuObjectSize)
		return &s3.CompleteMultipartUploadOutput{}, nil
	}

	mgr := New(c, func(o *Options) {
		o.PartSizeBytes = 4
		o.MultipartUploadThreshold = 6
		o.Concurrency = 1
	})
	_, err := mgr.UploadObject(context.Background(), &UploadObjectInput{
		Bucket: aws.String("Bucket"),
		Key:    aws.String("Key"),
		Body:   f,
	})
	if err != nil {
		t.Fatal(err)
	}

	if e, a := "abcdefgh", uploaded.String(); e != a {
		t.Errorf("expect %q, got %q", e, a)
	}
	if objectSize != 8 {
		t.Errorf("expect object size 8, got %d", objectSize)
	}
}

func TestUploadObjectSectionReaderTruncatedFile(t *testing.T) {
	f := testFile(t, "abcdefgh")
	c, invocations, _ := s3testing.NewUploadLoggingClient(nil)
	var uploaded bytes.Buffer
	c.UploadPartFn = func(_ context.Context, _ *s3testing.TransferManagerLoggingClient, in *s3.UploadPartInput) (*s3.UploadPartOutput, error) {
		if aws.ToInt32(in.PartNumber) == 2 {
			// The second part's range was handed out before the file shrank.
			if err := f.Truncate(4); err != nil {
				return nil, err
			}
		}
		_, err := uploaded.ReadFrom(in.Body)
		return &s3.UploadPartOutput{ETag: aws.String("etag")}, err
	}

	mgr := New(c, func(o *Options) {
		o.PartSizeBytes = 4
		o.MultipartUploadThreshold = 6
		o.Concurrency = 1
	})
	_, err := mgr.UploadObject(context.Background(), &UploadObjectInput{
		Bucket: aws.String("Bucket"),
		Key:    aws.String("Key"),
		Body:   f,
	})
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("expect %v, got %v (uploaded %q)", io.ErrUnexpectedEOF, err, uploaded.String())
	}

	if slices.Contains(*invocations, "CompleteMultipartUpload") {
		t.Errorf("expect no CompleteMultipartUpload, got %v", *invocations)
	}
	if !slices.Contains(*invocations, "AbortMultipartUpload") {
		t.Errorf("expect AbortMultipartUpload, got %v", *invocations)
	}
}

type rewindListener struct{ body io.Seeker }

func (l rewindListener) OnObjectTransferFailed(context.Context, *ObjectTransferFailedEvent) {
	l.body.Seek(0, io.SeekStart)
}

func TestUploadObjectSectionReaderListenerSeek(t *testing.T) {
	for _, operation := range []string{"CreateMultipartUpload", "UploadPart"} {
		t.Run(operation, func(t *testing.T) {
			body := strings.NewReader("abcdefgh")
			c, _, _ := s3testing.NewUploadLoggingClient(nil)
			fail := errors.New("fail")
			if operation == "CreateMultipartUpload" {
				c.CreateMultipartUploadFn = func(*s3testing.TransferManagerLoggingClient, *s3.CreateMultipartUploadInput) (*s3.CreateMultipartUploadOutput, error) {
					return nil, fail
				}
			} else {
				c.UploadPartFn = func(context.Context, *s3testing.TransferManagerLoggingClient, *s3.UploadPartInput) (*s3.UploadPartOutput, error) {
					return nil, fail
				}
			}

			mgr := New(c, func(o *Options) {
				o.PartSizeBytes = 4
				o.MultipartUploadThreshold = 6
				o.ObjectProgressListeners.Register(rewindListener{body})
			})
			_, err := mgr.UploadObject(context.Background(), &UploadObjectInput{
				Bucket: aws.String("Bucket"),
				Key:    aws.String("Key"),
				Body:   body,
			})
			if !errors.Is(err, fail) {
				t.Fatalf("expect %v, got %v", fail, err)
			}

			if n := body.Len(); n != 8 {
				t.Errorf("expect the listener's rewind to remain, %d bytes left", n)
			}
		})
	}
}

func TestUploadObjectNegativePartSize(t *testing.T) {
	cases := map[string]struct {
		threshold int64
		calls     []string
		expectErr bool
	}{
		"multipart":       {threshold: 6, expectErr: true},
		"below threshold": {threshold: 16, calls: []string{"PutObject"}},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			c, invocations, _ := s3testing.NewUploadLoggingClient(nil)
			mgr := New(c, func(o *Options) {
				o.PartSizeBytes = -1
				o.MultipartUploadThreshold = tc.threshold
			})
			_, err := mgr.UploadObject(context.Background(), &UploadObjectInput{
				Bucket: aws.String("Bucket"),
				Key:    aws.String("Key"),
				Body:   strings.NewReader("abcdefgh"),
			})
			if (err != nil) != tc.expectErr {
				t.Fatalf("expect error %t, got %v", tc.expectErr, err)
			}

			if !slices.Equal(tc.calls, *invocations) {
				t.Errorf("expect calls %v, got %v", tc.calls, *invocations)
			}
		})
	}
}
