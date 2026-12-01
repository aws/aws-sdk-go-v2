package reflectionless

import (
	"bytes"
	"go/ast"
	"go/format"
	"go/token"
	"strconv"
	"strings"
)

type importRequirement struct {
	Path  string
	Alias string
}

func importsForExpr(expr ast.Expr, importsByQualifier map[string]importRequirement) []importRequirement {
	var imports []importRequirement
	seen := map[string]bool{}
	for _, qualifier := range extractPackageQualifiersFromExpr(expr) {
		req, ok := importsByQualifier[qualifier]
		if !ok {
			continue
		}
		key := importRequirementKey(req)
		if !seen[key] {
			seen[key] = true
			imports = append(imports, req)
		}
	}
	return imports
}

func pointerDepthAndBaseType(expr ast.Expr) (int, string) {
	depth := 0
	for {
		switch current := expr.(type) {
		case *ast.ParenExpr:
			expr = current.X
		case *ast.StarExpr:
			depth++
			expr = current.X
		default:
			return depth, typeExprName(expr)
		}
	}
}

func typeExprName(expr ast.Expr) string {
	var rendered bytes.Buffer
	if err := format.Node(&rendered, token.NewFileSet(), expr); err != nil {
		return "unknown"
	}
	return rendered.String()
}

func mapImportsByQualifier(file *ast.File) map[string]importRequirement {
	imports := make(map[string]importRequirement, len(file.Imports))
	for _, item := range file.Imports {
		if item.Path == nil {
			continue
		}
		path, err := strconv.Unquote(item.Path.Value)
		if err != nil || path == "" {
			continue
		}
		if item.Name != nil {
			if item.Name.Name == "_" || item.Name.Name == "." {
				continue
			}
			imports[item.Name.Name] = importRequirement{Path: path, Alias: item.Name.Name}
			continue
		}
		parts := strings.Split(path, "/")
		imports[parts[len(parts)-1]] = importRequirement{Path: path}
	}
	return imports
}

func extractPackageQualifiersFromExpr(expr ast.Expr) []string {
	var qualifiers []string
	seen := map[string]bool{}
	ast.Inspect(expr, func(node ast.Node) bool {
		selector, ok := node.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		id, ok := selector.X.(*ast.Ident)
		if ok && !seen[id.Name] {
			seen[id.Name] = true
			qualifiers = append(qualifiers, id.Name)
		}
		return true
	})
	return qualifiers
}

func importRequirementKey(req importRequirement) string {
	if req.Alias != "" {
		return req.Alias + ":" + req.Path
	}
	return req.Path
}
