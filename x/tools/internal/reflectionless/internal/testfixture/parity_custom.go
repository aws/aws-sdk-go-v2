package testfixture

import "github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

// Price is not generated. Its Money field has a pointer-receiver marshaler.
type Price struct {
	Amount Money `dynamodbav:"amount"`
}

// StringSet encodes itself as a string set.
type StringSet []string

// MarshalDynamoDBAttributeValue encodes the set as SS.
func (s StringSet) MarshalDynamoDBAttributeValue() (types.AttributeValue, error) {
	return &types.AttributeValueMemberSS{Value: s}, nil
}

// Status decodes NULL as "unknown".
type Status struct {
	V string
}

// UnmarshalDynamoDBAttributeValue decodes S values and maps NULL to "unknown".
func (s *Status) UnmarshalDynamoDBAttributeValue(av types.AttributeValue) error {
	switch v := av.(type) {
	case *types.AttributeValueMemberNULL:
		s.V = "unknown"
	case *types.AttributeValueMemberS:
		s.V = v.Value
	}
	return nil
}
