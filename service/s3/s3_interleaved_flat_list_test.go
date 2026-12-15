package s3

import (
	"context"
	"reflect"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
)

// https://github.com/aws/smithy-go/issues/770
//
// ListObjectVersions returns Version and DeleteMarker as sibling flattened
// lists, interleaved in key order. Elements of one list that came before an
// element of the other must not be dropped.
func TestListObjectVersions_InterleavedFlattenedLists(t *testing.T) {
	version := func(id string) string {
		return `<Version><Key>k</Key><VersionId>` + id + `</VersionId></Version>`
	}
	marker := func(id string) string {
		return `<DeleteMarker><Key>k</Key><VersionId>` + id + `</VersionId></DeleteMarker>`
	}

	for name, tt := range map[string]struct {
		elements       string
		expectVersions []string
		expectMarkers  []string
	}{
		"version, marker, version": {
			elements:       version("v1") + marker("m1") + version("v2"),
			expectVersions: []string{"v1", "v2"},
			expectMarkers:  []string{"m1"},
		},
		"version, version, marker": {
			elements:       version("v1") + version("v2") + marker("m1"),
			expectVersions: []string{"v1", "v2"},
			expectMarkers:  []string{"m1"},
		},
		"marker, version, version": {
			elements:       marker("m1") + version("v1") + version("v2"),
			expectVersions: []string{"v1", "v2"},
			expectMarkers:  []string{"m1"},
		},
		"marker, version, marker": {
			elements:       marker("m1") + version("v1") + marker("m2"),
			expectVersions: []string{"v1"},
			expectMarkers:  []string{"m1", "m2"},
		},
		"alternating": {
			elements:       version("v1") + marker("m1") + version("v2") + marker("m2") + version("v3"),
			expectVersions: []string{"v1", "v2", "v3"},
			expectMarkers:  []string{"m1", "m2"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			client, _ := sanityClient(sanityResp{
				status: 200,
				body: `<ListVersionsResult ` + sanityNS + `><Name>b</Name><IsTruncated>false</IsTruncated>` +
					tt.elements + `</ListVersionsResult>`,
			})

			out, err := client.ListObjectVersions(context.Background(), &ListObjectVersionsInput{
				Bucket: aws.String("b"),
			})
			if err != nil {
				t.Fatalf("expect no error, got %v", err)
			}

			var versions, markers []string
			for _, v := range out.Versions {
				versions = append(versions, aws.ToString(v.VersionId))
			}
			for _, m := range out.DeleteMarkers {
				markers = append(markers, aws.ToString(m.VersionId))
			}

			if !reflect.DeepEqual(tt.expectVersions, versions) {
				t.Errorf("expect versions %v, got %v", tt.expectVersions, versions)
			}
			if !reflect.DeepEqual(tt.expectMarkers, markers) {
				t.Errorf("expect delete markers %v, got %v", tt.expectMarkers, markers)
			}
		})
	}
}
