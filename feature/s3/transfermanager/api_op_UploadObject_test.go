package transfermanager

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/aws/retry"
	s3testing "github.com/aws/aws-sdk-go-v2/feature/s3/transfermanager/internal/testing"
	"github.com/aws/aws-sdk-go-v2/feature/s3/transfermanager/types"
	"github.com/aws/aws-sdk-go-v2/internal/awstesting"
	"github.com/aws/aws-sdk-go-v2/internal/sdk"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	s3types "github.com/aws/aws-sdk-go-v2/service/s3/types"
)

// getReaderLength discards the bytes from reader and returns the length
func getReaderLength(r io.Reader) int64 {
	n, _ := io.Copy(io.Discard, r)
	return n
}

func TestUploadOrderMulti(t *testing.T) {
	c, invocations, args := s3testing.NewUploadLoggingClient(nil)
	mgr := New(c)

	resp, err := mgr.UploadObject(context.Background(), &UploadObjectInput{
		Bucket:               aws.String("Bucket"),
		Key:                  aws.String("Key - value"),
		Body:                 bytes.NewReader(buf20MB),
		ChecksumType:         types.ChecksumTypeFullObject,
		ChecksumAlgorithm:    types.ChecksumAlgorithmCrc32c,
		ChecksumCRC32C:       aws.String("CRC32CValue"),
		ServerSideEncryption: "aws:kms",
		SSEKMSKeyID:          aws.String("KmsId"),
		ContentType:          aws.String("content/type"),
	})

	if err != nil {
		t.Errorf("Expected no error but received %v", err)
	}

	if diff := cmpDiff([]string{"CreateMultipartUpload", "UploadPart", "UploadPart", "UploadPart", "CompleteMultipartUpload"}, *invocations); len(diff) > 0 {
		t.Error(diff)
	}

	if "UPLOAD-ID" != aws.ToString(resp.UploadID) {
		t.Errorf("expect %q, got %q", "UPLOAD-ID", aws.ToString(resp.UploadID))
	}

	if "VERSION-ID" != aws.ToString(resp.VersionID) {
		t.Errorf("expect %q, got %q", "VERSION-ID", aws.ToString(resp.VersionID))
	}

	if e, a := "https://mock.amazonaws.com/key", aws.ToString(resp.Location); e != a {
		t.Errorf("expect %q, got %q", e, a)
	}

	// Validate input values

	// UploadPart
	for i := 1; i < 4; i++ {
		v := aws.ToString((*args)[i].(*s3.UploadPartInput).UploadId)
		if "UPLOAD-ID" != v {
			t.Errorf("Expected %q, but received %q", "UPLOAD-ID", v)
		}
	}

	// CompleteMultipartUpload
	completemu := (*args)[4].(*s3.CompleteMultipartUploadInput)

	if v := aws.ToString(completemu.UploadId); "UPLOAD-ID" != v {
		t.Errorf("Expected %q, but received %q", "UPLOAD-ID", v)
	}
	if e, a := "CRC32CValue", aws.ToString(completemu.ChecksumCRC32C); e != a {
		t.Errorf("Expected %v, but received %v", e, a)
	}
	if e, a := s3types.ChecksumTypeFullObject, completemu.ChecksumType; e != a {
		t.Errorf("Expected %v, but received %v", e, a)
	}

	parts := (*args)[4].(*s3.CompleteMultipartUploadInput).MultipartUpload.Parts

	for i := range 3 {
		num := parts[i].PartNumber
		etag := aws.ToString(parts[i].ETag)

		if int32(i+1) != aws.ToInt32(num) {
			t.Errorf("expect %d, got %d", i+1, num)
		}

		if matched, err := regexp.MatchString(`^ETAG\d+$`, etag); !matched || err != nil {
			t.Errorf("Failed regexp expression `^ETAG\\d+$`")
		}
	}

	// Custom headers
	createmu := (*args)[0].(*s3.CreateMultipartUploadInput)

	if e, a := s3types.ServerSideEncryption("aws:kms"), createmu.ServerSideEncryption; e != a {
		t.Errorf("expect %q, got %q", e, a)
	}

	if e, a := "KmsId", aws.ToString(createmu.SSEKMSKeyId); e != a {
		t.Errorf("expect %q, got %q", e, a)
	}

	if e, a := "content/type", aws.ToString(createmu.ContentType); e != a {
		t.Errorf("expect %q, got %q", e, a)
	}

	if e, a := s3types.ChecksumAlgorithmCrc32c, createmu.ChecksumAlgorithm; e != a {
		t.Errorf("expect %v, got %v", e, a)
	}

	if e, a := s3types.ChecksumTypeFullObject, createmu.ChecksumType; e != a {
		t.Errorf("expect %v, got %v", e, a)
	}
}

func TestSingleUploadLimitedByMPUThreshold(t *testing.T) {
	c, invocations, args := s3testing.NewUploadLoggingClient(nil)
	mgr := New(c)

	resp, err := mgr.UploadObject(context.Background(), &UploadObjectInput{
		Bucket:               aws.String("Bucket"),
		Key:                  aws.String("Key - value"),
		Body:                 bytes.NewReader(make([]byte, 16*1024*1024-1)),
		ServerSideEncryption: "aws:kms",
		SSEKMSKeyID:          aws.String("KmsId"),
		ContentType:          aws.String("content/type"),
	})

	if err != nil {
		t.Errorf("Expected no error but received %v", err)
	}

	if diff := cmpDiff([]string{"PutObject"}, *invocations); len(diff) > 0 {
		t.Error(diff)
	}

	if "VERSION-ID" != aws.ToString(resp.VersionID) {
		t.Errorf("expect %q, got %q", "VERSION-ID", aws.ToString(resp.VersionID))
	}

	if len(aws.ToString(resp.UploadID)) > 0 {
		t.Errorf("expect empty string, got %q", aws.ToString(resp.UploadID))
	}

	putObjectInput := (*args)[0].(*s3.PutObjectInput)

	if e, a := s3types.ServerSideEncryption("aws:kms"), putObjectInput.ServerSideEncryption; e != a {
		t.Errorf("expect %q, got %q", e, a)
	}

	if e, a := "KmsId", aws.ToString(putObjectInput.SSEKMSKeyId); e != a {
		t.Errorf("expect %q, got %q", e, a)
	}

	if e, a := "content/type", aws.ToString(putObjectInput.ContentType); e != a {
		t.Errorf("Expected %q, but received %q", e, a)
	}
}

func TestUploadOrderMultiJustMeetThreshold(t *testing.T) {
	c, invocations, args := s3testing.NewUploadLoggingClient(nil)
	mgr := New(c)

	resp, err := mgr.UploadObject(context.Background(), &UploadObjectInput{
		Bucket:               aws.String("Bucket"),
		Key:                  aws.String("Key - value"),
		Body:                 bytes.NewReader(make([]byte, 16*1024*1024)),
		ServerSideEncryption: "aws:kms",
		SSEKMSKeyID:          aws.String("KmsId"),
		ContentType:          aws.String("content/type"),
	})

	if err != nil {
		t.Errorf("Expected no error but received %v", err)
	}

	if diff := cmpDiff([]string{"CreateMultipartUpload", "UploadPart", "UploadPart",
		"CompleteMultipartUpload"}, *invocations); len(diff) > 0 {
		t.Error(diff)
	}

	if "UPLOAD-ID" != aws.ToString(resp.UploadID) {
		t.Errorf("expect %q, got %q", "UPLOAD-ID", aws.ToString(resp.UploadID))
	}

	if "VERSION-ID" != aws.ToString(resp.VersionID) {
		t.Errorf("expect %q, got %q", "VERSION-ID", aws.ToString(resp.VersionID))
	}

	// Validate input values

	// UploadPart
	for i := 1; i < 3; i++ {
		v := aws.ToString((*args)[i].(*s3.UploadPartInput).UploadId)
		if "UPLOAD-ID" != v {
			t.Errorf("Expected %q, but received %q", "UPLOAD-ID", v)
		}
	}

	// CompleteMultipartUpload
	v := aws.ToString((*args)[3].(*s3.CompleteMultipartUploadInput).UploadId)
	if "UPLOAD-ID" != v {
		t.Errorf("Expected %q, but received %q", "UPLOAD-ID", v)
	}

	parts := (*args)[3].(*s3.CompleteMultipartUploadInput).MultipartUpload.Parts

	for i := range 2 {
		num := parts[i].PartNumber
		etag := aws.ToString(parts[i].ETag)

		if int32(i+1) != aws.ToInt32(num) {
			t.Errorf("expect %d, got %d", i+1, num)
		}

		if matched, err := regexp.MatchString(`^ETAG\d+$`, etag); !matched || err != nil {
			t.Errorf("Failed regexp expression `^ETAG\\d+$`")
		}
	}

	// Custom headers
	cmu := (*args)[0].(*s3.CreateMultipartUploadInput)

	if e, a := s3types.ServerSideEncryption("aws:kms"), cmu.ServerSideEncryption; e != a {
		t.Errorf("expect %q, got %q", e, a)
	}

	if e, a := "KmsId", aws.ToString(cmu.SSEKMSKeyId); e != a {
		t.Errorf("expect %q, got %q", e, a)
	}

	if e, a := "content/type", aws.ToString(cmu.ContentType); e != a {
		t.Errorf("expect %q, got %q", e, a)
	}
}

func TestUploadObjectReuseInput(t *testing.T) {
	for name, firstErr := range map[string]error{
		"after success": nil,
		"after failure": errors.New("create failed"),
	} {
		t.Run(name, func(t *testing.T) {
			c, _, _ := s3testing.NewUploadLoggingClient(nil)
			mgr := New(c, func(o *Options) {
				o.PartSizeBytes = 4
				o.MultipartUploadThreshold = 8
				o.Concurrency = 1 // Record the parts in order.
			})
			const data = "abcdefghij"
			// Keep this on the buffered path even if ReaderAt is handled separately.
			body := struct{ io.ReadSeeker }{strings.NewReader(data)}
			input := &UploadObjectInput{Bucket: aws.String("Bucket"), Key: aws.String("Key"), Body: body}

			var uploaded bytes.Buffer
			c.UploadPartFn = func(_ context.Context, _ *s3testing.TransferManagerLoggingClient, part *s3.UploadPartInput) (*s3.UploadPartOutput, error) {
				_, err := uploaded.ReadFrom(part.Body)
				return &s3.UploadPartOutput{ETag: aws.String("etag")}, err
			}
			if firstErr != nil {
				c.CreateMultipartUploadFn = func(*s3testing.TransferManagerLoggingClient, *s3.CreateMultipartUploadInput) (*s3.CreateMultipartUploadOutput, error) {
					return nil, firstErr
				}
			}
			if _, err := mgr.UploadObject(context.Background(), input); !errors.Is(err, firstErr) {
				t.Fatalf("first upload: got error %v, want %v", err, firstErr)
			}
			if input.Body != body {
				t.Error("UploadObject replaced the caller's Body")
			}
			if got := uploaded.String(); firstErr == nil && got != data {
				t.Errorf("first upload: got %q, want %q", got, data)
			}

			if _, err := body.Seek(0, io.SeekStart); err != nil {
				t.Fatal(err)
			}
			c.CreateMultipartUploadFn = nil
			uploaded.Reset()
			if _, err := mgr.UploadObject(context.Background(), input); err != nil {
				t.Fatal(err)
			}
			if got := uploaded.String(); got != data {
				t.Errorf("second upload: got %q, want %q", got, data)
			}
		})
	}
}

func TestUploadOrderMultiDifferentPartSize(t *testing.T) {
	c, ops, args := s3testing.NewUploadLoggingClient(nil)
	mgr := New(c, func(options *Options) {
		options.PartSizeBytes = 1024 * 1024 * 11
		options.Concurrency = 1
	})

	_, err := mgr.UploadObject(context.Background(), &UploadObjectInput{
		Bucket: aws.String("Bucket"),
		Key:    aws.String("Key"),
		Body:   bytes.NewReader(buf20MB),
	})

	if err != nil {
		t.Errorf("expect no error, got %v", err)
	}

	vals := []string{"CreateMultipartUpload", "UploadPart", "UploadPart", "CompleteMultipartUpload"}
	if !reflect.DeepEqual(vals, *ops) {
		t.Errorf("expect %v, got %v", vals, *ops)
	}

	// Part lengths
	if len := getReaderLength((*args)[1].(*s3.UploadPartInput).Body); 1024*1024*11 != len {
		t.Errorf("expect %d, got %d", 1024*1024*11, len)
	}
	if len := getReaderLength((*args)[2].(*s3.UploadPartInput).Body); 1024*1024*9 != len {
		t.Errorf("expect %d, got %d", 1024*1024*9, len)
	}
}

func TestUploadOrderMultiSeekableBodyUsesSectionReaders(t *testing.T) {
	c, ops, args := s3testing.NewUploadLoggingClient(nil)
	mgr := New(c, func(options *Options) {
		options.PartSizeBytes = 4
		options.MultipartUploadThreshold = 6
		options.Concurrency = 1
	})

	body := bytes.NewReader([]byte("0123456789abc"))
	if _, err := body.Seek(2, io.SeekStart); err != nil {
		t.Fatalf("failed to seek body: %v", err)
	}

	_, err := mgr.UploadObject(context.Background(), &UploadObjectInput{
		Bucket: aws.String("Bucket"),
		Key:    aws.String("Key"),
		Body:   body,
	})
	if err != nil {
		t.Errorf("expect no error, got %v", err)
	}

	if diff := cmpDiff([]string{"CreateMultipartUpload", "UploadPart", "UploadPart", "UploadPart", "CompleteMultipartUpload"}, *ops); len(diff) > 0 {
		t.Error(diff)
	}

	for i, expect := range []string{"2345", "6789", "abc"} {
		part := (*args)[i+1].(*s3.UploadPartInput)
		if _, ok := part.Body.(*io.SectionReader); !ok {
			t.Errorf("expect part %d body to be %T, got %T", i+1, &io.SectionReader{}, part.Body)
		}

		actual, err := io.ReadAll(part.Body)
		if err != nil {
			t.Fatalf("failed to read part %d body: %v", i+1, err)
		}
		if string(actual) != expect {
			t.Errorf("expect part %d body %q, got %q", i+1, expect, string(actual))
		}
	}
}

func TestUploadSeekableBodyThresholdBoundary(t *testing.T) {
	cases := map[string]struct {
		body      string
		expectOps []string
	}{
		"below threshold": {
			body:      "01234",
			expectOps: []string{"PutObject"},
		},
		"at threshold": {
			body:      "012345",
			expectOps: []string{"CreateMultipartUpload", "UploadPart", "CompleteMultipartUpload"},
		},
		"just above threshold": {
			body:      "0123456",
			expectOps: []string{"CreateMultipartUpload", "UploadPart", "CompleteMultipartUpload"},
		},
		"equal to part size": {
			body:      "01234567",
			expectOps: []string{"CreateMultipartUpload", "UploadPart", "CompleteMultipartUpload"},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			c, ops, _ := s3testing.NewUploadLoggingClient(nil)
			mgr := New(c, func(options *Options) {
				options.PartSizeBytes = 8
				options.MultipartUploadThreshold = 6
				options.Concurrency = 1
			})

			_, err := mgr.UploadObject(context.Background(), &UploadObjectInput{
				Bucket: aws.String("Bucket"),
				Key:    aws.String("Key"),
				Body:   bytes.NewReader([]byte(tc.body)),
			})
			if err != nil {
				t.Fatalf("expect no error, got %v", err)
			}
			if diff := cmpDiff(tc.expectOps, *ops); len(diff) > 0 {
				t.Error(diff)
			}
		})
	}
}

func TestUploadOrderMultiWithPartSizeEqualToThreshold(t *testing.T) {
	c, ops, args := s3testing.NewUploadLoggingClient(nil)
	mgr := New(c, func(options *Options) {
		options.PartSizeBytes = 1024 * 1024 * 16
		options.Concurrency = 1
	})

	_, err := mgr.UploadObject(context.Background(), &UploadObjectInput{
		Bucket: aws.String("Bucket"),
		Key:    aws.String("Key"),
		Body:   bytes.NewReader(buf20MB),
	})

	if err != nil {
		t.Errorf("expect no error, got %v", err)
	}

	vals := []string{"CreateMultipartUpload", "UploadPart", "UploadPart", "CompleteMultipartUpload"}
	if !reflect.DeepEqual(vals, *ops) {
		t.Errorf("expect %v, got %v", vals, *ops)
	}

	// Part lengths
	if e, a := 1024*1024*16, getReaderLength((*args)[1].(*s3.UploadPartInput).Body); int64(e) != a {
		t.Errorf("expect %d, got %d", e, a)
	}
	if e, a := 1024*1024*4, getReaderLength((*args)[2].(*s3.UploadPartInput).Body); int64(e) != a {
		t.Errorf("expect %d, got %d", e, a)
	}
}

func TestUploadOrderMultiWithMaxParts(t *testing.T) {
	c, ops, args := s3testing.NewUploadLoggingClient(nil)
	mgr := New(c, func(options *Options) {
		options.MaxUploadParts = 2
		options.Concurrency = 1
	})

	_, err := mgr.UploadObject(context.Background(), &UploadObjectInput{
		Bucket: aws.String("Bucket"),
		Key:    aws.String("Key"),
		Body:   bytes.NewReader(buf40MB),
	})

	if err != nil {
		t.Errorf("expect no error, got %v", err)
	}

	vals := []string{"CreateMultipartUpload", "UploadPart", "UploadPart", "CompleteMultipartUpload"}
	if !reflect.DeepEqual(vals, *ops) {
		t.Errorf("expect %v, got %v", vals, *ops)
	}

	// max 2 parts means the part size will be recalculated to 40MB/2+1=20MB + 1
	// Part lengths
	if e, a := 1024*1024*20+1, getReaderLength((*args)[1].(*s3.UploadPartInput).Body); int64(e) != a {
		t.Errorf("expect %d, got %d", e, a)
	}
	if e, a := 1024*1024*20-1, getReaderLength((*args)[2].(*s3.UploadPartInput).Body); int64(e) != a {
		t.Errorf("expect %d, got %d", e, a)
	}
}

func TestUploadOrderMultiExceedMaxParts(t *testing.T) {
	c, ops, args := s3testing.NewUploadLoggingClient(nil)
	mgr := New(c, func(options *Options) {
		options.MaxUploadParts = 2
		options.Concurrency = 1
	})

	_, err := mgr.UploadObject(context.Background(), &UploadObjectInput{
		Bucket: aws.String("Bucket"),
		Key:    aws.String("Key"),
		Body:   bytes.NewBuffer(buf20MB), // When size is unknown (streaming), error once the part count exceeds MaxUploadParts
	})

	if err == nil {
		t.Errorf("expect error, got none")
	} else if e, a := "exceeded total allowed MaxUploadParts", err.Error(); !strings.Contains(a, e) {
		t.Errorf("expect %q to be contained in %q", e, a)
	}

	// The worker may or may not send part 2 before observing the error set
	// by the main goroutine, so both sequences are valid.
	withTwo := []string{"CreateMultipartUpload", "UploadPart", "UploadPart", "AbortMultipartUpload"}
	withOne := []string{"CreateMultipartUpload", "UploadPart", "AbortMultipartUpload"}
	if !reflect.DeepEqual(withTwo, *ops) && !reflect.DeepEqual(withOne, *ops) {
		t.Errorf("expect %v or %v, got %v", withTwo, withOne, *ops)
	}

	for i := 1; i < len(*ops)-1; i++ {
		if e, a := 1024*1024*8, getReaderLength((*args)[i].(*s3.UploadPartInput).Body); int64(e) != a {
			t.Errorf("expect %d, got %d", e, a)
		}
	}
}

func TestUploadWithPartSizeIncreased(t *testing.T) {
	c, ops, args := s3testing.NewUploadLoggingClient([]string{"CreateMultipartUpload", "CompleteMultipartUpload"})
	mgr := New(c, func(o *Options) {
		o.PartSizeBytes = 5
		o.Concurrency = 1
	})
	_, err := mgr.UploadObject(context.Background(), &UploadObjectInput{
		Bucket: aws.String("Bucket"),
		Key:    aws.String("Key"),
		Body:   bytes.NewReader(buf20MB),
	})

	if err != nil {
		t.Errorf("expect no error, got %v", err)
	}

	// in this case the content length is 20971520 bytes, the calculated parts count will be
	// 20971520 / 5 = 4194304 exceeding 10000 limit, so the part size increase to
	// 20971520 / 10000 + 1 = 2098 bytes, and total parts uploaded will be 20971520 / 2098 = 9996
	// (upper bound for last part)
	if e, a := 9996, len(*ops); e != a {
		t.Errorf("expect %d parts uploaded, got %d", e, a)
	}
	if e, a := int64(2098), getReaderLength((*args)[0].(*s3.UploadPartInput).Body); e != a {
		t.Errorf("expect updated part size to be %d, got %d", e, a)
	}
}

func TestUploadOrderSingle(t *testing.T) {
	c, invocations, params := s3testing.NewUploadLoggingClient(nil)
	mgr := New(c)
	resp, err := mgr.UploadObject(context.Background(), &UploadObjectInput{
		Bucket:               aws.String("Bucket"),
		Key:                  aws.String("Key - value"),
		Body:                 bytes.NewReader(buf2MB),
		ServerSideEncryption: "aws:kms",
		SSEKMSKeyID:          aws.String("KmsId"),
		ContentType:          aws.String("content/type"),
	})

	if err != nil {
		t.Errorf("expect no error but received %v", err)
	}

	if diff := cmpDiff([]string{"PutObject"}, *invocations); len(diff) > 0 {
		t.Error(diff)
	}

	if e := "VERSION-ID"; e != aws.ToString(resp.VersionID) {
		t.Errorf("expect %q, got %q", e, aws.ToString(resp.VersionID))
	}

	if e, a := "https://mock.amazonaws.com/key", aws.ToString(resp.Location); e != a {
		t.Errorf("expect %q, got %q", e, a)
	}

	if len(aws.ToString(resp.UploadID)) > 0 {
		t.Errorf("expect empty string, got %q", aws.ToString(resp.UploadID))
	}

	putObjectInput := (*params)[0].(*s3.PutObjectInput)

	if e, a := s3types.ServerSideEncryption("aws:kms"), putObjectInput.ServerSideEncryption; e != a {
		t.Errorf("expect %q, got %q", e, a)
	}

	if e, a := "KmsId", aws.ToString(putObjectInput.SSEKMSKeyId); e != a {
		t.Errorf("expect %q, got %q", e, a)
	}

	if e, a := "content/type", aws.ToString(putObjectInput.ContentType); e != a {
		t.Errorf("Expected %q, but received %q", e, a)
	}
}

func TestUploadSingleFailure(t *testing.T) {
	c, invocations, _ := s3testing.NewUploadLoggingClient(nil)

	c.PutObjectFn = func(*s3testing.TransferManagerLoggingClient, *s3.PutObjectInput) (*s3.PutObjectOutput, error) {
		return nil, fmt.Errorf("put object failure")
	}

	mgr := New(c)
	resp, err := mgr.UploadObject(context.Background(), &UploadObjectInput{
		Bucket: aws.String("Bucket"),
		Key:    aws.String("Key"),
		Body:   bytes.NewReader(buf2MB),
	})

	if err == nil {
		t.Error("expect error, got nil")
	}

	if diff := cmpDiff([]string{"PutObject"}, *invocations); len(diff) > 0 {
		t.Error(diff)
	}

	if resp != nil {
		t.Errorf("expect response to be nil, got %v", resp)
	}
}

func TestUploadOrderZero(t *testing.T) {
	c, invocations, params := s3testing.NewUploadLoggingClient(nil)
	mgr := New(c)
	resp, err := mgr.UploadObject(context.Background(), &UploadObjectInput{
		Bucket: aws.String("Bucket"),
		Key:    aws.String("Key"),
		Body:   bytes.NewReader(make([]byte, 0)),
	})

	if err != nil {
		t.Errorf("expect no error, got %v", err)
	}

	if diff := cmpDiff([]string{"PutObject"}, *invocations); len(diff) > 0 {
		t.Error(diff)
	}

	if len(aws.ToString(resp.UploadID)) > 0 {
		t.Errorf("expect empty string, got %q", aws.ToString(resp.UploadID))
	}

	if e, a := int64(0), getReaderLength((*params)[0].(*s3.PutObjectInput).Body); e != a {
		t.Errorf("Expected %d, but received %d", e, a)
	}
}

func TestUploadOrderMultiFailure(t *testing.T) {
	c, invocations, _ := s3testing.NewUploadLoggingClient(nil)

	c.UploadPartFn = func(ctx context.Context, u *s3testing.TransferManagerLoggingClient, params *s3.UploadPartInput) (*s3.UploadPartOutput, error) {
		if *params.PartNumber == 2 {
			return nil, fmt.Errorf("an unexpected error")
		}
		return &s3.UploadPartOutput{ETag: aws.String(fmt.Sprintf("ETAG%d", u.PartNum))}, nil
	}

	mgr := New(c, func(o *Options) {
		o.Concurrency = 1
	})
	_, err := mgr.UploadObject(context.Background(), &UploadObjectInput{
		Bucket: aws.String("Bucket"),
		Key:    aws.String("Key"),
		Body:   bytes.NewReader(buf20MB),
	})

	if err == nil {
		t.Error("expect error, got nil")
	}

	if diff := cmpDiff([]string{"CreateMultipartUpload", "UploadPart", "UploadPart", "AbortMultipartUpload"}, *invocations); len(diff) > 0 {
		t.Error(diff)
	}
}

func TestUploadOrderMultiFailureOnComplete(t *testing.T) {
	c, invocations, _ := s3testing.NewUploadLoggingClient(nil)

	c.CompleteMultipartUploadFn = func(context.Context, *s3testing.TransferManagerLoggingClient, *s3.CompleteMultipartUploadInput) (*s3.CompleteMultipartUploadOutput, error) {
		return nil, fmt.Errorf("complete multipart error")
	}

	mgr := New(c, func(o *Options) {
		o.Concurrency = 1
	})
	_, err := mgr.UploadObject(context.Background(), &UploadObjectInput{
		Bucket: aws.String("Bucket"),
		Key:    aws.String("Key"),
		Body:   bytes.NewReader(buf20MB),
	})

	if err == nil {
		t.Error("expect error, got nil")
	} else if e, a := "complete multipart error", err.Error(); !strings.Contains(a, e) {
		t.Errorf("Expected %v to be contained in %q", e, a)
	}

	if diff := cmpDiff([]string{"CreateMultipartUpload", "UploadPart", "UploadPart", "UploadPart",
		"CompleteMultipartUpload", "AbortMultipartUpload"}, *invocations); len(diff) > 0 {
		t.Error(diff)
	}
}

func TestUploadOrderMultiFailureOnCreate(t *testing.T) {
	c, invocations, _ := s3testing.NewUploadLoggingClient(nil)

	c.CreateMultipartUploadFn = func(*s3testing.TransferManagerLoggingClient, *s3.CreateMultipartUploadInput) (*s3.CreateMultipartUploadOutput, error) {
		return nil, fmt.Errorf("create multipart upload failure")
	}

	mgr := New(c)
	_, err := mgr.UploadObject(context.Background(), &UploadObjectInput{
		Bucket: aws.String("Bucket"),
		Key:    aws.String("Key"),
		Body:   bytes.NewReader(make([]byte, 1024*1024*16)),
	})

	if err == nil {
		t.Error("expect error, got nil")
	}

	if diff := cmpDiff([]string{"CreateMultipartUpload"}, *invocations); len(diff) > 0 {
		t.Error(diff)
	}
}

type failreader struct {
	failBytes int64
	readBytes int64
}

func (f *failreader) Read(b []byte) (int, error) {
	f.readBytes += int64(len(b))
	if f.readBytes > f.failBytes {
		return 0, fmt.Errorf("random failure")
	}
	return len(b), nil
}

func TestUploadOrderReadFail1(t *testing.T) {
	c, invocations, _ := s3testing.NewUploadLoggingClient(nil)
	mgr := New(c)
	_, err := mgr.UploadObject(context.Background(), &UploadObjectInput{
		Bucket: aws.String("Bucket"),
		Key:    aws.String("Key"),
		Body:   &failreader{failBytes: 1},
	})
	if err == nil {
		t.Fatalf("expect error to not be nil")
	}

	if e, a := "random failure", err.Error(); !strings.Contains(a, e) {
		t.Errorf("expect %v, got %v", e, a)
	}

	if diff := cmpDiff([]string(nil), *invocations); len(diff) > 0 {
		t.Error(diff)
	}
}

func TestUploadOrderReadFail2(t *testing.T) {
	c, invocations, _ := s3testing.NewUploadLoggingClient([]string{"UploadPart"})
	mgr := New(c, func(o *Options) {
		o.Concurrency = 1
	})
	_, err := mgr.UploadObject(context.Background(), &UploadObjectInput{
		Bucket: aws.String("Bucket"),
		Key:    aws.String("Key"),
		Body:   &failreader{failBytes: 16*1024*1024 + 1},
	})
	if err == nil {
		t.Fatalf("expect error to not be nil")
	}

	if e, a := "random failure", err.Error(); !strings.Contains(a, e) {
		t.Errorf("expect %v, got %q", e, a)
	}

	if diff := cmpDiff([]string{"CreateMultipartUpload", "AbortMultipartUpload"}, *invocations); len(diff) > 0 {
		t.Error(diff)
	}
}

type sizedReader struct {
	size int
	cur  int
	err  error
}

func (s *sizedReader) Read(p []byte) (n int, err error) {
	if s.cur >= s.size {
		if s.err == nil {
			s.err = io.EOF
		}
		return 0, s.err
	}

	n = len(p)
	s.cur += len(p)
	if s.cur > s.size {
		n -= s.cur - s.size
	}

	return n, err
}

func TestUploadOrderMultiBufferedReader(t *testing.T) {
	c, invocations, params := s3testing.NewUploadLoggingClient(nil)
	mgr := New(c)
	_, err := mgr.UploadObject(context.Background(), &UploadObjectInput{
		Bucket: aws.String("Bucket"),
		Key:    aws.String("Key"),
		Body:   &sizedReader{size: 1024 * 1024 * 21},
	})
	if err != nil {
		t.Errorf("expect no error, got %v", err)
	}

	if diff := cmpDiff([]string{"CreateMultipartUpload", "UploadPart", "UploadPart",
		"UploadPart", "CompleteMultipartUpload"}, *invocations); len(diff) > 0 {
		t.Error(diff)
	}

	// Part lengths
	var parts []int64
	for i := 1; i <= 3; i++ {
		parts = append(parts, getReaderLength((*params)[i].(*s3.UploadPartInput).Body))
	}
	slices.Sort(parts)

	if diff := cmpDiff([]int64{1024 * 1024 * 5, 1024 * 1024 * 8, 1024 * 1024 * 8}, parts); len(diff) > 0 {
		t.Error(diff)
	}
}

func TestUploadOrderMultiBufferedReaderWithSinglePartSizeThreshold(t *testing.T) {
	c, invocations, params := s3testing.NewUploadLoggingClient(nil)
	mgr := New(c, func(o *Options) {
		o.MultipartUploadThreshold = defaultPartSizeBytes
	})
	_, err := mgr.UploadObject(context.Background(), &UploadObjectInput{
		Bucket: aws.String("Bucket"),
		Key:    aws.String("Key"),
		Body:   &sizedReader{size: defaultPartSizeBytes},
	})
	if err != nil {
		t.Errorf("expect no error, got %v", err)
	}

	if diff := cmpDiff([]string{"CreateMultipartUpload", "UploadPart", "CompleteMultipartUpload"},
		*invocations); len(diff) > 0 {
		t.Error(diff)
	}

	// Part lengths
	parts := []int64{getReaderLength((*params)[1].(*s3.UploadPartInput).Body)}

	if diff := cmpDiff([]int64{1024 * 1024 * 8}, parts); len(diff) > 0 {
		t.Error(diff)
	}
}

func TestUploadOrderMultiBufferedReaderJustExceedMPUThreshold(t *testing.T) {
	c, invocations, params := s3testing.NewUploadLoggingClient(nil)
	mgr := New(c)
	_, err := mgr.UploadObject(context.Background(), &UploadObjectInput{
		Bucket: aws.String("Bucket"),
		Key:    aws.String("Key"),
		Body:   &sizedReader{size: defaultMultipartUploadThreshold + 1},
	})
	if err != nil {
		t.Errorf("expect no error, got %v", err)
	}

	if diff := cmpDiff([]string{"CreateMultipartUpload", "UploadPart", "UploadPart", "UploadPart",
		"CompleteMultipartUpload"}, *invocations); len(diff) > 0 {
		t.Error(diff)
	}

	// Part lengths
	var parts []int64
	for i := 1; i < 4; i++ {
		parts = append(parts, getReaderLength((*params)[i].(*s3.UploadPartInput).Body))
	}
	slices.Sort(parts)

	if diff := cmpDiff([]int64{1, 1024 * 1024 * 8, 1024 * 1024 * 8}, parts); len(diff) > 0 {
		t.Error(diff)
	}
}

func TestUploadOrderMultiBufferedReaderPartial(t *testing.T) {
	c, invocations, params := s3testing.NewUploadLoggingClient(nil)
	mgr := New(c)
	_, err := mgr.UploadObject(context.Background(), &UploadObjectInput{
		Bucket: aws.String("Bucket"),
		Key:    aws.String("Key"),
		Body:   &sizedReader{size: 1024 * 1024 * 21, err: io.EOF},
	})
	if err != nil {
		t.Errorf("expect no error, got %v", err)
	}

	if diff := cmpDiff([]string{"CreateMultipartUpload", "UploadPart", "UploadPart",
		"UploadPart", "CompleteMultipartUpload"}, *invocations); len(diff) > 0 {
		t.Error(diff)
	}

	// Part lengths
	var parts []int64
	for i := 1; i <= 3; i++ {
		parts = append(parts, getReaderLength((*params)[i].(*s3.UploadPartInput).Body))
	}
	slices.Sort(parts)

	if diff := cmpDiff([]int64{1024 * 1024 * 5, 1024 * 1024 * 8, 1024 * 1024 * 8}, parts); len(diff) > 0 {
		t.Error(diff)
	}
}

// TestUploadOrderMultiBufferedReaderEOF tests the edge case where the
// file size is the same as part size.
func TestUploadOrderMultiBufferedReaderEOF(t *testing.T) {
	c, invocations, params := s3testing.NewUploadLoggingClient(nil)
	mgr := New(c)
	_, err := mgr.UploadObject(context.Background(), &UploadObjectInput{
		Bucket: aws.String("Bucket"),
		Key:    aws.String("Key"),
		Body:   &sizedReader{size: 1024 * 1024 * 16, err: io.EOF},
	})

	if err != nil {
		t.Errorf("expect no error, got %v", err)
	}

	if diff := cmpDiff([]string{"CreateMultipartUpload", "UploadPart", "UploadPart", "CompleteMultipartUpload"}, *invocations); len(diff) > 0 {
		t.Error(diff)
	}

	// Part lengths
	var parts []int64
	for i := 1; i <= 2; i++ {
		parts = append(parts, getReaderLength((*params)[i].(*s3.UploadPartInput).Body))
	}
	slices.Sort(parts)

	if diff := cmpDiff([]int64{1024 * 1024 * 8, 1024 * 1024 * 8}, parts); len(diff) > 0 {
		t.Error(diff)
	}
}

func TestUploadOrderSingleBufferedReader(t *testing.T) {
	c, invocations, _ := s3testing.NewUploadLoggingClient(nil)
	mgr := New(c)
	resp, err := mgr.UploadObject(context.Background(), &UploadObjectInput{
		Bucket: aws.String("Bucket"),
		Key:    aws.String("Key"),
		Body:   &sizedReader{size: 1024 * 1024 * 2},
	})

	if err != nil {
		t.Errorf("expect no error, got %v", err)
	}

	if diff := cmpDiff([]string{"PutObject"}, *invocations); len(diff) > 0 {
		t.Error(diff)
	}

	if len(aws.ToString(resp.UploadID)) > 0 {
		t.Errorf("expect no value, got %q", aws.ToString(resp.UploadID))
	}
}

func TestUploadZeroLenObject(t *testing.T) {
	c, invocations, _ := s3testing.NewUploadLoggingClient(nil)

	mgr := New(c)
	resp, err := mgr.UploadObject(context.Background(), &UploadObjectInput{
		Bucket: aws.String("Bucket"),
		Key:    aws.String("Key"),
		Body:   strings.NewReader(""),
	})

	if err != nil {
		t.Errorf("expect no error but received %v", err)
	}
	if diff := cmpDiff([]string{"PutObject"}, *invocations); len(diff) > 0 {
		t.Errorf("expect request to have been made, but was not, %v", diff)
	}

	if len(aws.ToString(resp.UploadID)) > 0 {
		t.Errorf("expect empty string, but received %q", aws.ToString(resp.UploadID))
	}
}

func TestProgressListener_SingleUpload_SeekableBody(t *testing.T) {
	c, _, _ := s3testing.NewUploadLoggingClient(nil)

	listener := &mockListener{}

	mgr := New(c, func(options *Options) {
		options.ObjectProgressListeners.Register(listener)
	})

	body := "foobarbaz"
	in := &UploadObjectInput{
		Bucket: aws.String("Bucket"),
		Key:    aws.String("Key"),
		Body:   strings.NewReader(body),
	}
	out, err := mgr.UploadObject(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}

	objectSize := int64(len(body))
	listener.expectComplete(t, in, out)
	listener.expectStartTotalBytes(t, objectSize)
	listener.expectCompleteTotalBytes(t, objectSize)
	listener.expectByteTransfers(t, objectSize)
}

func TestProgressListener_SingleUpload_UnseekableBody(t *testing.T) {
	c, _, _ := s3testing.NewUploadLoggingClient(nil)

	listener := &mockListener{}

	mgr := New(c, func(options *Options) {
		options.ObjectProgressListeners.Register(listener)
	})

	body := "foobarbaz"
	in := &UploadObjectInput{
		Bucket: aws.String("Bucket"),
		Key:    aws.String("Key"),
		Body:   bytes.NewBuffer([]byte(body)),
	}
	out, err := mgr.UploadObject(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}

	objectSize := int64(len(body))
	listener.expectComplete(t, in, out)
	listener.expectStartTotalBytes(t, objectSize)
	listener.expectCompleteTotalBytes(t, objectSize)
	listener.expectByteTransfers(t, objectSize)
}

func TestProgressListener_MultiUpload(t *testing.T) {
	c, _, _ := s3testing.NewUploadLoggingClient(nil)

	listener := &mockListener{}

	mgr := New(c, func(options *Options) {
		options.ObjectProgressListeners.Register(listener)
		options.Concurrency = 1
	})

	in := &UploadObjectInput{
		Bucket: aws.String("Bucket"),
		Key:    aws.String("Key"),
		Body:   bytes.NewReader(buf40MB),
	}
	out, err := mgr.UploadObject(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}

	objectSize := int64(len(buf40MB))
	listener.expectComplete(t, in, out)
	listener.expectStartTotalBytes(t, objectSize)
	listener.expectCompleteTotalBytes(t, objectSize)

	// 40MB / 8 (default part size) = 5 expected events
	// we keep the input size a multiple of the part size so the intermediate
	// byte counts are predictable
	const eightMB = 1024 * 1024 * 8
	listener.expectByteTransfers(t,
		eightMB,
		eightMB*2,
		eightMB*3,
		eightMB*4,
		eightMB*5)
}

func TestProgressListener_MultiUploadFailAtComplete(t *testing.T) {
	ctx := &awstesting.FakeContext{DoneCh: make(chan struct{})}
	ctx.Error = fmt.Errorf("context canceled error which shouldn't be returned finally")
	c, _, _ := s3testing.NewUploadLoggingClient(nil)
	c.CompleteMultipartUploadFn = func(context.Context, *s3testing.TransferManagerLoggingClient, *s3.CompleteMultipartUploadInput) (*s3.CompleteMultipartUploadOutput, error) {
		close(ctx.DoneCh)
		return &s3.CompleteMultipartUploadOutput{}, fmt.Errorf("complete mpu error due to context canceled")
	}

	listener := &mockListener{}

	mgr := New(c, func(options *Options) {
		options.ObjectProgressListeners.Register(listener)
		options.Concurrency = 1
		options.FailTimeout = 5 * time.Second
	})

	in := &UploadObjectInput{
		Bucket: aws.String("Bucket"),
		Key:    aws.String("Key"),
		Body:   bytes.NewReader(buf40MB),
	}
	_, err := mgr.UploadObject(context.Background(), in)
	if err == nil {
		t.Fatal("expect error but received none")
	}

	objectSize := int64(len(buf40MB))
	listener.expectStartTotalBytes(t, objectSize)
	listener.expectFailed(t, in, err.(*multipartUploadError).err)

	// 40MB / 8 (default part size) = 5 expected events
	// we keep the input size a multiple of the part size so the intermediate
	// byte counts are predictable
	const eightMB = 1024 * 1024 * 8
	listener.expectByteTransfers(t,
		eightMB,
		eightMB*2,
		eightMB*3,
		eightMB*4,
		eightMB*5)
}

type testIncompleteReader struct {
	Size int64
	read int64
}

func (r *testIncompleteReader) Read(p []byte) (n int, err error) {
	r.read += int64(len(p))
	if r.read >= r.Size {
		return int(r.read - r.Size), io.ErrUnexpectedEOF
	}
	return len(p), nil
}

func TestUploadUnexpectedEOF(t *testing.T) {
	c, invocations, _ := s3testing.NewUploadLoggingClient(nil)
	mgr := New(c, func(o *Options) {
		o.Concurrency = 1
	})
	_, err := mgr.UploadObject(context.Background(), &UploadObjectInput{
		Bucket: aws.String("Bucket"),
		Key:    aws.String("Key"),
		Body: &testIncompleteReader{
			Size: defaultMultipartUploadThreshold + 1,
		},
	})
	if err == nil {
		t.Error("expect error, got nil")
	}

	// Ensure upload started.
	if e, a := "CreateMultipartUpload", (*invocations)[0]; e != a {
		t.Errorf("expect %q, got %q", e, a)
	}

	// Part may or may not be sent because of timing of sending parts and
	// reading next part in upload manager. Just check for the last abort.
	if e, a := "AbortMultipartUpload", (*invocations)[len(*invocations)-1]; e != a {
		t.Errorf("expect %q, got %q", e, a)
	}
}

func TestSSE(t *testing.T) {
	c, _, _ := s3testing.NewUploadLoggingClient(nil)
	c.UploadPartFn = func(ctx context.Context, u *s3testing.TransferManagerLoggingClient, params *s3.UploadPartInput) (*s3.UploadPartOutput, error) {
		if params.SSECustomerAlgorithm == nil {
			t.Fatal("SSECustomerAlgoritm should not be nil")
		}
		if params.SSECustomerKey == nil {
			t.Fatal("SSECustomerKey should not be nil")
		}
		return &s3.UploadPartOutput{ETag: aws.String(fmt.Sprintf("ETAG%d", u.PartNum))}, nil
	}

	mgr := New(c, func(o *Options) {
		o.Concurrency = 5
	})

	_, err := mgr.UploadObject(context.Background(), &UploadObjectInput{
		Bucket:               aws.String("Bucket"),
		Key:                  aws.String("Key"),
		SSECustomerAlgorithm: aws.String("AES256"),
		SSECustomerKey:       aws.String("foo"),
		Body:                 bytes.NewBuffer(make([]byte, 1024*1024*10)),
	})

	if err != nil {
		t.Fatal("Expected no error, but received" + err.Error())
	}
}

func TestUploadWithContextCanceled(t *testing.T) {
	c := s3.New(s3.Options{
		UsePathStyle: true,
		Region:       "mock-region",
	})
	u := New(c)

	ctx := &awstesting.FakeContext{DoneCh: make(chan struct{})}
	ctx.Error = fmt.Errorf("context canceled")
	close(ctx.DoneCh)

	_, err := u.UploadObject(ctx, &UploadObjectInput{
		Bucket: aws.String("Bucket"),
		Key:    aws.String("Key"),
		Body:   bytes.NewReader(make([]byte, 0)),
	})
	if err == nil {
		t.Fatalf("expect error, got nil")
	}

	if e, a := "canceled", err.Error(); !strings.Contains(a, e) {
		t.Errorf("expected error message to contain %q, but did not %q", e, a)
	}
}

func TestUploadWithContextCanceledWhenUploadPart(t *testing.T) {
	ctx := &awstesting.FakeContext{DoneCh: make(chan struct{})}
	ctx.Error = fmt.Errorf("error that should not occur in output")
	c, invocations, _ := s3testing.NewUploadLoggingClient(nil)
	var index atomic.Int64
	var once sync.Once
	c.UploadPartFn = func(context.Context, *s3testing.TransferManagerLoggingClient, *s3.UploadPartInput) (out *s3.UploadPartOutput, err error) {
		if i := index.Load(); i > 0 {
			once.Do(func() {
				close(ctx.DoneCh)
				out = &s3.UploadPartOutput{}
				err = fmt.Errorf("upload part error due to context canceled")
			})
		}
		out = &s3.UploadPartOutput{}
		index.Add(1)
		return
	}
	u := New(c, func(o *Options) {
		o.FailTimeout = 5 * time.Second
	})

	_, err := u.UploadObject(ctx, &UploadObjectInput{
		Bucket: aws.String("Bucket"),
		Key:    aws.String("Key"),
		Body:   bytes.NewReader(make([]byte, 24*1024*1024)),
	})
	if err == nil {
		t.Fatalf("expect error, got nil")
	}
	if e, a := "upload part error due to context canceled", err.Error(); !strings.Contains(a, e) {
		t.Errorf("expected %q to be within %q", e, a)
	}
	if e, a := "error that should not occur in output", err.Error(); strings.Contains(a, e) {
		t.Errorf("expect %q to not be within %q", e, a)
	}

	withTwo := []string{"CreateMultipartUpload", "UploadPart", "UploadPart", "AbortMultipartUpload"}
	// third chunk might reach s3 client due to concurrency
	withThree := []string{"CreateMultipartUpload", "UploadPart", "UploadPart", "UploadPart", "AbortMultipartUpload"}
	if !reflect.DeepEqual(withTwo, *invocations) && !reflect.DeepEqual(withThree, *invocations) {
		t.Errorf("expect either %v or %v, but got %v", withTwo, withThree, *invocations)
	}
}

// TestUploadFirstErrorWins verifies that when an UploadPart error races with a
// context-cancellation read error, the final reported error is always the
// UploadPart error (the root cause), not the secondary read error.
//
// The contextAwareBody forces the producer goroutine to block in readFillBuf
// until the context is canceled, then return the context error. This guarantees
// the producer calls seterr with "read multipart upload data failed" while the
// worker concurrently calls seterr with the UploadPart error. seterr resolves
// the race in favor of the non-cancellation error regardless of ordering.
func TestUploadFirstErrorWins(t *testing.T) {
	ctx := &awstesting.FakeContext{DoneCh: make(chan struct{})}
	ctx.Error = context.Canceled
	c, _, _ := s3testing.NewUploadLoggingClient(nil)
	var index atomic.Int64
	var once sync.Once

	// contextAwareBody returns data for the first two parts, then blocks
	// until the context is canceled — at which point it returns ctx.Error.
	// This forces the producer goroutine through the shouldContinue →
	// "read multipart upload data failed" → seterr path while the worker
	// is concurrently calling seterr with the UploadPart error.
	body := &contextAwareBody{
		ctx:       ctx,
		data:      make([]byte, 24*1024*1024),
		threshold: 16*1024*1024 + 1, // enough for 2 full parts
	}

	c.UploadPartFn = func(context.Context, *s3testing.TransferManagerLoggingClient, *s3.UploadPartInput) (out *s3.UploadPartOutput, err error) {
		if idx := index.Load(); idx > 0 {
			once.Do(func() {
				close(ctx.DoneCh)
				err = fmt.Errorf("primary upload part error")
			})
		}
		out = &s3.UploadPartOutput{}
		index.Add(1)
		return
	}
	u := New(c, func(o *Options) {
		o.FailTimeout = 5 * time.Second
	})

	_, err := u.UploadObject(ctx, &UploadObjectInput{
		Bucket: aws.String("Bucket"),
		Key:    aws.String("Key"),
		Body:   body,
	})
	if err == nil {
		t.Fatal("expect error, got nil")
	}
	if strings.Contains(err.Error(), "read multipart upload data failed") {
		t.Fatalf("secondary cancellation read error leaked into output: %v", err)
	}
	if !strings.Contains(err.Error(), "primary upload part error") {
		t.Fatalf("expected primary error in output, got: %v", err)
	}
}

// contextAwareBody serves data normally until threshold bytes have been read,
// then blocks until the context is canceled and returns the context error.
// This simulates a network body that fails when the request context is canceled.
type contextAwareBody struct {
	ctx       *awstesting.FakeContext
	data      []byte
	offset    int
	threshold int
}

func (r *contextAwareBody) Read(p []byte) (int, error) {
	if r.offset >= r.threshold {
		<-r.ctx.DoneCh
		return 0, r.ctx.Error
	}
	remaining := r.threshold - r.offset
	n := len(p)
	if n > remaining {
		n = remaining
	}
	copy(p[:n], r.data[r.offset:r.offset+n])
	r.offset += n
	return n, nil
}

func TestUploadWithContextCanceledWhenComplete(t *testing.T) {
	ctx := &awstesting.FakeContext{DoneCh: make(chan struct{})}
	ctx.Error = fmt.Errorf("context canceled error which shouldn't be returned finally")
	c, invocations, _ := s3testing.NewUploadLoggingClient(nil)
	c.CompleteMultipartUploadFn = func(context.Context, *s3testing.TransferManagerLoggingClient, *s3.CompleteMultipartUploadInput) (*s3.CompleteMultipartUploadOutput, error) {
		close(ctx.DoneCh)
		return &s3.CompleteMultipartUploadOutput{}, fmt.Errorf("complete mpu error due to context canceled")
	}
	u := New(c, func(o *Options) {
		o.FailTimeout = 5 * time.Second
	})

	_, err := u.UploadObject(ctx, &UploadObjectInput{
		Bucket: aws.String("Bucket"),
		Key:    aws.String("Key"),
		Body:   bytes.NewReader(make([]byte, 16*1024*1024)),
	})
	if err == nil {
		t.Fatalf("expect error, got nil")
	}
	if e, a := "complete mpu error due to context canceled", err.Error(); !strings.Contains(a, e) {
		t.Errorf("expected error message to contain %q, but did not %q", e, a)
	} else if noe := "context canceled error which shouldn't be returned finally"; strings.Contains(a, noe) {
		t.Errorf("expect %q to not be within %q", noe, a)
	}

	if diff := cmpDiff([]string{"CreateMultipartUpload", "UploadPart", "UploadPart", "CompleteMultipartUpload", "AbortMultipartUpload"}, *invocations); len(diff) > 0 {
		t.Error(diff)
	}
}

func TestUploadRetry(t *testing.T) {
	const part, retries = 3, 10
	testFile, testFileCleanup, err := createTempFile(t, defaultPartSizeBytes*part)
	if err != nil {
		t.Fatalf("failed to create test file, %v", err)
	}
	defer testFileCleanup(t)

	cases := map[string]struct {
		Body io.Reader
	}{
		"bytes.Buffer": {
			Body: bytes.NewBuffer(make([]byte, defaultPartSizeBytes*part)),
		},
		"bytes.Reader": {
			Body: bytes.NewReader(make([]byte, defaultPartSizeBytes*part)),
		},
		"os.File": {
			Body: testFile,
		},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			restoreSleep := sdk.TestingUseNopSleep()
			defer restoreSleep()

			failsLeft := make([]int, part)
			for i := range failsLeft {
				failsLeft[i] = retries
			}
			client := s3.New(s3.Options{
				Region:       "us-west-2",
				UsePathStyle: true,
				HTTPClient: &retryHTTPClient{
					failsLeft: failsLeft,
				},
				Retryer: retry.NewStandard(func(o *retry.StandardOptions) {
					o.MaxAttempts = retries + 1
				}),
			})

			uploader := New(client)
			_, err := uploader.UploadObject(context.Background(), &UploadObjectInput{
				Bucket: aws.String("bucket"),
				Key:    aws.String("key"),
				Body:   c.Body,
			})

			if err != nil {
				t.Fatalf("expect no error, got %v", err)
			}
		})
	}
}

type retryHTTPClient struct {
	failsLeft []int
}

func (c *retryHTTPClient) Do(r *http.Request) (*http.Response, error) {
	_, hasUploads := r.URL.Query()["uploads"]
	switch {
	case r.Method == "POST" && hasUploads:
		// CreateMultipartUpload req
		return &http.Response{
			StatusCode: 200,
			Header:     http.Header{"Content-Length": {strconv.Itoa(len(createUploadResp))}},
			Body:       io.NopCloser(bytes.NewReader([]byte(createUploadResp))),
		}, nil
	case r.Method == "PUT":
		defer func() {
			if err := r.Body.Close(); err != nil {
				log.Printf("failed to close request body: %q", err)
			}
		}()
		partStr := r.URL.Query().Get("partNumber")
		part, err := strconv.ParseInt(partStr, 10, 64)
		if err != nil {
			return &http.Response{StatusCode: 400, Status: "BadRequest"}, fmt.Errorf("unable to parse partNumber, %q, %v", partStr, err)
		}
		if part <= 0 || part > int64(len(c.failsLeft)) {
			return &http.Response{StatusCode: 400, Status: "BadRequest"}, fmt.Errorf("invalid partNumber %v", part)
		}

		n, _ := io.Copy(io.Discard, r.Body)
		if c.failsLeft[part-1] == 0 {
			if e, a := r.ContentLength, n; e != a {
				errBody := fmt.Sprintf("content length mismatch, expect %d, got %d", e, a)
				return &http.Response{
					StatusCode: 400,
					Status:     "InternalException",
					Header:     http.Header{"Content-Length": {strconv.Itoa(len(errBody))}},
					Body:       io.NopCloser(strings.NewReader(errBody)),
				}, nil
			}
			return &http.Response{
				StatusCode: 200,
				Header:     http.Header{"Content-Length": []string{strconv.Itoa(len(uploadPartResp))}},
				Body:       io.NopCloser(bytes.NewReader([]byte(uploadPartResp))),
			}, nil
		}
		c.failsLeft[part-1]--
		errBody := fmt.Sprintf("mock error, partNumber %s", partStr)
		return &http.Response{
			StatusCode: 500,
			Status:     "InternalException",
			Header:     http.Header{"Content-Length": {strconv.Itoa(len(errBody))}},
			Body:       io.NopCloser(strings.NewReader(errBody)),
		}, nil
	case r.Method == "POST":
		// CompleteMultipartUpload req
		return &http.Response{
			StatusCode: 200,
			Header:     http.Header{"Content-Length": []string{strconv.Itoa(len(completeUploadResp))}},
			Body:       io.NopCloser(bytes.NewReader([]byte(completeUploadResp))),
		}, nil
	case r.Method == "DELETE":
		return &http.Response{
			StatusCode: 200,
			Header:     http.Header{"Content-Length": []string{strconv.Itoa(len(abortUploadResp))}},
			Body:       io.NopCloser(bytes.NewReader([]byte(abortUploadResp))),
		}, nil
	}
	return &http.Response{StatusCode: 400, Status: "BadRequest"}, fmt.Errorf("invalid request %v %v", r.Method, r.URL)
}

func createTempFile(t *testing.T, size int64) (*os.File, func(*testing.T), error) {
	file, err := os.CreateTemp(os.TempDir(), aws.SDKName+t.Name())
	if err != nil {
		return nil, nil, err
	}
	filename := file.Name()
	if err := file.Truncate(size); err != nil {
		return nil, nil, err
	}

	return file,
		func(t *testing.T) {
			if err := file.Close(); err != nil {
				t.Errorf("failed to close temp file, %s, %v", filename, err)
			}
			if err := os.Remove(filename); err != nil {
				t.Errorf("failed to remove temp file, %s, %v", filename, err)
			}
		},
		nil
}

const createUploadResp = `<CreateMultipartUploadResponse>
  <Bucket>bucket</Bucket>
  <Key>key</Key>
  <UploadId>abc123</UploadId>
</CreateMultipartUploadResponse>`

const uploadPartResp = `<UploadPartResponse>
  <ETag>key</ETag>
</UploadPartResponse>`

const completeUploadResp = `<CompleteMultipartUploadResponse>
  <Bucket>bucket</Bucket>
  <Key>key</Key>
  <ETag>key</ETag>
  <Location>https://bucket.us-west-2.amazonaws.com/key</Location>
  <UploadId>abc123</UploadId>
</CompleteMultipartUploadResponse>`

const abortUploadResp = `<AbortMultipartUploadResponse></AbortMultipartUploadResponse>`

func cmpDiff(e, a any) string {
	if !reflect.DeepEqual(e, a) {
		return fmt.Sprintf("%v != %v", e, a)
	}
	return ""
}
