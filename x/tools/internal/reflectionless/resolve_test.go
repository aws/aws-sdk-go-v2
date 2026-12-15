package reflectionless

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

func TestResolveHelpers(t *testing.T) {
	f, e := parser.ParseFile(token.NewFileSet(), "x.go", `package p; import j "example.com/json"; import "example.com/time"; type X struct { A *j.T; B map[string]time.T }`, 0)
	if e != nil {
		t.Fatal(e)
	}
	imports := mapImportsByQualifier(f)
	if len(imports) != 2 {
		t.Fatalf("imports: %#v", imports)
	}
	typeSpec := f.Decls[2].(*ast.GenDecl).Specs[0].(*ast.TypeSpec)
	fields := typeSpec.Type.(*ast.StructType).Fields.List
	if got := importsForExpr(fields[0].Type, imports); len(got) != 1 || got[0].Alias != "j" {
		t.Fatalf("aliased imports: %#v", got)
	}
	if got := importsForExpr(fields[1].Type, imports); len(got) != 1 || got[0].Path != "example.com/time" {
		t.Fatalf("default imports: %#v", got)
	}
	if d, b := pointerDepthAndBaseType(&ast.ParenExpr{X: &ast.StarExpr{X: &ast.StarExpr{X: ast.NewIdent("int")}}}); d != 2 || b != "int" {
		t.Fatalf("pointer: %d %s", d, b)
	}
	if got := extractPackageQualifiersFromExpr(fields[1].Type); len(got) != 1 || got[0] != "time" {
		t.Fatalf("qualifiers: %#v", got)
	}
	if importRequirementKey(importRequirement{Alias: "j", Path: "p"}) != "j:p" {
		t.Fatal("key")
	}
	for _, src := range []string{`package p; import _ "blank"; import . "dot"; import z ""; type T struct{}`} {
		f, err := parser.ParseFile(token.NewFileSet(), "x.go", src, 0)
		if err != nil {
			t.Fatal(err)
		}
		_ = mapImportsByQualifier(f)
	}
}
