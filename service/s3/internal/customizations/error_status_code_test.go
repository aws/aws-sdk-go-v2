package customizations

import "testing"

func TestDeriveErrorBody(t *testing.T) {
	cases := map[string]struct {
		status int
		body   string
		expect string
	}{
		"empty body": {
			status: 404,
			expect: "<Error><Code>NotFound</Code><Message>Not Found</Message></Error>",
		},
		"whitespace body": {
			status: 403,
			body:   "  \n",
			expect: "<Error><Code>Forbidden</Code><Message>Forbidden</Message></Error>",
		},
		"multi word status": {
			status: 503,
			expect: "<Error><Code>ServiceUnavailable</Code><Message>Service Unavailable</Message></Error>",
		},
		"html body": {
			status: 500,
			body:   "<html><body>oops</body></html>",
			expect: "<Error><Code>InternalServerError</Code><Message>Internal Server Error</Message></Error>",
		},
		"plain text body": {
			status: 400,
			body:   "bad",
			expect: "<Error><Code>BadRequest</Code><Message>Bad Request</Message></Error>",
		},
		"empty error element keeps ids": {
			status: 409,
			body:   "<Error><RequestId>r&amp;1</RequestId><HostId>h</HostId></Error>",
			expect: "<Error><Code>Conflict</Code><Message>Conflict</Message><RequestId>r&amp;1</RequestId><HostId>h</HostId></Error>",
		},
		"code and message": {
			status: 404,
			body:   "<Error><Code>NoSuchKey</Code><Message>m</Message></Error>",
			expect: "<Error><Code>NoSuchKey</Code><Message>m</Message></Error>",
		},
		"code only": {
			status: 400,
			body:   "<Error><Code>X</Code></Error>",
			expect: "<Error><Code>X</Code></Error>",
		},
		"message only": {
			status: 400,
			body:   "<Error><Message>m</Message></Error>",
			expect: "<Error><Message>m</Message></Error>",
		},
		"malformed xml": {
			status: 400,
			body:   "<Error><Code>Bad",
			expect: "<Error><Code>Bad",
		},
		"unknown status": {
			status: 599,
			expect: "",
		},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			if actual := string(deriveErrorBody(c.status, []byte(c.body))); actual != c.expect {
				t.Errorf("expect %q, got %q", c.expect, actual)
			}
		})
	}
}
