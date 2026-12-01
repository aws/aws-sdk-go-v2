package testfixture

import (
	cmp "cmp"
	f "fmt"
	dtypes "github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	clock "time"
)

//go:generate go run ../../../../cmd/reflectionless/main.go

type Primitive struct {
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

type Pointers struct {
	String *string `dynamodbav:"string"`
	Int    *int64  `dynamodbav:"int"`
	Deep   **int   `dynamodbav:"deep"`
}

type PointerCollections struct {
	Strings *[]string         `dynamodbav:"strings"`
	Numbers *map[string]int64 `dynamodbav:"numbers"`
	Bytes   *[]byte           `dynamodbav:"bytes"`
}

type AliasCollision struct {
	Value dtypes.AttributeValue `dynamodbav:"value"`
}

type GenericBase[T any] struct {
	Value T `dynamodbav:"value"`
}
type GenericOuter struct{ GenericBase[int] }

type GenericConstraintFallback[T cmp.Ordered] struct {
	Value T `dynamodbav:"value,string"`
}

type Collections struct {
	Strings   []string           `dynamodbav:"strings"`
	Numbers   []int64            `dynamodbav:"numbers"`
	Flags     map[string]bool    `dynamodbav:"flags"`
	Scores    map[string]float64 `dynamodbav:"scores"`
	Custom    []Nested           `dynamodbav:"custom"`
	ByteLists [][]byte           `dynamodbav:"byte_lists"`
}

type Nested struct {
	Name  string `dynamodbav:"name"`
	Count int    `dynamodbav:"count"`
}

type AdvancedTags struct {
	Text     string     `dynamodbav:"text,string"`
	Strings  []string   `dynamodbav:"strings,stringset"`
	Numbers  []int64    `dynamodbav:"numbers,numberset"`
	Binary   [][]byte   `dynamodbav:"binary,binaryset"`
	Unix     clock.Time `dynamodbav:"unix,unixtime"`
	Empty    string     `dynamodbav:"empty,nullempty"`
	Elements []string   `dynamodbav:"elements,omitemptyelem"`
}

type CrossFile struct {
	ForeignFields
	Label string `dynamodbav:"label"`
}

type AliasedType struct {
	Created clock.Time `dynamodbav:"created"`
}

type OmitKinds struct {
	Count uintptr `dynamodbav:"count,omitempty"`
	Any   any     `dynamodbav:"any,omitempty"`
}

type AliasedFmt struct {
	Value f.Stringer `dynamodbav:"value"`
}

type EmbeddedBase struct {
	ID     string `dynamodbav:"id"`
	Hidden string `dynamodbav:"-"`
}

type Embedded struct {
	EmbeddedBase
	Label       string            `dynamodbav:"label"`
	Renamed     string            `dynamodbav:"legacy_name"`
	Omit        string            `dynamodbav:"omit,omitempty"`
	OmitNumber  int               `dynamodbav:"omit_number,omitempty"`
	OmitSlice   []string          `dynamodbav:"omit_slice,omitempty"`
	OmitPointer *string           `dynamodbav:"omit_pointer,omitempty"`
	OmitMap     map[string]string `dynamodbav:"omit_map,omitempty"`
}

func (Embedded) ExistingValueReceiverMethod() {}

type PointerEmbeddedBase struct {
	ID string `dynamodbav:"id"`
}

type PointerEmbedded struct {
	*PointerEmbeddedBase
	Label string `dynamodbav:"label"`
}
