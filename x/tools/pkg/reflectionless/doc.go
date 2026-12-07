// Package reflectionless generates DynamoDB marshaler and unmarshaler methods
// for Go structs. These methods implement the interfaces used by the AWS SDK's
// attributevalue packages. Pass generated model pointers to
// attributevalue.Marshal and attributevalue.Unmarshal; the SDK discovers and
// invokes the generated methods automatically. Supported fields are encoded
// directly, while unsupported types and tag options use SDK fallback logic.
//
// # Generate methods with go generate
//
// Install the command:
//
//	go install github.com/aws/aws-sdk-go-v2/x/tools/cmd/reflectionless@latest
//
// Add a go:generate directive to a Go file in the package with the model. The
// command reads the source filename from go generate and writes the generated
// file beside it by default:
//
//	//go:generate reflectionless
//
// Run generation from the module root with `go generate ./...`. Choose a
// target in the directive:
//
//   - `//go:generate reflectionless` generates DynamoDB methods (the default).
//   - `//go:generate reflectionless -target streams` generates DynamoDB Streams
//     methods.
//   - `//go:generate reflectionless -target dynamodb,streams` generates both
//     method sets.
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
// # Generation options
//
// [Options] selects the target, source structs, output path and filename, and
// an optional Go template. Set Target to `"dynamodb,streams"` to generate both
// method sets. Set Mode to `"struct"` and Line to a source line number to
// generate the next struct at or after that line. The
// `pkg/reflectionless/example` package contains runnable models for scalar
// types, one- and two-level pointers, collections, custom types, SDK fallback,
// and both targets.
package reflectionless
