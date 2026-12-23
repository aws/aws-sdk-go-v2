package testfixture

import (
	"time"

	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
)

// RefEmbedBase is the SDK-only oracle for EmbedBase.
type RefEmbedBase struct {
	ID string `dynamodbav:"id"`
}

// RefEmbedFallback is the SDK-only oracle for EmbedFallback.
type RefEmbedFallback struct {
	RefEmbedBase
	Name    string    `dynamodbav:"name"`
	Created time.Time `dynamodbav:"created,omitempty"`
	Tags    []string  `dynamodbav:"tags,stringset"`
}

// RefEmbedShadow is the SDK-only oracle for EmbedShadow.
type RefEmbedShadow struct {
	RefEmbedBase
	RefForeignFields
	Label string `dynamodbav:"label"`
}

// RefOrder is the SDK-only oracle for Order.
type RefOrder struct {
	RefEmbedBase
	Total int `dynamodbav:"total"`
}

// RefUint8Item is the SDK-only oracle for Uint8Item.
type RefUint8Item struct {
	Data  []uint8   `dynamodbav:"data"`
	Lists [][]uint8 `dynamodbav:"lists"`
}

// RefFoldItem is the SDK-only oracle for FoldItem.
type RefFoldItem struct {
	Name  string
	Email string `dynamodbav:"email"`
	Kind  string
	KIND  string
}

// RefListing is the SDK-only oracle for Listing.
type RefListing struct {
	Price Price    `dynamodbav:"price"`
	Pair  [2]Money `dynamodbav:"pair"`
}

// RefSetTypeItem is the SDK-only oracle for SetTypeItem.
type RefSetTypeItem struct {
	Tags StringSet `dynamodbav:"tags"`
}

// RefTicket is the SDK-only oracle for Ticket.
type RefTicket struct {
	State Status `dynamodbav:"state"`
}

// RefParentItem is the SDK-only oracle for ParentItem.
type RefParentItem struct {
	Child RefPair `dynamodbav:"child"`
}

// RefPair is the SDK-only oracle for Pair.
type RefPair struct {
	A string `dynamodbav:"a"`
	B string `dynamodbav:"b"`
}

// RefScalars is the SDK-only oracle for Scalars.
type RefScalars struct {
	Count  int               `dynamodbav:"count"`
	Data   []byte            `dynamodbav:"data"`
	Labels map[string]string `dynamodbav:"labels"`
	Tags   []string          `dynamodbav:"tags"`
	Nums   []int             `dynamodbav:"nums"`
	Flag   bool              `dynamodbav:"flag"`
}

// RefStamped is the SDK-only oracle for Stamped.
type RefStamped struct {
	attributevalue.UnixTime
	Note string `dynamodbav:"note"`
}
