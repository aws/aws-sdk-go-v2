package testfixture

import (
	cmp "cmp"
	f "fmt"
	dtypes "github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	clock "time"
)

//go:generate go run ../../../../cmd/reflectionless/main.go

// Primitive exercises generation for scalar Go types.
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

// Pointers exercises generation for one- and two-level pointers.
type Pointers struct {
	String *string `dynamodbav:"string"`
	Int    *int64  `dynamodbav:"int"`
	Deep   **int   `dynamodbav:"deep"`
}

// PointerCollections exercises pointer-wrapped slices, maps, and binary data.
type PointerCollections struct {
	Strings *[]string         `dynamodbav:"strings"`
	Numbers *map[string]int64 `dynamodbav:"numbers"`
	Bytes   *[]byte           `dynamodbav:"bytes"`
}

// SetCollections exercises slices decoded from DynamoDB set attribute values.
type SetCollections struct {
	Strings           []string `dynamodbav:"strings"`
	Numbers           []int64  `dynamodbav:"numbers"`
	StringsFromNumber []string `dynamodbav:"strings_from_number"`
	Binary            [][]byte `dynamodbav:"binary"`
}

// FallbackItem exercises SDK fallback for custom types and pointer fields.
type FallbackItem struct {
	Price   Money          `dynamodbav:"price"`
	Created *clock.Time    `dynamodbav:"created"`
	Child   *FallbackChild `dynamodbav:"child"`
	Count   int64          `dynamodbav:"count"`
}

// AliasCollision exercises attribute-value type aliases in model fields.
type AliasCollision struct {
	Value dtypes.AttributeValue `dynamodbav:"value"`
}

// GenericBase exercises code generation for a generic struct.
type GenericBase[T any] struct {
	Value T `dynamodbav:"value"`
}

// GenericOuter embeds an instantiated GenericBase.
type GenericOuter struct{ GenericBase[int] }

// GenericConstraintFallback exercises fallback for constrained generic types.
type GenericConstraintFallback[T cmp.Ordered] struct {
	Value T `dynamodbav:"value,string"`
}

// Collections exercises slices, maps, nested values, and fallback collections.
type Collections struct {
	Strings   []string           `dynamodbav:"strings"`
	Numbers   []int64            `dynamodbav:"numbers"`
	Flags     map[string]bool    `dynamodbav:"flags"`
	Scores    map[string]float64 `dynamodbav:"scores"`
	Custom    []Nested           `dynamodbav:"custom"`
	ByteLists [][]byte           `dynamodbav:"byte_lists"`
}

// Nested is a nested record used by collection fixtures.
type Nested struct {
	Name  string `dynamodbav:"name"`
	Count int    `dynamodbav:"count"`
}

// AdvancedTags exercises DynamoDB-specific tag options and fallback behavior.
type AdvancedTags struct {
	Text     string     `dynamodbav:"text,string"`
	Strings  []string   `dynamodbav:"strings,stringset"`
	Numbers  []int64    `dynamodbav:"numbers,numberset"`
	Binary   [][]byte   `dynamodbav:"binary,binaryset"`
	Unix     clock.Time `dynamodbav:"unix,unixtime"`
	Empty    string     `dynamodbav:"empty,nullempty"`
	Elements []string   `dynamodbav:"elements,omitemptyelem"`
}

// CrossFile embeds fields declared in shared.go.
type CrossFile struct {
	ForeignFields
	Label string `dynamodbav:"label"`
}

// AliasedType exercises a custom package qualifier in a field type.
type AliasedType struct {
	Created clock.Time `dynamodbav:"created"`
}

// OmitKinds exercises omitempty handling for interfaces and integers.
type OmitKinds struct {
	Count uintptr `dynamodbav:"count,omitempty"`
	Any   any     `dynamodbav:"any,omitempty"`
}

// AliasedFmt exercises fallback for an imported interface type.
type AliasedFmt struct {
	Value f.Stringer `dynamodbav:"value"`
}

// EmbeddedBase provides promoted fields for Embedded.
type EmbeddedBase struct {
	ID     string `dynamodbav:"id"`
	Hidden string `dynamodbav:"-"`
}

// Embedded exercises field promotion and DynamoDB tag handling.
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

// ExistingValueReceiverMethod helps verify generated receiver naming.
func (Embedded) ExistingValueReceiverMethod() {}

// PointerEmbeddedBase provides fields for pointer embedding.
type PointerEmbeddedBase struct {
	ID string `dynamodbav:"id"`
}

// PointerEmbedded exercises generated handling for embedded pointers.
type PointerEmbedded struct {
	*PointerEmbeddedBase
	Label string `dynamodbav:"label"`
}
