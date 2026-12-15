package reflectionless

import (
	"fmt"
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
)

// structMode selects how the generated methods encode a struct.
type structMode int

const (
	// modeFields encodes each field in generated code.
	modeFields structMode = iota
	// modeShadow passes the whole struct to attributevalue through a wrapper
	// that hides the generated methods promoted from embedded structs.
	modeShadow
	// modeConvert passes the whole struct to attributevalue as a defined type
	// without methods. Methods promoted from embedded fields stay visible,
	// which matches reflection when they come from another package.
	modeConvert
)

type packageScan struct {
	specs     map[string]*ast.TypeSpec
	typeFiles map[string]string
	methods   map[string]map[string]string
	generated map[string]bool
	covered   map[string]map[string]bool
	// always and coveredAlways only count files that are part of every
	// non-test build of the package.
	always        map[string]bool
	coveredAlways map[string]map[string]bool
	structs       []string
}

func scanPackage(source, destination, packageName string) (*packageScan, error) {
	scan := &packageScan{
		specs:     map[string]*ast.TypeSpec{},
		typeFiles: map[string]string{},
		methods:   map[string]map[string]string{},
		generated: map[string]bool{},
		covered:   map[string]map[string]bool{},

		always:        map[string]bool{},
		coveredAlways: map[string]map[string]bool{},
	}
	dir := filepath.Dir(source)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read source package directory: %w", err)
	}
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".go" {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		if pathsReferToSameFile(path, destination) {
			continue
		}
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, path, nil, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			return nil, fmt.Errorf("parse source package file %q: %w", path, err)
		}
		if file.Name == nil || file.Name.Name != packageName {
			continue
		}
		scan.always[path] = inEveryBuild(dir, entry.Name())
		scan.addFile(fset, file, path)
	}
	return scan, nil
}

var buildContexts = func() []build.Context {
	var contexts []build.Context
	for _, platform := range [][2]string{{"linux", "amd64"}, {"darwin", "arm64"}, {"windows", "amd64"}} {
		ctx := build.Default
		ctx.GOOS, ctx.GOARCH = platform[0], platform[1]
		ctx.CgoEnabled = true
		ctx.BuildTags = nil
		contexts = append(contexts, ctx)
	}
	return contexts
}()

// inEveryBuild reports whether a file is compiled into the package on every
// platform without extra build tags. Test files never are.
func inEveryBuild(dir, name string) bool {
	if strings.HasSuffix(name, "_test.go") {
		return false
	}
	for _, ctx := range buildContexts {
		if ok, err := ctx.MatchFile(dir, name); err != nil || !ok {
			return false
		}
	}
	return true
}

func (s *packageScan) addFile(fset *token.FileSet, file *ast.File, path string) {
	s.generated[path] = isReflectionlessGenerated(file)

	type structLine struct {
		name string
		line int
	}
	var structs []structLine
	for _, decl := range file.Decls {
		switch decl := decl.(type) {
		case *ast.GenDecl:
			if decl.Tok != token.TYPE {
				continue
			}
			for _, spec := range decl.Specs {
				typeSpec, ok := spec.(*ast.TypeSpec)
				if !ok || typeSpec.Name == nil {
					continue
				}
				name := typeSpec.Name.Name
				s.specs[name] = typeSpec
				s.typeFiles[name] = path
				switch typ := typeSpec.Type.(type) {
				case *ast.StructType:
					s.structs = append(s.structs, name)
					structs = append(structs, structLine{name, fset.Position(typeSpec.Pos()).Line})
				case *ast.InterfaceType:
					for _, method := range typ.Methods.List {
						for _, methodName := range method.Names {
							s.addMethod(name, methodName.Name, path)
						}
					}
				}
			}
		case *ast.FuncDecl:
			if decl.Recv == nil || len(decl.Recv.List) == 0 {
				continue
			}
			if receiver := receiverTypeName(decl.Recv.List[0].Type); receiver != "" {
				s.addMethod(receiver, decl.Name.Name, path)
			}
		}
	}

	for _, group := range file.Comments {
		for _, comment := range group.List {
			targets, mode, ok := parseDirective(comment.Text)
			if !ok {
				continue
			}
			line := fset.Position(comment.Pos()).Line
			var names []string
			for _, item := range structs {
				if mode == "file" {
					names = append(names, item.name)
				} else if item.line >= line {
					names = append(names, item.name)
					break
				}
			}
			for _, target := range targets {
				if s.covered[target] == nil {
					s.covered[target] = map[string]bool{}
					s.coveredAlways[target] = map[string]bool{}
				}
				for _, name := range names {
					s.covered[target][name] = true
					if s.always[path] {
						s.coveredAlways[target][name] = true
					}
				}
			}
		}
	}
}

func (s *packageScan) addMethod(typeName, method, path string) {
	if s.methods[typeName] == nil {
		s.methods[typeName] = map[string]string{}
	}
	s.methods[typeName][method] = path
}

func isReflectionlessGenerated(file *ast.File) bool {
	for _, group := range file.Comments {
		if group.Pos() > file.Package {
			break
		}
		if strings.Contains(group.Text(), "Code generated by reflectionless. DO NOT EDIT.") {
			return true
		}
	}
	return false
}

// parseDirective reports the targets and mode of a go:generate directive that
// runs reflectionless.
func parseDirective(text string) (targets []string, mode string, ok bool) {
	if !strings.HasPrefix(text, "//go:generate ") {
		return nil, "", false
	}
	args := strings.Fields(strings.TrimPrefix(text, "//go:generate "))
	isReflectionless := false
	for _, arg := range args {
		if strings.Contains(arg, "reflectionless") {
			isReflectionless = true
			break
		}
	}
	if !isReflectionless {
		return nil, "", false
	}
	target, mode := "dynamodb", "file"
	for i := 0; i < len(args); i++ {
		name := strings.TrimLeft(args[i], "-")
		if name == args[i] {
			continue
		}
		value := ""
		if before, after, found := strings.Cut(name, "="); found {
			name, value = before, after
		} else if i+1 < len(args) {
			value = args[i+1]
		}
		switch name {
		case "target":
			target = value
		case "mode":
			mode = value
		}
	}
	targets, err := parseTargets(target)
	if err != nil {
		return nil, "", false
	}
	return targets, mode, true
}

// resolveLocal follows aliases to the declared type name. It reports false
// when the name refers to a type from another package.
func (s *packageScan) resolveLocal(name string) (string, bool) {
	seen := map[string]bool{}
	for {
		spec := s.specs[name]
		if spec == nil || seen[name] {
			return name, true
		}
		seen[name] = true
		target := stripTypeWrappers(spec.Type)
		if _, ok := target.(*ast.SelectorExpr); ok {
			return name, false
		}
		ident, ok := target.(*ast.Ident)
		if !ok || !spec.Assign.IsValid() {
			return name, true
		}
		name = ident.Name
	}
}

func stripTypeWrappers(expr ast.Expr) ast.Expr {
	for {
		switch typ := expr.(type) {
		case *ast.StarExpr:
			expr = typ.X
		case *ast.ParenExpr:
			expr = typ.X
		case *ast.IndexExpr:
			expr = typ.X
		case *ast.IndexListExpr:
			expr = typ.X
		default:
			return expr
		}
	}
}

// walkEmbedded calls fn for every type embedded in name, directly or through
// embedded structs, including fields the dynamodbav tag renames or ignores,
// because Go promotes their methods either way. local is false for types
// declared in another package, whose methods the scan cannot see.
func (s *packageScan) walkEmbedded(name string, fn func(embedded string, local bool)) {
	seen := map[string]bool{}
	var walk func(string)
	walk = func(name string) {
		if seen[name] {
			return
		}
		seen[name] = true
		spec := s.specs[name]
		if spec == nil {
			return
		}
		structType, _, ok := resolveStructSpec(spec, s.specs, map[string]bool{})
		if !ok || structType.Fields == nil {
			return
		}
		for _, field := range structType.Fields.List {
			if len(field.Names) != 0 {
				continue
			}
			ident, ok := stripTypeWrappers(field.Type).(*ast.Ident)
			if !ok {
				fn("", false)
				continue
			}
			embedded, local := s.resolveLocal(ident.Name)
			if !local {
				fn("", false)
				continue
			}
			fn(embedded, true)
			walk(embedded)
		}
	}
	walk(name)
}

// structModes picks how each selected struct is generated and rejects
// generation that would change how the selected structs, or the structs that
// embed them, are encoded.
func (s *packageScan) structModes(selected []Struct, targets []string) (map[string]structMode, error) {
	selectedNames := map[string]bool{}
	for _, item := range selected {
		selectedNames[item.Name] = true
	}
	modes := map[string]structMode{}
	for _, item := range selected {
		nonLocal := false
		s.walkEmbedded(item.Name, func(_ string, local bool) {
			if !local {
				nonLocal = true
			}
		})
		switch {
		case nonLocal:
			modes[item.Name] = modeConvert
		case item.UseSDKFallback:
			modes[item.Name] = modeShadow
		default:
			modes[item.Name] = modeFields
		}
	}

	for _, targetName := range targets {
		target := targetConfig(targetName)
		methodNames := []string{target.marshalMethod, target.unmarshalMethod}
		handWritten := func(name string) (string, bool) {
			for _, method := range methodNames {
				if path := s.methods[name][method]; path != "" && !s.generated[path] {
					return method, true
				}
			}
			return "", false
		}
		hasBothMethods := func(name string) bool {
			for _, method := range methodNames {
				if path := s.methods[name][method]; path == "" || !s.always[path] {
					return false
				}
			}
			return true
		}
		generated := func(name string) bool {
			if selectedNames[name] || s.covered[targetName][name] {
				return true
			}
			for _, method := range methodNames {
				if path := s.methods[name][method]; path != "" && s.generated[path] {
					return true
				}
			}
			return false
		}

		for _, item := range selected {
			var err error
			s.walkEmbedded(item.Name, func(embedded string, local bool) {
				if err != nil || !local {
					return
				}
				if modes[item.Name] == modeConvert {
					if generated(embedded) {
						err = fmt.Errorf("%s embeds %s, which has generated %s methods, and also embeds a type from another package; %s cannot be generated without being encoded with %s's methods", item.Name, embedded, targetName, item.Name, embedded)
					}
					return
				}
				if method, ok := handWritten(embedded); ok {
					err = fmt.Errorf("%s embeds %s, which declares %s in %s; generated methods for %s would replace that marshaler", item.Name, embedded, method, filepath.Base(s.methods[embedded][method]), item.Name)
				}
			})
			if err != nil {
				return nil, err
			}
		}

		for _, name := range s.structs {
			if selectedNames[name] || hasBothMethods(name) || s.coveredAlways[targetName][name] {
				continue
			}
			found := ""
			s.walkEmbedded(name, func(embedded string, local bool) {
				if found == "" && local && selectedNames[embedded] {
					found = embedded
				}
			})
			if found != "" {
				return nil, fmt.Errorf("%s (%s) embeds %s; generated %s methods for %s would be promoted to %s and change how it is encoded; generate %s too or stop embedding %s", name, filepath.Base(s.typeFiles[name]), found, targetName, found, name, name, found)
			}
		}
	}
	return modes, nil
}
