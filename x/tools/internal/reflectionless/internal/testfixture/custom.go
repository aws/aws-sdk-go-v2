package testfixture

import (
	"strconv"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// Money is a custom named value with a pointer-receiver SDK marshaler.
type Money struct {
	Cents int64
}

// MarshalDynamoDBAttributeValue encodes Money as a DynamoDB number.
func (m *Money) MarshalDynamoDBAttributeValue() (types.AttributeValue, error) {
	return &types.AttributeValueMemberN{Value: strconv.FormatInt(m.Cents, 10)}, nil
}

// FallbackChild is a custom nested value used to verify nil fallback encoding.
type FallbackChild struct {
	Name string `dynamodbav:"name"`
}
