package reflectionless

import (
	"fmt"
	"strings"
)

func isListOrMapType(baseType string) bool {
	if baseType == "[]byte" {
		return false
	}

	return strings.HasPrefix(baseType, "[]") || strings.HasPrefix(baseType, "map[")
}

type collectionSpec struct {
	Kind     string
	ElemType string
}

func collectionSpecForType(baseType string) (collectionSpec, bool) {
	if strings.HasPrefix(baseType, "[]") {
		elem := strings.TrimSpace(strings.TrimPrefix(baseType, "[]"))
		if _, ok := attributeValueMemberFor(elem); ok {
			return collectionSpec{Kind: "list", ElemType: elem}, true
		}

		return collectionSpec{}, false
	}

	if !strings.HasPrefix(baseType, "map[") {
		return collectionSpec{}, false
	}

	end := strings.Index(baseType, "]")
	if end < 0 {
		return collectionSpec{}, false
	}

	keyType := strings.TrimSpace(baseType[len("map["):end])
	if keyType != "string" {
		return collectionSpec{}, false
	}

	elem := strings.TrimSpace(baseType[end+1:])
	if _, ok := attributeValueMemberFor(elem); ok {
		return collectionSpec{Kind: "map", ElemType: elem}, true
	}

	return collectionSpec{}, false
}

// decodeCollectionValueExpr returns an expression of type (T, bool) that
// decodes avExpr into the collection. It reports false for any input the
// generated code does not handle, so the caller can hand the field to
// attributevalue instead.
func decodeCollectionValueExpr(spec collectionSpec, avExpr, typesQualifier, existingExpr string) string {
	suffix, _ := attributeValueMemberFor(spec.ElemType)
	numberCase := func(target string) string {
		if spec.ElemType != "string" {
			return ""
		}
		return fmt.Sprintf("case *%s.AttributeValueMemberN: %s = mv.Value\n", typesQualifier, target)
	}
	if spec.Kind == "list" {
		elem := func(target string) string {
			return fmt.Sprintf("switch mv := item.(type) {\ncase nil, *%s.AttributeValueMemberNULL:\ncase *%s.AttributeValueMember%s: %s\n%sdefault: return nil, false\n}",
				typesQualifier, typesQualifier, suffix, elemDecode(spec.ElemType, "mv.Value", target, "return nil, false"), numberCase(target))
		}
		var setCases string
		if spec.ElemType == "string" {
			setCases = fmt.Sprintf("case *%[1]s.AttributeValueMemberSS: if len(av.Value) == 0 && existing != nil { return existing, true }; out := make([]string, len(av.Value)); copy(out, av.Value); return out, true\n"+
				"case *%[1]s.AttributeValueMemberNS: if len(av.Value) == 0 && existing != nil { return existing, true }; out := make([]string, len(av.Value)); copy(out, av.Value); return out, true\n", typesQualifier)
		} else if suffix == "N" {
			setCases = fmt.Sprintf("case *%s.AttributeValueMemberNS: if len(av.Value) == 0 && existing != nil { return existing, true }; out := make([]%s, len(av.Value)); for i, setValue := range av.Value { %s }; return out, true\n",
				typesQualifier, spec.ElemType, elemDecode(spec.ElemType, "setValue", "out[i]", "return nil, false"))
		}
		return fmt.Sprintf("func() ([]%[1]s, bool) { existing := %[2]s; switch av := %[3]s.(type) {\ncase *%[4]s.AttributeValueMemberL: if len(av.Value) == 0 && existing != nil { return existing, true }; out := make([]%[1]s, len(av.Value)); for i, item := range av.Value { %[5]s }; return out, true\n%[6]s}; return nil, false }()",
			spec.ElemType, existingExpr, avExpr, typesQualifier, elem("out[i]"), setCases)
	}

	elem := fmt.Sprintf("switch mv := item.(type) {\ncase nil, *%[1]s.AttributeValueMemberNULL: var zero %[2]s; out[k] = zero\ncase *%[1]s.AttributeValueMember%[3]s: %[4]s\n%[5]sdefault: return nil, false\n}",
		typesQualifier, spec.ElemType, suffix, elemDecode(spec.ElemType, "mv.Value", "out[k]", "return nil, false"), numberCase("out[k]"))
	return fmt.Sprintf("func() (map[string]%[1]s, bool) { av, ok := %[2]s.(*%[3]s.AttributeValueMemberM); if !ok { return nil, false }; out := make(map[string]%[1]s, len(av.Value)); for k, item := range av.Value { %[4]s }; existing := %[5]s; if existing == nil { return out, true }; for k, v := range out { existing[k] = v }; return existing, true }()",
		spec.ElemType, avExpr, typesQualifier, elem, existingExpr)
}

// elemDecode returns statements that decode valueExpr into target and run
// fail when the value does not parse.
func elemDecode(baseType, valueExpr, target, fail string) string {
	call, convert, ok := numberParse(baseType, valueExpr)
	if !ok {
		return target + " = " + decodeMemberValue(baseType, valueExpr)
	}
	return fmt.Sprintf("parsed, err := %s; if err != nil { %s }; %s = %s", call, fail, target, convert)
}

// numberParse returns the strconv call that parses valueExpr into baseType
// and the conversion from its result, named parsed.
func numberParse(baseType, valueExpr string) (call, convert string, ok bool) {
	fn, bits := "", ""
	switch baseType {
	case "int":
		fn, bits = "ParseInt", "strconv.IntSize"
	case "int8":
		fn, bits = "ParseInt", "8"
	case "int16":
		fn, bits = "ParseInt", "16"
	case "int32", "rune":
		fn, bits = "ParseInt", "32"
	case "int64":
		fn, bits = "ParseInt", "64"
	case "uint":
		fn, bits = "ParseUint", "strconv.IntSize"
	case "uint8", "byte":
		fn, bits = "ParseUint", "8"
	case "uint16":
		fn, bits = "ParseUint", "16"
	case "uint32":
		fn, bits = "ParseUint", "32"
	case "uint64":
		fn, bits = "ParseUint", "64"
	case "float32":
		fn, bits = "ParseFloat", "32"
	case "float64":
		fn, bits = "ParseFloat", "64"
	default:
		return "", "", false
	}
	call = "strconv." + fn + "(" + valueExpr + ", 10, " + bits + ")"
	if fn == "ParseFloat" {
		call = "strconv." + fn + "(" + valueExpr + ", " + bits + ")"
	}
	convert = baseType + "(parsed)"
	if baseType == "int64" || baseType == "uint64" || baseType == "float64" {
		convert = "parsed"
	}
	return call, convert, true
}

func encodeCollectionValueExpr(spec collectionSpec, valueExpr, typesQualifier string) string {
	suffix, _ := attributeValueMemberFor(spec.ElemType)
	encodedElem := encodeMemberValue(spec.ElemType, "v")
	elemExpr := fmt.Sprintf("&%s.AttributeValueMember%s{Value: %s}", typesQualifier, suffix, encodedElem)
	elemExpr = marshalNilableExpr("v", spec.ElemType, 0, elemExpr, typesQualifier)
	if spec.Kind == "list" {
		return fmt.Sprintf(
			"&%s.AttributeValueMemberL{Value: func() []%s.AttributeValue { out := make([]%s.AttributeValue, 0, len(%s)); for _, v := range %s { out = append(out, %s) }; return out }()} ",
			typesQualifier, typesQualifier, typesQualifier,
			valueExpr, valueExpr, elemExpr,
		)
	}
	return fmt.Sprintf(
		"&%s.AttributeValueMemberM{Value: func() map[string]%s.AttributeValue { out := make(map[string]%s.AttributeValue, len(%s)); for k, v := range %s { out[k] = %s }; return out }()} ",
		typesQualifier, typesQualifier, typesQualifier,
		valueExpr, valueExpr, elemExpr,
	)
}

type resolvedField struct {
	Selector     string
	DynamoName   string
	OmitEmpty    bool
	PointerDepth int
	BaseType     string
	TagOptions   string
	Wrapped      bool
	Imports      []importRequirement
	NilGuards    []EmbeddedPointerGuard
}

func marshalNilableExpr(fieldExpr, baseType string, pointerDepth int, encoded string, qualifiers ...string) string {
	typesQualifier := "types"
	if len(qualifiers) > 0 && qualifiers[0] != "" {
		typesQualifier = qualifiers[0]
	}
	nilable := pointerDepth > 0 || strings.HasPrefix(baseType, "[]") || strings.HasPrefix(baseType, "map[")
	if !nilable {
		return encoded
	}
	nilCheck := ""
	if pointerDepth > 0 {
		for depth := 0; depth < pointerDepth; depth++ {
			if depth > 0 {
				nilCheck += " || "
			}
			nilCheck += strings.Repeat("*", depth) + fieldExpr + " == nil"
		}
	} else {
		nilCheck = fieldExpr + " == nil"
	}
	return fmt.Sprintf("func() %s.AttributeValue { if %s { return &%s.AttributeValueMemberNULL{Value: true} }; return %s }()", typesQualifier, nilCheck, typesQualifier, encoded)
}

func omitEmptyCondition(fieldExpr, baseType string, pointerDepth int) (string, bool) {
	if pointerDepth > 0 {
		return fieldExpr + " != nil", true
	}
	if baseType == "any" || strings.HasPrefix(baseType, "interface{") || strings.HasPrefix(baseType, "interface {") {
		return fieldExpr + " != nil", true
	}
	if strings.HasPrefix(baseType, "[]") || strings.HasPrefix(baseType, "map[") {
		return fieldExpr + " != nil", true
	}
	if strings.HasPrefix(baseType, "[") {
		return "len(" + fieldExpr + ") != 0", true
	}
	switch baseType {
	case "string":
		return fieldExpr + " != \"\"", true
	case "bool":
		return fieldExpr, true
	case "int", "int8", "int16", "int32", "int64", "uint", "uint8", "uint16", "uint32", "uint64", "uintptr", "float32", "float64", "byte", "rune":
		return fieldExpr + " != 0", true
	default:
		return "", false
	}
}

func attributeValueMemberFor(baseType string) (string, bool) {
	switch baseType {
	case "string":
		return "S", true
	case "bool":
		return "BOOL", true
	case "[]byte":
		return "B", true
	case "int", "int8", "int16", "int32", "int64", "uint", "uint8", "uint16", "uint32", "uint64", "float32", "float64", "byte", "rune":
		return "N", true
	default:
		return "", false
	}
}

func decodeMemberValue(baseType, valueExpr string) string {
	switch baseType {
	case "string":
		return valueExpr
	case "bool":
		return valueExpr
	case "[]byte":
		return "func() []byte { out := make([]byte, len(" + valueExpr + ")); copy(out, " + valueExpr + "); return out }()"
	case "int":
		return "func() int { v, _ := strconv.ParseInt(" + valueExpr + ", 10, strconv.IntSize); return int(v) }()"
	case "int8":
		return "func() int8 { v, _ := strconv.ParseInt(" + valueExpr + ", 10, 8); return int8(v) }()"
	case "int16":
		return "func() int16 { v, _ := strconv.ParseInt(" + valueExpr + ", 10, 16); return int16(v) }()"
	case "int32", "rune":
		return "func() int32 { v, _ := strconv.ParseInt(" + valueExpr + ", 10, 32); return int32(v) }()"
	case "int64":
		return "func() int64 { v, _ := strconv.ParseInt(" + valueExpr + ", 10, 64); return v }()"
	case "uint":
		return "func() uint { v, _ := strconv.ParseUint(" + valueExpr + ", 10, strconv.IntSize); return uint(v) }()"
	case "uint8", "byte":
		return "func() uint8 { v, _ := strconv.ParseUint(" + valueExpr + ", 10, 8); return uint8(v) }()"
	case "uint16":
		return "func() uint16 { v, _ := strconv.ParseUint(" + valueExpr + ", 10, 16); return uint16(v) }()"
	case "uint32":
		return "func() uint32 { v, _ := strconv.ParseUint(" + valueExpr + ", 10, 32); return uint32(v) }()"
	case "uint64":
		return "func() uint64 { v, _ := strconv.ParseUint(" + valueExpr + ", 10, 64); return v }()"
	case "float32":
		return "func() float32 { v, _ := strconv.ParseFloat(" + valueExpr + ", 32); return float32(v) }()"
	case "float64":
		return "func() float64 { v, _ := strconv.ParseFloat(" + valueExpr + ", 64); return v }()"
	default:
		return valueExpr
	}
}

func encodeMemberValue(baseType, valueExpr string) string {
	switch baseType {
	case "string":
		return valueExpr
	case "bool":
		return valueExpr
	case "[]byte":
		return "func() []byte { if " + valueExpr + " == nil { return []byte{} }; return " + valueExpr + " }()"
	case "int":
		return "strconv.FormatInt(int64(" + valueExpr + "), 10)"
	case "int8":
		return "strconv.FormatInt(int64(" + valueExpr + "), 10)"
	case "int16":
		return "strconv.FormatInt(int64(" + valueExpr + "), 10)"
	case "int32", "rune":
		return "strconv.FormatInt(int64(" + valueExpr + "), 10)"
	case "int64":
		return "strconv.FormatInt(" + valueExpr + ", 10)"
	case "uint":
		return "strconv.FormatUint(uint64(" + valueExpr + "), 10)"
	case "uint8", "byte":
		return "strconv.FormatUint(uint64(" + valueExpr + "), 10)"
	case "uint16":
		return "strconv.FormatUint(uint64(" + valueExpr + "), 10)"
	case "uint32":
		return "strconv.FormatUint(uint64(" + valueExpr + "), 10)"
	case "uint64":
		return "strconv.FormatUint(" + valueExpr + ", 10)"
	case "float32":
		return "strconv.FormatFloat(float64(" + valueExpr + "), 'f', -1, 32)"
	case "float64":
		return "strconv.FormatFloat(" + valueExpr + ", 'f', -1, 64)"
	default:
		return valueExpr
	}
}

func pointerExpr(expr, baseType string, depth int) string {
	if depth == 0 {
		return expr
	}
	var body strings.Builder
	body.WriteString("func() ")
	body.WriteString(strings.Repeat("*", depth))
	body.WriteString(baseType)
	body.WriteString(" { value := ")
	body.WriteString(expr)
	body.WriteString("; pointer0 := &value")
	for i := 1; i < depth; i++ {
		fmt.Fprintf(&body, "; pointer%d := &pointer%d", i, i-1)
	}
	fmt.Fprintf(&body, "; return pointer%d }()", depth-1)
	return body.String()
}

func valueExprForField(expr, baseType string, depth int) string {
	if depth == 0 {
		return expr
	}
	var body strings.Builder
	body.WriteString("func() ")
	body.WriteString(baseType)
	body.WriteString(" { pointer := ")
	body.WriteString(expr)
	checks := []string{"pointer == nil"}
	dereference := "pointer"
	for i := 1; i < depth; i++ {
		dereference = "*" + dereference
		checks = append(checks, dereference+" == nil")
	}
	fmt.Fprintf(&body, "; if %s { var zero %s; return zero }; return %s }()", strings.Join(checks, " || "), baseType, strings.Repeat("*", depth)+"pointer")
	return body.String()
}
