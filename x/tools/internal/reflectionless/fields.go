package reflectionless

import (
	"go/ast"
	"reflect"
	"sort"
	"strconv"
	"strings"
)

type fieldLevel struct {
	typeName   string
	structType *ast.StructType
	selector   string
	index      []int
	multiple   bool
	nilGuards  []EmbeddedPointerGuard
}

// parseStructFields enumerates direct and promoted fields using Go's embedded
// field depth rules, then removes fields hidden by a shallower declaration.
func parseStructFields(spec *ast.TypeSpec, typeSpecs map[string]*ast.TypeSpec) []Field {
	root, ok := spec.Type.(*ast.StructType)
	if !ok {
		return nil
	}
	current := []fieldLevel{{typeName: spec.Name.Name, structType: root}}
	visited := map[string]bool{}
	var fields []Field

	for len(current) > 0 {
		next := make([]fieldLevel, 0)
		nextCounts := make(map[string]int)
		for _, level := range current {
			if visited[level.typeName] {
				continue
			}
			visited[level.typeName] = true
			if level.structType.Fields == nil {
				continue
			}

			for index, astField := range level.structType.Fields.List {
				tagValue := ""
				if astField.Tag != nil {
					tagValue = astField.Tag.Value
				}
				tagName, tagged, ignored := dynamodbTagName(astField.Tag)
				if ignored {
					continue
				}

				if len(astField.Names) == 0 {
					name := embeddedFieldName(astField.Type)
					if name == "" {
						continue
					}
					embeddedType, typeName, found := embeddedStruct(astField.Type, typeSpecs)
					if !tagged && found {
						key := typeName
						nextCounts[key]++
						if nextCounts[key] == 1 {
							selector := joinFieldSelector(level.selector, name)
							guards := append([]EmbeddedPointerGuard(nil), level.nilGuards...)
							if _, isPointer := astField.Type.(*ast.StarExpr); isPointer {
								guards = append(guards, EmbeddedPointerGuard{Selector: selector, TypeName: name})
							}
							next = append(next, fieldLevel{
								typeName:   typeName,
								structType: embeddedType,
								selector:   selector,
								index:      appendIndex(level.index, index),
								multiple:   level.multiple,
								nilGuards:  guards,
							})
						}
						continue
					}
					start := len(fields)
					appendParsedField(&fields, level, astField, name, tagName, tagged, tagValue, index)
					if !tagged && !found {
						for i := start; i < len(fields); i++ {
							fields[i].UnresolvedEmbed = true
						}
					}
					continue
				}

				for _, name := range astField.Names {
					if !ast.IsExported(name.Name) {
						continue
					}
					appendParsedField(&fields, level, astField, name.Name, tagName, tagged, tagValue, index)
				}
			}
		}
		for i := range next {
			// Duplicate embedded types need duplicate promoted fields so the
			// dominance pass can discard ambiguous names at the same depth.
			next[i].multiple = next[i].multiple || nextCounts[next[i].typeName] > 1
		}
		current = next
	}

	return visibleParsedFields(fields)
}

func appendParsedField(fields *[]Field, level fieldLevel, astField *ast.Field, goName, tagName string, tagged bool, tagValue string, fieldIndex int) {
	name := goName
	nameFromTag := false
	if tagged && tagName != "" {
		name = tagName
		nameFromTag = true
	}
	selector := joinFieldSelector(level.selector, goName)
	index := appendIndex(level.index, fieldIndex)
	*fields = append(*fields, Field{
		Name:           name,
		Type:           astField.Type,
		Tag:            tagValue,
		TagOptions:     dynamodbTagOptions(astField.Tag),
		OmitEmpty:      hasDynamoDBTagOption(astField.Tag, "omitempty"),
		Index:          index,
		Selector:       selector,
		NilGuards:      append([]EmbeddedPointerGuard(nil), level.nilGuards...),
		NameFromTag:    nameFromTag,
		UseSDKFallback: hasUnsupportedDynamoDBTagOption(astField.Tag) || isByteSliceCollection(astField.Type) || (hasDynamoDBTagOption(astField.Tag, "omitempty") && needsSDKOmitEmpty(astField.Type)),
	})
	if level.multiple {
		duplicate := (*fields)[len(*fields)-1]
		duplicate.Index = append([]int(nil), duplicate.Index...)
		*fields = append(*fields, duplicate)
	}
}

// The SDK encodes [][]byte as a binary set, not as a list of binary values.
// Let its encoder handle this shape so ordering, empty values, and validation
// stay identical to attributevalue.
func isByteSliceCollection(expr ast.Expr) bool {
	switch typ := expr.(type) {
	case *ast.StarExpr:
		return isByteSliceCollection(typ.X)
	case *ast.ArrayType:
		inner, ok := typ.Elt.(*ast.ArrayType)
		if !ok || inner.Len != nil {
			return false
		}
		ident, ok := inner.Elt.(*ast.Ident)
		return ok && (ident.Name == "byte" || ident.Name == "uint8")
	default:
		return false
	}
}

func hasUnsupportedDynamoDBTagOption(tag *ast.BasicLit) bool {
	if tag == nil {
		return false
	}
	value, err := strconv.Unquote(tag.Value)
	if err != nil {
		return true
	}
	parts := strings.Split(reflect.StructTag(value).Get("dynamodbav"), ",")
	for _, option := range parts[1:] {
		if option != "" && option != "omitempty" {
			return true
		}
	}
	return false
}

func needsSDKOmitEmpty(expr ast.Expr) bool {
	depth, baseType := pointerDepthAndBaseType(expr)
	if depth > 0 || strings.HasPrefix(baseType, "[]") || strings.HasPrefix(baseType, "map[") || strings.HasPrefix(baseType, "[") {
		return false
	}
	switch baseType {
	case "string", "bool", "int", "int8", "int16", "int32", "int64", "uint", "uint8", "uint16", "uint32", "uint64", "uintptr", "float32", "float64", "byte", "rune":
		return false
	default:
		return true
	}
}

func embeddedStruct(expr ast.Expr, specs map[string]*ast.TypeSpec) (*ast.StructType, string, bool) {
	name := embeddedFieldName(expr)
	if name == "" {
		return nil, "", false
	}
	spec, ok := specs[name]
	if !ok {
		return nil, "", false
	}
	return resolveStructSpec(spec, specs, map[string]bool{})
}

func resolveStructSpec(spec *ast.TypeSpec, specs map[string]*ast.TypeSpec, seen map[string]bool) (*ast.StructType, string, bool) {
	if spec == nil || spec.Name == nil || seen[spec.Name.Name] {
		return nil, "", false
	}
	seen[spec.Name.Name] = true
	switch expr := spec.Type.(type) {
	case *ast.StructType:
		return expr, spec.Name.Name, true
	case *ast.Ident:
		if target, ok := specs[expr.Name]; ok {
			structType, resolvedName, found := resolveStructSpec(target, specs, seen)
			if !found {
				return nil, "", false
			}
			if spec.Assign.IsValid() {
				return structType, resolvedName, true
			}
			return structType, spec.Name.Name, true
		}
	case *ast.StarExpr:
		return resolveStructSpec(&ast.TypeSpec{Name: spec.Name, Type: expr.X}, specs, seen)
	case *ast.IndexExpr:
		if id, ok := expr.X.(*ast.Ident); ok {
			if target, exists := specs[id.Name]; exists {
				return resolveStructSpec(target, specs, seen)
			}
		}
	}
	return nil, "", false
}

func embeddedFieldName(expr ast.Expr) string {
	switch item := expr.(type) {
	case *ast.Ident:
		return item.Name
	case *ast.SelectorExpr:
		return item.Sel.Name
	case *ast.StarExpr:
		return embeddedFieldName(item.X)
	case *ast.IndexExpr:
		return embeddedFieldName(item.X)
	case *ast.IndexListExpr:
		return embeddedFieldName(item.X)
	case *ast.ParenExpr:
		return embeddedFieldName(item.X)
	default:
		return ""
	}
}

func dynamodbTagName(tag *ast.BasicLit) (name string, present, ignored bool) {
	if tag == nil {
		return "", false, false
	}
	value, err := strconv.Unquote(tag.Value)
	if err != nil {
		return "", false, false
	}
	fieldTag := reflect.StructTag(value).Get("dynamodbav")
	if fieldTag == "" {
		return "", false, false
	}
	parts := strings.Split(fieldTag, ",")
	if len(parts) == 0 {
		return "", false, false
	}
	if parts[0] == "-" {
		return "", true, true
	}
	if parts[0] == "" {
		return "", false, false
	}
	return parts[0], true, false
}

func dynamodbTagOptions(tag *ast.BasicLit) string {
	if tag == nil {
		return ""
	}
	value, err := strconv.Unquote(tag.Value)
	if err != nil {
		return ""
	}
	fieldTag := reflect.StructTag(value).Get("dynamodbav")
	if i := strings.Index(fieldTag, ","); i >= 0 {
		return fieldTag[i:]
	}
	return ""
}

func hasDynamoDBTagOption(tag *ast.BasicLit, option string) bool {
	if tag == nil {
		return false
	}
	value, err := strconv.Unquote(tag.Value)
	if err != nil {
		return false
	}
	for _, part := range strings.Split(reflect.StructTag(value).Get("dynamodbav"), ",")[1:] {
		if part == option {
			return true
		}
	}
	return false
}

func visibleParsedFields(fields []Field) []Field {
	sort.SliceStable(fields, func(i, j int) bool {
		if fields[i].Name != fields[j].Name {
			return fields[i].Name < fields[j].Name
		}
		if len(fields[i].Index) != len(fields[j].Index) {
			return len(fields[i].Index) < len(fields[j].Index)
		}
		if fields[i].NameFromTag != fields[j].NameFromTag {
			return fields[i].NameFromTag
		}
		return compareFieldIndex(fields[i].Index, fields[j].Index) < 0
	})

	visible := make([]Field, 0, len(fields))
	for i := 0; i < len(fields); {
		j := i + 1
		for j < len(fields) && fields[j].Name == fields[i].Name {
			j++
		}
		group := fields[i:j]
		depth := len(group[0].Index)
		end := 1
		for end < len(group) && len(group[end].Index) == depth {
			end++
		}
		shallow := group[:end]
		winner := -1
		for k := range shallow {
			if shallow[k].NameFromTag {
				if winner >= 0 {
					winner = -2
					break
				}
				winner = k
			}
		}
		if winner == -1 && len(shallow) == 1 {
			winner = 0
		}
		if winner >= 0 {
			visible = append(visible, shallow[winner])
		}
		i = j
	}

	sort.SliceStable(visible, func(i, j int) bool {
		return compareFieldIndex(visible[i].Index, visible[j].Index) < 0
	})
	return visible
}

func compareFieldIndex(a, b []int) int {
	for i := 0; i < len(a) && i < len(b); i++ {
		if a[i] < b[i] {
			return -1
		}
		if a[i] > b[i] {
			return 1
		}
	}
	if len(a) < len(b) {
		return -1
	}
	if len(a) > len(b) {
		return 1
	}
	return 0
}

func appendIndex(prefix []int, value int) []int {
	index := make([]int, len(prefix)+1)
	copy(index, prefix)
	index[len(prefix)] = value
	return index
}

func joinFieldSelector(prefix, name string) string {
	if prefix == "" {
		return name
	}
	return prefix + "." + name
}
