package transfermanager

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"reflect"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	s3types "github.com/aws/aws-sdk-go-v2/service/s3/types"

	"github.com/aws/aws-sdk-go-v2/aws"
	s3testing "github.com/aws/aws-sdk-go-v2/feature/s3/transfermanager/internal/testing"
	"github.com/aws/aws-sdk-go-v2/feature/s3/transfermanager/types"
	"github.com/aws/aws-sdk-go-v2/internal/awstesting"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/smithy-go"
)

var etag string = "myetag"
var vID string = "myversion"

func TestGetObject(t *testing.T) {
	cases := map[string]struct {
		data               []byte
		errReaders         []s3testing.TestErrReader
		getObjectFn        func(*s3testing.TransferManagerLoggingClient, *s3.GetObjectInput) (*s3.GetObjectOutput, error)
		optFn              func(*Options)
		rng                string
		versionID          string
		checksumType       s3types.ChecksumType
		expectInvocations  int
		expectRanges       []string
		expectContentRange string
		expectVersions     []string
		expectETags        []string
		partsCount         int32
		expectParts        []int32
		expectGetErr       string
		expectReadErr      string
		dataValidationFn   func(*testing.T, []byte)
	}{
		"range download in order": {
			data:        buf20MB,
			getObjectFn: s3testing.RangeGetObjectFn,
			optFn: func(o *Options) {
				o.GetObjectType = types.GetObjectRanges
				o.Concurrency = 1
			},
			expectInvocations: 3,
			expectRanges:      []string{"bytes=0-8388607", "bytes=8388608-16777215", "bytes=16777216-20971519"},
			expectETags:       []string{etag, etag, etag},
		},
		"range download a limited range in single chunk": {
			data:        buf20MB,
			getObjectFn: s3testing.RangeGetObjectFn,
			optFn: func(o *Options) {
				o.GetObjectType = types.GetObjectRanges
			},
			rng:                "bytes=2-8388609",
			expectInvocations:  1,
			expectRanges:       []string{"bytes=2-8388609"},
			expectContentRange: "bytes 2-8388609/20971520",
			expectETags:        []string{etag},
		},
		"range download a limited range sequentially in multiple chunks": {
			data:        buf20MB,
			getObjectFn: s3testing.RangeGetObjectFn,
			optFn: func(o *Options) {
				o.GetObjectType = types.GetObjectRanges
				o.Concurrency = 1
			},
			rng:               "bytes=2-16777218",
			expectInvocations: 3,
			expectRanges:      []string{"bytes=2-8388609", "bytes=8388610-16777217", "bytes=16777218-16777218"},
			expectETags:       []string{etag, etag, etag},
		},
		"range download a limited range with invalid range input": {
			data:        buf20MB,
			getObjectFn: s3testing.RangeGetObjectFn,
			optFn: func(o *Options) {
				o.GetObjectType = types.GetObjectRanges
			},
			rng:          "bytes=2--8388609",
			expectGetErr: "invalid range format",
		},
		"range download zero": {
			data:        []byte{},
			getObjectFn: s3testing.NonRangeGetObjectFn,
			optFn: func(o *Options) {
				o.GetObjectType = types.GetObjectRanges
			},
			expectInvocations: 1,
		},
		"range download with customized part size and versionID": {
			data:        buf20MB,
			getObjectFn: s3testing.RangeGetObjectFn,
			optFn: func(o *Options) {
				o.GetObjectType = types.GetObjectRanges
				o.PartSizeBytes = 10 * 1024 * 1024
				o.Concurrency = 1
			},
			versionID:         vID,
			expectInvocations: 2,
			expectRanges:      []string{"bytes=0-10485759", "bytes=10485760-20971519"},
			expectVersions:    []string{vID, vID},
		},
		"range download with s3 error": {
			data:        buf20MB,
			getObjectFn: s3testing.ErrRangeGetObjectFn,
			optFn: func(o *Options) {
				o.GetObjectType = types.GetObjectRanges
				o.Concurrency = 1
			},
			expectInvocations: 2,
			expectReadErr:     "s3 service error",
		},
		"range download with content mismatch error": {
			data:        buf20MB,
			getObjectFn: s3testing.MismatchRangeGetObjectFn,
			optFn: func(o *Options) {
				o.GetObjectType = types.GetObjectRanges
				o.Concurrency = 1
			},
			expectInvocations: 2,
			expectReadErr:     "PreconditionFailed",
		},
		"range download with resp range mismatch error": {
			data:        buf20MB,
			getObjectFn: s3testing.WrongRangeGetObjectFn,
			optFn: func(o *Options) {
				o.GetObjectType = types.GetObjectRanges
				o.Concurrency = 1
			},
			expectInvocations: 2,
			expectReadErr:     "range mismatch between request",
		},
		"content length download single chunk": {
			data:        buf2MB,
			getObjectFn: s3testing.NonRangeGetObjectFn,
			optFn: func(o *Options) {
				o.GetObjectType = types.GetObjectRanges
			},
			expectInvocations: 1,
			expectRanges:      []string{"bytes=0-2097151"},
			expectETags:       []string{etag},
			dataValidationFn: func(t *testing.T, bytes []byte) {
				count := 0
				for _, b := range bytes {
					count += int(b)
				}
				if count != 0 {
					t.Errorf("expect 0 count, got %d", count)
				}
			},
		},
		"range download single chunk": {
			data:        buf2MB,
			getObjectFn: s3testing.RangeGetObjectFn,
			optFn: func(o *Options) {
				o.GetObjectType = types.GetObjectRanges
			},
			versionID:         vID,
			expectInvocations: 1,
			expectVersions:    []string{vID},
			expectRanges:      []string{"bytes=0-2097151"},
			dataValidationFn: func(t *testing.T, bytes []byte) {
				count := 0
				for _, b := range bytes {
					count += int(b)
				}
				if count != 0 {
					t.Errorf("expect 0 count, got %d", count)
				}
			},
		},
		"range download success without retry": {
			data:        []byte("123"),
			getObjectFn: s3testing.ErrReaderFn,
			errReaders: []s3testing.TestErrReader{
				{Buf: []byte("123"), Len: 3, Err: io.EOF},
			},
			optFn: func(o *Options) {
				o.GetObjectType = types.GetObjectRanges
			},
			expectInvocations: 1,
			dataValidationFn: func(t *testing.T, bytes []byte) {
				if e, a := "123", string(bytes); e != a {
					t.Errorf("expect %q response, got %q", e, a)
				}
			},
		},
		"range download with success retry": {
			data:        []byte("123"),
			getObjectFn: s3testing.ErrReaderFn,
			errReaders: []s3testing.TestErrReader{
				{Buf: []byte("ab"), Len: 3, Err: io.ErrUnexpectedEOF},
				{Buf: []byte("123"), Len: 3, Err: io.EOF},
			},
			optFn: func(o *Options) {
				o.GetObjectType = types.GetObjectRanges
			},
			expectInvocations: 2,
			dataValidationFn: func(t *testing.T, bytes []byte) {
				if e, a := "123", string(bytes); e != a {
					t.Errorf("expect %q response, got %q", e, a)
				}
			},
		},
		"range download fail retry": {
			data:        []byte("ab"),
			getObjectFn: s3testing.ErrReaderFn,
			errReaders: []s3testing.TestErrReader{
				{Buf: []byte("ab"), Len: 2, Err: io.ErrUnexpectedEOF},
			},
			optFn: func(o *Options) {
				o.PartBodyMaxRetries = 1
				o.GetObjectType = types.GetObjectRanges
			},
			expectInvocations: 1,
			expectReadErr:     "unexpected EOF",
		},
		"parts download in order": {
			data:        buf2MB,
			getObjectFn: s3testing.PartGetObjectFn,
			optFn: func(o *Options) {
				o.Concurrency = 1
			},
			partsCount:         3,
			expectInvocations:  3,
			expectContentRange: "bytes 0-2097151/2097152",
			expectETags:        []string{etag, etag, etag},
			expectParts:        []int32{1, 2, 3},
		},
		"parts download with composite checksum type": {
			data:        buf2MB,
			getObjectFn: s3testing.PartGetObjectFn,
			optFn: func(o *Options) {
				o.Concurrency = 1
			},
			checksumType:      s3types.ChecksumTypeComposite,
			partsCount:        3,
			expectInvocations: 3,
			expectETags:       []string{etag, etag, etag},
			expectParts:       []int32{1, 2, 3},
		},
		"parts download with version ID": {
			data:              buf2MB,
			getObjectFn:       s3testing.PartGetObjectFn,
			optFn:             func(o *Options) {},
			partsCount:        3,
			versionID:         vID,
			expectInvocations: 3,
			expectVersions:    []string{vID, vID, vID},
		},
		"part download zero": {
			data:              buf2MB,
			getObjectFn:       s3testing.PartGetObjectFn,
			optFn:             func(o *Options) {},
			partsCount:        1,
			expectInvocations: 1,
			expectParts:       []int32{1},
		},
		"part download with s3 error": {
			data:        buf2MB,
			getObjectFn: s3testing.ErrPartGetObjectFn,
			optFn: func(o *Options) {
				o.Concurrency = 1
			},
			partsCount:        3,
			expectInvocations: 2,
			expectReadErr:     "s3 service error",
		},
		"part download with mismatch error": {
			data:        buf2MB,
			getObjectFn: s3testing.MismatchPartGetObjectFn,
			optFn: func(o *Options) {
				o.Concurrency = 1
			},
			partsCount:        3,
			expectInvocations: 2,
			expectReadErr:     "PreconditionFailed",
		},
		"part download with resp range start mismatch error": {
			data:        buf20MB,
			getObjectFn: s3testing.WrongPartRangeStartGetObjectFn,
			optFn: func(o *Options) {
				o.Concurrency = 1
			},
			partsCount:        3,
			expectInvocations: 2,
			expectReadErr:     "range mismatch between computed start position",
		},
		"part download with resp range end mismatch error": {
			data:        buf20MB,
			getObjectFn: s3testing.WrongPartRangeEndGetObjectFn,
			optFn: func(o *Options) {
				o.Concurrency = 1
			},
			partsCount:        3,
			expectInvocations: 2,
			expectReadErr:     "range mismatch between computed end position",
		},
		"part download single chunk": {
			data:              []byte("123"),
			getObjectFn:       s3testing.PartGetObjectFn,
			optFn:             func(o *Options) {},
			partsCount:        1,
			expectInvocations: 1,
			expectParts:       []int32{1},
			dataValidationFn: func(t *testing.T, bytes []byte) {
				if e, a := "123", string(bytes); e != a {
					t.Errorf("expect %q response, got %q", e, a)
				}
			},
		},
		"part download success without retry": {
			getObjectFn: s3testing.ErrReaderFn,
			optFn:       func(o *Options) {},
			errReaders: []s3testing.TestErrReader{
				{Buf: []byte("ab"), Len: 2, Err: io.EOF},
			},
			partsCount:        1,
			expectInvocations: 1,
			expectParts:       []int32{1},
			dataValidationFn: func(t *testing.T, bytes []byte) {
				if e, a := "ab", string(bytes); e != a {
					t.Errorf("expect %q response, got %q", e, a)
				}
			},
		},
		"part download with success retry": {
			getObjectFn: s3testing.ErrReaderFn,
			optFn:       func(o *Options) {},
			errReaders: []s3testing.TestErrReader{
				{Buf: []byte("ab"), Len: 3, Err: io.ErrUnexpectedEOF},
				{Buf: []byte("123"), Len: 3, Err: io.EOF},
			},
			partsCount:        1,
			expectInvocations: 2,
			expectParts:       []int32{1, 1},
			dataValidationFn: func(t *testing.T, bytes []byte) {
				if e, a := "123", string(bytes); e != a {
					t.Errorf("expect %q response, got %q", e, a)
				}
			},
		},
		"part download fail retry": {
			data:        []byte("ab"),
			getObjectFn: s3testing.ErrReaderFn,
			optFn: func(o *Options) {
				o.PartBodyMaxRetries = 1
			},
			errReaders: []s3testing.TestErrReader{
				{Buf: []byte("ab"), Len: 2, Err: io.ErrUnexpectedEOF},
			},
			expectInvocations: 1,
			expectReadErr:     "unexpected EOF",
			dataValidationFn: func(t *testing.T, bytes []byte) {
				if e, a := "ab", string(bytes); e != a {
					t.Errorf("expect %q response, got %q", e, a)
				}
			},
		},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			s3Client, invocations, parts, ranges, versions, etags := s3testing.NewDownloadClient()
			s3Client.Data = c.data
			s3Client.GetObjectFn = c.getObjectFn
			s3Client.ErrReaders = c.errReaders
			s3Client.PartsCount = c.partsCount
			s3Client.ChecksumType = c.checksumType
			mgr := New(s3Client, c.optFn)

			input := &GetObjectInput{
				Bucket: aws.String("bucket"),
				Key:    aws.String("key"),
				Range:  aws.String(c.rng),
			}
			input.VersionID = nzstring(c.versionID)

			out, err := mgr.GetObject(context.Background(), input)

			if err != nil {
				if c.expectGetErr == "" {
					t.Fatalf("expect no error when getting object, got %q", err)
				} else if e, a := c.expectGetErr, err.Error(); !strings.Contains(a, e) {
					t.Fatalf("expect %s error message to be in %s", e, a)
				}
			} else if c.expectGetErr != "" {
				t.Fatal("expect error when getting object, got nil")
			}

			if err != nil {
				return
			}

			actualBuf, err := io.ReadAll(out.Body)
			if err != nil {
				if c.expectReadErr == "" {
					t.Fatalf("expect no error when reading response, got %q", err)
				} else if e, a := c.expectReadErr, err.Error(); !strings.Contains(a, e) {
					t.Fatalf("expect %s error message to be in %s", e, a)
				}
			} else if c.expectReadErr != "" {
				t.Fatal("expect error when reading response, got nil")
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
			if c.expectContentRange != "" {
				if e, a := c.expectContentRange, aws.ToString(out.ContentRange); e != a {
					t.Errorf("expect ContentRange %q, got %q", e, a)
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

			if c.checksumType == s3types.ChecksumTypeComposite {
				if out.ChecksumCRC32 != nil || out.ChecksumCRC32C != nil || out.ChecksumCRC64NVME != nil ||
					out.ChecksumSHA1 != nil || out.ChecksumSHA256 != nil {
					t.Errorf("expect all composite checksum value to be empty in output, got non-empty value: %s, %s, %s, %s, %s",
						aws.ToString(out.ChecksumCRC32), aws.ToString(out.ChecksumCRC32C), aws.ToString(out.ChecksumCRC64NVME),
						aws.ToString(out.ChecksumSHA1), aws.ToString(out.ChecksumSHA256))
				}
			}

			if c.dataValidationFn != nil {
				c.dataValidationFn(t, actualBuf)
			}
		})
	}
}

func TestGetAsyncWithFailure(t *testing.T) {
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
			s3Client.PartsCount = 10
			s3Client.Data = buf80MB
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
					} else {
						start, end = count*defaultPartSizeBytes, (count+1)*defaultPartSizeBytes-1
					}
					body := bytes.NewReader(make([]byte, defaultPartSizeBytes))
					out = &s3.GetObjectOutput{
						Body:          io.NopCloser(body),
						ContentLength: aws.Int64(int64(body.Len())),
						ContentRange:  aws.String(fmt.Sprintf("bytes %d-%d/%d", start, end, body.Len()*10)),
					}

					if count > 0 {
						// sleep here to ensure context switching between goroutines
						time.Sleep(25 * time.Millisecond)
					}
				}

				reqCount.Add(1)
				return out, err
			}

			mgr := New(s3Client, func(o *Options) {
				o.Concurrency = 2
				o.GetObjectType = c.downloadType
			})

			// Expect this request to exit quickly after failure
			out, err := mgr.GetObject(context.Background(), &GetObjectInput{
				Bucket: aws.String("Bucket"),
				Key:    aws.String("Key"),
			})
			_, err = io.ReadAll(out.Body)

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

func TestGetObjectWithContextCanceled(t *testing.T) {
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
			mgr := New(s3.New(s3.Options{
				Region: "mock-region",
			}), func(o *Options) {
				o.GetObjectType = c.downloadType
			})

			ctx := &awstesting.FakeContext{DoneCh: make(chan struct{})}
			ctx.Error = fmt.Errorf("context canceled")
			close(ctx.DoneCh)

			_, err := mgr.GetObject(ctx, &GetObjectInput{
				Bucket: aws.String("bucket"),
				Key:    aws.String("Key"),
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

func TestGetObject_HeadObjectForwardsRequiredFields(t *testing.T) {
	cases := map[string]struct {
		getObjectType types.GetObjectType
		partsCount    int32
	}{
		"GetObjectRanges": {
			getObjectType: types.GetObjectRanges,
		},
		"GetObjectParts": {
			getObjectType: types.GetObjectParts,
			partsCount:    3,
		},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			s3Client, _, _, _, _, _ := s3testing.NewDownloadClient()
			s3Client.Data = buf2MB
			s3Client.GetObjectFn = s3testing.RangeGetObjectFn
			s3Client.PartsCount = c.partsCount

			if c.getObjectType == types.GetObjectParts {
				s3Client.GetObjectFn = s3testing.PartGetObjectFn
			}

			mgr := New(s3Client, func(o *Options) {
				o.GetObjectType = c.getObjectType
			})

			// 32 bytes encoded as base64 — the value SSE-C requires
			sseKey := base64.StdEncoding.EncodeToString([]byte("01234567890123456789012345678901"))
			sseKeyMD5 := base64.StdEncoding.EncodeToString([]byte("md5-of-the-key!!"))
			modifiedSince := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
			unmodifiedSince := time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)

			input := &GetObjectInput{
				Bucket:               aws.String("bucket"),
				Key:                  aws.String("key"),
				SSECustomerAlgorithm: aws.String("AES256"),
				SSECustomerKey:       aws.String(sseKey),
				SSECustomerKeyMD5:    aws.String(sseKeyMD5),
				ExpectedBucketOwner:  aws.String("123456789012"),
				RequestPayer:         "requester",
				VersionID:            aws.String("version-abc"),
				IfMatch:              aws.String(etag),
				IfModifiedSince:      &modifiedSince,
				IfUnmodifiedSince:    &unmodifiedSince,
			}

			out, err := mgr.GetObject(context.Background(), input)
			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			// drain the body
			io.Copy(io.Discard, out.Body)

			if len(s3Client.HeadObjectInputs) == 0 {
				t.Fatal("expected HeadObject to be called, but it was not")
			}

			headInput := s3Client.HeadObjectInputs[0]

			// SSE-C fields
			if e, a := "AES256", aws.ToString(headInput.SSECustomerAlgorithm); e != a {
				t.Errorf("HeadObject SSECustomerAlgorithm: expected %q, got %q", e, a)
			}
			if e, a := sseKey, aws.ToString(headInput.SSECustomerKey); e != a {
				t.Errorf("HeadObject SSECustomerKey: expected %q, got %q", e, a)
			}
			if e, a := sseKeyMD5, aws.ToString(headInput.SSECustomerKeyMD5); e != a {
				t.Errorf("HeadObject SSECustomerKeyMD5: expected %q, got %q", e, a)
			}

			// Requester-pays
			if e, a := s3types.RequestPayerRequester, headInput.RequestPayer; e != a {
				t.Errorf("HeadObject RequestPayer: expected %q, got %q", e, a)
			}

			// Account safety
			if e, a := "123456789012", aws.ToString(headInput.ExpectedBucketOwner); e != a {
				t.Errorf("HeadObject ExpectedBucketOwner: expected %q, got %q", e, a)
			}

			// Version
			if e, a := "version-abc", aws.ToString(headInput.VersionId); e != a {
				t.Errorf("HeadObject VersionId: expected %q, got %q", e, a)
			}

			// Conditional request fields
			if e, a := etag, aws.ToString(headInput.IfMatch); e != a {
				t.Errorf("HeadObject IfMatch: expected %q, got %q", e, a)
			}
			if headInput.IfModifiedSince == nil || !headInput.IfModifiedSince.Equal(modifiedSince) {
				t.Errorf("HeadObject IfModifiedSince: expected %v, got %v", modifiedSince, headInput.IfModifiedSince)
			}
			if headInput.IfUnmodifiedSince == nil || !headInput.IfUnmodifiedSince.Equal(unmodifiedSince) {
				t.Errorf("HeadObject IfUnmodifiedSince: expected %v, got %v", unmodifiedSince, headInput.IfUnmodifiedSince)
			}
		})
	}
}

// ifMatchClient answers HeadObject and GetObject like S3 does for an object
// whose current ETag is etag: a request whose IfMatch names another ETag fails
// with PreconditionFailed.
type ifMatchClient struct {
	*s3testing.TransferManagerLoggingClient
}

func preconditionFailed(ifMatch *string) error {
	if ifMatch != nil && aws.ToString(ifMatch) != etag {
		return &smithy.GenericAPIError{Code: "PreconditionFailed", Message: "At least one of the pre-conditions you specified did not hold"}
	}
	return nil
}

func (c *ifMatchClient) HeadObject(ctx context.Context, params *s3.HeadObjectInput, optFns ...func(*s3.Options)) (*s3.HeadObjectOutput, error) {
	if err := preconditionFailed(params.IfMatch); err != nil {
		return nil, err
	}
	return c.TransferManagerLoggingClient.HeadObject(ctx, params, optFns...)
}

func (c *ifMatchClient) GetObject(ctx context.Context, params *s3.GetObjectInput, optFns ...func(*s3.Options)) (*s3.GetObjectOutput, error) {
	if err := preconditionFailed(params.IfMatch); err != nil {
		return nil, err
	}
	return c.TransferManagerLoggingClient.GetObject(ctx, params, optFns...)
}

func TestGetObject_IfMatch(t *testing.T) {
	cases := map[string]struct {
		getObjectType types.GetObjectType
		ifMatch       string
		expectErr     bool
	}{
		"GetObjectParts, ETag differs": {
			getObjectType: types.GetObjectParts,
			ifMatch:       "oldetag",
			expectErr:     true,
		},
		"GetObjectRanges, ETag differs": {
			getObjectType: types.GetObjectRanges,
			ifMatch:       "oldetag",
			expectErr:     true,
		},
		"GetObjectParts, ETag matches": {
			getObjectType: types.GetObjectParts,
			ifMatch:       etag,
		},
		"GetObjectRanges, ETag matches": {
			getObjectType: types.GetObjectRanges,
			ifMatch:       etag,
		},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			s3Client, _, _, _, _, _ := s3testing.NewDownloadClient()
			s3Client.Data = buf2MB
			s3Client.GetObjectFn = s3testing.RangeGetObjectFn
			if c.getObjectType == types.GetObjectParts {
				s3Client.PartsCount = 3
				s3Client.GetObjectFn = s3testing.PartGetObjectFn
			}

			mgr := New(&ifMatchClient{s3Client}, func(o *Options) {
				o.GetObjectType = c.getObjectType
			})

			out, err := mgr.GetObject(context.Background(), &GetObjectInput{
				Bucket:  aws.String("bucket"),
				Key:     aws.String("key"),
				IfMatch: aws.String(c.ifMatch),
			})
			if err == nil {
				_, err = io.ReadAll(out.Body)
			}

			if !c.expectErr {
				if err != nil {
					t.Fatalf("expected no error, got %v", err)
				}
				return
			}
			var apiErr smithy.APIError
			if !errors.As(err, &apiErr) {
				t.Fatalf("expected a PreconditionFailed error, got %v", err)
			}
			if e, a := "PreconditionFailed", apiErr.ErrorCode(); e != a {
				t.Errorf("expected error code %q, got %q", e, a)
			}
		})
	}
}

// TestGetObjectUnequalParts exercises the full GetObject -> HeadObject ->
// concurrentReader.partRead path for multipart objects whose parts have unequal
// sizes (#3526). partRead must reassemble the stream in order regardless of part
// layout, arrival order, or the memory budget. It also covers a tight
// GetObjectBufferSize so the byte-throttled dispatch path is exercised end to end.
func TestGetObjectUnequalParts(t *testing.T) {
	const mib = 1024 * 1024
	cases := map[string]struct {
		sizes       []int
		concurrency int
		bufferSize  int64
	}{
		"single goroutine":       {sizes: []int{6 * mib, 5 * mib, 1 * mib}, concurrency: 1},
		"multiple goroutines":    {sizes: []int{6 * mib, 5 * mib, 1 * mib}, concurrency: 5},
		"largest middle part":    {sizes: []int{2 * mib, 9 * mib, 1 * mib, 4 * mib}, concurrency: 5},
		"single part":            {sizes: []int{3 * mib}, concurrency: 5},
		"tight buffer throttles": {sizes: []int{2 * mib, 9 * mib, 1 * mib, 4 * mib}, concurrency: 5, bufferSize: 3 * mib},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			partsData := make([][]byte, len(c.sizes))
			var expect []byte
			for i, s := range c.sizes {
				// distinct byte per part so any misordering corrupts the result
				b := bytes.Repeat([]byte{byte('A' + i)}, s)
				partsData[i] = b
				expect = append(expect, b...)
			}

			s3Client, _, _, _, _, _ := s3testing.NewDownloadClient()
			s3Client.Data = expect
			s3Client.PartsData = partsData
			s3Client.PartsCount = int32(len(c.sizes))
			s3Client.GetObjectFn = s3testing.UnequalPartGetObjectFn

			mgr := New(s3Client, func(o *Options) {
				o.GetObjectType = types.GetObjectParts
				o.Concurrency = c.concurrency
				if c.bufferSize != 0 {
					o.GetObjectBufferSize = c.bufferSize
				}
			})

			out, err := mgr.GetObject(context.Background(), &GetObjectInput{
				Bucket: aws.String("bucket"),
				Key:    aws.String("key"),
			})
			if err != nil {
				t.Fatalf("expect no error getting object, got %v", err)
			}

			got, err := io.ReadAll(out.Body)
			if err != nil {
				t.Fatalf("expect no error reading body, got %v", err)
			}

			if e, a := len(expect), len(got); e != a {
				t.Fatalf("expect %d bytes, got %d", e, a)
			}
			if !bytes.Equal(expect, got) {
				t.Fatalf("expect downloaded object to equal the assembled parts")
			}
		})
	}
}

func TestGetObjectReadWaitsForCapacityWithoutPolling(t *testing.T) {
	const partSize = 1024
	const partsCount = 4
	gated := func(started chan<- struct{}, release <-chan struct{}, fn func(*s3testing.TransferManagerLoggingClient, *s3.GetObjectInput) (*s3.GetObjectOutput, error)) func(*s3testing.TransferManagerLoggingClient, *s3.GetObjectInput) (*s3.GetObjectOutput, error) {
		return func(c *s3testing.TransferManagerLoggingClient, params *s3.GetObjectInput) (*s3.GetObjectOutput, error) {
			select {
			case started <- struct{}{}:
			default:
			}
			<-release
			return fn(c, params)
		}
	}
	cases := map[string]struct {
		getObjectType types.GetObjectType
		getObjectFn   func(*s3testing.TransferManagerLoggingClient, *s3.GetObjectInput) (*s3.GetObjectOutput, error)
	}{
		"parts":  {getObjectType: types.GetObjectParts, getObjectFn: s3testing.UnequalPartGetObjectFn},
		"ranges": {getObjectType: types.GetObjectRanges, getObjectFn: s3testing.RangeGetObjectFn},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			partsData := make([][]byte, partsCount)
			var expect []byte
			for i := range partsData {
				partsData[i] = bytes.Repeat([]byte{byte('A' + i)}, partSize)
				expect = append(expect, partsData[i]...)
			}

			started := make(chan struct{}, 1)
			release := make(chan struct{})
			s3Client, _, _, _, _, _ := s3testing.NewDownloadClient()
			s3Client.Data = expect
			s3Client.PartsData = partsData
			s3Client.PartsCount = partsCount
			s3Client.GetObjectFn = gated(started, release, c.getObjectFn)

			mgr := New(s3Client, func(o *Options) {
				o.GetObjectType = c.getObjectType
				o.PartSizeBytes = partSize
				o.GetObjectBufferSize = 1
			})

			out, err := mgr.GetObject(context.Background(), &GetObjectInput{
				Bucket: aws.String("bucket"),
				Key:    aws.String("key"),
			})
			if err != nil {
				t.Fatalf("expect no error getting object, got %v", err)
			}

			type result struct {
				data []byte
				err  error
			}
			done := make(chan result, 1)
			go func() {
				data, err := io.ReadAll(out.Body)
				done <- result{data, err}
			}()

			// Every part download is held at the gate, so the dispatcher reaches
			// its capacity and has nothing to do until a part arrives.
			<-started
			if !waitForDispatcherBlocked(5 * time.Second) {
				close(release)
				<-done
				t.Fatalf("expect dispatcher to block on a channel receive while parts download, it kept running")
			}
			close(release)

			res := <-done
			if res.err != nil {
				t.Fatalf("expect no error reading body, got %v", res.err)
			}
			if !bytes.Equal(expect, res.data) {
				t.Fatalf("expect downloaded object to equal the assembled parts")
			}
		})
	}
}

// waitForDispatcherBlocked reports whether the goroutine running
// concurrentReader.Read is parked on a channel receive before the timeout.
// A dispatcher that polls for capacity stays running or runnable instead.
func waitForDispatcherBlocked(timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	buf := make([]byte, 1<<20)
	for time.Now().Before(deadline) {
		n := runtime.Stack(buf, true)
		for _, g := range strings.Split(string(buf[:n]), "\n\n") {
			if !strings.Contains(g, "(*concurrentReader).Read(") {
				continue
			}
			header, _, _ := strings.Cut(g, "\n")
			if strings.Contains(header, "[chan receive") {
				return true
			}
		}
		runtime.Gosched()
	}
	return false
}
