package reflectionless

import (
	"flag"
	"os"
)

const (
	// DefaultFileNameFormat is the default output filename for file mode.
	DefaultFileNameFormat = "{{name}}_gen.go"
	// DefaultStructFileNameFormat is the default output filename for struct mode.
	DefaultStructFileNameFormat = "{{name}}_{{structName}}_gen.go"
)

// Options configures source selection and generated output.
type Options struct {
	// Source is the Go source file containing the models to generate.
	Source string
	// OutputDir is the directory for the generated file. An empty value uses
	// the source file's directory.
	OutputDir string
	// Target selects dynamodb, streams, or both as a comma-separated list.
	Target string
	// Package overrides the package clause in generated source.
	Package string
	// Mode selects file generation or generation of one struct at or after Line.
	Mode string
	// Line is the source line used when Mode is struct.
	Line string
	// FileNameFormat is the output filename template for file mode.
	FileNameFormat string
	// StructFileNameFormat is the output filename template for struct mode.
	StructFileNameFormat string
	// TemplatePath names an optional Go template used to render the generated
	// source. The template receives Source, Package, Target, and Structs values.
	TemplatePath string
}

// LoadOptions reads command-line flags and go generate environment variables
// into an Options value.
func LoadOptions() (opts Options) {
	flag.StringVar(&opts.Target, "target", "dynamodb", `supported targets: "dynamodb", "streams", or "dynamodb,streams"`)
	flag.StringVar(&opts.Package, "package", "", "package name for generated code (defaults to the source package)")
	flag.StringVar(&opts.FileNameFormat, "file-name-format", "{{name}}_gen.{{extension}}", "output filename format for file mode")
	flag.StringVar(&opts.StructFileNameFormat, "struct-file-name-format", "{{name}}_{{structName}}_gen.{{extension}}", "output filename format for struct mode")
	flag.StringVar(&opts.Mode, "mode", "file", `"file" generates all structs; "struct" generates the next struct at GOLINE`)
	flag.StringVar(&opts.TemplatePath, "template", "", "optional Go template file used to render generated source")
	flag.Parse()

	opts.Source = os.Getenv("GOFILE")
	opts.OutputDir = os.Getenv("PWD")
	opts.Line = os.Getenv("GOLINE")

	return opts
}
