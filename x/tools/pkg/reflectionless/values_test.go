package reflectionless

import (
	"strings"
	"testing"
)

func TestValueHelpers(t *testing.T) {
	for _, typ := range []string{"string", "bool", "[]byte", "int", "int8", "int16", "int32", "int64", "uint", "uint8", "uint16", "uint32", "uint64", "float32", "float64", "byte", "rune"} {
		if _, ok := attributeValueMemberFor(typ); !ok {
			t.Errorf("member %s", typ)
		}
		if decodeMemberValue(typ, "x") == "" || encodeMemberValue(typ, "x") == "" {
			t.Errorf("value conversion %s", typ)
		}
	}
	if isListOrMapType("[]byte") || !isListOrMapType("[]int") || !isListOrMapType("map[string]int") {
		t.Fatal("collection classification")
	}
	for typ, want := range map[string]collectionSpec{"[]int": {"list", "int"}, "map[string]bool": {"map", "bool"}} {
		got, ok := collectionSpecForType(typ)
		if !ok || got != want {
			t.Errorf("%s: %#v", typ, got)
		}
	}
	for _, typ := range []string{"int", "map[int]string", "[]Custom", "map[string"} {
		if _, ok := collectionSpecForType(typ); ok {
			t.Errorf("unexpected %s", typ)
		}
	}
	if !strings.Contains(decodeCollectionValueExpr(collectionSpec{"list", "int"}, "raw", "fmt", "types", "attributevalue", "nil"), "MemberL") || !strings.Contains(encodeCollectionValueExpr(collectionSpec{"map", "string"}, "v", "types"), "MemberM") {
		t.Fatal("collection expressions")
	}
	if pointerExpr("x", "int", 0) != "x" || valueExprForField("x", "int", 0) != "x" || !strings.Contains(pointerExpr("x", "int", 2), "pointer1") || !strings.Contains(valueExprForField("x", "int", 2), "nil") {
		t.Fatal("pointer expressions")
	}
}
