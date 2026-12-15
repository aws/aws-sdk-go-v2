package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/aws/aws-sdk-go-v2/x/tools/internal/reflectionless"
)

func main() {
	var opts reflectionless.Options
	flag.StringVar(&opts.Target, "target", "dynamodb", `supported targets: "dynamodb", "streams", or "dynamodb,streams"`)
	flag.StringVar(&opts.FileNameFormat, "file-name-format", reflectionless.DefaultFileNameFormat, "output filename format for file mode")
	flag.StringVar(&opts.StructFileNameFormat, "struct-file-name-format", reflectionless.DefaultStructFileNameFormat, "output filename format for struct mode")
	flag.StringVar(&opts.Mode, "mode", "file", `"file" generates all structs; "struct" generates the next struct at GOLINE`)
	flag.Parse()

	opts.Source = os.Getenv("GOFILE")
	opts.Line = os.Getenv("GOLINE")

	if err := reflectionless.Generate(opts); err != nil {
		fmt.Fprintln(os.Stderr, "reflectionless:", err)
		os.Exit(1)
	}
}
