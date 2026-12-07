package reflectionless

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerate(t *testing.T) {
	if Generate(Options{}) == nil {
		t.Fatal("missing source")
	}
	dir := t.TempDir()
	src := filepath.Join(dir, "model.go")
	write := func(s string) {
		t.Helper()
		if e := os.WriteFile(src, []byte(s), 0600); e != nil {
			t.Fatal(e)
		}
	}
	write(`package p
import "example.com/custom"
type Nested struct { N int }
type X struct {
 A int; B string; C bool; D []byte; E *int; F **string
 G []int; H []string; I map[string]bool; J map[int]string
 K Nested; L custom.Value; M []Nested; N map[string]Nested
}
func (item *X) Keep() {}
`)
	for _, o := range []Options{{Source: src, Mode: "bad"}, {Source: src, Target: "bad"}, {Source: src, FileNameFormat: "other.go"}, {Source: src, FileNameFormat: "{{name}}/bad.go"}} {
		if Generate(o) == nil {
			t.Errorf("expected error: %#v", o)
		}
	}
	write("package p\ntype X int\n")
	if Generate(Options{Source: src}) == nil {
		t.Fatal("no struct")
	}
	write(`package p
import "example.com/custom"
type Nested struct { N int }
type X struct {
 A int; B string; C bool; D []byte; E *int; F **string
 G []int; H []string; I map[string]bool; J map[int]string
 K Nested; L custom.Value; M []Nested; N map[string]Nested
}
func (item *X) Keep() {}
`)
	if e := Generate(Options{Source: src, Target: "dynamodb", Package: "generated"}); e != nil {
		t.Fatal(e)
	}
	out, e := os.ReadFile(filepath.Join(dir, "model_gen.go"))
	if e != nil {
		t.Fatal(e)
	}
	if !strings.Contains(string(out), "package generated") {
		t.Fatalf("output: %s", out)
	}
}

func TestGenerateStructMode(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "types.go")
	if err := os.WriteFile(src, []byte("package p\ntype First struct { A string }\ntype Second struct { B int }\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := Generate(Options{Source: src, Mode: "struct", Line: "3", StructFileNameFormat: "{{name}}_{{structName}}_gen.{{extension}}"}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "types_Second_gen.go")); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(dir, "types_Second_gen.go")); err != nil {
		t.Fatal(err)
	}
	if err := Generate(Options{Source: src, Mode: "struct", Line: "3", StructFileNameFormat: DefaultStructFileNameFormat}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "types_Second_gen.go")); err != nil {
		t.Fatalf("default struct filename format: %v", err)
	}
}

func TestGenerateRejectsExistingTargetMethod(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "custom.go")
	contents := `package p
import "github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
type Custom struct { Value string }
func (c *Custom) MarshalDynamoDBAttributeValue() (types.AttributeValue, error) {
	return &types.AttributeValueMemberS{Value: c.Value}, nil
}
`
	if err := os.WriteFile(source, []byte(contents), 0600); err != nil {
		t.Fatal(err)
	}
	err := Generate(Options{Source: source})
	if err == nil || !strings.Contains(err.Error(), "Custom already declares MarshalDynamoDBAttributeValue") {
		t.Fatalf("expected duplicate method error, got %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "custom_gen.go")); !os.IsNotExist(err) {
		t.Fatalf("generated file should not be written: %v", err)
	}
}

func TestGenerateRejectsExistingTargetMethodInSiblingFile(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "model.go")
	if err := os.WriteFile(source, []byte("package p\ntype Custom struct { Value string }\n"), 0600); err != nil {
		t.Fatal(err)
	}
	custom := `package p
import "github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
func (c *Custom) MarshalDynamoDBAttributeValue() (types.AttributeValue, error) {
	return &types.AttributeValueMemberS{Value: c.Value}, nil
}
`
	if err := os.WriteFile(filepath.Join(dir, "custom.go"), []byte(custom), 0600); err != nil {
		t.Fatal(err)
	}
	err := Generate(Options{Source: source})
	if err == nil || !strings.Contains(err.Error(), "Custom already declares MarshalDynamoDBAttributeValue") {
		t.Fatalf("expected duplicate method error, got %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "model_gen.go")); !os.IsNotExist(err) {
		t.Fatalf("generated file should not be written: %v", err)
	}
}

func TestGenerateStreamsUsesTargetQualifiersWithoutRewritingNames(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "event.go")
	contents := `package p
import mytypes "time"
type Event struct {
	At mytypes.Time ` + "`dynamodbav:\"types.kind\"`" + `
}
`
	if err := os.WriteFile(source, []byte(contents), 0600); err != nil {
		t.Fatal(err)
	}
	if err := Generate(Options{Source: source, Target: "dynamodb,streams"}); err != nil {
		t.Fatal(err)
	}
	generated, err := os.ReadFile(filepath.Join(dir, "event_gen.go"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`out["types.kind"]`,
		"func (e *Event) MarshalDynamoDBAttributeValue() (types.AttributeValue, error)",
		"func (e *Event) MarshalDynamoDBStreamsAttributeValue() (streamtypes.AttributeValue, error)",
		`import mytypes "time"`,
		`import streamtypes "github.com/aws/aws-sdk-go-v2/service/dynamodbstreams/types"`,
		`import streamsattributevalue "github.com/aws/aws-sdk-go-v2/feature/dynamodbstreams/attributevalue"`,
	} {
		if !strings.Contains(string(generated), want) {
			t.Errorf("generated output missing %q:\n%s", want, generated)
		}
	}
	if strings.Contains(string(generated), "mystreamtypes") || strings.Contains(string(generated), `out["streamtypes.kind"]`) {
		t.Fatalf("streams rendering rewrote source identifiers or attribute names:\n%s", generated)
	}
}

func TestGenerateRejectsSourceAsOutput(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "model.go")
	original := []byte("package p\ntype X struct { Value string }\n")
	if err := os.WriteFile(source, original, 0600); err != nil {
		t.Fatal(err)
	}
	err := Generate(Options{Source: source, FileNameFormat: "{{name}}.go"})
	if err == nil {
		t.Fatal("expected source/output collision to be rejected")
	}
	after, readErr := os.ReadFile(source)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if !bytes.Equal(after, original) {
		t.Fatalf("source was modified: %s", after)
	}
}

func TestGenerateHonorsOutputDirAndBuildConstraints(t *testing.T) {
	root := t.TempDir()
	sourceDir := filepath.Join(root, "src")
	outputDir := filepath.Join(root, "generated")
	if err := os.MkdirAll(sourceDir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(outputDir, 0700); err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(sourceDir, "model.go")
	contents := []byte("//go:build linux\n\npackage p\ntype Model struct { Name string }\n")
	if err := os.WriteFile(source, contents, 0600); err != nil {
		t.Fatal(err)
	}
	if err := Generate(Options{Source: source, OutputDir: outputDir}); err != nil {
		t.Fatal(err)
	}
	generated, err := os.ReadFile(filepath.Join(outputDir, "model_gen.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(generated), "//go:build linux\n\n// Code generated by reflectionless. DO NOT EDIT.\n\npackage p") {
		t.Fatalf("build constraint missing: %s", generated)
	}
	if _, err := os.Stat(filepath.Join(sourceDir, "model_gen.go")); !os.IsNotExist(err) {
		t.Fatalf("unexpected generated file beside source: %v", err)
	}
}

func TestGenerateFallbackGenericConstraintsAndAvoidsNameCollisions(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "generic.go")
	contents := []byte("package p\nimport types \"example.com/constraint\"\n\n" +
		"type _reflectionlessBox struct{}\n" +
		"type Box[T types.Constraint] struct { Value T `dynamodbav:\"value,string\"` }\n" +
		"func (_reflectionlessFallback *Box[T]) Existing() {}\n")
	if err := os.WriteFile(source, contents, 0600); err != nil {
		t.Fatal(err)
	}
	if err := Generate(Options{Source: source}); err != nil {
		t.Fatal(err)
	}
	generated, err := os.ReadFile(filepath.Join(dir, "generic_gen.go"))
	if err != nil {
		t.Fatal(err)
	}
	output := string(generated)
	for _, want := range []string{
		`type _reflectionlessFallback Box[T]`,
	} {
		if !strings.Contains(output, want) {
			t.Errorf("generated source missing %q:\n%s", want, output)
		}
	}
	if strings.Contains(output, `import reflectionlessConstraint "example.com/constraint"`) {
		t.Fatalf("generated helper should reuse Box's declared constraint without importing it again:\n%s", output)
	}
}

func TestGenerateUsesSafeReceiverName(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "model.go")
	contents := []byte("package p\ntype Model struct { Value string }\nfunc (types *Model) Existing() {}\ntype Other struct { Value string }\nfunc (in *Other) Existing() {}\n")
	if err := os.WriteFile(source, contents, 0600); err != nil {
		t.Fatal(err)
	}
	if err := Generate(Options{Source: source}); err != nil {
		t.Fatal(err)
	}
	generated, err := os.ReadFile(filepath.Join(dir, "model_gen.go"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(generated), "func (types *Model) UnmarshalDynamoDBAttributeValue") {
		t.Fatalf("generated receiver shadows the types import:\n%s", generated)
	}
	if !strings.Contains(string(generated), "func (m *Model) UnmarshalDynamoDBAttributeValue") {
		t.Fatalf("generated safe receiver not found:\n%s", generated)
	}
	if !strings.Contains(string(generated), "func (o *Other) UnmarshalDynamoDBAttributeValue") {
		t.Fatalf("generated safe receiver not found for Other:\n%s", generated)
	}
}

func TestReceiverInitials(t *testing.T) {
	for typeName, want := range map[string]string{
		"Animal":     "a",
		"MyClass":    "mc",
		"myClass":    "mc",
		"URL":        "u",
		"HTTPServer": "hs",
	} {
		if got := receiverInitials([]rune(typeName)); got != want {
			t.Errorf("receiverInitials(%q) = %q, want %q", typeName, got, want)
		}
	}
}

func TestGenerateReceiverNameAvoidsGeneratedLocals(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "raw.go")
	contents := []byte("package p\nimport r \"time\"\nimport ra \"math/big\"\ntype Raw struct { Created r.Time; Amount ra.Int }\n")
	if err := os.WriteFile(source, contents, 0600); err != nil {
		t.Fatal(err)
	}
	if err := Generate(Options{Source: source}); err != nil {
		t.Fatal(err)
	}
	generated, err := os.ReadFile(filepath.Join(dir, "raw_gen.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(generated), "func (rValue *Raw) UnmarshalDynamoDBAttributeValue") {
		t.Fatalf("receiver collided with a generated local:\n%s", generated)
	}
}

func TestGenerateFallsBackForUnresolvedImports(t *testing.T) {
	tests := []struct {
		name    string
		source  string
		target  string
		want    string
		missing string
	}{
		{
			name:   "default import name differs from path",
			source: "package p\nimport \"math/rand/v2\"\ntype Model struct { Value rand.Rand }\n",
			want:   "type _reflectionlessFallback Model",
		},
		{
			name:   "dot import",
			source: "package p\nimport . \"time\"\ntype Model struct { Value Time }\n",
			want:   "type _reflectionlessFallback Model",
		},
		{
			name:    "qualifier nested in function type",
			source:  "package p\nimport \"time\"\ntype Model struct { Callback func(time.Time) }\n",
			want:    `import "time"`,
			missing: `type _reflectionlessFallback Model`,
		},
		{
			name:    "streams import alias collision",
			source:  "package p\nimport streamtypes \"time\"\ntype Model struct { Value streamtypes.Time }\n",
			target:  "dynamodb,streams",
			want:    "func (m *Model) UnmarshalDynamoDBStreamsAttributeValue",
			missing: `import streamtypes "time"`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			source := filepath.Join(dir, "model.go")
			if err := os.WriteFile(source, []byte(tc.source), 0600); err != nil {
				t.Fatal(err)
			}
			if err := Generate(Options{Source: source, Target: tc.target}); err != nil {
				t.Fatal(err)
			}
			generated, err := os.ReadFile(filepath.Join(dir, "model_gen.go"))
			if err != nil {
				t.Fatal(err)
			}
			output := string(generated)
			if !strings.Contains(output, tc.want) {
				t.Errorf("generated output missing %q:\n%s", tc.want, output)
			}
			if tc.missing != "" && strings.Contains(output, tc.missing) {
				t.Errorf("generated output unexpectedly contains %q:\n%s", tc.missing, output)
			}
		})
	}
}

func TestGeneratePreservesExistingOutputOnRenderFailure(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "model.go")
	destination := filepath.Join(dir, "model_gen.go")
	original := []byte("previous generated file\n")
	if err := os.WriteFile(source, []byte("package p\ntype Model struct { Value string }\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(destination, original, 0600); err != nil {
		t.Fatal(err)
	}
	err := Generate(Options{Source: source, TemplatePath: filepath.Join(dir, "missing.tmpl")})
	if err == nil {
		t.Fatal("expected template rendering to fail")
	}
	after, err := os.ReadFile(destination)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(after, original) {
		t.Fatalf("existing output changed after failed generation: %s", after)
	}
}
