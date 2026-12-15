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
//
// The entries below are taken from the example response in
// https://docs.aws.amazon.com/AmazonS3/latest/API/API_ListObjectVersions.html
func TestListObjectVersions_InterleavedFlattenedLists(t *testing.T) {
	const owner = `<Owner><ID>75aa57f09aa0c8caeab4f8c24e99d10f8e7faeebf76c078efc7c6caea54ba06a</ID></Owner>`

	const (
		version1 = `<Version>` +
			`<Key>my-image.jpg</Key>` +
			`<VersionId>3/L4kqtJl40Nr8X8gdRQBpUMLUo</VersionId>` +
			`<IsLatest>true</IsLatest>` +
			`<LastModified>2009-10-12T17:50:30.000Z</LastModified>` +
			`<ETag>"fba9dede5f27731c9771645a39863328"</ETag>` +
			`<Size>434234</Size>` +
			`<StorageClass>STANDARD</StorageClass>` +
			owner +
			`</Version>`
		marker1 = `<DeleteMarker>` +
			`<Key>my-second-image.jpg</Key>` +
			`<VersionId>03jpff543dhffds434rfdsFDN943fdsFkdmqnh892</VersionId>` +
			`<IsLatest>true</IsLatest>` +
			`<LastModified>2009-11-12T17:50:30.000Z</LastModified>` +
			owner +
			`</DeleteMarker>`
		version2 = `<Version>` +
			`<Key>my-second-image.jpg</Key>` +
			`<VersionId>QUpfdndhfd8438MNFDN93jdnJFkdmqnh893</VersionId>` +
			`<IsLatest>false</IsLatest>` +
			`<LastModified>2009-10-10T17:50:30.000Z</LastModified>` +
			`<ETag>"9b2cf535f27731c974343645a3985328"</ETag>` +
			`<Size>166434</Size>` +
			`<StorageClass>STANDARD</StorageClass>` +
			owner +
			`</Version>`
		marker2 = `<DeleteMarker>` +
			`<Key>my-third-image.jpg</Key>` +
			`<VersionId>03jpff543dhffds434rfdsFDN943fdsFkdmqnh892</VersionId>` +
			`<IsLatest>true</IsLatest>` +
			`<LastModified>2009-10-15T17:50:30.000Z</LastModified>` +
			owner +
			`</DeleteMarker>`
		version3 = `<Version>` +
			`<Key>my-third-image.jpg</Key>` +
			`<VersionId>UIORUnfndfhnw89493jJFJ</VersionId>` +
			`<IsLatest>false</IsLatest>` +
			`<LastModified>2009-10-11T12:50:30.000Z</LastModified>` +
			`<ETag>"772cf535f27731c974343645a3985328"</ETag>` +
			`<Size>64</Size>` +
			`<StorageClass>STANDARD</StorageClass>` +
			owner +
			`</Version>`
	)

	const (
		image1 = "my-image.jpg"
		image2 = "my-second-image.jpg"
		image3 = "my-third-image.jpg"
	)

	for name, tt := range map[string]struct {
		elements       string
		expectVersions []string
		expectMarkers  []string
	}{
		"docs example, alternating": {
			elements:       version1 + marker1 + version2 + marker2 + version3,
			expectVersions: []string{image1, image2, image3},
			expectMarkers:  []string{image2, image3},
		},
		"version, marker, version": {
			elements:       version1 + marker1 + version2,
			expectVersions: []string{image1, image2},
			expectMarkers:  []string{image2},
		},
		"version, version, marker": {
			elements:       version1 + version2 + marker1,
			expectVersions: []string{image1, image2},
			expectMarkers:  []string{image2},
		},
		"marker, version, version": {
			elements:       marker1 + version1 + version2,
			expectVersions: []string{image1, image2},
			expectMarkers:  []string{image2},
		},
		"marker, version, marker": {
			elements:       marker1 + version1 + marker2,
			expectVersions: []string{image1},
			expectMarkers:  []string{image2, image3},
		},
	} {
		t.Run(name, func(t *testing.T) {
			client, _ := sanityClient(sanityResp{
				status: 200,
				body: `<?xml version="1.0" encoding="UTF-8"?>` +
					`<ListVersionsResult ` + sanityNS + `>` +
					`<Name>bucket</Name><Prefix>my</Prefix><KeyMarker/><VersionIdMarker/>` +
					`<MaxKeys>5</MaxKeys><IsTruncated>false</IsTruncated>` +
					tt.elements +
					`</ListVersionsResult>`,
			})

			out, err := client.ListObjectVersions(context.Background(), &ListObjectVersionsInput{
				Bucket: aws.String("bucket"),
			})
			if err != nil {
				t.Fatalf("expect no error, got %v", err)
			}

			var versions, markers []string
			for _, v := range out.Versions {
				versions = append(versions, aws.ToString(v.Key))
			}
			for _, m := range out.DeleteMarkers {
				markers = append(markers, aws.ToString(m.Key))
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
