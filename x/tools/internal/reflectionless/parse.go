package reflectionless

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"
)

// ParsedFile contains the parsed source file, its imports, and its struct
// declarations for code generation.
type ParsedFile struct {
	Name    string
	Path    string
	Imports []Import
	Structs []Struct
	FileSet *token.FileSet
	AST     *ast.File
}

// Import describes an import declared by a source file.
type Import struct {
	// Name is the explicit import alias, or empty when the package name is used.
	Name string
	// Path is the import path.
	Path string
}

// Struct describes a named struct declaration, its fields, and source position.
type Struct struct {
	Name           string
	Line           int
	Fields         []Field
	UseSDKFallback bool
	TypeSpec       *ast.TypeSpec
}

// EmbeddedPointerGuard identifies an embedded pointer that must be checked
// before accessing a promoted field and allocated before unmarshalling it.
type EmbeddedPointerGuard struct {
	Selector string
	TypeName string
}

// Field describes a field in a struct. Type retains the Go syntax tree node.
// UseSDKFallback marks a field that generated code passes to attributevalue
// with its original tag options. UnresolvedEmbed marks an embedded field whose
// type is not declared in the source file, so its promoted fields are unknown.
type Field struct {
	Name            string
	Type            ast.Expr
	Tag             string
	TagOptions      string
	OmitEmpty       bool
	UseSDKFallback  bool
	UnresolvedEmbed bool
	Index           []int
	Selector        string
	NilGuards       []EmbeddedPointerGuard
	NameFromTag     bool
}

// ParseFile parses a Go source file and discovers its structs and imports.
func ParseFile(path string) (*ParsedFile, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
	if err != nil {
		return nil, err
	}
	if f.Name == nil {
		return nil, fmt.Errorf("%s: missing package clause", path)
	}

	p := &ParsedFile{
		Name:    f.Name.Name,
		Path:    path,
		FileSet: fset,
		AST:     f,
	}

	if err := parseImports(p); err != nil {
		return nil, err
	}
	parseStructs(p)

	return p, nil
}

func parseImports(pf *ParsedFile) error {
	for _, imp := range pf.AST.Imports {
		if imp.Path == nil {
			continue
		}
		importPath, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			return fmt.Errorf("%s: invalid import path %s: %w", pf.Path, imp.Path.Value, err)
		}
		name := ""
		if imp.Name != nil {
			name = imp.Name.Name
		}
		pf.Imports = append(pf.Imports, Import{Name: name, Path: importPath})
	}

	return nil
}

func parseStructs(pf *ParsedFile) {
	typeSpecs := make(map[string]*ast.TypeSpec)
	for _, decl := range pf.AST.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.TYPE {
			continue
		}
		for _, spec := range gen.Specs {
			typeSpec, ok := spec.(*ast.TypeSpec)
			if !ok || typeSpec.Name == nil {
				continue
			}
			typeSpecs[typeSpec.Name.Name] = typeSpec
			if _, ok := typeSpec.Type.(*ast.StructType); !ok {
				continue
			}
			pf.Structs = append(pf.Structs, Struct{Name: typeSpec.Name.Name, Line: pf.FileSet.Position(typeSpec.Pos()).Line, TypeSpec: typeSpec})
		}
	}

	for i := range pf.Structs {
		pf.Structs[i].Fields = parseStructFields(pf.Structs[i].TypeSpec, typeSpecs)
		if needsGenericEmbedFallback(pf.Structs[i].TypeSpec, typeSpecs, map[string]bool{}) {
			pf.Structs[i].UseSDKFallback = true
		}
		for _, field := range pf.Structs[i].Fields {
			if field.UnresolvedEmbed {
				pf.Structs[i].UseSDKFallback = true
				break
			}
		}
	}
}

func needsGenericEmbedFallback(spec *ast.TypeSpec, specs map[string]*ast.TypeSpec, seen map[string]bool) bool {
	if spec == nil || spec.Name == nil || seen[spec.Name.Name] {
		return false
	}
	seen[spec.Name.Name] = true
	root, ok := spec.Type.(*ast.StructType)
	if !ok || root.Fields == nil {
		return false
	}
	for _, field := range root.Fields.List {
		if len(field.Names) != 0 {
			continue
		}
		name := embeddedFieldName(field.Type)
		target := specs[name]
		if target == nil {
			continue
		}
		if (containsTypeInstantiation(field.Type) && target.TypeParams != nil && len(target.TypeParams.List) > 0) || isInstantiatedGenericAlias(target, specs, map[string]bool{}) {
			return true
		}
		_, resolvedName, found := embeddedStruct(field.Type, specs)
		if found && needsGenericEmbedFallback(specs[resolvedName], specs, seen) {
			return true
		}
	}
	return false
}

func containsTypeInstantiation(expr ast.Expr) bool {
	switch item := expr.(type) {
	case *ast.IndexExpr, *ast.IndexListExpr:
		return true
	case *ast.StarExpr:
		return containsTypeInstantiation(item.X)
	case *ast.ParenExpr:
		return containsTypeInstantiation(item.X)
	default:
		return false
	}
}

func isInstantiatedGenericAlias(spec *ast.TypeSpec, specs map[string]*ast.TypeSpec, seen map[string]bool) bool {
	if spec == nil || spec.Name == nil || seen[spec.Name.Name] {
		return false
	}
	seen[spec.Name.Name] = true
	switch typ := spec.Type.(type) {
	case *ast.IndexExpr:
		return isGenericTypeName(embeddedFieldName(typ.X), specs)
	case *ast.IndexListExpr:
		return isGenericTypeName(embeddedFieldName(typ.X), specs)
	case *ast.Ident:
		return isInstantiatedGenericAlias(specs[typ.Name], specs, seen)
	case *ast.StarExpr:
		return isInstantiatedGenericExpr(typ.X, specs)
	case *ast.ParenExpr:
		return isInstantiatedGenericExpr(typ.X, specs)
	}
	return false
}

func isInstantiatedGenericExpr(expr ast.Expr, specs map[string]*ast.TypeSpec) bool {
	switch typ := expr.(type) {
	case *ast.IndexExpr:
		return isGenericTypeName(embeddedFieldName(typ.X), specs)
	case *ast.IndexListExpr:
		return isGenericTypeName(embeddedFieldName(typ.X), specs)
	case *ast.StarExpr:
		return isInstantiatedGenericExpr(typ.X, specs)
	case *ast.ParenExpr:
		return isInstantiatedGenericExpr(typ.X, specs)
	}
	return false
}

func isGenericTypeName(name string, specs map[string]*ast.TypeSpec) bool {
	target := specs[name]
	return target != nil && target.TypeParams != nil && len(target.TypeParams.List) > 0
}
