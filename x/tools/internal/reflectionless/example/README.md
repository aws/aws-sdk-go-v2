# Reflectionless examples

Add the command to your module as a tool (Go 1.24 or later) with
`go get -tool github.com/aws/aws-sdk-go-v2/x/tools/cmd/reflectionless@latest`.
Add a directive to a model source file, then run `go generate ./...` from the
module root. The default target generates DynamoDB methods:

```go
//go:generate go tool reflectionless
```

To generate DynamoDB Streams methods only, use:

```go
//go:generate go tool reflectionless -target streams
```

To generate both method sets, use:

```go
//go:generate go tool reflectionless -target dynamodb,streams
```

- `data_types.go` shows all directly supported scalar types: strings, booleans,
  binary values, signed and unsigned integers, and floating-point values. The
  `PrimitivePointers` and `PrimitiveDoublePointers` models show one- and
  two-level pointers to those types, respectively.
- `custom_types.go` shows named scalar types and `time.Time`, which use the
  AWS SDK `attributevalue` fallback.
- `collections.go` shows direct generation for slices and maps of scalar
  values, binary data, and `omitempty`. Its `BinarySetItem` shows SDK fallback
  for `[][]byte`, preserving the SDK's binary-set behavior.
- `streams.go` demonstrates generation for both DynamoDB and DynamoDB Streams.
  The resulting `ChangeEvent` methods use the corresponding SDK attribute-value
  types and interfaces.

The generated `*_gen.go` files are included so the examples can be inspected
without running the generator first.

Generated methods implement the AWS SDK marshaler and unmarshaler interfaces.
Use the SDK entry points so they are discovered automatically:

```go
av, err := attributevalue.Marshal(&example.PrimitivePointers{})
if err != nil {
    return err
}

var decoded example.PrimitivePointers
if err := attributevalue.Unmarshal(av, &decoded); err != nil {
    return err
}
```
