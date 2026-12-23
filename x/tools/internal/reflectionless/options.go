package reflectionless

const (
	// DefaultFileNameFormat is the default output filename for file mode.
	DefaultFileNameFormat = "{{name}}_gen.{{extension}}"
	// DefaultStructFileNameFormat is the default output filename for struct mode.
	DefaultStructFileNameFormat = "{{name}}_{{structName}}_gen.{{extension}}"
)

// Options configures source selection and generated output.
type Options struct {
	// Source is the Go source file containing the models to generate. The
	// generated file is written to the same directory.
	Source string
	// Target selects dynamodb, streams, or both as a comma-separated list.
	Target string
	// Mode selects file generation or generation of one struct at or after Line.
	Mode string
	// Line is the source line used when Mode is struct.
	Line string
	// FileNameFormat is the output filename template for file mode.
	FileNameFormat string
	// StructFileNameFormat is the output filename template for struct mode.
	StructFileNameFormat string
}
