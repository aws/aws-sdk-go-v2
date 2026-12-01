package reflectionless

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

func TestFieldResolutionEdges(t *testing.T) {
	src := `package p
type Base struct { Value int; Tagged int ` + "`dynamodbav:\"tagged\"`" + ` }
type Alias = Base
type Ptr *Base
type Cycle Cycle
type Deep struct { *Alias }
type Duplicate struct { Base; Other Base }
type Other struct { Value string }
type Ambiguous struct { Base; Other }
type Dominant struct { Base; Value string }
type TaggedConflict struct { A int ` + "`dynamodbav:\"same\"`" + `; B int ` + "`dynamodbav:\"same\"`" + ` }
type Ignore struct { X int ` + "`dynamodbav:\"-\"`" + ` }
type Multi struct { A, B int }
type Generic[T any] struct { T }
`
	f, err := parser.ParseFile(token.NewFileSet(), "x.go", src, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	pf := &ParsedFile{AST: f, FileSet: token.NewFileSet()}
	parseStructs(pf)
	if len(pf.Structs) < 10 {
		t.Fatalf("structs: %d", len(pf.Structs))
	}
	byName := map[string]Struct{}
	for _, item := range pf.Structs {
		byName[item.Name] = item
	}
	fieldNames := func(item Struct) map[string]bool {
		names := map[string]bool{}
		for _, f := range item.Fields {
			names[f.Name] = true
		}
		return names
	}
	if fieldNames(byName["Ambiguous"])["Value"] {
		t.Fatal("same-depth promoted field should be ambiguous")
	}
	if !fieldNames(byName["Dominant"])["Value"] {
		t.Fatal("shallow field should dominate promoted field")
	}
	if fieldNames(byName["Ignore"])["X"] {
		t.Fatal("ignored field was included")
	}
	if len(byName["Multi"].Fields) != 2 {
		t.Fatalf("multi-name fields: %#v", byName["Multi"].Fields)
	}
	if _, _, ok := embeddedStruct(&ast.StarExpr{X: ast.NewIdent("Ptr")}, map[string]*ast.TypeSpec{}); ok {
		t.Fatal("unknown embedded type")
	}
}

func TestFieldHelperBranches(t *testing.T) {
	parseExpr := func(src string) ast.Expr {
		t.Helper()
		e, err := parser.ParseExpr(src)
		if err != nil {
			t.Fatal(err)
		}
		return e
	}
	for _, src := range []string{"Thing", "pkg.Thing", "*Thing", "Thing[int]", "Thing[int,string]", "(Thing)", "struct{}"} {
		_ = embeddedFieldName(parseExpr(src))
	}
	specs := map[string]*ast.TypeSpec{}
	for _, src := range []string{"type S struct{}", "type A = S", "type B S", "type P *S", "type G[T any] struct{}", "type C C", "type N int"} {
		f, err := parser.ParseFile(token.NewFileSet(), "x.go", "package p\n"+src, 0)
		if err != nil {
			t.Fatal(err)
		}
		g := f.Decls[0].(*ast.GenDecl)
		s := g.Specs[0].(*ast.TypeSpec)
		specs[s.Name.Name] = s
	}
	for _, name := range []string{"S", "A", "B", "P", "G", "C", "N", "Missing"} {
		spec := specs[name]
		if spec == nil {
			spec = &ast.TypeSpec{Name: ast.NewIdent(name), Type: ast.NewIdent("Missing")}
		}
		_, _, _ = resolveStructSpec(spec, specs, map[string]bool{})
	}
	for _, tag := range []*ast.BasicLit{nil, {Kind: token.STRING, Value: "bad"}, {Kind: token.STRING, Value: "`json:\"name\"`"}, {Kind: token.STRING, Value: "`dynamodbav:\",omitempty\"`"}, {Kind: token.STRING, Value: "`dynamodbav:\"-\"`"}, {Kind: token.STRING, Value: "`dynamodbav:\"name,omitempty\"`"}} {
		_, _, _ = dynamodbTagName(tag)
	}
	_ = compareFieldIndex([]int{1}, []int{2})
	_ = compareFieldIndex([]int{1, 2}, []int{1})
	_ = compareFieldIndex([]int{1}, []int{1})
}
