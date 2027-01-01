package transfermanager

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/aws/aws-sdk-go-v2/internal/awstesting"

	"github.com/aws/aws-sdk-go-v2/aws"
	s3testing "github.com/aws/aws-sdk-go-v2/feature/s3/transfermanager/internal/testing"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type filenameFilter struct {
	keyword string
}

func (ff *filenameFilter) FilterFile(path string) bool {
	if strings.Contains(filepath.Base(path), ff.keyword) {
		return false
	}
	return true
}

type keynameCallback struct {
	keyword string
}

func (kc *keynameCallback) UpdateRequest(in *UploadObjectInput) {
	if k := aws.ToString(in.Key); k == kc.keyword {
		*in.Key = k + "/gotyou"
	}
}

func TestUploadDirectory(t *testing.T) {
	_, filename, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(filename), "testdata")

	cases := map[string]struct {
		source               string
		followSymLinks       bool
		recursive            bool
		keyPrefix            string
		filter               FileFilter
		callback             PutRequestCallback
		failurePolicy        UploadDirectoryFailurePolicy
		putobjectFunc        func(*s3testing.TransferManagerLoggingClient, *s3.PutObjectInput) (*s3.PutObjectOutput, error)
		preprocessFunc       func(string) (func() error, error)
		expectKeys           []string
		expectErr            string
		expectFilesUploaded  int64
		expectFilesFailed    int64
		listenerValidationFn func(*testing.T, *mockDirectoryListener, any, any, error)
	}{
		"single file recursively": {
			source:              filepath.Join(root, "single-file-dir"),
			recursive:           true,
			expectKeys:          []string{"foo"},
			expectFilesUploaded: 1,
			listenerValidationFn: func(t *testing.T, l *mockDirectoryListener, in, out any, err error) {
				l.expectStart(t, in)
				l.expectComplete(t, in, out, 1)
			},
		},
		"multi file at root recursively": {
			source:              filepath.Join(root, "multi-file-at-root"),
			recursive:           true,
			expectKeys:          []string{"foo", "bar", "baz"},
			expectFilesUploaded: 3,
			listenerValidationFn: func(t *testing.T, l *mockDirectoryListener, in, out any, err error) {
				l.expectStart(t, in)
				l.expectComplete(t, in, out, 3)
			},
		},
		"multi file with subdir recursively": {
			source:              filepath.Join(root, "multi-file-with-subdir"),
			recursive:           true,
			expectKeys:          []string{"foo", "bar", "zoo/baz", "zoo/oii/yee"},
			expectFilesUploaded: 4,
			listenerValidationFn: func(t *testing.T, l *mockDirectoryListener, in, out any, err error) {
				l.expectStart(t, in)
				l.expectComplete(t, in, out, 4)
			},
		},
		"multi file with subdir non-recursively": {
			source:              filepath.Join(root, "multi-file-with-subdir"),
			expectKeys:          []string{"foo", "bar"},
			expectFilesUploaded: 2,
			listenerValidationFn: func(t *testing.T, l *mockDirectoryListener, in, out any, err error) {
				l.expectStart(t, in)
				l.expectComplete(t, in, out, 2)
			},
		},
		"multi file with subdir and filter recursively": {
			source:              filepath.Join(root, "multi-file-with-subdir"),
			recursive:           true,
			filter:              &filenameFilter{"ar"},
			expectKeys:          []string{"foo", "zoo/baz", "zoo/oii/yee"},
			expectFilesUploaded: 3,
			listenerValidationFn: func(t *testing.T, l *mockDirectoryListener, in, out any, err error) {
				l.expectStart(t, in)
				l.expectComplete(t, in, out, 3)
			},
		},
		"folder with single file and symlink recursively": {
			source:         filepath.Join(root, "single-file-dir"),
			followSymLinks: true,
			recursive:      true,
			preprocessFunc: func(root string) (func() error, error) {
				symlinkPath := filepath.Join(root, "single-file-dir", "symFoo")
				postprocessFunc := func() error {
					os.Remove(symlinkPath)
					return nil
				}
				if err := os.Symlink(filepath.Join(root, "dstFile1"), symlinkPath); err != nil {
					return postprocessFunc, err
				}
				return postprocessFunc, nil
			},
			expectKeys:          []string{"symFoo", "foo"},
			expectFilesUploaded: 2,
			listenerValidationFn: func(t *testing.T, l *mockDirectoryListener, in, out any, err error) {
				l.expectStart(t, in)
				l.expectComplete(t, in, out, 2)
			},
		},
		"folder containing both file and symlink": {
			source:         filepath.Join(root, "multi-file-contain-symlink"),
			followSymLinks: true,
			recursive:      true,
			preprocessFunc: func(root string) (func() error, error) {
				symlinkPath := filepath.Join(root, "multi-file-contain-symlink", "to", "the", "symFoo")
				postprocessFunc := func() error {
					os.Remove(symlinkPath)
					return nil
				}
				if err := os.Symlink(filepath.Join(root, "dstFile1"), symlinkPath); err != nil {
					return postprocessFunc, err
				}
				return postprocessFunc, nil
			},
			expectKeys:          []string{"foo", "bar", "to/baz", "to/the/symFoo", "to/the/yee"},
			expectFilesUploaded: 5,
			listenerValidationFn: func(t *testing.T, l *mockDirectoryListener, in, out any, err error) {
				l.expectStart(t, in)
				l.expectComplete(t, in, out, 5)
			},
		},
		"folder containing multi symlinks": {
			source:         filepath.Join(root, "multi-file-contain-symlink"),
			followSymLinks: true,
			recursive:      true,
			preprocessFunc: func(root string) (func() error, error) {
				symlinkPath1 := filepath.Join(root, "multi-file-contain-symlink", "to", "the", "symFoo")
				symlinkPath2 := filepath.Join(root, "multi-file-contain-symlink", "to", "the", "symBar")
				symlinkPath3 := filepath.Join(root, "multi-file-contain-symlink", "to", "symZoo") // the relative symlink
				postprocessFunc := func() error {
					// this cleans up all possible symlinks regardless of
					// whether or not it is successfully created
					os.Remove(symlinkPath1)
					os.Remove(symlinkPath2)
					os.Remove(symlinkPath3)
					return nil
				}
				if err := os.Symlink(filepath.Join(root, "dstFile1"), symlinkPath1); err != nil {
					return postprocessFunc, err
				}
				if err := os.Symlink(filepath.Join(root, "dstFile2"), symlinkPath2); err != nil {
					return postprocessFunc, err
				}
				relTarget, err := filepath.Rel(filepath.Dir(symlinkPath3), filepath.Join(root, "dstFile2"))
				if err != nil {
					return postprocessFunc, err
				}
				if err = os.Symlink(relTarget, symlinkPath3); err != nil {
					return postprocessFunc, err
				}
				return postprocessFunc, nil
			},
			expectKeys:          []string{"foo", "bar", "to/baz", "to/the/symFoo", "to/the/symBar", "to/the/yee", "to/symZoo"},
			expectFilesUploaded: 7,
			listenerValidationFn: func(t *testing.T, l *mockDirectoryListener, in, out any, err error) {
				l.expectStart(t, in)
				l.expectComplete(t, in, out, 7)
			},
		},
		"folder containing multi symlinks but not follow": {
			source:    filepath.Join(root, "multi-file-contain-symlink"),
			recursive: true,
			preprocessFunc: func(root string) (func() error, error) {
				symlinkPath1 := filepath.Join(root, "multi-file-contain-symlink", "to", "the", "symFoo")
				symlinkPath2 := filepath.Join(root, "multi-file-contain-symlink", "to", "the", "symBar")
				postprocessFunc := func() error {
					// this cleans up all possible symlinks regardless of
					// whether or not it is successfully created
					os.Remove(symlinkPath1)
					os.Remove(symlinkPath2)
					return nil
				}
				if err := os.Symlink(filepath.Join(root, "dstFile1"), symlinkPath1); err != nil {
					return postprocessFunc, err
				}
				if err := os.Symlink(filepath.Join(root, "dstFile2"), symlinkPath2); err != nil {
					return postprocessFunc, err
				}

				return postprocessFunc, nil
			},
			expectKeys:          []string{"foo", "bar", "to/baz", "to/the/yee"},
			expectFilesUploaded: 4,
			listenerValidationFn: func(t *testing.T, l *mockDirectoryListener, in, out any, err error) {
				l.expectStart(t, in)
				l.expectComplete(t, in, out, 4)
			},
		},
		// Two distinct directory symlinks that point to the same underlying directory
		// must each be traversed and uploaded as separate S3 key subtrees.
		// Regression test for the edge case raised during review of #3439.
		"two symlinks referring to the same directory are each uploaded": {
			source:         filepath.Join(root, "multi-file-contain-symlink"),
			followSymLinks: true,
			recursive:      true,
			preprocessFunc: func(root string) (func() error, error) {
				symlinkPath1 := filepath.Join(root, "multi-file-contain-symlink", "to", "the", "symlinkDirA")
				symlinkPath2 := filepath.Join(root, "multi-file-contain-symlink", "to", "the", "symlinkDirB")
				postprocessFunc := func() error {
					os.Remove(symlinkPath1)
					os.Remove(symlinkPath2)
					return nil
				}
				// Both symlinks point to the exact same directory (dstDir1 contains one file: foo)
				if err := os.Symlink(filepath.Join(root, "dstDir1"), symlinkPath1); err != nil {
					return postprocessFunc, err
				}
				if err := os.Symlink(filepath.Join(root, "dstDir1"), symlinkPath2); err != nil {
					return postprocessFunc, err
				}
				return postprocessFunc, nil
			},
			// dstDir1 contains one file (foo), so each directory symlink contributes one key:
			//   to/the/symlinkDirA/foo  and  to/the/symlinkDirB/foo
			// plus the original 4 files in multi-file-contain-symlink = 6 total
			expectKeys:          []string{"foo", "bar", "to/baz", "to/the/yee", "to/the/symlinkDirA/foo", "to/the/symlinkDirB/foo"},
			expectFilesUploaded: 6,
			listenerValidationFn: func(t *testing.T, l *mockDirectoryListener, in, out any, err error) {
				l.expectStart(t, in)
				l.expectComplete(t, in, out, 6)
			},
		},
		"folder containing files and symlink referring to folder": {
			source:         filepath.Join(root, "multi-file-contain-symlink"),
			followSymLinks: true,
			recursive:      true,
			preprocessFunc: func(root string) (func() error, error) {
				symlinkPath := filepath.Join(root, "multi-file-contain-symlink", "to", "the", "symFoo")
				postprocessFunc := func() error {
					os.Remove(symlinkPath)
					return nil
				}
				if err := os.Symlink(filepath.Join(root, "dstDir1"), symlinkPath); err != nil {
					return postprocessFunc, err
				}
				return postprocessFunc, nil
			},
			expectKeys:          []string{"foo", "bar", "to/baz", "to/the/symFoo/foo", "to/the/yee"},
			expectFilesUploaded: 5,
			listenerValidationFn: func(t *testing.T, l *mockDirectoryListener, in, out any, err error) {
				l.expectStart(t, in)
				l.expectComplete(t, in, out, 5)
			},
		},
		"folder containing files and empty folder": {
			source:         filepath.Join(root, "multi-file-contain-symlink"),
			followSymLinks: true,
			recursive:      true,
			preprocessFunc: func(root string) (func() error, error) {
				path := filepath.Join(root, "multi-file-contain-symlink", "to", "too")
				postprocessFunc := func() error {
					os.Remove(path)
					return nil
				}
				if err := os.MkdirAll(path, os.ModePerm); err != nil {
					return postprocessFunc, err
				}
				return postprocessFunc, nil
			},
			expectKeys:          []string{"foo", "bar", "to/baz", "to/the/yee"},
			expectFilesUploaded: 4,
			listenerValidationFn: func(t *testing.T, l *mockDirectoryListener, in, out any, err error) {
				l.expectStart(t, in)
				l.expectComplete(t, in, out, 4)
			},
		},
		"error when a file upload fails": {
			source:    filepath.Join(root, "multi-file-with-subdir"),
			recursive: true,
			putobjectFunc: func(svc *s3testing.TransferManagerLoggingClient, param *s3.PutObjectInput) (*s3.PutObjectOutput, error) {
				if aws.ToString(param.Key) == "zoo/oii/yee" {
					return nil, fmt.Errorf("banned key")
				}
				return &s3.PutObjectOutput{}, nil
			},
			expectErr: "banned key",
			listenerValidationFn: func(t *testing.T, l *mockDirectoryListener, in, out any, err error) {
				l.expectFailed(t, in, err)
			},
		},
		"specified files uploads failure ignored by failure policy for recursive upload": {
			source:    filepath.Join(root, "multi-file-with-subdir"),
			recursive: true,
			putobjectFunc: func(svc *s3testing.TransferManagerLoggingClient, param *s3.PutObjectInput) (*s3.PutObjectOutput, error) {
				if key := aws.ToString(param.Key); key == "zoo/oii/yee" || key == "foo" {
					return nil, fmt.Errorf("banned key")
				}
				return &s3.PutObjectOutput{}, nil
			},
			failurePolicy:       IgnoreUploadFailurePolicy{},
			expectKeys:          []string{"zoo/baz", "bar", "zoo/oii/yee", "foo"},
			expectFilesUploaded: 2,
			expectFilesFailed:   2,
			listenerValidationFn: func(t *testing.T, l *mockDirectoryListener, in, out any, err error) {
				l.expectStart(t, in)
				l.expectComplete(t, in, out, 2)
			},
		},
		"specified files uploads failure ignored by failure policy for non-recursive upload": {
			source: filepath.Join(root, "multi-file-with-subdir"),
			putobjectFunc: func(svc *s3testing.TransferManagerLoggingClient, param *s3.PutObjectInput) (*s3.PutObjectOutput, error) {
				if key := aws.ToString(param.Key); key == "zoo/oii/yee" || key == "foo" {
					return nil, fmt.Errorf("banned key")
				}
				return &s3.PutObjectOutput{}, nil
			},
			failurePolicy:       IgnoreUploadFailurePolicy{},
			expectKeys:          []string{"bar", "foo"},
			expectFilesUploaded: 1,
			expectFilesFailed:   1,
			listenerValidationFn: func(t *testing.T, l *mockDirectoryListener, in, out any, err error) {
				l.expectStart(t, in)
				l.expectComplete(t, in, out, 1)
			},
		},
		"error when a symlink refers to its upper dir": {
			source:         filepath.Join(root, "multi-file-contain-symlink"),
			followSymLinks: true,
			recursive:      true,
			preprocessFunc: func(root string) (func() error, error) {
				symlinkPath := filepath.Join(root, "multi-file-contain-symlink", "to", "the", "symLoop")
				postprocessFunc := func() error {
					os.Remove(symlinkPath)
					return nil
				}
				if err := os.Symlink(filepath.Join(root, "multi-file-contain-symlink", "to"), symlinkPath); err != nil {
					return postprocessFunc, err
				}
				return postprocessFunc, nil
			},
			expectErr: "traversed duplicate path",
			listenerValidationFn: func(t *testing.T, l *mockDirectoryListener, in, out any, err error) {
				l.expectFailed(t, in, err)
			},
		},
		// A symlink that resolves to a file already present elsewhere in the
		// source tree represents a distinct S3 object (different key) and
		// should be uploaded successfully alongside the original file.
		"symlink pointing to another file already in source is uploaded": {
			source:         filepath.Join(root, "multi-file-contain-symlink"),
			followSymLinks: true,
			recursive:      true,
			preprocessFunc: func(root string) (func() error, error) {
				symlinkPath := filepath.Join(root, "multi-file-contain-symlink", "to", "the", "symLoop")
				postprocessFunc := func() error {
					os.Remove(symlinkPath)
					return nil
				}
				if err := os.Symlink(filepath.Join(root, "multi-file-contain-symlink", "foo"), symlinkPath); err != nil {
					return postprocessFunc, err
				}
				return postprocessFunc, nil
			},
			expectKeys:          []string{"foo", "bar", "to/baz", "to/the/symLoop", "to/the/yee"},
			expectFilesUploaded: 5,
			listenerValidationFn: func(t *testing.T, l *mockDirectoryListener, in, out any, err error) {
				l.expectStart(t, in)
				l.expectComplete(t, in, out, 5)
			},
		},
		// Multiple distinct symlinks pointing to the same underlying file must
		// each be uploaded as a separate S3 object (issue #3439).
		"multiple symlinks pointing to the same target file are each uploaded": {
			source:         filepath.Join(root, "multi-file-contain-symlink"),
			followSymLinks: true,
			recursive:      true,
			preprocessFunc: func(root string) (func() error, error) {
				symlinkPath1 := filepath.Join(root, "multi-file-contain-symlink", "to", "the", "symLink1")
				symlinkPath2 := filepath.Join(root, "multi-file-contain-symlink", "to", "the", "symLink2")
				postprocessFunc := func() error {
					os.Remove(symlinkPath1)
					os.Remove(symlinkPath2)
					return nil
				}
				if err := os.Symlink(filepath.Join(root, "dstFile1"), symlinkPath1); err != nil {
					return postprocessFunc, err
				}
				if err := os.Symlink(filepath.Join(root, "dstFile1"), symlinkPath2); err != nil {
					return postprocessFunc, err
				}
				return postprocessFunc, nil
			},
			expectKeys:          []string{"foo", "bar", "to/baz", "to/the/symLink1", "to/the/symLink2", "to/the/yee"},
			expectFilesUploaded: 6,
			listenerValidationFn: func(t *testing.T, l *mockDirectoryListener, in, out any, err error) {
				l.expectStart(t, in)
				l.expectComplete(t, in, out, 6)
			},
		},
		"error when source is not directory": {
			source:    filepath.Join(root, "non-dir-source"),
			expectErr: "doesn't point to a valid directory",
		},
		"single file recursively with keyprefix": {
			source:              filepath.Join(root, "single-file-dir"),
			recursive:           true,
			keyPrefix:           "bla",
			expectKeys:          []string{"bla/foo"},
			expectFilesUploaded: 1,
			listenerValidationFn: func(t *testing.T, l *mockDirectoryListener, in, out any, err error) {
				l.expectStart(t, in)
				l.expectComplete(t, in, out, 1)
			},
		},
		"multi file with subdir and filter recursively with keyprefix": {
			source:              filepath.Join(root, "multi-file-with-subdir"),
			recursive:           true,
			keyPrefix:           "bla",
			filter:              &filenameFilter{"ar"},
			expectKeys:          []string{"bla/foo", "bla/zoo/baz", "bla/zoo/oii/yee"},
			expectFilesUploaded: 3,
			listenerValidationFn: func(t *testing.T, l *mockDirectoryListener, in, out any, err error) {
				l.expectStart(t, in)
				l.expectComplete(t, in, out, 3)
			},
		},
		"folder containing both file and symlink with keyprefix": {
			source:         filepath.Join(root, "multi-file-contain-symlink"),
			followSymLinks: true,
			recursive:      true,
			keyPrefix:      "bla",
			preprocessFunc: func(root string) (func() error, error) {
				symlinkPath1 := filepath.Join(root, "multi-file-contain-symlink", "to", "the", "symFoo")
				symlinkPath2 := filepath.Join(root, "multi-file-contain-symlink", "to", "symBar")
				postprocessFunc := func() error {
					os.Remove(symlinkPath1)
					os.Remove(symlinkPath2)
					return nil
				}
				if err := os.Symlink(filepath.Join(root, "dstFile1"), symlinkPath1); err != nil {
					return postprocessFunc, err
				}
				if err := os.Symlink(filepath.Join(root, "dstDir1"), symlinkPath2); err != nil {
					return postprocessFunc, err
				}
				return postprocessFunc, nil
			},
			expectKeys:          []string{"bla/foo", "bla/bar", "bla/to/baz", "bla/to/the/symFoo", "bla/to/symBar/foo", "bla/to/the/yee"},
			expectFilesUploaded: 6,
			listenerValidationFn: func(t *testing.T, l *mockDirectoryListener, in, out any, err error) {
				l.expectStart(t, in)
				l.expectComplete(t, in, out, 6)
			},
		},
		"folder containing symlink folder with prefix but non-recursive": {
			source:         filepath.Join(root, "multi-file-contain-symlink"),
			followSymLinks: true,
			keyPrefix:      "bla",
			preprocessFunc: func(root string) (func() error, error) {
				symlinkPath := filepath.Join(root, "multi-file-contain-symlink", "symDir")
				postprocessFunc := func() error {
					os.Remove(symlinkPath)
					return nil
				}
				if err := os.Symlink(filepath.Join(root, "dstDir1"), symlinkPath); err != nil {
					return postprocessFunc, err
				}
				return postprocessFunc, nil
			},
			expectKeys:          []string{"bla/foo", "bla/bar"},
			expectFilesUploaded: 2,
			listenerValidationFn: func(t *testing.T, l *mockDirectoryListener, in, out any, err error) {
				l.expectStart(t, in)
				l.expectComplete(t, in, out, 2)
			},
		},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			s3Client, params := s3testing.NewUploadDirectoryClient([]string{"UploadPart", "CompleteMultipartUpload"})
			s3Client.PutObjectFn = c.putobjectFunc
			mgr := New(s3Client)

			if c.preprocessFunc != nil {
				postprocessFunc, err := c.preprocessFunc(root)
				defer postprocessFunc()
				if err != nil {
					t.Fatalf("error when preprocessing: %v", err)
				}
			}

			req := &UploadDirectoryInput{
				Bucket:              aws.String("mock-bucket"),
				Source:              aws.String(c.source),
				FollowSymbolicLinks: aws.Bool(c.followSymLinks),
				Recursive:           aws.Bool(c.recursive),
				KeyPrefix:           aws.String(c.keyPrefix),
				Filter:              c.filter,
				Callback:            c.callback,
				FailurePolicy:       c.failurePolicy,
			}

			listener := &mockDirectoryListener{}

			resp, err := mgr.UploadDirectory(context.Background(), req, func(o *Options) {
				o.DirectoryProgressListeners.Register(listener)
			})
			if err != nil {
				if c.expectErr == "" {
					t.Fatalf("expect no err, got %v", err)
				} else if e, a := c.expectErr, err.Error(); !strings.Contains(a, e) {
					t.Fatalf("expect %s error message to be in %s", e, a)
				}
			} else if c.expectErr != "" {
				t.Fatalf("expect error %s, got none", c.expectErr)

			}

			if c.listenerValidationFn != nil {
				c.listenerValidationFn(t, listener, req, resp, err)
			}

			if err != nil {
				return
			}

			if e, a := c.expectFilesUploaded, resp.ObjectsUploaded; e != a {
				t.Errorf("expect %d objects uploaded, got %d", e, a)
			}
			if e, a := c.expectFilesFailed, resp.ObjectsFailed; e != a {
				t.Errorf("expect %d objects failed, got %d", e, a)
			}

			var actualKeys []string
			for _, param := range *params {
				if input, ok := param.(*s3.PutObjectInput); ok {
					actualKeys = append(actualKeys, aws.ToString(input.Key))
				} else if input, ok := param.(*s3.CreateMultipartUploadInput); ok {
					actualKeys = append(actualKeys, aws.ToString(input.Key))
				} else {
					t.Fatalf("error when casting captured inputs")
				}
			}

			sort.Strings(actualKeys)
			sort.Strings(c.expectKeys)
			if e, a := c.expectKeys, actualKeys; !reflect.DeepEqual(e, a) {
				t.Errorf("expect upload keys to be %v, got %v", e, a)
			}
		})
	}
}

func TestUploadDirectoryOperationListenersAreIsolated(t *testing.T) {
	client := New(nil, func(o *Options) {
		for i := 0; i < 3; i++ {
			o.DirectoryProgressListeners.Register(&mockDirectoryListener{})
		}
	})
	// Empty directories avoid S3 calls; Register grows the hook lists normally.
	input := &UploadDirectoryInput{Bucket: aws.String("unused"), Source: aws.String(t.TempDir())}
	a, b := &mockDirectoryListener{}, &mockDirectoryListener{}
	ready, resume := make(chan struct{}), make(chan struct{})
	done := make(chan error, 1)
	var outputA *UploadDirectoryOutput
	go func() {
		var err error
		outputA, err = client.UploadDirectory(context.Background(), input, func(o *Options) {
			o.DirectoryProgressListeners.Register(a)
			close(ready)
			<-resume
		})
		done <- err
	}()
	// Fix the interleaving so shared backing storage always fails the regression.
	<-ready
	outputB, errB := client.UploadDirectory(context.Background(), input, func(o *Options) {
		o.DirectoryProgressListeners.Register(b)
	})
	close(resume)
	errA := <-done
	if errA != nil || errB != nil {
		t.Fatalf("directory transfer failed: A=%v B=%v", errA, errB)
	}
	if len(a.complete) != 1 || a.complete[0].Output != outputA {
		t.Errorf("A received %d completions; expected its own completion once", len(a.complete))
	}
	if len(b.complete) != 1 || b.complete[0].Output != outputB {
		t.Errorf("B received %d completions; expected its own completion once", len(b.complete))
	}
}

func TestUploadDirectoryRelativeSymlinks(t *testing.T) {
	cases := map[string]struct {
		source string
		files  map[string]string // path -> content
		links  map[string]string // path -> target
		expect map[string]string // key -> content
	}{
		"file in the same folder": {
			source: "src",
			files:  map[string]string{"src/foo": "foo"},
			links:  map[string]string{"src/link": "foo"},
			expect: map[string]string{"foo": "foo", "link": "foo"},
		},
		"folder in the same folder": {
			source: "src",
			files:  map[string]string{"src/dir/foo": "foo"},
			links:  map[string]string{"src/link": "dir"},
			expect: map[string]string{"dir/foo": "foo", "link/foo": "foo"},
		},
		"chain of links": {
			source: "src",
			files:  map[string]string{"src/foo": "foo"},
			links:  map[string]string{"src/link1": "foo", "src/link2": "link1"},
			expect: map[string]string{"foo": "foo", "link1": "foo", "link2": "foo"},
		},
		// a file with the target's name also exists next to the link
		"file in the parent folder": {
			source: "src",
			files:  map[string]string{"src/foo": "parent", "src/dir/foo": "sibling"},
			links:  map[string]string{"src/dir/link": "../foo"},
			expect: map[string]string{"foo": "parent", "dir/foo": "sibling", "dir/link": "parent"},
		},
		// a file with the target's name also exists where the folder is linked
		"link inside a linked folder": {
			source: "src",
			files:  map[string]string{"src/shared/foo": "wrong", "other/shared/foo": "right"},
			links:  map[string]string{"src/dir": "../other/real", "other/real/link": "../shared/foo"},
			expect: map[string]string{"shared/foo": "wrong", "dir/link": "right"},
		},
		"linked source": {
			source: "src",
			files:  map[string]string{"foo": "wrong", "other/foo": "right"},
			links:  map[string]string{"src": "other/real", "other/real/link": "../foo"},
			expect: map[string]string{"link": "right"},
		},
		// the target only exists once the source link is followed
		"source is an absolute link": {
			source: "app/current",
			files:  map[string]string{"app/shared/log": "log", "app/releases/1/foo": "foo"},
			links:  map[string]string{"app/current": "$root/app/releases/1", "app/releases/1/log": "../../shared/log"},
			expect: map[string]string{"foo": "foo", "log": "log"},
		},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			for path, content := range c.files {
				path = filepath.Join(root, path)
				if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(content), 0644); err != nil {
					t.Fatal(err)
				}
			}
			// Windows needs a linked folder to exist before its link is created
			for path := range c.links {
				if err := os.MkdirAll(filepath.Dir(filepath.Join(root, path)), 0755); err != nil {
					t.Fatal(err)
				}
			}
			for path, target := range c.links {
				target = strings.Replace(target, "$root", root, 1)
				if err := os.Symlink(filepath.FromSlash(target), filepath.Join(root, path)); err != nil {
					t.Fatal(err)
				}
			}

			var mu sync.Mutex
			actual := map[string]string{}
			s3Client, _ := s3testing.NewUploadDirectoryClient(nil)
			s3Client.PutObjectFn = func(_ *s3testing.TransferManagerLoggingClient, in *s3.PutObjectInput) (*s3.PutObjectOutput, error) {
				body, err := io.ReadAll(in.Body)
				if err != nil {
					return nil, err
				}
				mu.Lock()
				defer mu.Unlock()
				actual[aws.ToString(in.Key)] = string(body)
				return &s3.PutObjectOutput{}, nil
			}

			_, err := New(s3Client).UploadDirectory(context.Background(), &UploadDirectoryInput{
				Bucket:              aws.String("mock-bucket"),
				Source:              aws.String(filepath.Join(root, c.source)),
				FollowSymbolicLinks: aws.Bool(true),
				Recursive:           aws.Bool(true),
			})
			if err != nil {
				t.Fatalf("expect no error, got %v", err)
			}
			if e, a := c.expect, actual; !reflect.DeepEqual(e, a) {
				t.Errorf("expect uploaded objects to be %v, got %v", e, a)
			}
		})
	}
}

func TestUploadDirectoryBrokenSymlink(t *testing.T) {
	for _, recursive := range []bool{true, false} {
		for _, follow := range []bool{true, false} {
			t.Run(fmt.Sprintf("recursive=%v follow=%v", recursive, follow), func(t *testing.T) {
				source := t.TempDir()
				if err := os.WriteFile(filepath.Join(source, "foo"), []byte("foo"), 0644); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink("missing", filepath.Join(source, "link")); err != nil {
					t.Fatal(err)
				}

				s3Client, _ := s3testing.NewUploadDirectoryClient(nil)
				out, err := New(s3Client).UploadDirectory(context.Background(), &UploadDirectoryInput{
					Bucket:              aws.String("mock-bucket"),
					Source:              aws.String(source),
					FollowSymbolicLinks: aws.Bool(follow),
					Recursive:           aws.Bool(recursive),
				})
				if follow {
					if err == nil || !strings.Contains(err.Error(), "error when stating file") {
						t.Fatalf("expect error about the broken link, got %v", err)
					}
					return
				}
				if err != nil {
					t.Fatalf("expect no error, got %v", err)
				}
				if e, a := int64(1), out.ObjectsUploaded; e != a {
					t.Errorf("expect %d object uploaded, got %d", e, a)
				}
			})
		}
	}
}

type fileNameCapture struct {
	mu    sync.Mutex
	names map[string]string // key -> name of the opened file
}

func (c *fileNameCapture) UpdateRequest(in *UploadObjectInput) {
	if f, ok := in.Body.(*os.File); ok {
		c.mu.Lock()
		c.names[aws.ToString(in.Key)] = f.Name()
		c.mu.Unlock()
	}
}

// A link whose chain only has absolute targets is opened at the file it leads
// to, so Callback sees the same file name it did before relative links were
// fixed. That also works for chains longer than the OS follows.
func TestUploadDirectoryAbsoluteLinkOpensTarget(t *testing.T) {
	for _, recursive := range []bool{true, false} {
		t.Run(fmt.Sprintf("recursive=%v", recursive), func(t *testing.T) {
			root := t.TempDir()
			source, store := filepath.Join(root, "src"), filepath.Join(root, "store")
			for _, dir := range []string{source, store} {
				if err := os.Mkdir(dir, 0755); err != nil {
					t.Fatal(err)
				}
			}
			target := filepath.Join(store, "abc")
			if err := os.WriteFile(target, []byte("abc"), 0644); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(source, "foo"), []byte("foo"), 0644); err != nil {
				t.Fatal(err)
			}
			expect := map[string]string{"foo": filepath.Join(source, "foo")}
			prev := target
			for i := 0; i < 45; i++ {
				link := filepath.Join(source, fmt.Sprintf("link%02d", i))
				if err := os.Symlink(prev, link); err != nil {
					t.Skipf("can't create symlinks: %v", err)
				}
				expect[filepath.Base(link)] = target
				prev = link
			}
			// a chain with a relative hop is left to the OS and opened at the link
			if err := os.Symlink("abc", filepath.Join(store, "relative")); err != nil {
				t.Fatal(err)
			}
			mixed := filepath.Join(source, "mixed")
			if err := os.Symlink(filepath.Join(store, "relative"), mixed); err != nil {
				t.Fatal(err)
			}
			expect["mixed"] = mixed

			capture := &fileNameCapture{names: map[string]string{}}
			s3Client, _ := s3testing.NewUploadDirectoryClient(nil)
			_, err := New(s3Client).UploadDirectory(context.Background(), &UploadDirectoryInput{
				Bucket:              aws.String("mock-bucket"),
				Source:              aws.String(source),
				FollowSymbolicLinks: aws.Bool(true),
				Recursive:           aws.Bool(recursive),
				Callback:            capture,
			})
			if err != nil {
				t.Fatalf("expect no error, got %v", err)
			}
			if e, a := expect, capture.names; !reflect.DeepEqual(e, a) {
				t.Errorf("expect opened files to be %v, got %v", e, a)
			}
		})
	}
}

// A bind mount can make a real folder look like one of its ancestors. That
// isn't a loop, so only links are compared.
func TestUploadDirectoryFolderSameAsAncestor(t *testing.T) {
	source := t.TempDir()
	if err := os.WriteFile(filepath.Join(source, "foo"), []byte("foo"), 0644); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(source)
	if err != nil {
		t.Fatal(err)
	}

	u := &directoryUploader{in: &UploadDirectoryInput{
		Source:              aws.String(source),
		FollowSymbolicLinks: aws.Bool(true),
	}}
	ch := make(chan fileEntry, 1)
	u.traverse(source, "", ch, []folder{{path: source, info: info}})
	if u.err != nil {
		t.Fatalf("expect no error, got %v", u.err)
	}
	if e, a := 1, len(ch); e != a {
		t.Errorf("expect %d file, got %d", e, a)
	}
}

// A link has to work when the path to it goes through a junction, which
// filepath.EvalSymlinks does not support.
func TestUploadDirectorySymlinksThroughJunction(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("junctions only exist on Windows")
	}

	root := t.TempDir()
	source := filepath.Join(root, "junction", "src")
	if err := os.MkdirAll(filepath.Join(root, "real", "src"), 0755); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("cmd", "/c", "mklink", "/J", filepath.Dir(source), filepath.Join(root, "real")).CombinedOutput(); err != nil {
		t.Fatalf("create junction: %v, %s", err, out)
	}
	if err := os.WriteFile(filepath.Join(source, "foo"), []byte("foo"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("foo", filepath.Join(source, "relative")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(source, "foo"), filepath.Join(source, "absolute")); err != nil {
		t.Fatal(err)
	}

	s3Client, params := s3testing.NewUploadDirectoryClient(nil)
	_, err := New(s3Client).UploadDirectory(context.Background(), &UploadDirectoryInput{
		Bucket:              aws.String("mock-bucket"),
		Source:              aws.String(source),
		FollowSymbolicLinks: aws.Bool(true),
	})
	if err != nil {
		t.Fatalf("expect no error, got %v", err)
	}
	if e, a := 3, len(*params); e != a {
		t.Errorf("expect %d uploaded objects, got %d", e, a)
	}
}

func TestUploadDirectoryObjectsTransferred(t *testing.T) {
	_, filename, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(filename), "testdata")

	cases := map[string]struct {
		source       string
		recursive    bool
		objectsCount []int64
	}{
		"single file": {
			source:       filepath.Join(root, "single-file-dir"),
			recursive:    true,
			objectsCount: []int64{1},
		},
		"multi file with subdir non-recursively": {
			source:       filepath.Join(root, "multi-file-with-subdir"),
			objectsCount: []int64{1, 2},
		},
		"multi file with subdir recursively": {
			source:       filepath.Join(root, "multi-file-with-subdir"),
			recursive:    true,
			objectsCount: []int64{1, 2, 3, 4},
		},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			s3Client, _ := s3testing.NewUploadDirectoryClient([]string{"UploadPart", "CompleteMultipartUpload"})
			mgr := New(s3Client)

			req := &UploadDirectoryInput{
				Bucket:    aws.String("mock-bucket"),
				Source:    aws.String(c.source),
				Recursive: aws.Bool(c.recursive),
			}

			listener := &mockDirectoryListener{}

			_, err := mgr.UploadDirectory(context.Background(), req, func(o *Options) {
				o.DirectoryProgressListeners.Register(listener)
				o.Concurrency = 1
			})
			if err != nil {
				t.Fatalf("expect no error, got %v", err)
			}

			listener.expectObjectsTransferred(t, c.objectsCount...)
		})
	}
}

func TestUploadDirectoryWithContextCanceled(t *testing.T) {
	_, filename, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(filename), "testdata")
	c := s3.New(s3.Options{
		UsePathStyle: true,
		Region:       "mock-region",
	})
	u := New(c)

	ctx := &awstesting.FakeContext{DoneCh: make(chan struct{})}
	ctx.Error = fmt.Errorf("context canceled")
	close(ctx.DoneCh)

	_, err := u.UploadDirectory(ctx, &UploadDirectoryInput{
		Bucket:    aws.String("mock-bucket"),
		Source:    aws.String(filepath.Join(root, "multi-file-contain-symlink")),
		Recursive: aws.Bool(true),
	})
	if err == nil {
		t.Fatalf("expect error, got nil")
	}

	if e, a := "canceled", err.Error(); !strings.Contains(a, e) {
		t.Errorf("expected error message to contain %q, but did not %q", e, a)
	}
}

// openFileCapture records the *os.File bodies that UploadDirectory opens. It
// implements PutRequestCallback, which the directory uploader invokes for every
// object with input.Body still set to the raw *os.File it opened (before that
// body is read/replaced for the actual PutObject call). This lets a black-box
// test observe the exact set of file handles opened and, after UploadDirectory
// returns, assert that each one was closed - a regression guard for
// aws/aws-sdk-go-v2#3512. It is safe for concurrent use by the upload workers.
type openFileCapture struct {
	mu    sync.Mutex
	files []*os.File
}

// UpdateRequest implements PutRequestCallback, capturing the opened *os.File.
func (c *openFileCapture) UpdateRequest(in *UploadObjectInput) {
	if f, ok := in.Body.(*os.File); ok {
		c.mu.Lock()
		c.files = append(c.files, f)
		c.mu.Unlock()
	}
}

func (c *openFileCapture) count() int {
	return len(c.files)
}

// closed returns the names of captured files that are closed. A closed
// *os.File that has already been closed makes isFileClosed report true, so a
// false result means the handle leaked.
func (c *openFileCapture) closed() []string {
	var closed []string
	for _, f := range c.files {
		if isFileClosed(f) {
			closed = append(closed, f.Name())
		}
	}
	sort.Strings(closed)
	return closed
}

// isFileClosed reports whether f's underlying descriptor has already been
// closed. It probes with a second Close rather than Stat because Stat is not a
// portable signal for closed-ness: on Windows (*os.File).Stat resolves by path
// rather than through the descriptor, so it never surfaces os.ErrClosed, and
// even the Unix Fstat path only began mapping internal/poll.ErrFileClosing to
// os.ErrClosed in Go 1.23 (golang/go#66665). A second Close, by contrast,
// consistently returns an error matching os.ErrClosed across platforms when the
// file is already closed, and returns nil (harmlessly closing the leaked handle)
// when it is not.
func isFileClosed(f *os.File) bool {
	return errors.Is(f.Close(), os.ErrClosed)
}

// TestUploadDirectoryClosesOpenedFiles verifies that UploadDirectory closes
// every file handle it opens before returning, across recursive/non-recursive
// walks and even when individual object uploads fail. Regression test for
// aws/aws-sdk-go-v2#3512.
func TestUploadDirectoryClosesOpenedFiles(t *testing.T) {
	_, filename, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(filename), "testdata")

	cases := map[string]struct {
		source               string
		recursive            bool
		followSymLinks       bool
		keyPrefix            string
		putobjectFunc        func(*s3testing.TransferManagerLoggingClient, *s3.PutObjectInput) (*s3.PutObjectOutput, error)
		preprocessFunc       func(string) (func(), error)
		failurePolicy        UploadDirectoryFailurePolicy
		expectFilesTraversed int
		expectErr            string
	}{
		"single file recursively": {
			source:               filepath.Join(root, "single-file-dir"),
			recursive:            true,
			expectFilesTraversed: 1,
		},
		"multi file at root recursively": {
			source:               filepath.Join(root, "multi-file-at-root"),
			recursive:            true,
			expectFilesTraversed: 3,
		},
		"multi file with subdir recursively": {
			source:               filepath.Join(root, "multi-file-with-subdir"),
			recursive:            true,
			expectFilesTraversed: 4,
		},
		"multi file with subdir non-recursively": {
			source:               filepath.Join(root, "multi-file-with-subdir"),
			expectFilesTraversed: 2,
		},
		"multi file with subdir and symlink recursively": {
			source:         filepath.Join(root, "multi-file-contain-symlink"),
			recursive:      true,
			followSymLinks: true,
			preprocessFunc: func(string) (func(), error) {
				symlinkPath1 := filepath.Join(root, "multi-file-contain-symlink", "to", "the", "symFoo")
				symlinkPath2 := filepath.Join(root, "multi-file-contain-symlink", "to", "symBar")
				postprocessFunc := func() {
					os.Remove(symlinkPath1)
					os.Remove(symlinkPath2)
				}
				if err := os.Symlink(filepath.Join(root, "dstFile1"), symlinkPath1); err != nil {
					return postprocessFunc, err
				}
				if err := os.Symlink(filepath.Join(root, "dstDir1"), symlinkPath2); err != nil {
					return postprocessFunc, err
				}
				return postprocessFunc, nil
			},
			expectFilesTraversed: 6,
		},
		"files are closed even when every upload fails and is ignored": {
			source:    filepath.Join(root, "multi-file-with-subdir"),
			recursive: true,
			putobjectFunc: func(*s3testing.TransferManagerLoggingClient, *s3.PutObjectInput) (*s3.PutObjectOutput, error) {
				return nil, fmt.Errorf("banned key")
			},
			expectFilesTraversed: 4,
			failurePolicy:        IgnoreUploadFailurePolicy{},
		},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			capture := &openFileCapture{}

			s3Client, _ := s3testing.NewUploadDirectoryClient([]string{"UploadPart", "CompleteMultipartUpload"})
			s3Client.PutObjectFn = c.putobjectFunc
			mgr := New(s3Client)

			if c.preprocessFunc != nil {
				postprocessFunc, err := c.preprocessFunc(root)
				defer postprocessFunc()
				if err != nil {
					t.Fatalf("error when preprocessing: %v", err)
				}
			}

			req := &UploadDirectoryInput{
				Bucket:              aws.String("mock-bucket"),
				Source:              aws.String(c.source),
				Recursive:           aws.Bool(c.recursive),
				FollowSymbolicLinks: aws.Bool(c.followSymLinks),
				KeyPrefix:           aws.String(c.keyPrefix),
				Callback:            capture,
				FailurePolicy:       c.failurePolicy,
			}

			_, err := mgr.UploadDirectory(context.Background(), req)
			if c.expectErr == "" {
				if err != nil {
					t.Fatalf("expect no error, got %v", err)
				}
			} else if err == nil || !strings.Contains(err.Error(), c.expectErr) {
				t.Fatalf("expect error containing %q, got %v", c.expectErr, err)
			}

			if e, a := c.expectFilesTraversed, capture.count(); e != a {
				t.Errorf("expected UploadDirectory to open %d file under %s, captured %d", e, c.source, a)
			}
			if e, a := c.expectFilesTraversed, capture.closed(); len(a) != e {
				t.Errorf("expected all %d opened files under %s to be closed after UploadDirectory returned, but only closed those: %v", e, c.source, a)
			}
		})
	}
}
