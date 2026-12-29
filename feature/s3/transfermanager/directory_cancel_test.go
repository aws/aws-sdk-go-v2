package transfermanager

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	s3testing "github.com/aws/aws-sdk-go-v2/feature/s3/transfermanager/internal/testing"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	s3types "github.com/aws/aws-sdk-go-v2/service/s3/types"
)

var errSmallTransfer = errors.New("small transfer failed")

// blockingClient fails the transfer of "small" once the transfer of "large" is
// in flight, and holds the latter open until its context is canceled.
type blockingClient struct {
	*s3testing.TransferManagerLoggingClient

	inFlight chan struct{}
	canceled atomic.Bool
}

func (c *blockingClient) block(ctx context.Context) error {
	select {
	case c.inFlight <- struct{}{}:
	default:
	}

	select {
	case <-ctx.Done():
		c.canceled.Store(true)
		return ctx.Err()
	case <-time.After(5 * time.Second):
		return nil
	}
}

func (c *blockingClient) fail() error {
	<-c.inFlight
	// another part of the blocked transfer may already have refilled the
	// channel, so do not wait for room
	select {
	case c.inFlight <- struct{}{}:
	default:
	}
	return errSmallTransfer
}

func (c *blockingClient) PutObject(ctx context.Context, in *s3.PutObjectInput, optFns ...func(*s3.Options)) (*s3.PutObjectOutput, error) {
	if aws.ToString(in.Key) == "small" {
		return nil, c.fail()
	}
	if err := c.block(ctx); err != nil {
		return nil, err
	}

	return c.TransferManagerLoggingClient.PutObject(ctx, in, optFns...)
}

func (c *blockingClient) UploadPart(ctx context.Context, in *s3.UploadPartInput, optFns ...func(*s3.Options)) (*s3.UploadPartOutput, error) {
	if err := c.block(ctx); err != nil {
		return nil, err
	}

	return c.TransferManagerLoggingClient.UploadPart(ctx, in, optFns...)
}

func (c *blockingClient) GetObject(ctx context.Context, in *s3.GetObjectInput, optFns ...func(*s3.Options)) (*s3.GetObjectOutput, error) {
	if aws.ToString(in.Key) == "small" {
		return nil, c.fail()
	}
	if err := c.block(ctx); err != nil {
		return nil, err
	}

	return &s3.GetObjectOutput{
		Body:          io.NopCloser(strings.NewReader("x")),
		ContentLength: aws.Int64(1),
		PartsCount:    aws.Int32(1),
	}, nil
}

// countingPolicy terminates on any failure and counts the failures it is given.
type countingPolicy struct {
	calls atomic.Int64
}

func (p *countingPolicy) OnUploadFailed(_ *UploadDirectoryInput, _ *UploadObjectInput, err error) error {
	p.calls.Add(1)
	return err
}

func (p *countingPolicy) OnDownloadFailed(_ *DownloadDirectoryInput, _ *GetObjectInput, err error) error {
	p.calls.Add(1)
	return err
}

func TestUploadDirectoryCancelsOngoingUploadsOnFailure(t *testing.T) {
	cases := map[string]struct {
		largeSize   int
		expectCalls []string
	}{
		"single part": {
			largeSize: 1,
		},
		"multipart": {
			largeSize:   20,
			expectCalls: []string{"CreateMultipartUpload", "AbortMultipartUpload"},
		},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			for file, size := range map[string]int{"large": c.largeSize, "small": 1} {
				if err := os.WriteFile(filepath.Join(dir, file), make([]byte, size), 0o600); err != nil {
					t.Fatal(err)
				}
			}

			logging, calls, _ := s3testing.NewUploadLoggingClient(nil)
			client := &blockingClient{TransferManagerLoggingClient: logging, inFlight: make(chan struct{}, 1)}
			listener := &mockListener{}
			mgr := New(client, func(o *Options) {
				o.PartSizeBytes = 10
				o.MultipartUploadThreshold = 10
				o.ObjectProgressListeners.Register(listener)
			})

			var policy countingPolicy
			_, err := mgr.UploadDirectory(context.Background(), &UploadDirectoryInput{
				Bucket:        aws.String("bucket"),
				Source:        aws.String(dir),
				FailurePolicy: &policy,
			})
			if err == nil || !strings.Contains(err.Error(), errSmallTransfer.Error()) {
				t.Errorf("expect error %v, got %v", errSmallTransfer, err)
			}
			if !client.canceled.Load() {
				t.Error("expect ongoing upload to be canceled")
			}
			if n := policy.calls.Load(); n != 1 {
				t.Errorf("expect policy to be called once, got %d", n)
			}
			if !slices.Equal(c.expectCalls, *calls) {
				t.Errorf("expect calls %v, got %v", c.expectCalls, *calls)
			}

			var largeFailed []*ObjectTransferFailedEvent
			for _, event := range listener.failed {
				if in, ok := event.Input.(*UploadObjectInput); ok && aws.ToString(in.Key) == "large" {
					largeFailed = append(largeFailed, event)
				}
			}
			if len(largeFailed) != 1 {
				t.Fatalf("expect one failed event for the canceled upload, got %d", len(largeFailed))
			}
			if err := largeFailed[0].Error; !errors.Is(err, context.Canceled) {
				t.Errorf("expect failed event error %v, got %v", context.Canceled, err)
			}
		})
	}
}

func TestDownloadDirectoryCancelsOngoingDownloadsOnFailure(t *testing.T) {
	logging, _, _, _, _, _ := s3testing.NewDownloadClient()
	logging.ListObjectsData = [][]s3types.Object{{
		{Key: aws.String("large")},
		{Key: aws.String("small")},
	}}
	client := &blockingClient{TransferManagerLoggingClient: logging, inFlight: make(chan struct{}, 1)}
	dir := t.TempDir()
	listener := &mockListener{}
	mgr := New(client, func(o *Options) {
		o.ObjectProgressListeners.Register(listener)
	})

	var policy countingPolicy
	_, err := mgr.DownloadDirectory(context.Background(), &DownloadDirectoryInput{
		Bucket:        aws.String("bucket"),
		Destination:   aws.String(dir),
		FailurePolicy: &policy,
	})
	if err == nil || !strings.Contains(err.Error(), errSmallTransfer.Error()) {
		t.Errorf("expect error %v, got %v", errSmallTransfer, err)
	}
	if !client.canceled.Load() {
		t.Error("expect ongoing download to be canceled")
	}
	if n := policy.calls.Load(); n != 1 {
		t.Errorf("expect policy to be called once, got %d", n)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Errorf("expect no files, got %v", entries)
	}

	// the canceled download fails on its first request, before the object
	// emitter has its input, so match the event by its error
	var canceledFailed []*ObjectTransferFailedEvent
	for _, event := range listener.failed {
		if errors.Is(event.Error, context.Canceled) {
			canceledFailed = append(canceledFailed, event)
		}
	}
	if len(canceledFailed) != 1 {
		t.Errorf("expect one failed event for the canceled download, got %d", len(canceledFailed))
	}
	if n := len(listener.failed); n != 2 {
		t.Errorf("expect failed events for both downloads, got %d", n)
	}
}
