package testfixture

import (
	"fmt"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"time"
)

// Reference types intentionally do not implement the generated marshaler
// interface, keeping attributevalue.Marshal/Unmarshal independent as the oracle.

type RefPrimitive struct {
	String  string  `dynamodbav:"string"`
	Bool    bool    `dynamodbav:"bool"`
	Bytes   []byte  `dynamodbav:"bytes"`
	Int     int     `dynamodbav:"int"`
	Int8    int8    `dynamodbav:"int8"`
	Int16   int16   `dynamodbav:"int16"`
	Int32   int32   `dynamodbav:"int32"`
	Int64   int64   `dynamodbav:"int64"`
	Uint    uint    `dynamodbav:"uint"`
	Uint8   uint8   `dynamodbav:"uint8"`
	Uint16  uint16  `dynamodbav:"uint16"`
	Uint32  uint32  `dynamodbav:"uint32"`
	Uint64  uint64  `dynamodbav:"uint64"`
	Float32 float32 `dynamodbav:"float32"`
	Float64 float64 `dynamodbav:"float64"`
}

type RefPointers struct {
	String *string `dynamodbav:"string"`
	Int    *int64  `dynamodbav:"int"`
	Deep   **int   `dynamodbav:"deep"`
}

type RefPointerCollections struct {
	Strings *[]string         `dynamodbav:"strings"`
	Numbers *map[string]int64 `dynamodbav:"numbers"`
	Bytes   *[]byte           `dynamodbav:"bytes"`
}

type RefAliasCollision struct {
	Value types.AttributeValue `dynamodbav:"value"`
}
type RefGenericBase[T any] struct {
	Value T `dynamodbav:"value"`
}
type RefGenericOuter struct{ RefGenericBase[int] }

type RefCollections struct {
	Strings   []string           `dynamodbav:"strings"`
	Numbers   []int64            `dynamodbav:"numbers"`
	Flags     map[string]bool    `dynamodbav:"flags"`
	Scores    map[string]float64 `dynamodbav:"scores"`
	Custom    []RefNested        `dynamodbav:"custom"`
	ByteLists [][]byte           `dynamodbav:"byte_lists"`
}

type RefNested struct {
	Name  string `dynamodbav:"name"`
	Count int    `dynamodbav:"count"`
}

type RefAdvancedTags struct {
	Text     string    `dynamodbav:"text,string"`
	Strings  []string  `dynamodbav:"strings,stringset"`
	Numbers  []int64   `dynamodbav:"numbers,numberset"`
	Binary   [][]byte  `dynamodbav:"binary,binaryset"`
	Unix     time.Time `dynamodbav:"unix,unixtime"`
	Empty    string    `dynamodbav:"empty,nullempty"`
	Elements []string  `dynamodbav:"elements,omitemptyelem"`
}

type RefEmbeddedBase struct {
	ID     string `dynamodbav:"id"`
	Hidden string `dynamodbav:"-"`
}

type RefEmbedded struct {
	RefEmbeddedBase
	Label       string            `dynamodbav:"label"`
	Renamed     string            `dynamodbav:"legacy_name"`
	Omit        string            `dynamodbav:"omit,omitempty"`
	OmitNumber  int               `dynamodbav:"omit_number,omitempty"`
	OmitSlice   []string          `dynamodbav:"omit_slice,omitempty"`
	OmitPointer *string           `dynamodbav:"omit_pointer,omitempty"`
	OmitMap     map[string]string `dynamodbav:"omit_map,omitempty"`
}

type RefPointerEmbeddedBase struct {
	ID string `dynamodbav:"id"`
}

type RefPointerEmbedded struct {
	*RefPointerEmbeddedBase
	Label string `dynamodbav:"label"`
}

type RefCrossFile struct {
	RefForeignFields
	Label string `dynamodbav:"label"`
}

type RefAliasedType struct {
	Created time.Time `dynamodbav:"created"`
}

type RefOmitKinds struct {
	Count uintptr `dynamodbav:"count,omitempty"`
	Any   any     `dynamodbav:"any,omitempty"`
}

type RefAliasedFmt struct {
	Value fmt.Stringer `dynamodbav:"value"`
}
