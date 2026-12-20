package transfermanager

import (
	"context"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws/middleware"
	"github.com/aws/aws-sdk-go-v2/feature/s3/transfermanager/types"
	smithymiddleware "github.com/aws/smithy-go/middleware"
	smithyhttp "github.com/aws/smithy-go/transport/http"
)

func featureMetrics(t *testing.T, features ...middleware.UserAgentFeature) string {
	t.Helper()

	stack := smithymiddleware.NewStack("test", smithyhttp.NewStackRequest)
	if err := addFeatureUserAgent(features...)(stack); err != nil {
		t.Fatal(err)
	}

	ua, ok := stack.Build.Get((*middleware.RequestUserAgent)(nil).ID())
	if !ok {
		t.Fatal("no user agent middleware")
	}

	req := smithyhttp.NewStackRequest().(*smithyhttp.Request)
	_, _, err := ua.HandleBuild(context.Background(), smithymiddleware.BuildInput{Request: req},
		smithymiddleware.BuildHandlerFunc(func(context.Context, smithymiddleware.BuildInput) (smithymiddleware.BuildOutput, smithymiddleware.Metadata, error) {
			return smithymiddleware.BuildOutput{}, smithymiddleware.Metadata{}, nil
		}))
	if err != nil {
		t.Fatal(err)
	}

	for _, tok := range strings.Fields(req.Header.Get("User-Agent")) {
		if strings.HasPrefix(tok, "m/") {
			return tok
		}
	}
	t.Fatalf("no feature metrics in user agent %q", req.Header.Get("User-Agent"))
	return ""
}

func TestUserAgentFeatures(t *testing.T) {
	file := &fakeDownloadFile{}

	cases := map[string]struct {
		features []middleware.UserAgentFeature
		expect   string
	}{
		"base": {
			expect: "m/G",
		},
		"default part size": {
			features: customPartSizeFeatures(Options{PartSizeBytes: defaultPartSizeBytes}),
			expect:   "m/G",
		},
		"custom part size": {
			features: customPartSizeFeatures(Options{PartSizeBytes: 16 * 1024 * 1024}),
			expect:   "m/AX,G",
		},
		"download writer at": {
			features: (&downloader{
				in:      &DownloadObjectInput{WriterAt: &fakeWriterAt{}},
				options: Options{PartSizeBytes: defaultPartSizeBytes},
			}).userAgentFeatures(),
			expect: "m/G",
		},
		"download file": {
			features: (&downloader{
				in:      &DownloadObjectInput{WriterAt: file},
				options: Options{PartSizeBytes: defaultPartSizeBytes},
			}).userAgentFeatures(),
			expect: "m/Ab,G",
		},
		"download file direct io": {
			features: (&downloader{
				in:       &DownloadObjectInput{WriterAt: file},
				options:  Options{PartSizeBytes: defaultPartSizeBytes, GetObjectType: types.GetObjectRanges},
				directIO: true,
			}).userAgentFeatures(),
			expect: "m/Ab,Ai,G",
		},
		"download file direct io ignored without ranges": {
			features: (&downloader{
				in:       &DownloadObjectInput{WriterAt: file},
				options:  Options{PartSizeBytes: defaultPartSizeBytes, GetObjectType: types.GetObjectParts},
				directIO: true,
			}).userAgentFeatures(),
			expect: "m/Ab,G",
		},
		"download file direct io custom part size": {
			features: (&downloader{
				in:       &DownloadObjectInput{WriterAt: file},
				options:  Options{PartSizeBytes: 16 * 1024 * 1024, GetObjectType: types.GetObjectRanges},
				directIO: true,
			}).userAgentFeatures(),
			expect: "m/AX,Ab,Ai,G",
		},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			if actual := featureMetrics(t, c.features...); actual != c.expect {
				t.Errorf("expect %q, got %q", c.expect, actual)
			}
		})
	}
}

type fakeWriterAt struct{}

func (*fakeWriterAt) WriteAt(p []byte, _ int64) (int, error) {
	return len(p), nil
}
