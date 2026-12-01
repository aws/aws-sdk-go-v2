package reflectionless

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"testing"
)

func TestParseFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "x.go")
	src := "package p\nimport x \"example.com/x\"\ntype Inner struct { A int; Skip string `dynamodbav:\"-\"` }\ntype Model struct { Inner; B x.T `dynamodbav:\"renamed\"`; hidden int }\n"
	if err := os.WriteFile(p, []byte(src), 0600); err != nil {
		t.Fatal(err)
	}
	got, err := ParseFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "p" || len(got.Imports) != 1 || len(got.Structs) != 2 {
		t.Fatalf("parsed: %#v", got)
	}
	fs := got.Structs[1].Fields
	if len(fs) != 2 || fs[0].Selector != "Inner.A" || fs[1].Name != "renamed" || !fs[1].NameFromTag {
		t.Fatalf("fields: %#v", fs)
	}
	if _, err := ParseFile(filepath.Join(t.TempDir(), "missing.go")); err == nil {
		t.Fatal("expected error")
	}
}

func TestGenericEmbeddedTypesUseSDKFallback(t *testing.T) {
	path := filepath.Join(t.TempDir(), "generic.go")
	source := `package p
type Box[T any] struct { Value T }
type BoxInt Box[int]
type BoxIntAlias BoxInt
type DirectOuter struct { Box[int] }
type PointerOuter struct { *Box[int] }
type AliasOuter struct { BoxIntAlias }
type PointerAlias *Box[int]
type PointerAliasOuter struct { PointerAlias }
`
	if err := os.WriteFile(path, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	parsed, err := ParseFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"DirectOuter", "PointerOuter", "AliasOuter", "PointerAliasOuter"} {
		found := false
		for _, item := range parsed.Structs {
			if item.Name == name {
				found = true
				if !item.UseSDKFallback {
					t.Errorf("%s should use the SDK fallback", name)
				}
			}
		}
		if !found {
			t.Errorf("struct %s was not parsed", name)
		}
	}

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "expr.go", "package p; type Box[T any] struct{}; type P *Box[int]; type Q (*Box[int])", 0)
	if err != nil {
		t.Fatal(err)
	}
	typeSpecs := map[string]*ast.TypeSpec{}
	for _, decl := range file.Decls {
		if group, ok := decl.(*ast.GenDecl); ok {
			for _, spec := range group.Specs {
				if typ, ok := spec.(*ast.TypeSpec); ok {
					typeSpecs[typ.Name.Name] = typ
				}
			}
		}
	}
	if !isInstantiatedGenericAlias(typeSpecs["P"], typeSpecs, map[string]bool{}) || !isInstantiatedGenericAlias(typeSpecs["Q"], typeSpecs, map[string]bool{}) {
		t.Fatal("pointer and parenthesized generic aliases should be recognized")
	}
}
