package example

//go:generate go run ../../../cmd/reflectionless/main.go

// InventoryItem demonstrates native slice and map encoding, byte slices, and
// optional fields. Its supported fields are generated directly.
type InventoryItem struct {
	ID          string           `dynamodbav:"pk"`
	Name        string           `dynamodbav:"name"`
	Tags        []string         `dynamodbav:"tags"`
	StockBySite map[string]int64 `dynamodbav:"stock_by_site"`
	Checksum    []byte           `dynamodbav:"checksum"`
	Description string           `dynamodbav:"description,omitempty"`
}

// BinarySetItem demonstrates SDK fallback for [][]byte, which the AWS SDK
// represents as a binary set rather than a list of binary values.
type BinarySetItem struct {
	ID     string   `dynamodbav:"pk"`
	Chunks [][]byte `dynamodbav:"chunks"`
}
