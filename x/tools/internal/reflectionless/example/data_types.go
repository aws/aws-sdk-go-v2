package example

//go:generate go run ../../../cmd/reflectionless/main.go

// PrimitiveTypes demonstrates each scalar type encoded directly by
// reflectionless, including binary data and all supported integer widths.
type PrimitiveTypes struct {
	String  string  `dynamodbav:"string"`
	Bool    bool    `dynamodbav:"bool"`
	Binary  []byte  `dynamodbav:"binary"`
	Int     int     `dynamodbav:"int"`
	Int8    int8    `dynamodbav:"int8"`
	Int16   int16   `dynamodbav:"int16"`
	Int32   int32   `dynamodbav:"int32"`
	Int64   int64   `dynamodbav:"int64"`
	Rune    rune    `dynamodbav:"rune"`
	Uint    uint    `dynamodbav:"uint"`
	Byte    byte    `dynamodbav:"byte"`
	Uint8   uint8   `dynamodbav:"uint8"`
	Uint16  uint16  `dynamodbav:"uint16"`
	Uint32  uint32  `dynamodbav:"uint32"`
	Uint64  uint64  `dynamodbav:"uint64"`
	Float32 float32 `dynamodbav:"float32"`
	Float64 float64 `dynamodbav:"float64"`
}

// PrimitivePointers demonstrates one-level pointers to the directly supported
// scalar types.
type PrimitivePointers struct {
	String  *string  `dynamodbav:"string"`
	Bool    *bool    `dynamodbav:"bool"`
	Binary  *[]byte  `dynamodbav:"binary"`
	Int     *int     `dynamodbav:"int"`
	Int8    *int8    `dynamodbav:"int8"`
	Int16   *int16   `dynamodbav:"int16"`
	Int32   *int32   `dynamodbav:"int32"`
	Int64   *int64   `dynamodbav:"int64"`
	Rune    *rune    `dynamodbav:"rune"`
	Uint    *uint    `dynamodbav:"uint"`
	Byte    *byte    `dynamodbav:"byte"`
	Uint16  *uint16  `dynamodbav:"uint16"`
	Uint32  *uint32  `dynamodbav:"uint32"`
	Uint64  *uint64  `dynamodbav:"uint64"`
	Float32 *float32 `dynamodbav:"float32"`
	Float64 *float64 `dynamodbav:"float64"`
}

// PrimitiveDoublePointers demonstrates two-level pointers to the directly
// supported scalar types.
type PrimitiveDoublePointers struct {
	String  **string  `dynamodbav:"string"`
	Bool    **bool    `dynamodbav:"bool"`
	Binary  **[]byte  `dynamodbav:"binary"`
	Int     **int     `dynamodbav:"int"`
	Int8    **int8    `dynamodbav:"int8"`
	Int16   **int16   `dynamodbav:"int16"`
	Int32   **int32   `dynamodbav:"int32"`
	Int64   **int64   `dynamodbav:"int64"`
	Rune    **rune    `dynamodbav:"rune"`
	Uint    **uint    `dynamodbav:"uint"`
	Byte    **byte    `dynamodbav:"byte"`
	Uint16  **uint16  `dynamodbav:"uint16"`
	Uint32  **uint32  `dynamodbav:"uint32"`
	Uint64  **uint64  `dynamodbav:"uint64"`
	Float32 **float32 `dynamodbav:"float32"`
	Float64 **float64 `dynamodbav:"float64"`
}
