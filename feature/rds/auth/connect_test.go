package auth_test

import (
	"context"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/rds/auth"
)

func TestBuildAuthToken(t *testing.T) {
	cases := []struct {
		endpoint      string
		region        string
		user          string
		expectedRegex string
		expectedError string
	}{
		{
			endpoint:      "https://prod-instance.us-east-1.rds.amazonaws.com:3306",
			region:        "us-west-2",
			user:          "mysqlUser",
			expectedRegex: `^prod-instance\.us-east-1\.rds\.amazonaws\.com:3306\?Action=connect.*?DBUser=mysqlUser.*`,
		},
		{
			endpoint:      "prod-instance.us-east-1.rds.amazonaws.com:3306",
			region:        "us-west-2",
			user:          "mysqlUser",
			expectedRegex: `^prod-instance\.us-east-1\.rds\.amazonaws\.com:3306\?Action=connect.*?DBUser=mysqlUser.*`,
		},
		{
			endpoint:      "prod-instance.us-east-1.rds.amazonaws.com",
			region:        "us-west-2",
			user:          "mysqlUser",
			expectedError: "port",
		},
		{
			endpoint:      "prod-instance.us-east-1.rds.amazonaws.com:kakasdkasd",
			region:        "us-west-2",
			user:          "mysqlUser",
			expectedError: "port",
		},
	}

	for _, c := range cases {
		creds := &staticCredentials{AccessKey: "AKID", SecretKey: "SECRET", Session: "SESSION"}
		url, err := auth.BuildAuthToken(context.Background(), c.endpoint, c.region, c.user, creds)
		if len(c.expectedError) > 0 {
			if err != nil {
				if !strings.Contains(err.Error(), c.expectedError) {
					t.Fatalf("expect err: %v, actual err: %v", c.expectedError, err)
				} else {
					continue
				}
			} else {
				t.Fatalf("expect err: %v, actual err: %v", c.expectedError, err)
			}
		} else if err != nil {
			t.Fatalf("expect no err, got: %v", err)
		}

		if re, a := regexp.MustCompile(c.expectedRegex), url; !re.MatchString(a) {
			t.Errorf("expect %s to match %s", re, a)
		}
	}
}

func TestBuildAuthToken_CredentialExpiry(t *testing.T) {
	cases := []struct {
		name              string
		credentials       *staticCredentials
		expectedExpiryMin int64
		expectedExpiryMax int64
	}{
		{
			name:              "static credentials",
			credentials:       &staticCredentials{AccessKey: "AKID", SecretKey: "SECRET", Session: "SESSION"},
			expectedExpiryMin: 900,
			expectedExpiryMax: 900,
		},
		{
			name: "expiring credentials with less than default remaining lifetime",
			credentials: &staticCredentials{
				AccessKey: "AKID", SecretKey: "SECRET", Session: "SESSION",
				CanExpire: true, Expires: time.Now().Add(5 * time.Minute),
			},
			// Signing happens after the expiry time is captured, so
			// the remaining lifetime is slightly under 5 minutes.
			expectedExpiryMin: 295,
			expectedExpiryMax: 300,
		},
		{
			name: "expiring credentials with more than default remaining lifetime",
			credentials: &staticCredentials{
				AccessKey: "AKID", SecretKey: "SECRET", Session: "SESSION",
				CanExpire: true, Expires: time.Now().Add(2 * time.Hour),
			},
			expectedExpiryMin: 900,
			expectedExpiryMax: 900,
		},
		{
			name: "expired credentials preserve default expiry",
			credentials: &staticCredentials{
				AccessKey: "AKID", SecretKey: "SECRET", Session: "SESSION",
				CanExpire: true, Expires: time.Now().Add(-5 * time.Minute),
			},
			expectedExpiryMin: 900,
			expectedExpiryMax: 900,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			token, err := auth.BuildAuthToken(context.Background(),
				"prod-instance.us-east-1.rds.amazonaws.com:3306", "us-west-2", "mysqlUser", c.credentials)
			if err != nil {
				t.Fatalf("expect no err, got: %v", err)
			}

			u, err := url.Parse("https://" + token)
			if err != nil {
				t.Fatalf("expect valid token URL, got: %v", err)
			}

			expiry, err := strconv.ParseInt(u.Query().Get("X-Amz-Expires"), 10, 64)
			if err != nil {
				t.Fatalf("expect valid X-Amz-Expires, got: %v", err)
			}

			if expiry < c.expectedExpiryMin || expiry > c.expectedExpiryMax {
				t.Errorf("expect X-Amz-Expires between %d and %d, got %d", c.expectedExpiryMin, c.expectedExpiryMax, expiry)
			}
		})
	}
}

type staticCredentials struct {
	AccessKey, SecretKey, Session string
	CanExpire                     bool
	Expires                       time.Time
}

func (s *staticCredentials) Retrieve(ctx context.Context) (aws.Credentials, error) {
	return aws.Credentials{
		AccessKeyID:     s.AccessKey,
		SecretAccessKey: s.SecretKey,
		SessionToken:    s.Session,
		CanExpire:       s.CanExpire,
		Expires:         s.Expires,
	}, nil
}
