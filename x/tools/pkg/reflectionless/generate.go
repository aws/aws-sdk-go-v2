package reflectionless

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
)

// Generate parses the source file, selects structs, and writes generated
// DynamoDB or DynamoDB Streams attribute-value methods beside the source file
// or in OutputDir. It returns an error when the source, options, or generated
// Go code cannot be processed.
func Generate(opts Options) error {
	if opts.Source == "" {
		return fmt.Errorf("source file is required (set GOFILE by using go generate)")
	}
	parsed, err := ParseFile(opts.Source)
	if err != nil {
		return err
	}
	if len(parsed.Structs) == 0 {
		return fmt.Errorf("%s contains no named struct declarations", opts.Source)
	}
	sourcePackage := parsed.Name
	if opts.Package != "" {
		parsed.Name = opts.Package
	}

	selected, err := selectStructs(parsed.Structs, opts.Mode, opts.Line)
	if err != nil {
		return err
	}
	targets, err := parseTargets(opts.Target)
	if err != nil {
		return err
	}
	base := strings.TrimSuffix(filepath.Base(opts.Source), filepath.Ext(opts.Source))
	outputFormat := opts.FileNameFormat
	if opts.Mode == "struct" {
		outputFormat = opts.StructFileNameFormat
	}
	if outputFormat == "" {
		outputFormat = "{{name}}_gen.{{extension}}"
	}
	outputName := strings.NewReplacer("{{name}}", base, "{{structName}}", selected[0].Name, "{{extension}}", "go").Replace(outputFormat)
	if filepath.Base(outputName) != outputName || !strings.HasSuffix(outputName, ".go") {
		return fmt.Errorf("output filename format must produce a .go filename without directories: %q", outputName)
	}
	suffix := strings.TrimSuffix(outputName, ".go")
	if !strings.HasPrefix(suffix, base) {
		return fmt.Errorf("filename format must start with {{name}} so the source name is preserved")
	}
	suffix = strings.TrimPrefix(suffix, base)
	outputDir := opts.OutputDir
	if outputDir == "" {
		outputDir = filepath.Dir(opts.Source)
	}
	sourceName := base
	destination := filepath.Join(outputDir, sourceName+suffix+".go")
	if pathsReferToSameFile(opts.Source, destination) {
		return fmt.Errorf("output filename resolves to source file %q", opts.Source)
	}
	if err := validateTargetMethods(opts.Source, destination, sourcePackage, selected, targets); err != nil {
		return err
	}
	stageDir, err := os.MkdirTemp(outputDir, "."+sourceName+"-reflectionless-*")
	if err != nil {
		return fmt.Errorf("create temporary generation directory: %w", err)
	}
	defer os.RemoveAll(stageDir)

	var generated []byte
	for i, target := range targets {
		generationSuffix := suffix
		if i > 0 {
			generationSuffix += "_" + target + "_tmp"
		}
		generatedPath := filepath.Join(stageDir, sourceName+generationSuffix+".go")
		if err := writeGeneratedFile(selected, parsed, generatedPath, target); err != nil {
			return err
		}
		content, err := os.ReadFile(generatedPath)
		if err != nil {
			return err
		}
		if i == 0 {
			generated = content
		} else {
			generated = mergeGenerated(generated, content)
		}
	}
	if opts.Package != "" {
		generated = bytes.Replace(generated, []byte("package "+sourcePackage+"\n"), []byte("package "+opts.Package+"\n"), 1)
	}
	generated, err = renderSource(generated, opts, parsed.Name, selected)
	if err != nil {
		return err
	}
	generated, err = format.Source(generated)
	if err != nil {
		return fmt.Errorf("format generated source: %w", err)
	}
	stagedDestination := filepath.Join(stageDir, filepath.Base(destination))
	if err := os.WriteFile(stagedDestination, generated, 0o644); err != nil {
		return err
	}
	if err := os.Rename(stagedDestination, destination); err != nil {
		return err
	}
	return nil
}

func validateTargetMethods(source, destination, packageName string, structs []Struct, targets []string) error {
	methods := make(map[string]map[string]bool)
	files, err := os.ReadDir(filepath.Dir(source))
	if err != nil {
		return fmt.Errorf("read source package directory: %w", err)
	}
	for _, entry := range files {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".go" {
			continue
		}
		path := filepath.Join(filepath.Dir(source), entry.Name())
		if pathsReferToSameFile(path, destination) {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
		if err != nil {
			return fmt.Errorf("parse source package file %q: %w", path, err)
		}
		if file.Name == nil || file.Name.Name != packageName {
			continue
		}
		for _, decl := range file.Decls {
			method, ok := decl.(*ast.FuncDecl)
			if !ok || method.Recv == nil || len(method.Recv.List) == 0 {
				continue
			}
			receiver := receiverTypeName(method.Recv.List[0].Type)
			if receiver == "" {
				continue
			}
			if methods[receiver] == nil {
				methods[receiver] = make(map[string]bool)
			}
			methods[receiver][method.Name.Name] = true
		}
	}
	for _, item := range structs {
		for _, targetName := range targets {
			target := targetConfig(targetName)
			for _, method := range []string{target.marshalMethod, target.unmarshalMethod} {
				if methods[item.Name][method] {
					return fmt.Errorf("%s already declares %s; remove the generation directive for this target or rename the existing method", item.Name, method)
				}
			}
		}
	}
	return nil
}

func pathsReferToSameFile(source, destination string) bool {
	sourcePath, sourceErr := canonicalPath(source)
	destinationPath, destinationErr := canonicalPath(destination)
	if sourceErr == nil && destinationErr == nil && filepath.Clean(sourcePath) == filepath.Clean(destinationPath) {
		return true
	}
	sourceInfo, sourceStatErr := os.Stat(source)
	destinationInfo, destinationStatErr := os.Stat(destination)
	return sourceStatErr == nil && destinationStatErr == nil && os.SameFile(sourceInfo, destinationInfo)
}

func canonicalPath(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	if resolved, err := filepath.EvalSymlinks(abs); err == nil {
		return resolved, nil
	}
	dir, base := filepath.Split(abs)
	resolvedDir, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return filepath.Clean(abs), nil
	}
	return filepath.Join(resolvedDir, base), nil
}
