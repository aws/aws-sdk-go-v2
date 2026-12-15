// Command reflectionless generates DynamoDB marshaler and unmarshaler methods
// for Go structs. These methods implement the interfaces used by the AWS SDK's
// attributevalue packages. Pass generated model pointers to
// attributevalue.Marshal and attributevalue.Unmarshal; the SDK discovers and
// invokes the generated methods automatically. Supported fields are encoded
// directly, while unsupported types and tag options use SDK fallback logic.
//
// # Generate methods with go generate
//
// Add the command to your module as a tool (Go 1.24 or later):
//
//	go get -tool github.com/aws/aws-sdk-go-v2/x/tools/cmd/reflectionless@latest
//
// The module's go.mod has replace directives for local development in the SDK
// repository, so `go install` and `go run` with a version suffix reject it.
// Tool dependencies ignore those directives.
//
// Add a go:generate directive to a Go file in the package with the model. The
// command reads the source filename from go generate and writes the generated
// file beside it:
//
//	//go:generate go tool reflectionless
//
// Run generation from the module root with `go generate ./...`. Choose a
// target in the directive:
//
//   - `//go:generate go tool reflectionless` generates DynamoDB methods (the
//     default).
//   - `//go:generate go tool reflectionless -target streams` generates DynamoDB
//     Streams methods.
//   - `//go:generate go tool reflectionless -target dynamodb,streams` generates
//     both method sets.
//
// A model can combine directly generated fields with SDK-supported custom
// types. For example, scalar and slice fields are handled by generated code;
// time.Time uses attributevalue's built-in support.
//
//	type Item struct {
//	    ID        string    `dynamodbav:"pk"`
//	    Tags      []string  `dynamodbav:"tags"`
//	    CreatedAt time.Time `dynamodbav:"created_at"`
//	}
//
// The attributevalue package automatically uses the generated methods:
//
//	import "github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
//
//	item := &Item{ID: "item-1", Tags: []string{"new", "featured"}}
//	av, err := attributevalue.Marshal(item)
//	if err != nil {
//	    return err
//	}
//
//	var decoded Item
//	if err := attributevalue.Unmarshal(av, &decoded); err != nil {
//	    return err
//	}
//
// Encoder and decoder options passed to MarshalWithOptions or UnmarshalWithOptions
// are not forwarded to generated methods. Generated fields use dynamodbav tags
// and generated encoding rules; options such as TagKey, EncodeTime,
// NullEmptySets, and UseNumber do not change their behavior.
//
// # Embedded structs
//
// Go promotes methods through embedded fields, so adding generated methods to
// a struct also changes how every struct that embeds it is encoded. Generation
// fails when a struct in the same package embeds a generated struct and is not
// itself covered by a reflectionless directive or by its own marshal and
// unmarshal methods.
//
// The generator cannot see embedders in other packages, and generating methods
// for them does not help: a struct that embeds a type from another package is
// encoded by attributevalue as a whole, so it keeps that type's promoted
// methods. Do not generate methods for a struct that is embedded by types in
// other packages.
//
// Generation also fails for a struct that already implements the target
// interfaces, either directly or through an embedded field declared in the
// same package.
//
// # Flags
//
//   - `-target` selects `dynamodb` (the default), `streams`, or
//     `dynamodb,streams`.
//   - `-mode struct` generates only the next struct at or after the directive
//     instead of every struct in the file.
//   - `-file-name-format` and `-struct-file-name-format` set the output file
//     name. Both must start with `{{name}}` (the source file name without its
//     extension) and may use `{{structName}}` and `{{extension}}`.
//
// The `internal/reflectionless/example` package contains runnable models for
// scalar types, one- and two-level pointers, collections, custom types, SDK
// fallback, and both targets.
package main
