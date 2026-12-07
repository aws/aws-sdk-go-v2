// Command reflectionless generates DynamoDB attribute-value methods for the
// Go source file selected by go generate or the GOFILE environment variable.
package main

import (
	"fmt"
	"os"

	"github.com/aws/aws-sdk-go-v2/x/tools/pkg/reflectionless"
)

func main() {
	opts := reflectionless.LoadOptions()

	if err := reflectionless.Generate(opts); err != nil {
		fmt.Fprintln(os.Stderr, "reflectionless:", err)
		os.Exit(1)
	}
}
