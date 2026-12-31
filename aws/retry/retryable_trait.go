package retry

import (
	"errors"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/smithy-go"
	smithytraits "github.com/aws/smithy-go/traits"
)

// schemaError is implemented by modeled error types generated with
// schema-based serde. SmithySchema returns the schema of the error's shape.
type schemaError interface {
	SmithySchema() *smithy.Schema
}

// modeledRetryableTrait returns the smithy.api#retryable trait from the
// schema of the first modeled error in err's chain, and whether the error's
// shape has the trait.
func modeledRetryableTrait(err error) (*smithytraits.Retryable, bool) {
	var v schemaError
	if !errors.As(err, &v) {
		return nil, false
	}
	schema := v.SmithySchema()
	if schema == nil {
		return nil, false
	}
	return smithy.SchemaTrait[*smithytraits.Retryable](schema)
}

// RetryableTrait is a retryable check for modeled errors targeted by the
// smithy.api#retryable trait. An error without the trait is not decided by
// this check, so other checks such as status codes and error codes still
// apply to it.
type RetryableTrait struct{}

// IsErrorRetryable returns true if the error is modeled with the
// smithy.api#retryable trait. Returns unknown otherwise.
func (RetryableTrait) IsErrorRetryable(err error) aws.Ternary {
	if _, ok := modeledRetryableTrait(err); ok {
		return aws.TrueTernary
	}
	return aws.UnknownTernary
}

// ThrottleTrait is a throttle check for modeled errors targeted by the
// smithy.api#retryable trait with throttling set to true. An error without
// the trait, or with throttling unset, is not decided by this check, so other
// checks such as error codes still apply to it.
type ThrottleTrait struct{}

// IsErrorThrottle returns true if the error is modeled with the
// smithy.api#retryable trait and throttling set to true. Returns unknown
// otherwise.
func (ThrottleTrait) IsErrorThrottle(err error) aws.Ternary {
	if trait, ok := modeledRetryableTrait(err); ok && trait.Throttling {
		return aws.TrueTernary
	}
	return aws.UnknownTernary
}
