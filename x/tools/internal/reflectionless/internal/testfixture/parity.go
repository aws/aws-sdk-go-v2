package testfixture

import (
	"time"

	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
)

//go:generate go run ../../../../cmd/reflectionless/main.go

// EmbedBase is embedded by EmbedFallback and by Order in order.go.
type EmbedBase struct {
	ID string `dynamodbav:"id"`
}

// EmbedFallback embeds a generated struct and has a field that attributevalue
// encodes with its tag options.
type EmbedFallback struct {
	EmbedBase
	Name    string    `dynamodbav:"name"`
	Created time.Time `dynamodbav:"created,omitempty"`
	Tags    []string  `dynamodbav:"tags,stringset"`
}

// EmbedShadow embeds a generated struct and a struct from another file, so
// its fields are encoded by attributevalue as a whole.
type EmbedShadow struct {
	EmbedBase
	ForeignFields
	Label string `dynamodbav:"label"`
}

// Uint8Item spells its binary field as []uint8.
type Uint8Item struct {
	Data  []uint8   `dynamodbav:"data"`
	Lists [][]uint8 `dynamodbav:"lists"`
}

// FoldItem exercises case-insensitive attribute name matching.
type FoldItem struct {
	Name  string
	Email string `dynamodbav:"email"`
	Kind  string
	KIND  string
}

// Listing holds fields whose marshalers are only reachable when the field is
// addressable.
type Listing struct {
	Price Price    `dynamodbav:"price"`
	Pair  [2]Money `dynamodbav:"pair"`
}

// SetTypeItem holds a named slice type with a value-receiver marshaler.
type SetTypeItem struct {
	Tags StringSet `dynamodbav:"tags"`
}

// Ticket holds a value field whose type has an Unmarshaler.
type Ticket struct {
	State Status `dynamodbav:"state"`
}

// ParentItem holds a nested struct value.
type ParentItem struct {
	Child Pair `dynamodbav:"child"`
}

// Pair is a nested struct with two fields.
type Pair struct {
	A string `dynamodbav:"a"`
	B string `dynamodbav:"b"`
}

// Scalars holds direct fields decoded from unexpected attribute types.
type Scalars struct {
	Count  int               `dynamodbav:"count"`
	Data   []byte            `dynamodbav:"data"`
	Labels map[string]string `dynamodbav:"labels"`
	Tags   []string          `dynamodbav:"tags"`
	Nums   []int             `dynamodbav:"nums"`
	Flag   bool              `dynamodbav:"flag"`
}

// Stamped embeds a type from another package that implements the marshaler
// interfaces, so attributevalue encodes the whole struct with its methods.
type Stamped struct {
	attributevalue.UnixTime
	Note string `dynamodbav:"note"`
}
