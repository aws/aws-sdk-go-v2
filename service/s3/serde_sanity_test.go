package s3

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/aws/protocol/eventstream"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go"
)

// These tests pin down the basic wire behavior of S3: what common operations
// send and how common responses and errors are read. They hold for both the
// legacy and the schema-based serde, and were written against the legacy one.

const sanityNS = `xmlns="http://s3.amazonaws.com/doc/2006-03-01/"`

type sanityResp struct {
	status int
	header map[string]string
	body   string
}

type sanityHTTP struct {
	resp sanityResp
	req  *http.Request
	body []byte
}

func (h *sanityHTTP) Do(r *http.Request) (*http.Response, error) {
	h.req = r
	if r.Body != nil {
		h.body, _ = io.ReadAll(r.Body)
	}

	header := http.Header{}
	for k, v := range h.resp.header {
		header.Set(k, v)
	}
	length := int64(len(h.resp.body))
	if v := header.Get("Content-Length"); v != "" {
		length, _ = strconv.ParseInt(v, 10, 64)
	}

	return &http.Response{
		StatusCode:    h.resp.status,
		Header:        header,
		Body:          io.NopCloser(strings.NewReader(h.resp.body)),
		ContentLength: length,
		Request:       r,
	}, nil
}

func sanityClient(resp sanityResp, optFns ...func(*Options)) (*Client, *sanityHTTP) {
	h := &sanityHTTP{resp: resp}
	o := Options{
		Region: "us-east-1",
		Credentials: aws.CredentialsProviderFunc(func(context.Context) (aws.Credentials, error) {
			return aws.Credentials{AccessKeyID: "AKID", SecretAccessKey: "SECRET"}, nil
		}),
		HTTPClient: h,
		Retryer:    aws.NopRetryer{},
	}
	for _, fn := range optFns {
		fn(&o)
	}
	return New(o), h
}

var sanityOK = sanityResp{status: 200}

func sanityXML(body string) string {
	return `<?xml version="1.0" encoding="UTF-8"?>` + "\n" + body
}

func sanityErrorBody(code, message string) string {
	return sanityXML(`<Error><Code>` + code + `</Code><Message>` + message + `</Message><RequestId>BODYREQ</RequestId><HostId>BODYHOST</HostId></Error>`)
}

type sanityCall func(ctx context.Context, c *Client) error

var (
	sanityBucket = aws.String("my-bucket")
	sanityKey    = aws.String("my/key")
)

// optional @httpPayload structures that are unset
var sanityUnsetPayload = map[string]sanityCall{
	"CompleteMultipartUpload": func(ctx context.Context, c *Client) error {
		_, err := c.CompleteMultipartUpload(ctx, &CompleteMultipartUploadInput{Bucket: sanityBucket, Key: sanityKey, UploadId: aws.String("u")})
		return err
	},
	"CreateBucket": func(ctx context.Context, c *Client) error {
		_, err := c.CreateBucket(ctx, &CreateBucketInput{Bucket: sanityBucket})
		return err
	},
	"PutBucketAcl": func(ctx context.Context, c *Client) error {
		_, err := c.PutBucketAcl(ctx, &PutBucketAclInput{Bucket: sanityBucket, ACL: types.BucketCannedACLPrivate})
		return err
	},
	"PutBucketLifecycleConfiguration": func(ctx context.Context, c *Client) error {
		_, err := c.PutBucketLifecycleConfiguration(ctx, &PutBucketLifecycleConfigurationInput{Bucket: sanityBucket})
		return err
	},
	"PutObjectAcl": func(ctx context.Context, c *Client) error {
		_, err := c.PutObjectAcl(ctx, &PutObjectAclInput{Bucket: sanityBucket, Key: sanityKey, ACL: types.ObjectCannedACLPrivate})
		return err
	},
	"PutObjectLegalHold": func(ctx context.Context, c *Client) error {
		_, err := c.PutObjectLegalHold(ctx, &PutObjectLegalHoldInput{Bucket: sanityBucket, Key: sanityKey})
		return err
	},
	"PutObjectLockConfiguration": func(ctx context.Context, c *Client) error {
		_, err := c.PutObjectLockConfiguration(ctx, &PutObjectLockConfigurationInput{Bucket: sanityBucket})
		return err
	},
	"PutObjectRetention": func(ctx context.Context, c *Client) error {
		_, err := c.PutObjectRetention(ctx, &PutObjectRetentionInput{Bucket: sanityBucket, Key: sanityKey})
		return err
	},
	"RestoreObject": func(ctx context.Context, c *Client) error {
		_, err := c.RestoreObject(ctx, &RestoreObjectInput{Bucket: sanityBucket, Key: sanityKey})
		return err
	},
}

func TestSanity_Request_UnsetPayloadSendsNoBody(t *testing.T) {
	for name, call := range sanityUnsetPayload {
		t.Run(name, func(t *testing.T) {
			c, h := sanityClient(sanityOK)
			if err := call(context.Background(), c); err != nil {
				t.Fatal(err)
			}
			if len(h.body) != 0 {
				t.Errorf("expect no body, got %q", h.body)
			}
			if h.req.ContentLength != 0 {
				t.Errorf("expect content length 0, got %d", h.req.ContentLength)
			}
		})
	}
}

func TestSanity_Request_EmptyPayloadStructSendsEmptyElement(t *testing.T) {
	for name, tt := range map[string]struct {
		call sanityCall
		root string
	}{
		"CompleteMultipartUpload": {root: "CompleteMultipartUpload", call: func(ctx context.Context, c *Client) error {
			_, err := c.CompleteMultipartUpload(ctx, &CompleteMultipartUploadInput{Bucket: sanityBucket, Key: sanityKey, UploadId: aws.String("u"), MultipartUpload: &types.CompletedMultipartUpload{}})
			return err
		}},
		"CreateBucket": {root: "CreateBucketConfiguration", call: func(ctx context.Context, c *Client) error {
			_, err := c.CreateBucket(ctx, &CreateBucketInput{Bucket: sanityBucket, CreateBucketConfiguration: &types.CreateBucketConfiguration{}})
			return err
		}},
		"PutBucketAcl": {root: "AccessControlPolicy", call: func(ctx context.Context, c *Client) error {
			_, err := c.PutBucketAcl(ctx, &PutBucketAclInput{Bucket: sanityBucket, AccessControlPolicy: &types.AccessControlPolicy{}})
			return err
		}},
		"PutObjectAcl": {root: "AccessControlPolicy", call: func(ctx context.Context, c *Client) error {
			_, err := c.PutObjectAcl(ctx, &PutObjectAclInput{Bucket: sanityBucket, Key: sanityKey, AccessControlPolicy: &types.AccessControlPolicy{}})
			return err
		}},
		"PutObjectLegalHold": {root: "LegalHold", call: func(ctx context.Context, c *Client) error {
			_, err := c.PutObjectLegalHold(ctx, &PutObjectLegalHoldInput{Bucket: sanityBucket, Key: sanityKey, LegalHold: &types.ObjectLockLegalHold{}})
			return err
		}},
		"PutObjectLockConfiguration": {root: "ObjectLockConfiguration", call: func(ctx context.Context, c *Client) error {
			_, err := c.PutObjectLockConfiguration(ctx, &PutObjectLockConfigurationInput{Bucket: sanityBucket, ObjectLockConfiguration: &types.ObjectLockConfiguration{}})
			return err
		}},
		"PutObjectRetention": {root: "Retention", call: func(ctx context.Context, c *Client) error {
			_, err := c.PutObjectRetention(ctx, &PutObjectRetentionInput{Bucket: sanityBucket, Key: sanityKey, Retention: &types.ObjectLockRetention{}})
			return err
		}},
		"RestoreObject": {root: "RestoreRequest", call: func(ctx context.Context, c *Client) error {
			_, err := c.RestoreObject(ctx, &RestoreObjectInput{Bucket: sanityBucket, Key: sanityKey, RestoreRequest: &types.RestoreRequest{}})
			return err
		}},
	} {
		t.Run(name, func(t *testing.T) {
			c, h := sanityClient(sanityOK)
			if err := tt.call(context.Background(), c); err != nil {
				t.Fatal(err)
			}
			expect := fmt.Sprintf(`<%s %s></%s>`, tt.root, sanityNS, tt.root)
			if actual := string(h.body); actual != expect {
				t.Errorf("expect body %q, got %q", expect, actual)
			}
			if actual := h.req.Header.Get("Content-Type"); actual != "application/xml" {
				t.Errorf("expect content type application/xml, got %q", actual)
			}
		})
	}
}

func TestSanity_Request_CreateBucket(t *testing.T) {
	t.Run("us-east-1 without a configuration", func(t *testing.T) {
		c, h := sanityClient(sanityOK)
		if _, err := c.CreateBucket(context.Background(), &CreateBucketInput{Bucket: aws.String("foo")}); err != nil {
			t.Fatal(err)
		}
		if actual := h.req.Method + " " + h.req.URL.String(); actual != "PUT https://foo.s3.us-east-1.amazonaws.com/" {
			t.Errorf("unexpected request %q", actual)
		}
		if len(h.body) != 0 {
			t.Errorf("expect no body, got %q", h.body)
		}
	})

	t.Run("with a location constraint", func(t *testing.T) {
		c, h := sanityClient(sanityOK, func(o *Options) { o.Region = "us-west-2" })
		_, err := c.CreateBucket(context.Background(), &CreateBucketInput{
			Bucket:                    aws.String("foo"),
			ACL:                       types.BucketCannedACLPrivate,
			CreateBucketConfiguration: &types.CreateBucketConfiguration{LocationConstraint: types.BucketLocationConstraintUsWest2},
		})
		if err != nil {
			t.Fatal(err)
		}
		if actual := h.req.Method + " " + h.req.URL.String(); actual != "PUT https://foo.s3.us-west-2.amazonaws.com/" {
			t.Errorf("unexpected request %q", actual)
		}
		expect := `<CreateBucketConfiguration ` + sanityNS + `><LocationConstraint>us-west-2</LocationConstraint></CreateBucketConfiguration>`
		if actual := string(h.body); actual != expect {
			t.Errorf("expect body %q, got %q", expect, actual)
		}
		if actual := h.req.Header.Get("Content-Type"); actual != "application/xml" {
			t.Errorf("expect content type application/xml, got %q", actual)
		}
		if actual := h.req.Header.Get("X-Amz-Acl"); actual != "private" {
			t.Errorf("expect acl header private, got %q", actual)
		}
	})
}

func TestSanity_Request_URLs(t *testing.T) {
	const encodedKey = "my/key%20%C3%BC%2B%3F%26%3D?x-id=PutObject"

	for name, tt := range map[string]struct {
		bucket string
		opts   []func(*Options)
		expect string
	}{
		"virtual host": {
			expect: "https://my-bucket.s3.us-east-1.amazonaws.com/" + encodedKey,
		},
		"path style": {
			opts:   []func(*Options){func(o *Options) { o.UsePathStyle = true }},
			expect: "https://s3.us-east-1.amazonaws.com/my-bucket/" + encodedKey,
		},
		"dotted bucket falls back to path style": {
			bucket: "my.dotted.bucket",
			expect: "https://s3.us-east-1.amazonaws.com/my.dotted.bucket/" + encodedKey,
		},
		"custom endpoint": {
			opts:   []func(*Options){func(o *Options) { o.BaseEndpoint = aws.String("https://example.com") }},
			expect: "https://my-bucket.example.com/" + encodedKey,
		},
		"custom endpoint with a path": {
			opts:   []func(*Options){func(o *Options) { o.BaseEndpoint = aws.String("https://example.com/prefix/sub") }},
			expect: "https://my-bucket.example.com/prefix/sub/" + encodedKey,
		},
		"custom endpoint with a path, path style": {
			opts: []func(*Options){func(o *Options) {
				o.BaseEndpoint = aws.String("https://example.com/prefix")
				o.UsePathStyle = true
			}},
			expect: "https://example.com/prefix/my-bucket/" + encodedKey,
		},
		"custom endpoint resolver": {
			opts: []func(*Options){func(o *Options) {
				o.EndpointResolver = EndpointResolverFromURL("https://legacy.example.com")
			}},
			expect: "https://my-bucket.legacy.example.com/" + encodedKey,
		},
		"custom endpoint resolver with a path, path style": {
			opts: []func(*Options){func(o *Options) {
				o.EndpointResolver = EndpointResolverFromURL("https://legacy.example.com/pre", func(e *aws.Endpoint) { e.HostnameImmutable = true })
				o.UsePathStyle = true
			}},
			expect: "https://legacy.example.com/pre/my-bucket/" + encodedKey,
		},
	} {
		t.Run(name, func(t *testing.T) {
			bucket := tt.bucket
			if bucket == "" {
				bucket = "my-bucket"
			}

			c, h := sanityClient(sanityOK, tt.opts...)
			_, err := c.PutObject(context.Background(), &PutObjectInput{
				Bucket: aws.String(bucket),
				Key:    aws.String("my/key ü+?&="),
				Body:   strings.NewReader("hello"),
			})
			if err != nil {
				t.Fatal(err)
			}

			actual := h.req.URL.String()
			// the raw path of a custom endpoint resolver is left as is
			if name == "custom endpoint resolver with a path, path style" {
				actual = strings.NewReplacer("+", "%2B", "&", "%26", "=", "%3D").Replace(actual)
				actual = strings.Replace(actual, "%2B%3F%26%3D?x-id%3DPutObject", "%2B%3F%26%3D?x-id=PutObject", 1)
			}
			if actual != tt.expect {
				t.Errorf("expect url %s, got %s", tt.expect, actual)
			}
			if string(h.body) != "hello" {
				t.Errorf("expect body hello, got %q", h.body)
			}
		})
	}
}

func TestSanity_Request_Query(t *testing.T) {
	c, h := sanityClient(sanityOK)
	_, err := c.ListObjectsV2(context.Background(), &ListObjectsV2Input{
		Bucket:            sanityBucket,
		Prefix:            aws.String("a b/ü"),
		Delimiter:         aws.String("/"),
		MaxKeys:           aws.Int32(5),
		ContinuationToken: aws.String("t+/="),
		EncodingType:      types.EncodingTypeUrl,
		FetchOwner:        aws.Bool(true),
	})
	if err != nil {
		t.Fatal(err)
	}

	q := h.req.URL.Query()
	for k, v := range map[string]string{
		"list-type":          "2",
		"prefix":             "a b/ü",
		"delimiter":          "/",
		"max-keys":           "5",
		"continuation-token": "t+/=",
		"encoding-type":      "url",
		"fetch-owner":        "true",
	} {
		if actual := q.Get(k); actual != v {
			t.Errorf("expect query %s=%q, got %q", k, v, actual)
		}
	}
	if actual := h.req.Method; actual != "GET" {
		t.Errorf("expect GET, got %s", actual)
	}
	if len(h.body) != 0 {
		t.Errorf("expect no body, got %q", h.body)
	}
}

func TestSanity_Request_PutObjectHeaders(t *testing.T) {
	c, h := sanityClient(sanityOK)
	_, err := c.PutObject(context.Background(), &PutObjectInput{
		Bucket:                    sanityBucket,
		Key:                       sanityKey,
		Body:                      strings.NewReader("hello"),
		ACL:                       types.ObjectCannedACLPrivate,
		CacheControl:              aws.String("no-cache"),
		ContentDisposition:        aws.String("attachment"),
		ContentEncoding:           aws.String("gzip"),
		ContentLanguage:           aws.String("en"),
		ContentType:               aws.String("text/plain"),
		Expires:                   aws.Time(time.Date(2030, 1, 2, 3, 4, 5, 0, time.UTC)),
		Metadata:                  map[string]string{"Foo": "bar", "baz": "q u x"},
		StorageClass:              types.StorageClassGlacier,
		Tagging:                   aws.String("a=b&c=d"),
		ServerSideEncryption:      types.ServerSideEncryptionAwsKms,
		SSEKMSKeyId:               aws.String("kid"),
		BucketKeyEnabled:          aws.Bool(true),
		ObjectLockMode:            types.ObjectLockModeGovernance,
		ExpectedBucketOwner:       aws.String("123456789012"),
		RequestPayer:              types.RequestPayerRequester,
		ObjectLockRetainUntilDate: aws.Time(time.Date(2031, 1, 2, 3, 4, 5, 0, time.UTC)),
	})
	if err != nil {
		t.Fatal(err)
	}

	for k, v := range map[string]string{
		"X-Amz-Acl":                    "private",
		"Cache-Control":                "no-cache",
		"Content-Disposition":          "attachment",
		"Content-Encoding":             "gzip",
		"Content-Language":             "en",
		"Content-Type":                 "text/plain",
		"Expires":                      "Wed, 02 Jan 2030 03:04:05 GMT",
		"X-Amz-Meta-Foo":               "bar",
		"X-Amz-Meta-Baz":               "q u x",
		"X-Amz-Storage-Class":          "GLACIER",
		"X-Amz-Tagging":                "a=b&c=d",
		"X-Amz-Server-Side-Encryption": "aws:kms",
		"X-Amz-Server-Side-Encryption-Aws-Kms-Key-Id":     "kid",
		"X-Amz-Server-Side-Encryption-Bucket-Key-Enabled": "true",
		"X-Amz-Object-Lock-Mode":                          "GOVERNANCE",
		"X-Amz-Object-Lock-Retain-Until-Date":             "2031-01-02T03:04:05Z",
		"X-Amz-Expected-Bucket-Owner":                     "123456789012",
		"X-Amz-Request-Payer":                             "requester",
	} {
		if actual := h.req.Header.Get(k); actual != v {
			t.Errorf("expect header %s=%q, got %q", k, v, actual)
		}
	}
	if string(h.body) != "hello" {
		t.Errorf("expect body hello, got %q", h.body)
	}
}

func TestSanity_Request_XMLBodies(t *testing.T) {
	for name, tt := range map[string]struct {
		call   sanityCall
		expect string
	}{
		"DeleteObjects": {
			call: func(ctx context.Context, c *Client) error {
				_, err := c.DeleteObjects(ctx, &DeleteObjectsInput{Bucket: sanityBucket, Delete: &types.Delete{Quiet: aws.Bool(true), Objects: []types.ObjectIdentifier{
					{Key: aws.String("a<&>\"'")},
					{Key: aws.String("b"), VersionId: aws.String("v"), Size: aws.Int64(1), ETag: aws.String("e")},
				}}})
				return err
			},
			expect: `<Delete ` + sanityNS + `><Object><Key>a&lt;&amp;&gt;&#34;&#39;</Key></Object><Object><ETag>e</ETag><Key>b</Key><Size>1</Size><VersionId>v</VersionId></Object><Quiet>true</Quiet></Delete>`,
		},
		"DeleteObjects with characters that need escaping": {
			call: func(ctx context.Context, c *Client) error {
				_, err := c.DeleteObjects(ctx, &DeleteObjectsInput{Bucket: sanityBucket, Delete: &types.Delete{Objects: []types.ObjectIdentifier{
					{Key: aws.String("a\r\nb\tc")}, {Key: aws.String("emoji 😀 ünï é")}, {Key: aws.String("sp  ace ")},
				}}})
				return err
			},
			expect: `<Delete ` + sanityNS + `><Object><Key>a&#xD;&#xA;b&#x9;c</Key></Object><Object><Key>emoji 😀 ünï é</Key></Object><Object><Key>sp  ace </Key></Object></Delete>`,
		},
		"PutBucketTagging": {
			call: func(ctx context.Context, c *Client) error {
				_, err := c.PutBucketTagging(ctx, &PutBucketTaggingInput{Bucket: sanityBucket, Tagging: &types.Tagging{TagSet: []types.Tag{
					{Key: aws.String("a"), Value: aws.String("1")}, {Key: aws.String("b&"), Value: aws.String("")},
				}}})
				return err
			},
			expect: `<Tagging ` + sanityNS + `><TagSet><Tag><Key>a</Key><Value>1</Value></Tag><Tag><Key>b&amp;</Key><Value></Value></Tag></TagSet></Tagging>`,
		},
		"CompleteMultipartUpload": {
			call: func(ctx context.Context, c *Client) error {
				_, err := c.CompleteMultipartUpload(ctx, &CompleteMultipartUploadInput{Bucket: sanityBucket, Key: sanityKey, UploadId: aws.String("u"),
					MultipartUpload: &types.CompletedMultipartUpload{Parts: []types.CompletedPart{
						{PartNumber: aws.Int32(1), ETag: aws.String(`"e1"`), ChecksumCRC32: aws.String("AAAAAA==")},
						{PartNumber: aws.Int32(2), ETag: aws.String(`"e2"`)},
					}}})
				return err
			},
			expect: `<CompleteMultipartUpload ` + sanityNS + `><Part><ChecksumCRC32>AAAAAA==</ChecksumCRC32><ETag>&#34;e1&#34;</ETag><PartNumber>1</PartNumber></Part><Part><ETag>&#34;e2&#34;</ETag><PartNumber>2</PartNumber></Part></CompleteMultipartUpload>`,
		},
		"PutBucketAcl with grantees": {
			call: func(ctx context.Context, c *Client) error {
				_, err := c.PutBucketAcl(ctx, &PutBucketAclInput{Bucket: sanityBucket, AccessControlPolicy: &types.AccessControlPolicy{Owner: &types.Owner{ID: aws.String("o")}, Grants: []types.Grant{
					{Permission: types.PermissionFullControl, Grantee: &types.Grantee{Type: types.TypeCanonicalUser, ID: aws.String("u")}},
					{Permission: types.PermissionRead, Grantee: &types.Grantee{Type: types.TypeGroup, URI: aws.String("http://acs.amazonaws.com/groups/global/AllUsers")}},
				}}})
				return err
			},
			expect: `<AccessControlPolicy ` + sanityNS + `><AccessControlList>` +
				`<Grant><Grantee xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xsi:type="CanonicalUser"><ID>u</ID></Grantee><Permission>FULL_CONTROL</Permission></Grant>` +
				`<Grant><Grantee xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xsi:type="Group"><URI>http://acs.amazonaws.com/groups/global/AllUsers</URI></Grantee><Permission>READ</Permission></Grant>` +
				`</AccessControlList><Owner><ID>o</ID></Owner></AccessControlPolicy>`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			c, h := sanityClient(sanityOK)
			if err := tt.call(context.Background(), c); err != nil {
				t.Fatal(err)
			}
			if actual := string(h.body); actual != tt.expect {
				t.Errorf("expect body\n%s\ngot\n%s", tt.expect, actual)
			}
			if actual := h.req.Header.Get("Content-Type"); actual != "application/xml" {
				t.Errorf("expect content type application/xml, got %q", actual)
			}
		})
	}
}

// ---- responses ----

func TestSanity_Response_HeadObject(t *testing.T) {
	c, _ := sanityClient(sanityResp{status: 200, header: map[string]string{
		"Content-Length":               "5",
		"Content-Type":                 "text/plain",
		"ETag":                         `"abc123"`,
		"Last-Modified":                "Mon, 02 Jan 2006 15:04:05 GMT",
		"x-amz-meta-foo":               "bar",
		"x-amz-meta-another-key":       "v2",
		"x-amz-version-id":             "ver1",
		"x-amz-storage-class":          "STANDARD_IA",
		"Expires":                      "Tue, 03 Jan 2006 15:04:05 GMT",
		"x-amz-checksum-crc32":         "AAAAAA==",
		"x-amz-server-side-encryption": "aws:kms",
		"x-amz-server-side-encryption-aws-kms-key-id":     "kid",
		"x-amz-delete-marker":                             "true",
		"x-amz-mp-parts-count":                            "3",
		"x-amz-object-lock-mode":                          "GOVERNANCE",
		"x-amz-object-lock-retain-until-date":             "2030-01-01T00:00:00Z",
		"x-amz-tagging-count":                             "2",
		"x-amz-server-side-encryption-bucket-key-enabled": "true",
	}})

	out, err := c.HeadObject(context.Background(), &HeadObjectInput{Bucket: sanityBucket, Key: sanityKey})
	if err != nil {
		t.Fatal(err)
	}

	checks := []struct {
		name           string
		actual, expect any
	}{
		{"ContentLength", aws.ToInt64(out.ContentLength), int64(5)},
		{"ContentType", aws.ToString(out.ContentType), "text/plain"},
		{"ETag", aws.ToString(out.ETag), `"abc123"`},
		{"LastModified", out.LastModified.UTC(), time.Date(2006, 1, 2, 15, 4, 5, 0, time.UTC)},
		{"Metadata foo", out.Metadata["foo"], "bar"},
		{"Metadata another-key", out.Metadata["another-key"], "v2"},
		{"VersionId", aws.ToString(out.VersionId), "ver1"},
		{"StorageClass", out.StorageClass, types.StorageClassStandardIa},
		{"Expires", out.Expires.UTC(), time.Date(2006, 1, 3, 15, 4, 5, 0, time.UTC)},
		{"ExpiresString", aws.ToString(out.ExpiresString), "Tue, 03 Jan 2006 15:04:05 GMT"},
		{"ChecksumCRC32", aws.ToString(out.ChecksumCRC32), "AAAAAA=="},
		{"ServerSideEncryption", out.ServerSideEncryption, types.ServerSideEncryptionAwsKms},
		{"SSEKMSKeyId", aws.ToString(out.SSEKMSKeyId), "kid"},
		{"DeleteMarker", aws.ToBool(out.DeleteMarker), true},
		{"PartsCount", aws.ToInt32(out.PartsCount), int32(3)},
		{"ObjectLockMode", out.ObjectLockMode, types.ObjectLockModeGovernance},
		{"ObjectLockRetainUntilDate", out.ObjectLockRetainUntilDate.UTC(), time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)},
		{"TagCount", aws.ToInt32(out.TagCount), int32(2)},
		{"BucketKeyEnabled", aws.ToBool(out.BucketKeyEnabled), true},
		{"Metadata length", len(out.Metadata), 2},
	}
	for _, check := range checks {
		if check.actual != check.expect {
			t.Errorf("%s: expect %v, got %v", check.name, check.expect, check.actual)
		}
	}
}

func TestSanity_Response_GetObject(t *testing.T) {
	// crc32 of "hello"
	const crc = "NhCmhg=="

	for name, tt := range map[string]struct {
		checksum    string
		expectRead  string
		expectError bool
	}{
		"matching checksum":    {checksum: crc},
		"mismatched checksum":  {checksum: "AAAAAA==", expectError: true},
		"no checksum returned": {},
	} {
		t.Run(name, func(t *testing.T) {
			header := map[string]string{
				"Content-Length": "5",
				"Content-Type":   "text/plain",
				"ETag":           `"e"`,
				"x-amz-meta-foo": "bar",
			}
			if tt.checksum != "" {
				header["x-amz-checksum-crc32"] = tt.checksum
			}

			c, _ := sanityClient(sanityResp{status: 200, header: header, body: "hello"})
			out, err := c.GetObject(context.Background(), &GetObjectInput{Bucket: sanityBucket, Key: sanityKey, ChecksumMode: types.ChecksumModeEnabled})
			if err != nil {
				t.Fatal(err)
			}
			defer out.Body.Close()

			body, err := io.ReadAll(out.Body)
			if tt.expectError {
				if err == nil || !strings.Contains(err.Error(), "checksum did not match") {
					t.Errorf("expect checksum error, got %v", err)
				}
			} else if err != nil {
				t.Errorf("expect no error, got %v", err)
			}
			if string(body) != "hello" {
				t.Errorf("expect body hello, got %q", body)
			}
			if aws.ToInt64(out.ContentLength) != 5 || out.Metadata["foo"] != "bar" || aws.ToString(out.ETag) != `"e"` {
				t.Errorf("unexpected output %+v", out)
			}
		})
	}
}

func TestSanity_Response_GetObjectInvalidExpires(t *testing.T) {
	c, _ := sanityClient(sanityResp{status: 200, header: map[string]string{"Expires": "2023-11-01"}})
	out, err := c.GetObject(context.Background(), &GetObjectInput{Bucket: sanityBucket, Key: sanityKey})
	if err != nil {
		t.Fatal(err)
	}
	out.Body.Close()

	if out.Expires != nil {
		t.Errorf("expect nil Expires, got %v", out.Expires)
	}
	if actual := aws.ToString(out.ExpiresString); actual != "2023-11-01" {
		t.Errorf("expect ExpiresString 2023-11-01, got %q", actual)
	}
}

func TestSanity_Response_GetBucketLocation(t *testing.T) {
	for name, tt := range map[string]struct {
		body   string
		expect types.BucketLocationConstraint
	}{
		"region":        {body: sanityXML(`<LocationConstraint ` + sanityNS + `>us-west-2</LocationConstraint>`), expect: "us-west-2"},
		"EU":            {body: sanityXML(`<LocationConstraint ` + sanityNS + `>EU</LocationConstraint>`), expect: "EU"},
		"empty element": {body: sanityXML(`<LocationConstraint ` + sanityNS + `/>`), expect: ""},
		"empty body":    {body: "", expect: ""},
	} {
		t.Run(name, func(t *testing.T) {
			c, _ := sanityClient(sanityResp{status: 200, body: tt.body})
			out, err := c.GetBucketLocation(context.Background(), &GetBucketLocationInput{Bucket: sanityBucket})
			if err != nil {
				t.Fatal(err)
			}
			if out.LocationConstraint != tt.expect {
				t.Errorf("expect %q, got %q", tt.expect, out.LocationConstraint)
			}
		})
	}
}

func TestSanity_Response_ListObjectsV2(t *testing.T) {
	c, _ := sanityClient(sanityResp{status: 200, body: sanityXML(`<ListBucketResult ` + sanityNS + `>` +
		`<Name>my-bucket</Name><Prefix>p/</Prefix><KeyCount>2</KeyCount><MaxKeys>1000</MaxKeys><Delimiter>/</Delimiter><EncodingType>url</EncodingType>` +
		`<IsTruncated>true</IsTruncated><NextContinuationToken>tok</NextContinuationToken>` +
		`<Contents><Key>a&amp;b</Key><LastModified>2006-01-02T15:04:05.000Z</LastModified><ETag>&quot;e1&quot;</ETag><Size>10</Size><StorageClass>STANDARD</StorageClass><Owner><ID>o1</ID><DisplayName>own</DisplayName></Owner></Contents>` +
		`<Contents><Key>b</Key><LastModified>2006-01-02T15:04:05Z</LastModified><Size>0</Size><StorageClass>NEW_CLASS</StorageClass></Contents>` +
		`<CommonPrefixes><Prefix>p/x/</Prefix></CommonPrefixes><CommonPrefixes><Prefix>p/y/</Prefix></CommonPrefixes>` +
		`</ListBucketResult>`)})

	out, err := c.ListObjectsV2(context.Background(), &ListObjectsV2Input{Bucket: sanityBucket})
	if err != nil {
		t.Fatal(err)
	}

	if aws.ToString(out.Name) != "my-bucket" || aws.ToString(out.Prefix) != "p/" || aws.ToString(out.Delimiter) != "/" ||
		aws.ToInt32(out.KeyCount) != 2 || aws.ToInt32(out.MaxKeys) != 1000 || out.EncodingType != types.EncodingTypeUrl ||
		!aws.ToBool(out.IsTruncated) || aws.ToString(out.NextContinuationToken) != "tok" {
		t.Errorf("unexpected output %+v", out)
	}
	if len(out.Contents) != 2 {
		t.Fatalf("expect 2 objects, got %d", len(out.Contents))
	}
	first := out.Contents[0]
	if aws.ToString(first.Key) != "a&b" || aws.ToString(first.ETag) != `"e1"` || aws.ToInt64(first.Size) != 10 ||
		first.StorageClass != types.ObjectStorageClassStandard || aws.ToString(first.Owner.ID) != "o1" ||
		!first.LastModified.UTC().Equal(time.Date(2006, 1, 2, 15, 4, 5, 0, time.UTC)) {
		t.Errorf("unexpected first object %+v", first)
	}
	if out.Contents[1].StorageClass != "NEW_CLASS" {
		t.Errorf("expect unknown storage class to be kept, got %q", out.Contents[1].StorageClass)
	}
	if len(out.CommonPrefixes) != 2 || aws.ToString(out.CommonPrefixes[0].Prefix) != "p/x/" || aws.ToString(out.CommonPrefixes[1].Prefix) != "p/y/" {
		t.Errorf("unexpected common prefixes %+v", out.CommonPrefixes)
	}
}

func TestSanity_Response_Lists(t *testing.T) {
	t.Run("ListBuckets", func(t *testing.T) {
		c, _ := sanityClient(sanityResp{status: 200, body: sanityXML(`<ListAllMyBucketsResult ` + sanityNS + `><Owner><ID>o</ID><DisplayName>d</DisplayName></Owner>` +
			`<Buckets><Bucket><Name>a</Name><CreationDate>2020-01-01T00:00:00.000Z</CreationDate><BucketRegion>us-west-2</BucketRegion></Bucket><Bucket><Name>b</Name></Bucket></Buckets>` +
			`<ContinuationToken>t</ContinuationToken></ListAllMyBucketsResult>`)})
		out, err := c.ListBuckets(context.Background(), &ListBucketsInput{})
		if err != nil {
			t.Fatal(err)
		}
		if len(out.Buckets) != 2 || aws.ToString(out.Buckets[0].Name) != "a" || aws.ToString(out.Buckets[0].BucketRegion) != "us-west-2" ||
			!out.Buckets[0].CreationDate.UTC().Equal(time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)) || out.Buckets[1].CreationDate != nil ||
			aws.ToString(out.Owner.ID) != "o" || aws.ToString(out.ContinuationToken) != "t" {
			t.Errorf("unexpected output %+v", out)
		}
	})

	t.Run("GetBucketAcl", func(t *testing.T) {
		c, _ := sanityClient(sanityResp{status: 200, body: sanityXML(`<AccessControlPolicy ` + sanityNS + `><Owner><ID>o</ID></Owner><AccessControlList>` +
			`<Grant><Grantee xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xsi:type="CanonicalUser"><ID>u</ID><DisplayName>n</DisplayName></Grantee><Permission>FULL_CONTROL</Permission></Grant>` +
			`<Grant><Grantee xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xsi:type="Group"><URI>http://acs.amazonaws.com/groups/global/AllUsers</URI></Grantee><Permission>READ</Permission></Grant>` +
			`</AccessControlList></AccessControlPolicy>`)})
		out, err := c.GetBucketAcl(context.Background(), &GetBucketAclInput{Bucket: sanityBucket})
		if err != nil {
			t.Fatal(err)
		}
		if len(out.Grants) != 2 || out.Grants[0].Grantee.Type != types.TypeCanonicalUser || aws.ToString(out.Grants[0].Grantee.ID) != "u" ||
			out.Grants[0].Permission != types.PermissionFullControl || out.Grants[1].Grantee.Type != types.TypeGroup ||
			aws.ToString(out.Grants[1].Grantee.URI) != "http://acs.amazonaws.com/groups/global/AllUsers" || out.Grants[1].Permission != types.PermissionRead {
			t.Errorf("unexpected grants %+v", out.Grants)
		}
	})

	t.Run("GetObjectTagging empty", func(t *testing.T) {
		c, _ := sanityClient(sanityResp{status: 200, body: sanityXML(`<Tagging ` + sanityNS + `><TagSet></TagSet></Tagging>`)})
		out, err := c.GetObjectTagging(context.Background(), &GetObjectTaggingInput{Bucket: sanityBucket, Key: sanityKey})
		if err != nil {
			t.Fatal(err)
		}
		if len(out.TagSet) != 0 {
			t.Errorf("expect no tags, got %+v", out.TagSet)
		}
	})

	t.Run("DeleteObjects", func(t *testing.T) {
		c, _ := sanityClient(sanityResp{status: 200, body: sanityXML(`<DeleteResult ` + sanityNS + `>` +
			`<Deleted><Key>a</Key><VersionId>v</VersionId><DeleteMarker>true</DeleteMarker><DeleteMarkerVersionId>dm</DeleteMarkerVersionId></Deleted>` +
			`<Error><Key>b</Key><Code>AccessDenied</Code><Message>denied</Message></Error></DeleteResult>`)})
		out, err := c.DeleteObjects(context.Background(), &DeleteObjectsInput{Bucket: sanityBucket, Delete: &types.Delete{Objects: []types.ObjectIdentifier{{Key: aws.String("a")}}}})
		if err != nil {
			t.Fatal(err)
		}
		if len(out.Deleted) != 1 || aws.ToString(out.Deleted[0].Key) != "a" || !aws.ToBool(out.Deleted[0].DeleteMarker) || aws.ToString(out.Deleted[0].DeleteMarkerVersionId) != "dm" ||
			len(out.Errors) != 1 || aws.ToString(out.Errors[0].Key) != "b" || aws.ToString(out.Errors[0].Code) != "AccessDenied" {
			t.Errorf("unexpected output %+v", out)
		}
	})

	t.Run("CopyObject", func(t *testing.T) {
		c, _ := sanityClient(sanityResp{status: 200, header: map[string]string{"x-amz-version-id": "v", "x-amz-copy-source-version-id": "sv"},
			body: sanityXML(`<CopyObjectResult ` + sanityNS + `><ETag>"e"</ETag><LastModified>2006-01-02T15:04:05.000Z</LastModified><ChecksumCRC32>AAAAAA==</ChecksumCRC32></CopyObjectResult>`)})
		out, err := c.CopyObject(context.Background(), &CopyObjectInput{Bucket: sanityBucket, Key: sanityKey, CopySource: aws.String("src/key")})
		if err != nil {
			t.Fatal(err)
		}
		if aws.ToString(out.VersionId) != "v" || aws.ToString(out.CopySourceVersionId) != "sv" || out.CopyObjectResult == nil ||
			aws.ToString(out.CopyObjectResult.ETag) != `"e"` || aws.ToString(out.CopyObjectResult.ChecksumCRC32) != "AAAAAA==" {
			t.Errorf("unexpected output %+v", out)
		}
	})
}

func TestSanity_Response_HeadBucket(t *testing.T) {
	c, _ := sanityClient(sanityResp{status: 200, header: map[string]string{
		"x-amz-bucket-region": "us-west-2", "x-amz-access-point-alias": "true", "x-amz-bucket-location-type": "AvailabilityZone", "x-amz-bucket-location-name": "usw2-az1",
	}})
	out, err := c.HeadBucket(context.Background(), &HeadBucketInput{Bucket: sanityBucket})
	if err != nil {
		t.Fatal(err)
	}
	if aws.ToString(out.BucketRegion) != "us-west-2" || !aws.ToBool(out.AccessPointAlias) || out.BucketLocationType != types.LocationTypeAvailabilityZone || aws.ToString(out.BucketLocationName) != "usw2-az1" {
		t.Errorf("unexpected output %+v", out)
	}
}

func TestSanity_Response_SelectObjectContent(t *testing.T) {
	var buf bytes.Buffer
	enc := eventstream.NewEncoder()
	for _, ev := range []struct{ typ, contentType, payload string }{
		{"Records", "application/octet-stream", "a,b\n1,2\n"},
		{"Stats", "text/xml", "<Stats><BytesScanned>10</BytesScanned><BytesProcessed>10</BytesProcessed><BytesReturned>4</BytesReturned></Stats>"},
		{"End", "", ""},
	} {
		msg := eventstream.Message{Headers: eventstream.Headers{
			{Name: ":message-type", Value: eventstream.StringValue("event")},
			{Name: ":event-type", Value: eventstream.StringValue(ev.typ)},
		}, Payload: []byte(ev.payload)}
		if ev.contentType != "" {
			msg.Headers = append(msg.Headers, eventstream.Header{Name: ":content-type", Value: eventstream.StringValue(ev.contentType)})
		}
		if err := enc.Encode(&buf, msg); err != nil {
			t.Fatal(err)
		}
	}

	c, _ := sanityClient(sanityResp{status: 200, body: buf.String()})
	out, err := c.SelectObjectContent(context.Background(), &SelectObjectContentInput{
		Bucket: sanityBucket, Key: sanityKey, Expression: aws.String("select * from s3object"), ExpressionType: types.ExpressionTypeSql,
		InputSerialization:  &types.InputSerialization{CSV: &types.CSVInput{}},
		OutputSerialization: &types.OutputSerialization{CSV: &types.CSVOutput{}},
	})
	if err != nil {
		t.Fatal(err)
	}

	stream := out.GetStream()
	defer stream.Close()

	var records string
	var scanned int64
	var kinds []string
	for ev := range stream.Events() {
		switch v := ev.(type) {
		case *types.SelectObjectContentEventStreamMemberRecords:
			kinds = append(kinds, "records")
			records += string(v.Value.Payload)
		case *types.SelectObjectContentEventStreamMemberStats:
			kinds = append(kinds, "stats")
			scanned = aws.ToInt64(v.Value.Details.BytesScanned)
		case *types.SelectObjectContentEventStreamMemberEnd:
			kinds = append(kinds, "end")
		}
	}
	if err := stream.Err(); err != nil {
		t.Fatal(err)
	}
	if records != "a,b\n1,2\n" || scanned != 10 || strings.Join(kinds, ",") != "records,stats,end" {
		t.Errorf("unexpected events %v records=%q scanned=%d", kinds, records, scanned)
	}
}

// ---- errors ----

type sanityErr struct {
	code, message string
	status        int
	requestID     string
	hostID        string
}

func sanityDescribe(t *testing.T, err error) sanityErr {
	t.Helper()
	if err == nil {
		t.Fatal("expect error, got none")
	}

	var out sanityErr
	var api smithy.APIError
	if !errors.As(err, &api) {
		t.Fatalf("expect smithy.APIError, got %T: %v", err, err)
	}
	out.code, out.message = api.ErrorCode(), api.ErrorMessage()

	var status interface{ HTTPStatusCode() int }
	if errors.As(err, &status) {
		out.status = status.HTTPStatusCode()
	}
	var rid interface{ ServiceRequestID() string }
	if errors.As(err, &rid) {
		out.requestID = rid.ServiceRequestID()
	}
	var hid interface{ ServiceHostID() string }
	if errors.As(err, &hid) {
		out.hostID = hid.ServiceHostID()
	}
	return out
}

func TestSanity_Error_StatusCodeWhenThereIsNoCode(t *testing.T) {
	ids := map[string]string{"x-amz-request-id": "HDRREQ", "x-amz-id-2": "HDRHOST"}

	for name, tt := range map[string]struct {
		call       func(ctx context.Context, c *Client) error
		resp       sanityResp
		expectCode string
	}{
		"HeadObject 404":            {call: sanityHead, resp: sanityResp{404, ids, ""}, expectCode: "NotFound"},
		"HeadObject 403":            {call: sanityHead, resp: sanityResp{403, ids, ""}, expectCode: "Forbidden"},
		"HeadObject 301":            {call: sanityHead, resp: sanityResp{301, ids, ""}, expectCode: "MovedPermanently"},
		"HeadObject 400":            {call: sanityHead, resp: sanityResp{400, ids, ""}, expectCode: "BadRequest"},
		"HeadObject 412":            {call: sanityHead, resp: sanityResp{412, ids, ""}, expectCode: "PreconditionFailed"},
		"HeadObject 500":            {call: sanityHead, resp: sanityResp{500, ids, ""}, expectCode: "InternalServerError"},
		"HeadObject 503":            {call: sanityHead, resp: sanityResp{503, ids, ""}, expectCode: "ServiceUnavailable"},
		"HeadBucket 404":            {call: sanityHeadBucket, resp: sanityResp{404, ids, ""}, expectCode: "NotFound"},
		"HeadBucket 403":            {call: sanityHeadBucket, resp: sanityResp{403, ids, ""}, expectCode: "Forbidden"},
		"GetObject 404 empty body":  {call: sanityGet, resp: sanityResp{404, ids, ""}, expectCode: "NotFound"},
		"GetObject 404 whitespace":  {call: sanityGet, resp: sanityResp{404, ids, "  \n"}, expectCode: "NotFound"},
		"ListObjectsV2 html body":   {call: sanityList, resp: sanityResp{500, ids, "<html><body>oops</body></html>"}, expectCode: "InternalServerError"},
		"ListObjectsV2 plain body":  {call: sanityList, resp: sanityResp{400, ids, "bad"}, expectCode: "BadRequest"},
		"ListObjectsV2 empty Error": {call: sanityList, resp: sanityResp{400, ids, sanityXML("<Error/>")}, expectCode: "BadRequest"},
	} {
		t.Run(name, func(t *testing.T) {
			c, _ := sanityClient(tt.resp)
			got := sanityDescribe(t, tt.call(context.Background(), c))
			if got.code != tt.expectCode {
				t.Errorf("expect code %q, got %q", tt.expectCode, got.code)
			}
			if got.status != tt.resp.status {
				t.Errorf("expect status %d, got %d", tt.resp.status, got.status)
			}
			if got.requestID != "HDRREQ" || got.hostID != "HDRHOST" {
				t.Errorf("expect ids from the headers, got %q and %q", got.requestID, got.hostID)
			}
		})
	}

	t.Run("a code or message in the body wins", func(t *testing.T) {
		c, _ := sanityClient(sanityResp{400, ids, sanityXML("<Error><Code>X</Code></Error>")})
		if got := sanityDescribe(t, sanityList(context.Background(), c)); got.code != "X" {
			t.Errorf("expect code X, got %q", got.code)
		}
	})
}

func TestSanity_Error_NotFoundIsTyped(t *testing.T) {
	for name, call := range map[string]func(ctx context.Context, c *Client) error{"HeadObject": sanityHead, "HeadBucket": sanityHeadBucket} {
		t.Run(name, func(t *testing.T) {
			c, _ := sanityClient(sanityResp{status: 404})
			var nf *types.NotFound
			if err := call(context.Background(), c); !errors.As(err, &nf) {
				t.Errorf("expect *types.NotFound, got %T: %v", err, err)
			}
		})
	}
}

func TestSanity_Error_ModeledErrors(t *testing.T) {
	ids := map[string]string{"x-amz-request-id": "HDRREQ", "x-amz-id-2": "HDRHOST"}

	t.Run("NoSuchKey", func(t *testing.T) {
		c, _ := sanityClient(sanityResp{404, ids, sanityErrorBody("NoSuchKey", "The specified key does not exist.")})
		err := sanityGet(context.Background(), c)

		var nsk *types.NoSuchKey
		if !errors.As(err, &nsk) {
			t.Fatalf("expect *types.NoSuchKey, got %T: %v", err, err)
		}
		if aws.ToString(nsk.Message) != "The specified key does not exist." {
			t.Errorf("unexpected message %q", aws.ToString(nsk.Message))
		}
		if got := sanityDescribe(t, err); got.code != "NoSuchKey" || got.status != 404 || got.requestID != "HDRREQ" || got.hostID != "HDRHOST" {
			t.Errorf("unexpected error %+v", got)
		}
	})

	t.Run("NoSuchBucket", func(t *testing.T) {
		c, _ := sanityClient(sanityResp{404, ids, sanityErrorBody("NoSuchBucket", "no bucket")})
		var e *types.NoSuchBucket
		if err := sanityList(context.Background(), c); !errors.As(err, &e) {
			t.Errorf("expect *types.NoSuchBucket, got %T: %v", err, err)
		}
	})

	t.Run("BucketAlreadyOwnedByYou", func(t *testing.T) {
		c, _ := sanityClient(sanityResp{409, ids, sanityErrorBody("BucketAlreadyOwnedByYou", "yours")})
		_, err := c.CreateBucket(context.Background(), &CreateBucketInput{Bucket: sanityBucket})
		var e *types.BucketAlreadyOwnedByYou
		if !errors.As(err, &e) {
			t.Errorf("expect *types.BucketAlreadyOwnedByYou, got %T: %v", err, err)
		}
	})

	t.Run("unmodeled code", func(t *testing.T) {
		c, _ := sanityClient(sanityResp{503, ids, sanityErrorBody("SlowDown", "Please reduce your request rate.")})
		got := sanityDescribe(t, sanityGet(context.Background(), c))
		if got.code != "SlowDown" || got.message != "Please reduce your request rate." || got.status != 503 {
			t.Errorf("unexpected error %+v", got)
		}
	})

	t.Run("code without a message", func(t *testing.T) {
		c, _ := sanityClient(sanityResp{400, ids, sanityXML("<Error><Code>X</Code></Error>")})
		got := sanityDescribe(t, sanityGet(context.Background(), c))
		if got.code != "X" || got.message != "UnknownError" {
			t.Errorf("unexpected error %+v", got)
		}
	})

	t.Run("malformed body", func(t *testing.T) {
		c, _ := sanityClient(sanityResp{400, ids, "<Error><Code>Bad"})
		if err := sanityGet(context.Background(), c); err == nil || !strings.Contains(err.Error(), "XML syntax error") {
			t.Errorf("expect an xml syntax error, got %v", err)
		}
	})
}

func TestSanity_Error_IDs(t *testing.T) {
	for name, tt := range map[string]struct {
		header                    map[string]string
		expectRequest, expectHost string
	}{
		"from the headers":              {header: map[string]string{"x-amz-request-id": "HDRREQ", "x-amz-id-2": "HDRHOST"}, expectRequest: "HDRREQ", expectHost: "HDRHOST"},
		"from the body without headers": {header: map[string]string{"Content-Type": "application/xml"}, expectRequest: "BODYREQ", expectHost: "BODYHOST"},
		"headers win over the body":     {header: map[string]string{"x-amz-request-id": "HDRREQ", "x-amz-id-2": "HDRHOST"}, expectRequest: "HDRREQ", expectHost: "HDRHOST"},
	} {
		t.Run(name, func(t *testing.T) {
			c, _ := sanityClient(sanityResp{404, tt.header, sanityErrorBody("NoSuchKey", "m")})
			got := sanityDescribe(t, sanityGet(context.Background(), c))
			if got.requestID != tt.expectRequest || got.hostID != tt.expectHost {
				t.Errorf("expect ids %q and %q, got %q and %q", tt.expectRequest, tt.expectHost, got.requestID, got.hostID)
			}
		})
	}

	t.Run("body ids are kept when the code comes from the status", func(t *testing.T) {
		c, _ := sanityClient(sanityResp{409, nil, sanityXML("<Error><RequestId>BODYREQ</RequestId><HostId>BODYHOST</HostId></Error>")})
		got := sanityDescribe(t, sanityGet(context.Background(), c))
		if got.code != "Conflict" || got.requestID != "BODYREQ" || got.hostID != "BODYHOST" {
			t.Errorf("unexpected error %+v", got)
		}
	})
}

func TestSanity_Error_StatusOK(t *testing.T) {
	// S3 can return an error in the body of a 200 response, which is retried
	// as a 5xx
	for name, call := range map[string]sanityCall{
		"CopyObject": func(ctx context.Context, c *Client) error {
			_, err := c.CopyObject(ctx, &CopyObjectInput{Bucket: sanityBucket, Key: sanityKey, CopySource: aws.String("src/key")})
			return err
		},
		"CompleteMultipartUpload": func(ctx context.Context, c *Client) error {
			_, err := c.CompleteMultipartUpload(ctx, &CompleteMultipartUploadInput{Bucket: sanityBucket, Key: sanityKey, UploadId: aws.String("u")})
			return err
		},
		"UploadPartCopy": func(ctx context.Context, c *Client) error {
			_, err := c.UploadPartCopy(ctx, &UploadPartCopyInput{Bucket: sanityBucket, Key: sanityKey, UploadId: aws.String("u"), PartNumber: aws.Int32(1), CopySource: aws.String("a/b")})
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			c, _ := sanityClient(sanityResp{200, map[string]string{"x-amz-request-id": "HDRREQ", "x-amz-id-2": "HDRHOST"}, sanityErrorBody("InternalError", "We encountered an internal error. Please try again.")})
			got := sanityDescribe(t, call(context.Background(), c))
			if got.code != "InternalError" || got.message != "We encountered an internal error. Please try again." || got.status != 500 {
				t.Errorf("unexpected error %+v", got)
			}
		})
	}

	t.Run("an empty 200 is not an error", func(t *testing.T) {
		c, _ := sanityClient(sanityResp{status: 200})
		_, err := c.CopyObject(context.Background(), &CopyObjectInput{Bucket: sanityBucket, Key: sanityKey, CopySource: aws.String("src/key")})
		if err != nil {
			t.Errorf("expect no error, got %v", err)
		}
	})
}

func sanityHead(ctx context.Context, c *Client) error {
	_, err := c.HeadObject(ctx, &HeadObjectInput{Bucket: sanityBucket, Key: sanityKey})
	return err
}

func sanityHeadBucket(ctx context.Context, c *Client) error {
	_, err := c.HeadBucket(ctx, &HeadBucketInput{Bucket: sanityBucket})
	return err
}

func sanityGet(ctx context.Context, c *Client) error {
	out, err := c.GetObject(ctx, &GetObjectInput{Bucket: sanityBucket, Key: sanityKey})
	if out != nil && out.Body != nil {
		out.Body.Close()
	}
	return err
}

func sanityList(ctx context.Context, c *Client) error {
	_, err := c.ListObjectsV2(ctx, &ListObjectsV2Input{Bucket: sanityBucket})
	return err
}
