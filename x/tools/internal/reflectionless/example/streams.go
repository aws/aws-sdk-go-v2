package example

//go:generate go run ../../../cmd/reflectionless/main.go -target dynamodb,streams

// ChangeEvent demonstrates generating both DynamoDB and DynamoDB Streams
// attribute-value methods for the same model.
type ChangeEvent struct {
	PartitionKey string `dynamodbav:"pk"`
	SortKey      string `dynamodbav:"sk"`
	Sequence     int64  `dynamodbav:"sequence"`
	Payload      []byte `dynamodbav:"payload"`
}
