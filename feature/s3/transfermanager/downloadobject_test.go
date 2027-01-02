package transfermanager

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/iotest"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	s3testing "github.com/aws/aws-sdk-go-v2/feature/s3/transfermanager/internal/testing"
	"github.com/aws/aws-sdk-go-v2/feature/s3/transfermanager/types"
	"github.com/aws/aws-sdk-go-v2/internal/awstesting"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

const megabyte = 1024 * 1024

func TestDownloadObject(t *testing.T) {
	cases := map[string]struct {
		data                 []byte
		partsData            [][]byte
		errReaders           []s3testing.TestErrReader
		getObjectFn          func(*s3testing.TransferManagerLoggingClient, *s3.GetObjectInput) (*s3.GetObjectOutput, error)
		rng                  string
		optFn                func(*Options)
		expectInvocations    int
		expectRanges         []string
		versionID            string
		partsCount           int32
		expectParts          []int32
		expectVersions       []string
		expectETags          []string
		expectComposite      bool
		expectErr            string
		dataValidationFn     func(*testing.T, *types.WriteAtBuffer)
		listenerValidationFn func(*testing.T, *mockListener, any, any, error)
	}{
		"range download in order": {
			data:        buf20MB,
			getObjectFn: s3testing.RangeGetObjectFn,
			optFn: func(o *Options) {
				o.Concurrency = 1
				o.GetObjectType = types.GetObjectRanges
			},
			expectInvocations: 3,
			expectRanges:      []string{"bytes=0-8388607", "bytes=8388608-16777215", "bytes=16777216-20971519"},
			expectETags:       []string{"", etag, etag},
			listenerValidationFn: func(t *testing.T, l *mockListener, in, out any, err error) {
				l.expectComplete(t, in, out)
				l.expectStartTotalBytes(t, 20*megabyte)
				l.expectByteTransfers(t,
					8*megabyte, 16*megabyte, 20*megabyte)
			},
		},
		"range download zero": {
			data:        []byte{},
			getObjectFn: s3testing.RangeGetObjectFn,
			optFn: func(o *Options) {
				o.GetObjectType = types.GetObjectRanges
			},
			expectInvocations: 1,
			expectRanges:      []string{"bytes=0-8388607"},
			listenerValidationFn: func(t *testing.T, l *mockListener, in, out any, err error) {
				l.expectComplete(t, in, out)
				l.expectStartTotalBytes(t, 0)
				l.expectByteTransfers(t, 0)
			},
		},
		"range download with customized part size with version ID": {
			data:        buf20MB,
			getObjectFn: s3testing.RangeGetObjectFn,
			optFn: func(o *Options) {
				o.Concurrency = 1
				o.GetObjectType = types.GetObjectRanges
				o.PartSizeBytes = 10 * 1024 * 1024
			},
			versionID:         vID,
			expectInvocations: 2,
			expectRanges:      []string{"bytes=0-10485759", "bytes=10485760-20971519"},
			expectVersions:    []string{vID, vID},
			listenerValidationFn: func(t *testing.T, l *mockListener, in, out any, err error) {
				l.expectComplete(t, in, out)
				l.expectStartTotalBytes(t, 20*megabyte)
				l.expectByteTransfers(t,
					10*megabyte, 20*megabyte)
			},
		},
		"single range download with specified range input": {
			data:        buf20MB,
			getObjectFn: s3testing.RangeGetObjectFn,
			optFn: func(o *Options) {
				o.GetObjectType = types.GetObjectRanges
			},
			rng:               "bytes=2-8388609",
			expectInvocations: 1,
			expectRanges:      []string{"bytes=2-8388609"},
			expectETags:       []string{""},
			listenerValidationFn: func(t *testing.T, l *mockListener, in, out any, err error) {
				l.expectComplete(t, in, out)
				l.expectStartTotalBytes(t, 8388608)
				l.expectByteTransfers(t,
					8*megabyte)
			},
		},
		"multiple range download with specified range input": {
			data:        buf20MB,
			getObjectFn: s3testing.RangeGetObjectFn,
			optFn: func(o *Options) {
				o.GetObjectType = types.GetObjectRanges
				o.Concurrency = 1
			},
			rng:               "bytes=2-16777218",
			expectInvocations: 3,
			expectRanges:      []string{"bytes=2-8388609", "bytes=8388610-16777217", "bytes=16777218-16777218"},
			expectETags:       []string{"", etag, etag},
			listenerValidationFn: func(t *testing.T, l *mockListener, in, out any, err error) {
				l.expectComplete(t, in, out)
				l.expectStartTotalBytes(t, 16777217)
				l.expectByteTransfers(t,
					8*megabyte, 16*megabyte, 16*megabyte+1)
			},
		},
		"range download with invalid range input": {
			data:        buf20MB,
			getObjectFn: s3testing.RangeGetObjectFn,
			optFn: func(o *Options) {
				o.GetObjectType = types.GetObjectRanges
			},
			rng:       "bytes=-2-8388609",
			expectErr: "invalid range format",
		},
		"range download with s3 error": {
			data:        buf20MB,
			getObjectFn: s3testing.ErrRangeGetObjectFn,
			optFn: func(o *Options) {
				o.Concurrency = 1
				o.GetObjectType = types.GetObjectRanges
			},
			expectInvocations: 2,
			expectErr:         "s3 service error",
			listenerValidationFn: func(t *testing.T, l *mockListener, in, out any, err error) {
				l.expectStartTotalBytes(t, 20*megabyte)
				l.expectFailed(t, in, err)
			},
		},
		"range download with content mismatch error": {
			data:        buf20MB,
			getObjectFn: s3testing.MismatchRangeGetObjectFn,
			optFn: func(o *Options) {
				o.Concurrency = 1
				o.GetObjectType = types.GetObjectRanges
			},
			expectInvocations: 2,
			expectErr:         "PreconditionFailed",
			listenerValidationFn: func(t *testing.T, l *mockListener, in, out any, err error) {
				l.expectStartTotalBytes(t, 20*megabyte)
				l.expectFailed(t, in, err)
			},
		},
		"range download with resp range mismatch error": {
			data:        buf20MB,
			getObjectFn: s3testing.WrongRangeGetObjectFn,
			optFn: func(o *Options) {
				o.Concurrency = 1
				o.GetObjectType = types.GetObjectRanges
			},
			expectInvocations: 2,
			expectErr:         "range mismatch between request",
			listenerValidationFn: func(t *testing.T, l *mockListener, in, out any, err error) {
				l.expectStartTotalBytes(t, 20*megabyte)
				l.expectFailed(t, in, err)
			},
		},
		"content length download single chunk": {
			data:        buf2MB,
			getObjectFn: s3testing.NonRangeGetObjectFn,
			optFn: func(o *Options) {
				o.GetObjectType = types.GetObjectRanges
			},
			expectInvocations: 1,
			expectRanges:      []string{"bytes=0-8388607"},
			dataValidationFn: func(t *testing.T, w *types.WriteAtBuffer) {
				count := 0
				for _, b := range w.Bytes() {
					count += int(b)
				}
				if count != 0 {
					t.Errorf("expect 0 count, got %d", count)
				}
			},
			listenerValidationFn: func(t *testing.T, l *mockListener, in, out any, err error) {
				l.expectComplete(t, in, out)
				l.expectByteTransfers(t, 2*megabyte)
			},
		},
		"range download single chunk with version ID": {
			data:        buf2MB,
			getObjectFn: s3testing.RangeGetObjectFn,
			optFn: func(o *Options) {
				o.Concurrency = 1
				o.GetObjectType = types.GetObjectRanges
			},
			versionID:         vID,
			expectInvocations: 1,
			expectVersions:    []string{vID},
			expectRanges:      []string{"bytes=0-8388607"},
			dataValidationFn: func(t *testing.T, w *types.WriteAtBuffer) {
				count := 0
				for _, b := range w.Bytes() {
					count += int(b)
				}
				if count != 0 {
					t.Errorf("expect 0 count, got %d", count)
				}
			},
			listenerValidationFn: func(t *testing.T, l *mockListener, in, out any, err error) {
				l.expectComplete(t, in, out)
				l.expectByteTransfers(t, 2*megabyte)
			},
		},
		"range download with success retry": {
			getObjectFn: s3testing.ErrReaderFn,
			errReaders: []s3testing.TestErrReader{
				{Buf: []byte("12"), Len: 3, Err: io.ErrUnexpectedEOF},
				{Buf: []byte("123"), Len: 3, Err: io.EOF},
			},
			optFn: func(o *Options) {
				o.Concurrency = 1
				o.GetObjectType = types.GetObjectRanges
			},
			expectInvocations: 2,
			expectETags:       []string{"", etag},
			dataValidationFn: func(t *testing.T, w *types.WriteAtBuffer) {
				if e, a := "123", string(w.Bytes()); e != a {
					t.Errorf("expect %q response, got %q", e, a)
				}
			},
			listenerValidationFn: func(t *testing.T, l *mockListener, in, out any, err error) {
				l.expectComplete(t, in, out)
				l.expectByteTransfers(t, 3)
			},
		},
		"range download success without retry": {
			getObjectFn: s3testing.ErrReaderFn,
			errReaders: []s3testing.TestErrReader{
				{Buf: []byte("123"), Len: 3, Err: io.EOF},
			},
			optFn: func(o *Options) {
				o.Concurrency = 1
				o.GetObjectType = types.GetObjectRanges
			},
			expectInvocations: 1,
			dataValidationFn: func(t *testing.T, w *types.WriteAtBuffer) {
				if e, a := "123", string(w.Bytes()); e != a {
					t.Errorf("expect %q response, got %q", e, a)
				}
			},
			listenerValidationFn: func(t *testing.T, l *mockListener, in, out any, err error) {
				l.expectComplete(t, in, out)
				l.expectByteTransfers(t, 3)
			},
		},
		"range download fail retry": {
			getObjectFn: s3testing.ErrReaderFn,
			errReaders: []s3testing.TestErrReader{
				{Buf: []byte("ab"), Len: 3, Err: io.ErrUnexpectedEOF},
			},
			optFn: func(o *Options) {
				o.Concurrency = 1
				o.PartBodyMaxRetries = 1
				o.GetObjectType = types.GetObjectRanges
			},
			expectInvocations: 1,
			expectErr:         "unexpected EOF",
			dataValidationFn: func(t *testing.T, w *types.WriteAtBuffer) {
				if e, a := "ab", string(w.Bytes()); e != a {
					t.Errorf("expect %q response, got %q", e, a)
				}
			},
			listenerValidationFn: func(t *testing.T, l *mockListener, in, out any, err error) {
				l.expectStartTotalBytes(t, 3)
				// no transferred because the first chunk blows up
				l.expectFailed(t, in, err)
			},
		},
		"parts download in order": {
			data:        buf2MB,
			getObjectFn: s3testing.PartGetObjectFn,
			optFn: func(o *Options) {
				o.Concurrency = 1
			},
			partsCount:        3,
			versionID:         vID,
			expectInvocations: 3,
			expectVersions:    []string{vID, vID, vID},
			expectParts:       []int32{1, 2, 3},
			listenerValidationFn: func(t *testing.T, l *mockListener, in, out any, err error) {
				l.expectComplete(t, in, out)
				l.expectByteTransfers(t, 2*megabyte, 4*megabyte, 6*megabyte)
			},
		},
		"parts download with unequal part sizes": {
			// A multipart upload can produce parts of unequal sizes; the
			// queue-time offsets assumed part 1's size for every part and
			// corrupted the assembled object (#3526).
			partsData: [][]byte{
				bytes.Repeat([]byte{'A'}, 2*megabyte),
				bytes.Repeat([]byte{'B'}, megabyte),
				bytes.Repeat([]byte{'C'}, 3*megabyte),
			},
			getObjectFn: s3testing.UnequalPartGetObjectFn,
			optFn: func(o *Options) {
				o.Concurrency = 1
			},
			partsCount:        3,
			expectInvocations: 3,
			expectParts:       []int32{1, 2, 3},
			dataValidationFn: func(t *testing.T, w *types.WriteAtBuffer) {
				expect := bytes.Join([][]byte{
					bytes.Repeat([]byte{'A'}, 2*megabyte),
					bytes.Repeat([]byte{'B'}, megabyte),
					bytes.Repeat([]byte{'C'}, 3*megabyte),
				}, nil)
				if e, a := len(expect), len(w.Bytes()); e != a {
					t.Fatalf("expect %d bytes, got %d", e, a)
				}
				if e, a := expect, w.Bytes(); !bytes.Equal(e, a) {
					t.Fatalf("expect downloaded object to equal the assembled parts")
				}
			},
		},
		"parts download with unequal part sizes and concurrency": {
			partsData: [][]byte{
				bytes.Repeat([]byte{'A'}, 2*megabyte),
				bytes.Repeat([]byte{'B'}, megabyte),
				bytes.Repeat([]byte{'C'}, 3*megabyte),
			},
			getObjectFn: s3testing.UnequalPartGetObjectFn,
			// default concurrency (5) exercises the multi-goroutine path
			optFn:             func(o *Options) {},
			partsCount:        3,
			expectInvocations: 3,
			dataValidationFn: func(t *testing.T, w *types.WriteAtBuffer) {
				expect := bytes.Join([][]byte{
					bytes.Repeat([]byte{'A'}, 2*megabyte),
					bytes.Repeat([]byte{'B'}, megabyte),
					bytes.Repeat([]byte{'C'}, 3*megabyte),
				}, nil)
				if e, a := expect, w.Bytes(); !bytes.Equal(e, a) {
					t.Fatalf("expect downloaded object to equal the assembled parts")
				}
			},
		},
		"parts download in order with composite checksum type": {
			data:        buf2MB,
			getObjectFn: s3testing.CompositePartGetObjectFn,
			optFn: func(o *Options) {
				o.Concurrency = 1
			},
			partsCount:        3,
			versionID:         vID,
			expectInvocations: 3,
			expectVersions:    []string{vID, vID, vID},
			expectParts:       []int32{1, 2, 3},
			expectComposite:   true,
			listenerValidationFn: func(t *testing.T, l *mockListener, in, out any, err error) {
				l.expectComplete(t, in, out)
				l.expectByteTransfers(t, 2*megabyte, 4*megabyte, 6*megabyte)
			},
		},
		"part download zero": {
			data:              buf2MB,
			getObjectFn:       s3testing.PartGetObjectFn,
			partsCount:        1,
			optFn:             func(o *Options) {},
			expectInvocations: 1,
			expectParts:       []int32{1},
			listenerValidationFn: func(t *testing.T, l *mockListener, in, out any, err error) {
				l.expectComplete(t, in, out)
				l.expectByteTransfers(t, 2*megabyte)
			},
		},
		"part download with s3 error": {
			data:        buf2MB,
			getObjectFn: s3testing.ErrPartGetObjectFn,
			optFn: func(o *Options) {
				o.Concurrency = 1
			},
			partsCount:        3,
			expectInvocations: 2,
			expectErr:         "s3 service error",
			listenerValidationFn: func(t *testing.T, l *mockListener, in, out any, err error) {
				l.expectFailed(t, in, err)
			},
		},
		"part download with mismatch error": {
			data:        buf2MB,
			getObjectFn: s3testing.MismatchPartGetObjectFn,
			optFn: func(o *Options) {
				o.Concurrency = 1
			},
			partsCount:        3,
			expectInvocations: 2,
			expectErr:         "PreconditionFailed",
			listenerValidationFn: func(t *testing.T, l *mockListener, in, out any, err error) {
				l.expectFailed(t, in, err)
			},
		},
		"part download single chunk": {
			data:              []byte("123"),
			getObjectFn:       s3testing.PartGetObjectFn,
			partsCount:        1,
			optFn:             func(o *Options) {},
			expectInvocations: 1,
			expectParts:       []int32{1},
			dataValidationFn: func(t *testing.T, w *types.WriteAtBuffer) {
				if e, a := "123", string(w.Bytes()); e != a {
					t.Errorf("expect %q response, got %q", e, a)
				}
			},
			listenerValidationFn: func(t *testing.T, l *mockListener, in, out any, err error) {
				l.expectComplete(t, in, out)
				l.expectByteTransfers(t, 3)
			},
		},
		"part download with success retry": {
			getObjectFn: s3testing.ErrReaderFn,
			errReaders: []s3testing.TestErrReader{
				{Buf: []byte("12"), Len: 3, Err: io.ErrUnexpectedEOF},
				{Buf: []byte("123"), Len: 3, Err: io.EOF},
			},
			optFn: func(o *Options) {
				o.Concurrency = 1
			},
			partsCount:        1,
			expectInvocations: 2,
			expectParts:       []int32{1, 1},
			expectETags:       []string{"", etag},
			dataValidationFn: func(t *testing.T, w *types.WriteAtBuffer) {
				if e, a := "123", string(w.Bytes()); e != a {
					t.Errorf("expect %q response, got %q", e, a)
				}
			},
			listenerValidationFn: func(t *testing.T, l *mockListener, in, out any, err error) {
				l.expectComplete(t, in, out)
				l.expectByteTransfers(t, 3)
			},
		},
		// the body ends cleanly one byte short of its Content-Range
		"part download short body": {
			getObjectFn: s3testing.ErrReaderFn,
			errReaders: []s3testing.TestErrReader{
				{Buf: []byte("ab"), Len: 3, Err: io.EOF},
			},
			optFn: func(o *Options) {
				o.Concurrency = 1
			},
			partsCount:        1,
			expectInvocations: 1,
			expectParts:       []int32{1},
			expectErr:         "downloaded 2 bytes, expected 3",
			listenerValidationFn: func(t *testing.T, l *mockListener, in, out any, err error) {
				l.expectStartTotalBytes(t, 3)
				l.expectFailed(t, in, err)
			},
		},
		"part download fail retry": {
			getObjectFn: s3testing.ErrReaderFn,
			errReaders: []s3testing.TestErrReader{
				{Buf: []byte("ab"), Len: 3, Err: io.ErrUnexpectedEOF},
			},
			optFn: func(o *Options) {
				o.Concurrency = 1
				o.PartBodyMaxRetries = 1
			},
			expectInvocations: 1,
			expectErr:         "unexpected EOF",
			dataValidationFn: func(t *testing.T, w *types.WriteAtBuffer) {
				if e, a := "ab", string(w.Bytes()); e != a {
					t.Errorf("expect %q response, got %q", e, a)
				}
			},
			listenerValidationFn: func(t *testing.T, l *mockListener, in, out any, err error) {
				l.expectStartTotalBytes(t, 3)
				// no transferred because the first chunk blows up
				l.expectFailed(t, in, err)
			},
		},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			s3Client, invocations, parts, ranges, versions, etags := s3testing.NewDownloadClient()
			s3Client.Data = c.data
			s3Client.PartsData = c.partsData
			s3Client.GetObjectFn = c.getObjectFn
			s3Client.ErrReaders = c.errReaders
			s3Client.PartsCount = c.partsCount

			mgr := New(s3Client, c.optFn)
			w := types.NewWriteAtBuffer(make([]byte, 0))

			input := &DownloadObjectInput{
				Bucket:    aws.String("bucket"),
				Key:       aws.String("key"),
				WriterAt:  w,
				VersionID: nzstring(c.versionID),
				Range:     aws.String(c.rng),
			}

			listener := &mockListener{}

			output, err := mgr.DownloadObject(context.Background(), input, func(o *Options) {
				o.ObjectProgressListeners.Register(listener)
			})
			if err != nil {
				if c.expectErr == "" {
					t.Fatalf("expect no error, got %q", err)
				} else if e, a := c.expectErr, err.Error(); !strings.Contains(a, e) {
					t.Fatalf("expect %s error message to be in %s", e, a)
				}
			} else {
				if c.expectErr != "" {
					t.Fatal("expect error, got nil")
				}
			}

			// there can be expects in both success and failure
			if c.listenerValidationFn != nil {
				c.listenerValidationFn(t, listener, input, output, err)
			}

			if err != nil {
				return
			}

			if e, a := c.expectInvocations, *invocations; e != a {
				t.Errorf("expect %v API calls, got %v", e, a)
			}

			if len(c.expectParts) > 0 {
				if e, a := c.expectParts, *parts; !reflect.DeepEqual(e, a) {
					t.Errorf("expect %v parts, got %v", e, a)
				}
			}
			if len(c.expectRanges) > 0 {
				if e, a := c.expectRanges, *ranges; !reflect.DeepEqual(e, a) {
					t.Errorf("expect %v ranges, got %v", e, a)
				}
			}
			if len(c.expectVersions) > 0 {
				if e, a := c.expectVersions, *versions; !reflect.DeepEqual(e, a) {
					t.Errorf("expect %v versions, got %v", e, a)
				}
			}
			if len(c.expectETags) > 0 {
				if e, a := c.expectETags, *etags; !reflect.DeepEqual(e, a) {
					t.Errorf("expect %v etags, got %v", e, a)
				}
			}

			if c.expectComposite {
				if output.ChecksumCRC32 != nil || output.ChecksumCRC32C != nil || output.ChecksumCRC64NVME != nil ||
					output.ChecksumSHA1 != nil || output.ChecksumSHA256 != nil {
					t.Errorf("expect all composite checksum value to be empty in output, got non-empty value: %s, %s, %s, %s, %s",
						aws.ToString(output.ChecksumCRC32), aws.ToString(output.ChecksumCRC32C), aws.ToString(output.ChecksumCRC64NVME),
						aws.ToString(output.ChecksumSHA1), aws.ToString(output.ChecksumSHA256))
				}
			}

			if c.dataValidationFn != nil {
				c.dataValidationFn(t, w)
			}
		})
	}
}

func TestDownloadObjectRetryETag(t *testing.T) {
	for _, test := range []struct {
		name         string
		getObjectTyp types.GetObjectType
	}{
		{name: "range", getObjectTyp: types.GetObjectRanges},
		{name: "part", getObjectTyp: types.GetObjectParts},
	} {
		for _, changed := range []bool{false, true} {
			name := test.name
			if changed {
				name += "/changed"
			} else {
				name += "/unchanged"
			}

			t.Run(name, func(t *testing.T) {
				client := &s3testing.TransferManagerLoggingClient{}
				client.GetObjectFn = func(c *s3testing.TransferManagerLoggingClient, params *s3.GetObjectInput) (*s3.GetObjectOutput, error) {
					if c.GetObjectInvocations == 1 {
						body := &s3testing.TestErrReader{
							Buf: []byte("12"),
							Err: io.ErrUnexpectedEOF,
							Len: 3,
						}
						return &s3.GetObjectOutput{
							Body:          io.NopCloser(body),
							ContentLength: aws.Int64(3),
							ContentRange:  aws.String("bytes 0-2/3"),
							ETag:          aws.String(etag),
							PartsCount:    aws.Int32(1),
						}, nil
					}

					if got, want := aws.ToString(params.IfMatch), etag; got != want {
						t.Errorf("expected retry If-Match %q, got %q", want, got)
					}
					if changed {
						return nil, errors.New("PreconditionFailed")
					}

					return &s3.GetObjectOutput{
						Body:          io.NopCloser(bytes.NewReader([]byte("123"))),
						ContentLength: aws.Int64(3),
						ContentRange:  aws.String("bytes 0-2/3"),
						ETag:          aws.String(etag),
						PartsCount:    aws.Int32(1),
					}, nil
				}

				manager := New(client, func(o *Options) {
					o.Concurrency = 1
					o.GetObjectType = test.getObjectTyp
				})
				writer := types.NewWriteAtBuffer(nil)
				_, err := manager.DownloadObject(context.Background(), &DownloadObjectInput{
					Bucket:   aws.String("bucket"),
					Key:      aws.String("key"),
					WriterAt: writer,
				})

				if changed {
					if err == nil || !strings.Contains(err.Error(), "PreconditionFailed") {
						t.Fatalf("expected PreconditionFailed, got %v", err)
					}
					return
				}
				if err != nil {
					t.Fatalf("expected successful retry, got %v", err)
				}
				if got, want := string(writer.Bytes()), "123"; got != want {
					t.Fatalf("expected downloaded data %q, got %q", want, got)
				}
			})
		}
	}
}

func TestDownloadAsyncWithFailure(t *testing.T) {
	cases := map[string]struct {
		downloadType types.GetObjectType
	}{
		"part download by default": {},
		"range download": {
			downloadType: types.GetObjectRanges,
		},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			reqCount := atomic.Int64{}

			s3Client := &s3testing.TransferManagerLoggingClient{}
			s3Client.GetObjectFn = func(c *s3testing.TransferManagerLoggingClient, params *s3.GetObjectInput) (out *s3.GetObjectOutput, err error) {
				count := reqCount.Load()
				switch count {
				case 1:
					// Give a chance for the multipart chunks to be queued up
					time.Sleep(1 * time.Second)
					err = fmt.Errorf("some connection error")
				default:
					var start, end int64
					if params.Range != nil {
						start, end, err = getReqRange(aws.ToString(params.Range))
						if err != nil {
							return
						}
					}
					body := bytes.NewReader(make([]byte, defaultPartSizeBytes))
					out = &s3.GetObjectOutput{
						Body:          io.NopCloser(body),
						ContentLength: aws.Int64(int64(body.Len())),
						ContentRange:  aws.String(fmt.Sprintf("bytes %d-%d/%d", start, end, body.Len()*10)),
						PartsCount:    aws.Int32(10),
					}
					if count > 0 {
						// sleep here to ensure context switching between goroutines
						time.Sleep(25 * time.Millisecond)
					}
				}
				reqCount.Add(1)
				return out, err
			}

			d := New(s3Client, func(o *Options) {
				o.Concurrency = 2
				o.GetObjectType = c.downloadType
			})

			w := types.NewWriteAtBuffer(make([]byte, 0))

			// Expect this request to exit quickly after failure
			_, err := d.DownloadObject(context.Background(), &DownloadObjectInput{
				Bucket:   aws.String("Bucket"),
				Key:      aws.String("Key"),
				WriterAt: w,
			})
			if err == nil {
				t.Fatal("expect error, got none")
			} else if e, a := "some connection error", err.Error(); !strings.Contains(a, e) {
				t.Fatalf("expect %s error message to be in %s", e, a)
			}

			if count := reqCount.Load(); count > 3 {
				t.Errorf("expect no more than 3 requests, but received %d", count)
			}
		})
	}
}

func TestDownloadObjectWithContextCanceled(t *testing.T) {
	cases := map[string]struct {
		downloadType types.GetObjectType
	}{
		"part download by default": {},
		"range download": {
			downloadType: types.GetObjectRanges,
		},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			d := New(s3.New(s3.Options{
				Region: "mock-region",
			}), func(o *Options) {
				o.GetObjectType = c.downloadType
			})

			ctx := &awstesting.FakeContext{DoneCh: make(chan struct{})}
			ctx.Error = fmt.Errorf("context canceled")
			close(ctx.DoneCh)

			w := types.NewWriteAtBuffer(make([]byte, 0))

			_, err := d.DownloadObject(ctx, &DownloadObjectInput{
				Bucket:   aws.String("bucket"),
				Key:      aws.String("Key"),
				WriterAt: w,
			})
			if err == nil {
				t.Fatalf("expected error, did not get one")
			}
			if e, a := "canceled", err.Error(); !strings.Contains(a, e) {
				t.Errorf("expected error message to contain %q, but did not %q", e, a)
			}
		})
	}
}

func randomBytes(seed int64, n int) []byte {
	b := make([]byte, n)
	rand.New(rand.NewSource(seed)).Read(b)
	return b
}

func checkBytes(t *testing.T, got, want []byte) {
	t.Helper()

	if len(got) != len(want) {
		t.Fatalf("got %d bytes, want %d", len(got), len(want))
	}
	for i := range got {
		if got[i] != want[i] {
			t.Fatalf("content mismatch at offset %d", i)
		}
	}
}

func partsGetObjectFn(data []byte, sizes []int) func(*s3testing.TransferManagerLoggingClient, *s3.GetObjectInput) (*s3.GetObjectOutput, error) {
	return func(_ *s3testing.TransferManagerLoggingClient, params *s3.GetObjectInput) (*s3.GetObjectOutput, error) {
		part := int(aws.ToInt32(params.PartNumber))
		var start int
		for _, n := range sizes[:part-1] {
			start += n
		}
		body := data[start : start+sizes[part-1]]
		return &s3.GetObjectOutput{
			Body:          io.NopCloser(bytes.NewReader(body)),
			ContentLength: aws.Int64(int64(len(body))),
			ContentRange:  aws.String(fmt.Sprintf("bytes %d-%d/%d", start, start+len(body)-1, len(data))),
			PartsCount:    aws.Int32(int32(len(sizes))),
			ETag:          aws.String(etag),
		}, nil
	}
}

func TestDownloadObjectIntegrity(t *testing.T) {
	cases := map[string]struct {
		size   int
		sizes  []int
		optFn  func(*Options)
		ranges bool
	}{
		"ranges": {
			size:   20*megabyte + 13,
			ranges: true,
		},
		"ranges custom part size": {
			size:   20*megabyte + 13,
			ranges: true,
			optFn:  func(o *Options) { o.PartSizeBytes = 5*megabyte + 7 },
		},
		"ranges single chunk": {
			size:   megabyte - 1,
			ranges: true,
		},
		"parts": {
			sizes: []int{8 * megabyte, 8 * megabyte, 8 * megabyte, 13},
		},
		"parts unequal": {
			sizes: []int{8*megabyte + 1, 5 * megabyte, 9*megabyte + 3, 1, 7 * megabyte},
		},
		"single part": {
			sizes: []int{3*megabyte + 5},
		},
	}

	for name, c := range cases {
		for _, concurrency := range []int{1, 5} {
			t.Run(fmt.Sprintf("%s/concurrency=%d", name, concurrency), func(t *testing.T) {
				size := c.size
				for _, n := range c.sizes {
					size += n
				}
				data := randomBytes(int64(size), size)

				s3Client := &s3testing.TransferManagerLoggingClient{Data: data}
				if c.ranges {
					s3Client.GetObjectFn = s3testing.RangeGetObjectFn
				} else {
					s3Client.GetObjectFn = partsGetObjectFn(data, c.sizes)
				}

				d := New(s3Client, func(o *Options) {
					o.Concurrency = concurrency
					if c.ranges {
						o.GetObjectType = types.GetObjectRanges
					}
					if c.optFn != nil {
						c.optFn(o)
					}
				})

				w := types.NewWriteAtBuffer(nil)
				out, err := d.DownloadObject(context.Background(), &DownloadObjectInput{
					Bucket:   aws.String("bucket"),
					Key:      aws.String("key"),
					WriterAt: w,
				})
				if err != nil {
					t.Fatal(err)
				}
				if got := aws.ToInt64(out.ContentLength); got != int64(size) {
					t.Errorf("ContentLength = %d, want %d", got, size)
				}
				checkBytes(t, w.Bytes(), data)
			})
		}
	}
}

// Every response is individually consistent and the byte totals add up, but
// the Content-Range of the last part points at the previous part's offset, so
// the writes overlap and leave a gap.
func TestDownloadObjectNonContiguousWrites(t *testing.T) {
	sizes := []int{8 * megabyte, 8 * megabyte, 8 * megabyte}
	data := randomBytes(5, 24*megabyte)
	fn := partsGetObjectFn(data, sizes)

	s3Client := &s3testing.TransferManagerLoggingClient{Data: data}
	s3Client.GetObjectFn = func(c *s3testing.TransferManagerLoggingClient, params *s3.GetObjectInput) (*s3.GetObjectOutput, error) {
		out, err := fn(c, params)
		if err != nil || aws.ToInt32(params.PartNumber) != 3 {
			return out, err
		}
		out.ContentRange = aws.String(fmt.Sprintf("bytes %d-%d/%d", 8*megabyte, 16*megabyte-1, len(data)))
		return out, nil
	}

	d := New(s3Client, func(o *Options) {
		o.Concurrency = 1
	})

	_, err := d.DownloadObject(context.Background(), &DownloadObjectInput{
		Bucket:   aws.String("bucket"),
		Key:      aws.String("key"),
		WriterAt: types.NewWriteAtBuffer(nil),
	})
	if err == nil || !strings.Contains(err.Error(), "not contiguous") {
		t.Fatalf("expected non-contiguous writes error, got %v", err)
	}
}

type failingWriterAt struct {
	failOff int64
	err     error
}

func (w *failingWriterAt) WriteAt(p []byte, off int64) (int, error) {
	if off == w.failOff {
		return 0, w.err
	}
	return len(p), nil
}

func TestDownloadObjectWriterAtError(t *testing.T) {
	for name, typ := range map[string]types.GetObjectType{
		"parts":  types.GetObjectParts,
		"ranges": types.GetObjectRanges,
	} {
		t.Run(name, func(t *testing.T) {
			data := buf20MB
			s3Client := &s3testing.TransferManagerLoggingClient{Data: data}
			if typ == types.GetObjectRanges {
				s3Client.GetObjectFn = s3testing.RangeGetObjectFn
			} else {
				s3Client.GetObjectFn = partsGetObjectFn(data, []int{8 * megabyte, 8 * megabyte, 4 * megabyte})
			}

			d := New(s3Client, func(o *Options) {
				o.Concurrency = 2
				o.GetObjectType = typ
			})

			errWrite := errors.New("write failed")
			_, err := d.DownloadObject(context.Background(), &DownloadObjectInput{
				Bucket:   aws.String("bucket"),
				Key:      aws.String("key"),
				WriterAt: &failingWriterAt{failOff: 8 * megabyte, err: errWrite},
			})
			if !errors.Is(err, errWrite) {
				t.Fatalf("err = %v, want %v", err, errWrite)
			}
		})
	}
}

type afterReturnWriterAt struct {
	returned atomic.Bool
	late     atomic.Int64
}

func (w *afterReturnWriterAt) WriteAt(p []byte, _ int64) (int, error) {
	time.Sleep(20 * time.Millisecond)
	if w.returned.Load() {
		w.late.Add(1)
	}
	return len(p), nil
}

// The first chunk's body fails after the async writer has started and has
// writes queued. Those writes must not outlive DownloadObject.
func TestDownloadObjectFirstChunkBodyError(t *testing.T) {
	for name, typ := range map[string]types.GetObjectType{
		"parts":  types.GetObjectParts,
		"ranges": types.GetObjectRanges,
	} {
		t.Run(name, func(t *testing.T) {
			base := runtime.NumGoroutine()

			const total = 20 * megabyte
			errBody := errors.New("body read failed")
			s3Client := &s3testing.TransferManagerLoggingClient{}
			s3Client.GetObjectFn = func(*s3testing.TransferManagerLoggingClient, *s3.GetObjectInput) (*s3.GetObjectOutput, error) {
				n := 9 * megabyte
				return &s3.GetObjectOutput{
					Body:          io.NopCloser(io.MultiReader(bytes.NewReader(make([]byte, n)), iotest.ErrReader(errBody))),
					ContentLength: aws.Int64(int64(n)),
					ContentRange:  aws.String(fmt.Sprintf("bytes 0-%d/%d", n-1, total)),
					PartsCount:    aws.Int32(3),
				}, nil
			}

			d := New(s3Client, func(o *Options) {
				o.GetObjectType = typ
			})

			w := &afterReturnWriterAt{}
			_, err := d.DownloadObject(context.Background(), &DownloadObjectInput{
				Bucket:   aws.String("bucket"),
				Key:      aws.String("key"),
				WriterAt: w,
			})
			w.returned.Store(true)
			if err == nil || !strings.Contains(err.Error(), errBody.Error()) {
				t.Fatalf("err = %v, want %v", err, errBody)
			}

			deadline := time.Now().Add(5 * time.Second)
			for runtime.NumGoroutine() > base {
				if time.Now().After(deadline) {
					t.Errorf("goroutines leaked: %d, want %d", runtime.NumGoroutine(), base)
					break
				}
				time.Sleep(time.Millisecond)
			}
			if n := w.late.Load(); n > 0 {
				t.Errorf("%d writes happened after DownloadObject returned", n)
			}
		})
	}
}

// sequencedWriterAt stores writes in memory. Writes of the poisoned content are
// held back until another write lands at the same offset (or a timeout
// passes), which forces the reordering a stale retry write would need to
// corrupt the destination.
type sequencedWriterAt struct {
	poison []byte

	mu     sync.Mutex
	data   []byte
	landed map[int64]chan struct{}
}

func (w *sequencedWriterAt) landedAt(off int64) chan struct{} {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.landed == nil {
		w.landed = map[int64]chan struct{}{}
	}
	ch, ok := w.landed[off]
	if !ok {
		ch = make(chan struct{})
		w.landed[off] = ch
	}
	return ch
}

func (w *sequencedWriterAt) WriteAt(p []byte, off int64) (int, error) {
	poisoned := bytes.Equal(p, w.poison)
	if poisoned {
		select {
		case <-w.landedAt(off):
		case <-time.After(200 * time.Millisecond):
		}
	}

	w.mu.Lock()
	copy(w.data[off:], p)
	w.mu.Unlock()

	if !poisoned {
		ch := w.landedAt(off)
		select {
		case <-ch:
		default:
			close(ch)
		}
	}
	return len(p), nil
}

// A chunk whose first attempt fails checksum validation is retried. The failed
// attempt's writes carry corrupt bytes, and they must not land after the
// retry's writes to the same offsets.
func TestDownloadObjectRetryAfterCorruptBody(t *testing.T) {
	const partSize = 8 * megabyte
	data := randomBytes(3, 3*partSize)
	corrupt := bytes.Repeat([]byte{0xff}, partSize)
	errChecksum := errors.New("checksum did not match")

	var corrupted atomic.Bool
	s3Client := &s3testing.TransferManagerLoggingClient{Data: data}
	s3Client.GetObjectFn = func(c *s3testing.TransferManagerLoggingClient, params *s3.GetObjectInput) (*s3.GetObjectOutput, error) {
		out, err := s3testing.RangeGetObjectFn(c, params)
		if err != nil {
			return nil, err
		}
		if strings.HasPrefix(aws.ToString(params.Range), fmt.Sprintf("bytes=%d-", partSize)) && corrupted.CompareAndSwap(false, true) {
			out.Body = io.NopCloser(io.MultiReader(bytes.NewReader(corrupt), iotest.ErrReader(errChecksum)))
		}
		return out, nil
	}

	d := New(s3Client, func(o *Options) {
		o.Concurrency = 2
		o.GetObjectType = types.GetObjectRanges
		o.PartSizeBytes = partSize
	})

	w := &sequencedWriterAt{poison: corrupt, data: make([]byte, len(data))}
	if _, err := d.DownloadObject(context.Background(), &DownloadObjectInput{
		Bucket:   aws.String("bucket"),
		Key:      aws.String("key"),
		WriterAt: w,
	}); err != nil {
		t.Fatal(err)
	}
	if !corrupted.Load() {
		t.Fatal("corrupt response was never served")
	}
	checkBytes(t, w.data, data)
}

// Without a caller range, 416 on the first request means the object is empty.
// With one, it means the range is past the end of the object.
func TestDownloadObjectRangeNotSatisfiable(t *testing.T) {
	for name, c := range map[string]struct {
		rng       string
		expectErr bool
	}{
		"no range":       {},
		"explicit range": {rng: "bytes=100-200", expectErr: true},
	} {
		t.Run(name, func(t *testing.T) {
			s3Client := &s3testing.TransferManagerLoggingClient{
				GetObjectFn: func(*s3testing.TransferManagerLoggingClient, *s3.GetObjectInput) (*s3.GetObjectOutput, error) {
					return nil, rangeNotSatisfiableError{}
				},
			}
			d := New(s3Client, func(o *Options) {
				o.GetObjectType = types.GetObjectRanges
			})

			in := &DownloadObjectInput{
				Bucket:   aws.String("bucket"),
				Key:      aws.String("key"),
				WriterAt: types.NewWriteAtBuffer(nil),
			}
			if c.rng != "" {
				in.Range = aws.String(c.rng)
			}
			out, err := d.DownloadObject(context.Background(), in)

			if c.expectErr {
				if err == nil {
					t.Fatalf("expected error, got output %+v", out)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got := aws.ToInt64(out.ContentLength); got != 0 {
				t.Errorf("ContentLength = %d, want 0", got)
			}
		})
	}
}

// Each response is individually consistent (the body matches its
// Content-Length) but together they don't cover the object.
func TestDownloadObjectIncompleteCoverage(t *testing.T) {
	data := randomBytes(4, 20*megabyte)

	cases := map[string]struct {
		typ types.GetObjectType
		fn  func(*s3testing.TransferManagerLoggingClient, *s3.GetObjectInput) (*s3.GetObjectOutput, error)
	}{
		// the object claims 3 parts' worth of bytes but reports only 1 part
		"parts count too low": {
			typ: types.GetObjectParts,
			fn: func(*s3testing.TransferManagerLoggingClient, *s3.GetObjectInput) (*s3.GetObjectOutput, error) {
				body := data[:8*megabyte]
				return &s3.GetObjectOutput{
					Body:          io.NopCloser(bytes.NewReader(body)),
					ContentLength: aws.Int64(int64(len(body))),
					ContentRange:  aws.String(fmt.Sprintf("bytes 0-%d/%d", len(body)-1, len(data))),
					PartsCount:    aws.Int32(1),
					ETag:          aws.String(etag),
				}, nil
			},
		},
		// a middle range comes back one byte short
		"short range body": {
			typ: types.GetObjectRanges,
			fn: func(c *s3testing.TransferManagerLoggingClient, params *s3.GetObjectInput) (*s3.GetObjectOutput, error) {
				out, err := s3testing.RangeGetObjectFn(c, params)
				if err != nil || !strings.HasPrefix(aws.ToString(params.Range), fmt.Sprintf("bytes=%d-", 8*megabyte)) {
					return out, err
				}
				body := data[8*megabyte : 16*megabyte-1]
				out.Body = io.NopCloser(bytes.NewReader(body))
				out.ContentLength = aws.Int64(int64(len(body)))
				return out, nil
			},
		},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			s3Client := &s3testing.TransferManagerLoggingClient{Data: data, GetObjectFn: c.fn}
			d := New(s3Client, func(o *Options) {
				o.GetObjectType = c.typ
			})

			_, err := d.DownloadObject(context.Background(), &DownloadObjectInput{
				Bucket:   aws.String("bucket"),
				Key:      aws.String("key"),
				WriterAt: types.NewWriteAtBuffer(nil),
			})
			if err == nil || !strings.Contains(err.Error(), "expected") {
				t.Fatalf("expected byte count error, got %v", err)
			}
		})
	}
}

func TestGetRespRange(t *testing.T) {
	cases := map[string]struct {
		rng         string
		expectStart int64
		expectEnd   int64
		expectErr   string
	}{
		"valid standard range": {
			rng:         "bytes 0-9/100",
			expectStart: 0,
			expectEnd:   9,
		},
		"valid single byte range": {
			rng:         "bytes 0-0/1",
			expectStart: 0,
			expectEnd:   0,
		},
		"valid non-zero start": {
			rng:         "bytes 100-199/200",
			expectStart: 100,
			expectEnd:   199,
		},
		"valid large chunk range": {
			rng:         "bytes 0-8388607/20971520",
			expectStart: 0,
			expectEnd:   8388607,
		},
		"valid unknown total": {
			rng:         "bytes 0-9/*",
			expectStart: 0,
			expectEnd:   9,
		},
		"valid without total": {
			rng:         "bytes 0-9",
			expectStart: 0,
			expectEnd:   9,
		},
		"valid empty total": {
			rng:         "bytes 0-9/",
			expectStart: 0,
			expectEnd:   9,
		},
		"valid trailing token": {
			rng:         "bytes 0-9/100 extra",
			expectStart: 0,
			expectEnd:   9,
		},
		"empty": {
			rng:         "",
			expectStart: -1,
			expectEnd:   -1,
			expectErr:   "invalid content range format",
		},
		"unit only without space": {
			rng:         "bytes",
			expectStart: -1,
			expectEnd:   -1,
			expectErr:   "invalid content range format",
		},
		"equals instead of space": {
			rng:         "bytes=0-9/100",
			expectStart: -1,
			expectEnd:   -1,
			expectErr:   "invalid content range format",
		},
		"missing dash in byte range": {
			rng:         "bytes 5/10",
			expectStart: -1,
			expectEnd:   -1,
			expectErr:   "invalid content range format",
		},
		"missing unit and space": {
			rng:         "0-9/100",
			expectStart: -1,
			expectEnd:   -1,
			expectErr:   "invalid content range format",
		},
		"space with empty range": {
			rng:         "bytes ",
			expectStart: -1,
			expectEnd:   -1,
			expectErr:   "invalid content range format",
		},
		"extra dash": {
			rng:         "bytes 0-5-10/100",
			expectStart: -1,
			expectEnd:   -1,
			expectErr:   "invalid content range format",
		},
		"unsatisfied wildcard range": {
			rng:         "bytes */100",
			expectStart: -1,
			expectEnd:   -1,
			expectErr:   "invalid content range format",
		},
		"non-numeric start": {
			rng:         "bytes a-9/100",
			expectStart: -1,
			expectEnd:   -1,
			expectErr:   "error when parsing response start",
		},
		"non-numeric end": {
			rng:         "bytes 0-b/100",
			expectStart: -1,
			expectEnd:   -1,
			expectErr:   "error when parsing response end",
		},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			start, end, err := getRespRange(c.rng)
			if c.expectErr != "" {
				if err == nil {
					t.Fatalf("expect error containing %q, got nil", c.expectErr)
				}
				if !strings.Contains(err.Error(), c.expectErr) {
					t.Errorf("expect error containing %q, got %q", c.expectErr, err.Error())
				}
			} else if err != nil {
				t.Fatalf("expect no error, got %v", err)
			}

			if e, a := c.expectStart, start; e != a {
				t.Errorf("expect start %d, got %d", e, a)
			}
			if e, a := c.expectEnd, end; e != a {
				t.Errorf("expect end %d, got %d", e, a)
			}
		})
	}
}

func TestDownloadObjectMalformedContentRange(t *testing.T) {
	cases := map[string]struct {
		downloadType types.GetObjectType
		contentRange string
	}{
		"range download empty content range": {
			downloadType: types.GetObjectRanges,
			contentRange: "",
		},
		"range download missing space": {
			downloadType: types.GetObjectRanges,
			contentRange: "bytes=0-9/100",
		},
		"part download missing dash": {
			downloadType: types.GetObjectParts,
			contentRange: "bytes 5/10",
		},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			s3Client := &s3testing.TransferManagerLoggingClient{}
			s3Client.GetObjectFn = func(_ *s3testing.TransferManagerLoggingClient, _ *s3.GetObjectInput) (*s3.GetObjectOutput, error) {
				body := []byte("0123456789")
				return &s3.GetObjectOutput{
					Body:          io.NopCloser(bytes.NewReader(body)),
					ContentLength: aws.Int64(int64(len(body))),
					ContentRange:  aws.String(c.contentRange),
					PartsCount:    aws.Int32(1),
				}, nil
			}

			mgr := New(s3Client, func(o *Options) {
				o.Concurrency = 1
				o.GetObjectType = c.downloadType
			})

			w := types.NewWriteAtBuffer(make([]byte, 0))
			_, err := mgr.DownloadObject(context.Background(), &DownloadObjectInput{
				Bucket:   aws.String("bucket"),
				Key:      aws.String("key"),
				WriterAt: w,
			})
			if err == nil {
				t.Fatalf("expected error for malformed Content-Range %q, got nil", c.contentRange)
			}
			if !strings.Contains(err.Error(), "invalid content range format") {
				t.Errorf("expected invalid content range format error, got %q", err.Error())
			}
		})
	}
}

type smallDownloadWriter struct {
	data     []byte
	capacity int
	writes   int
}

func (w *smallDownloadWriter) WriteAt(b []byte, off int64) (int, error) {
	if off != 0 || len(b) != len(w.data) {
		return 0, fmt.Errorf("unexpected write of %d bytes at %d", len(b), off)
	}
	w.capacity = cap(b)
	w.writes++
	return copy(w.data, b), nil
}

func TestDownloadObjectSmallBuffer(t *testing.T) {
	data := randomBytes(1, 1024)
	for _, mode := range []types.GetObjectType{types.GetObjectParts, types.GetObjectRanges} {
		t.Run(string(mode), func(t *testing.T) {
			client := &s3testing.TransferManagerLoggingClient{Data: data, GetObjectFn: s3testing.RangeGetObjectFn}
			if mode == types.GetObjectParts {
				client.GetObjectFn = partsGetObjectFn(data, []int{len(data)})
			}
			w := &smallDownloadWriter{data: make([]byte, len(data))}
			mgr := New(client, func(o *Options) { o.GetObjectType = mode })
			_, err := mgr.DownloadObject(context.Background(), &DownloadObjectInput{
				Bucket: aws.String("bucket"), Key: aws.String("key"), WriterAt: w,
			})
			if err != nil {
				t.Fatal(err)
			}
			checkBytes(t, w.data, data)
			if w.capacity > 64*1024 {
				t.Fatalf("got %d bytes of buffer capacity for a %d-byte object", w.capacity, len(data))
			}
		})
	}
}

func TestDownloadObjectSmallBufferReadError(t *testing.T) {
	data := randomBytes(1, 1024)
	client := &s3testing.TransferManagerLoggingClient{Data: data}
	client.GetObjectFn = func(c *s3testing.TransferManagerLoggingClient, p *s3.GetObjectInput) (*s3.GetObjectOutput, error) {
		out, err := s3testing.RangeGetObjectFn(c, p)
		if err == nil && c.GetObjectInvocations == 1 {
			// A checksum failure can arrive after the last byte of the object.
			out.Body = io.NopCloser(io.MultiReader(bytes.NewReader(make([]byte, len(data))), iotest.ErrReader(io.ErrUnexpectedEOF)))
		}
		return out, err
	}
	w := &smallDownloadWriter{data: make([]byte, len(data))}
	mgr := New(client, func(o *Options) { o.GetObjectType = types.GetObjectRanges })
	_, err := mgr.DownloadObject(context.Background(), &DownloadObjectInput{
		Bucket: aws.String("bucket"), Key: aws.String("key"), WriterAt: w,
	})
	if err != nil {
		t.Fatal(err)
	}
	checkBytes(t, w.data, data)
	if client.GetObjectInvocations != 2 || w.writes != 1 {
		t.Fatalf("got %d requests and %d writes, want two requests and one write", client.GetObjectInvocations, w.writes)
	}
}

func TestDownloadObjectSmallBufferWriteError(t *testing.T) {
	data := randomBytes(1, 1024)
	for _, mode := range []types.GetObjectType{types.GetObjectParts, types.GetObjectRanges} {
		t.Run(string(mode), func(t *testing.T) {
			for _, writeErr := range []error{nil, io.ErrClosedPipe} {
				client := &s3testing.TransferManagerLoggingClient{Data: data, GetObjectFn: s3testing.RangeGetObjectFn}
				if mode == types.GetObjectParts {
					client.GetObjectFn = partsGetObjectFn(data, []int{len(data)})
				}
				mgr := New(client, func(o *Options) { o.GetObjectType = mode })
				_, err := mgr.DownloadObject(context.Background(), &DownloadObjectInput{
					Bucket: aws.String("bucket"), Key: aws.String("key"), WriterAt: &failingWriterAt{err: writeErr},
				})
				want := writeErr
				if want == nil {
					want = io.ErrShortWrite
				}
				if !errors.Is(err, want) {
					t.Fatalf("got %v, want %v", err, want)
				}
			}
		})
	}
}

// An ignored range or incorrect length can send more than a small buffer
// before the response fails. Never let the failed attempt leave extra bytes.
func TestDownloadObjectSmallBufferRetry(t *testing.T) {
	for _, explicitRange := range []bool{true, false} {
		t.Run(fmt.Sprintf("range=%v", explicitRange), func(t *testing.T) {
			data := randomBytes(1, 1024)
			client := &s3testing.TransferManagerLoggingClient{Data: data}
			w := types.NewWriteAtBuffer(nil)
			in := &DownloadObjectInput{Bucket: aws.String("bucket"), Key: aws.String("key"), WriterAt: w}
			if explicitRange {
				client.Data = randomBytes(2, 100013)
				in.Range = aws.String("bytes=70-1093")
				data = client.Data[70:1094]
			}
			client.GetObjectFn = func(c *s3testing.TransferManagerLoggingClient, p *s3.GetObjectInput) (*s3.GetObjectOutput, error) {
				if c.GetObjectInvocations == 1 {
					out, err := s3testing.NonRangeGetObjectFn(c, p)
					if err != nil {
						return nil, err
					}
					out.Body = io.NopCloser(io.MultiReader(bytes.NewReader(make([]byte, 70000)), iotest.ErrReader(io.ErrUnexpectedEOF)))
					return out, nil
				}
				return s3testing.RangeGetObjectFn(c, p)
			}
			mgr := New(client, func(o *Options) { o.GetObjectType = types.GetObjectRanges })
			if _, err := mgr.DownloadObject(context.Background(), in); err != nil {
				t.Fatal(err)
			}
			checkBytes(t, w.Bytes(), data)
		})
	}
}
