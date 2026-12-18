package reflectionless

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/aws/aws-sdk-go-v2/x/tools/internal/reflectionless/internal/testfixture"
)

func TestParityFixtureGeneratedSourceIsCurrent(t *testing.T) {
	fixtureDir := filepath.Join("internal", "testfixture")
	dir := t.TempDir()
	for _, name := range []string{"generated.go", "parity.go", "order.go"} {
		source, err := os.ReadFile(filepath.Join(fixtureDir, name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), source, 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"generated", "parity", "order"} {
		if err := Generate(Options{Source: filepath.Join(dir, name+".go")}); err != nil {
			t.Fatal(err)
		}
		want, err := os.ReadFile(filepath.Join(fixtureDir, name+"_gen.go"))
		if err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(filepath.Join(dir, name+"_gen.go"))
		if err != nil {
			t.Fatal(err)
		}
		// Windows checkouts may convert the committed file to CRLF.
		want = bytes.ReplaceAll(want, []byte("\r\n"), []byte("\n"))
		if !bytes.Equal(got, want) {
			t.Fatalf("%s_gen.go is stale; run go generate ./internal/reflectionless/internal/testfixture", name)
		}
	}
}

func assertMarshalParity(t *testing.T, name string, reference, generated any) {
	t.Helper()
	want, err := attributevalue.Marshal(reference)
	if err != nil {
		t.Fatalf("%s reference marshal: %v", name, err)
	}
	got, err := attributevalue.Marshal(generated)
	if err != nil {
		t.Fatalf("%s generated marshal: %v", name, err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s marshal mismatch\n got: %#v\nwant: %#v", name, got, want)
	}
}

func assertMarshalErrorParity(t *testing.T, name string, reference, generated any) {
	t.Helper()
	_, wantErr := attributevalue.Marshal(reference)
	_, gotErr := attributevalue.Marshal(generated)
	if (wantErr == nil) != (gotErr == nil) {
		t.Errorf("%s marshal errors differ: reference=%v generated=%v", name, wantErr, gotErr)
	}
}

func assertUnmarshalParity(t *testing.T, name string, input types.AttributeValue, reference, generated any) {
	t.Helper()
	wantErr := attributevalue.Unmarshal(input, reference)
	gotErr := attributevalue.Unmarshal(input, generated)
	if (wantErr == nil) != (gotErr == nil) {
		t.Errorf("%s unmarshal errors differ: reference=%v generated=%v", name, wantErr, gotErr)
		return
	}
	if !reflect.DeepEqual(canonical(reflect.ValueOf(generated)), canonical(reflect.ValueOf(reference))) {
		t.Errorf("%s unmarshal mismatch\n got: %#v\nwant: %#v", name, generated, reference)
	}
}

func canonical(v reflect.Value) any {
	if !v.IsValid() {
		return nil
	}
	switch v.Kind() {
	case reflect.Interface, reflect.Pointer:
		if v.IsNil() {
			return nil
		}
		return canonical(v.Elem())
	case reflect.Struct:
		out := map[string]any{}
		t := v.Type()
		for i := 0; i < v.NumField(); i++ {
			field := t.Field(i)
			if field.PkgPath != "" {
				continue
			}
			fv := v.Field(i)
			if field.Anonymous {
				if nested, ok := canonical(fv).(map[string]any); ok {
					for k, x := range nested {
						out[k] = x
					}
					continue
				}
			}
			out[field.Name] = canonical(fv)
		}
		return out
	case reflect.Slice, reflect.Array:
		if v.Kind() == reflect.Slice && v.IsNil() {
			return nil
		}
		out := make([]any, v.Len())
		for i := range out {
			out[i] = canonical(v.Index(i))
		}
		return out
	case reflect.Map:
		if v.IsNil() {
			return nil
		}
		out := map[any]any{}
		iter := v.MapRange()
		for iter.Next() {
			out[canonical(iter.Key())] = canonical(iter.Value())
		}
		return out
	default:
		return v.Interface()
	}
}

func TestGeneratedMarshalMatchesAttributevalue(t *testing.T) {
	tests := []struct {
		name string
		run  func(*testing.T)
	}{
		{"primitive zero", func(t *testing.T) {
			assertMarshalParity(t, "primitive zero", testfixture.RefPrimitive{}, &testfixture.Primitive{})
		}},
		{"primitive populated", func(t *testing.T) {
			ref := testfixture.RefPrimitive{String: "hello", Bool: true, Bytes: []byte{0, 1, 255}, Int: -42, Int8: -8, Int16: -160, Int32: -32000, Int64: -64000, Uint: 42, Uint8: 8, Uint16: 160, Uint32: 32000, Uint64: 64000, Float32: 1.25, Float64: -3.5}
			got := testfixture.Primitive{String: ref.String, Bool: ref.Bool, Bytes: ref.Bytes, Int: ref.Int, Int8: ref.Int8, Int16: ref.Int16, Int32: ref.Int32, Int64: ref.Int64, Uint: ref.Uint, Uint8: ref.Uint8, Uint16: ref.Uint16, Uint32: ref.Uint32, Uint64: ref.Uint64, Float32: ref.Float32, Float64: ref.Float64}
			assertMarshalParity(t, "primitive populated", ref, &got)
		}},
		{"pointer nil", func(t *testing.T) {
			assertMarshalParity(t, "pointer nil", testfixture.RefPointers{}, &testfixture.Pointers{})
		}},
		{"pointer populated", func(t *testing.T) {
			s := "value"
			n := int64(19)
			d := 7
			dd := &d
			ref := testfixture.RefPointers{String: &s, Int: &n, Deep: &dd}
			got := testfixture.Pointers{String: &s, Int: &n, Deep: &dd}
			assertMarshalParity(t, "pointer populated", ref, &got)
		}},
		{"pointer collections to nil values", func(t *testing.T) {
			var ss []string
			var mm map[string]int64
			var bb []byte
			ref := testfixture.RefPointerCollections{Strings: &ss, Numbers: &mm, Bytes: &bb}
			got := testfixture.PointerCollections{Strings: &ss, Numbers: &mm, Bytes: &bb}
			assertMarshalParity(t, "pointer collections to nil values", ref, &got)
		}},
		{"nested nil pointer", func(t *testing.T) {
			var inner *int
			ref := testfixture.RefPointers{Deep: &inner}
			got := testfixture.Pointers{Deep: &inner}
			assertMarshalParity(t, "nested nil pointer", ref, &got)
		}},
		{"collections nil", func(t *testing.T) {
			assertMarshalParity(t, "collections nil", testfixture.RefCollections{}, &testfixture.Collections{})
		}},
		{"collections empty non-nil", func(t *testing.T) {
			ref := testfixture.RefCollections{Strings: []string{}, Numbers: []int64{}, Flags: map[string]bool{}, Scores: map[string]float64{}, Custom: []testfixture.RefNested{}}
			got := testfixture.Collections{Strings: []string{}, Numbers: []int64{}, Flags: map[string]bool{}, Scores: map[string]float64{}, Custom: []testfixture.Nested{}}
			assertMarshalParity(t, "collections empty non-nil", ref, &got)
		}},
		{"collections populated", func(t *testing.T) {
			ref := testfixture.RefCollections{Strings: []string{"a", "b"}, Numbers: []int64{-1, 2}, Flags: map[string]bool{"yes": true, "no": false}, Scores: map[string]float64{"x": 1.5}, Custom: []testfixture.RefNested{{Name: "nested", Count: 3}}, ByteLists: [][]byte{{1}, {1, 2}}}
			got := testfixture.Collections{Strings: []string{"a", "b"}, Numbers: []int64{-1, 2}, Flags: map[string]bool{"yes": true, "no": false}, Scores: map[string]float64{"x": 1.5}, Custom: []testfixture.Nested{{Name: "nested", Count: 3}}, ByteLists: [][]byte{{1}, {1, 2}}}
			assertMarshalParity(t, "collections populated", ref, &got)
		}},
		{"embedded and tags", func(t *testing.T) {
			ref := testfixture.RefEmbedded{RefEmbeddedBase: testfixture.RefEmbeddedBase{ID: "id", Hidden: "ignored"}, Label: "label", Renamed: "old"}
			got := testfixture.Embedded{EmbeddedBase: testfixture.EmbeddedBase{ID: "id", Hidden: "ignored"}, Label: "label", Renamed: "old"}
			assertMarshalParity(t, "embedded and tags", ref, &got)
		}},
		{"omitempty values", func(t *testing.T) {
			ptr := "present"
			ref := testfixture.RefEmbedded{RefEmbeddedBase: testfixture.RefEmbeddedBase{ID: "id"}, Omit: "value", OmitNumber: 3, OmitSlice: []string{"x"}, OmitPointer: &ptr}
			got := testfixture.Embedded{EmbeddedBase: testfixture.EmbeddedBase{ID: "id"}, Omit: "value", OmitNumber: 3, OmitSlice: []string{"x"}, OmitPointer: &ptr}
			assertMarshalParity(t, "omitempty values", ref, &got)
		}},
		{"omitempty empty non-nil collections", func(t *testing.T) {
			ref := testfixture.RefEmbedded{OmitSlice: []string{}, OmitMap: map[string]string{}}
			got := testfixture.Embedded{OmitSlice: []string{}, OmitMap: map[string]string{}}
			assertMarshalParity(t, "omitempty empty non-nil collections", ref, &got)
		}},
		{"advanced tag options", func(t *testing.T) {
			when := time.Date(2024, 3, 4, 5, 6, 7, 0, time.UTC)
			ref := testfixture.RefAdvancedTags{Text: "42", Strings: []string{"a", "b"}, Numbers: []int64{2, 4}, Binary: [][]byte{{1}, {2}}, Unix: when, Elements: []string{"", "kept"}}
			got := testfixture.AdvancedTags{Text: "42", Strings: []string{"a", "b"}, Numbers: []int64{2, 4}, Binary: [][]byte{{1}, {2}}, Unix: when, Elements: []string{"", "kept"}}
			assertMarshalParity(t, "advanced tag options", ref, &got)
		}},
		{"cross-file embedded type", func(t *testing.T) {
			ref := testfixture.RefCrossFile{RefForeignFields: testfixture.RefForeignFields{ExternalID: "x"}, Label: "l"}
			got := testfixture.CrossFile{ForeignFields: testfixture.ForeignFields{ExternalID: "x"}, Label: "l"}
			assertMarshalParity(t, "cross-file embedded type", ref, &got)
		}},
		{"generic embedded type", func(t *testing.T) {
			ref := testfixture.RefGenericOuter{RefGenericBase: testfixture.RefGenericBase[int]{Value: 17}}
			got := testfixture.GenericOuter{GenericBase: testfixture.GenericBase[int]{Value: 17}}
			assertMarshalParity(t, "generic embedded type", ref, &got)
		}},
		{"aliased import", func(t *testing.T) {
			when := time.Date(2025, 6, 7, 8, 9, 10, 0, time.UTC)
			assertMarshalParity(t, "aliased import", testfixture.RefAliasedType{Created: when}, &testfixture.AliasedType{Created: when})
		}},
		{"omitempty kinds", func(t *testing.T) {
			assertMarshalParity(t, "omitempty kinds", testfixture.RefOmitKinds{}, &testfixture.OmitKinds{})
			ref := testfixture.RefOmitKinds{Count: 7, Any: "set"}
			got := testfixture.OmitKinds{Count: 7, Any: "set"}
			assertMarshalParity(t, "omitempty kinds populated", ref, &got)
		}},
		{"aliased fmt import", func(t *testing.T) {
			when := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
			assertMarshalParity(t, "aliased fmt import", testfixture.RefAliasedFmt{Value: when}, &testfixture.AliasedFmt{Value: when})
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

func TestGeneratedMarshalInvalidBinarySetMatchesAttributevalue(t *testing.T) {
	ref := testfixture.RefCollections{ByteLists: [][]byte{nil, {1}}}
	got := testfixture.Collections{ByteLists: [][]byte{nil, {1}}}
	assertMarshalErrorParity(t, "nil binary-set element", ref, &got)
}

func TestGeneratedPointerEmbeddedParity(t *testing.T) {
	ref := testfixture.RefPointerEmbedded{Label: "present"}
	got := testfixture.PointerEmbedded{Label: "present"}
	assertMarshalParity(t, "nil embedded pointer", ref, &got)

	input := &types.AttributeValueMemberM{Value: map[string]types.AttributeValue{
		"id":    &types.AttributeValueMemberS{Value: "allocated"},
		"label": &types.AttributeValueMemberS{Value: "present"},
	}}
	refOut := testfixture.RefPointerEmbedded{}
	gotOut := testfixture.PointerEmbedded{}
	assertUnmarshalParity(t, "nil embedded pointer allocation", input, &refOut, &gotOut)
}

func TestGeneratedUnmarshalNullCollectionElementsMatchAttributevalue(t *testing.T) {
	input := &types.AttributeValueMemberM{Value: map[string]types.AttributeValue{
		"strings": &types.AttributeValueMemberL{Value: []types.AttributeValue{
			&types.AttributeValueMemberNULL{Value: false},
			&types.AttributeValueMemberS{Value: "present"},
		}},
		"flags": &types.AttributeValueMemberM{Value: map[string]types.AttributeValue{
			"null": &types.AttributeValueMemberNULL{Value: true},
			"nil":  nil,
			"set":  &types.AttributeValueMemberBOOL{Value: true},
		}},
	}}
	ref := testfixture.RefCollections{}
	got := testfixture.Collections{}
	assertUnmarshalParity(t, "null collection elements", input, &ref, &got)
}

func TestGeneratedUnmarshalTopLevelNullMatchesAttributevalue(t *testing.T) {
	for _, input := range []types.AttributeValue{nil, &types.AttributeValueMemberNULL{Value: false}} {
		ref := testfixture.RefPrimitive{String: "old", Int: 42}
		got := testfixture.Primitive{String: "old", Int: 42}
		assertUnmarshalParity(t, "top-level null", input, &ref, &got)
	}
}

func TestGeneratedUnmarshalNilAttributeValuesMatchAttributevalue(t *testing.T) {
	primitiveInput := &types.AttributeValueMemberM{Value: map[string]types.AttributeValue{
		"string": nil,
		"int":    nil,
	}}
	refPrimitive := testfixture.RefPrimitive{String: "old", Int: 42}
	gotPrimitive := testfixture.Primitive{String: "old", Int: 42}
	assertUnmarshalParity(t, "nil primitive attributes", primitiveInput, &refPrimitive, &gotPrimitive)

	pointerInput := &types.AttributeValueMemberM{Value: map[string]types.AttributeValue{"string": nil}}
	refPointers := testfixture.RefPointers{String: stringPtr("old")}
	gotPointers := testfixture.Pointers{String: stringPtr("old")}
	assertUnmarshalParity(t, "nil pointer attribute", pointerInput, &refPointers, &gotPointers)

	collectionInput := &types.AttributeValueMemberM{Value: map[string]types.AttributeValue{
		"strings": nil,
		"custom":  nil,
	}}
	refCollections := testfixture.RefCollections{Strings: []string{"old"}, Custom: []testfixture.RefNested{{Name: "old"}}}
	gotCollections := testfixture.Collections{Strings: []string{"old"}, Custom: []testfixture.Nested{{Name: "old"}}}
	assertUnmarshalParity(t, "nil collection and fallback attributes", collectionInput, &refCollections, &gotCollections)
}

func TestGeneratedUnmarshalMatchesAttributevalue(t *testing.T) {
	inputs := []struct {
		name  string
		value types.AttributeValue
	}{
		{"primitive", mustMarshal(t, testfixture.RefPrimitive{String: "hello", Bool: true, Bytes: []byte{1, 2}, Int: -7, Int8: -8, Int16: -16, Int32: -32, Int64: -64, Uint: 7, Uint8: 8, Uint16: 16, Uint32: 32, Uint64: 64, Float32: 1.5, Float64: 2.5})},
		{"pointers", mustMarshal(t, testfixture.RefPointers{String: stringPtr("s"), Int: int64Ptr(5)})},
		{"pointer collections", mustMarshal(t, func() testfixture.RefPointerCollections {
			var strings []string
			var numbers map[string]int64
			var bytes []byte
			return testfixture.RefPointerCollections{Strings: &strings, Numbers: &numbers, Bytes: &bytes}
		}())},
		{"collections", mustMarshal(t, testfixture.RefCollections{Strings: []string{"x"}, Numbers: []int64{2}, Flags: map[string]bool{"f": true}, Scores: map[string]float64{"s": 2.5}, Custom: []testfixture.RefNested{{Name: "n", Count: 4}}})},
		{"embedded", mustMarshal(t, testfixture.RefEmbedded{RefEmbeddedBase: testfixture.RefEmbeddedBase{ID: "id"}, Label: "label", Renamed: "old"})},
		{"advanced tags", mustMarshal(t, testfixture.RefAdvancedTags{Text: "42", Strings: []string{"a", "b"}, Numbers: []int64{2, 4}, Binary: [][]byte{{1}, {2}}, Unix: time.Date(2024, 3, 4, 5, 6, 7, 0, time.UTC), Elements: []string{"", "kept"}})},
		{"cross-file embedded", mustMarshal(t, testfixture.RefCrossFile{RefForeignFields: testfixture.RefForeignFields{ExternalID: "x"}, Label: "l"})},
		{"generic embedded", mustMarshal(t, testfixture.RefGenericOuter{RefGenericBase: testfixture.RefGenericBase[int]{Value: 17}})},
		{"aliased import", mustMarshal(t, testfixture.RefAliasedType{Created: time.Date(2025, 6, 7, 8, 9, 10, 0, time.UTC)})},
		{"omitempty kinds", mustMarshal(t, testfixture.RefOmitKinds{Count: 7, Any: "set"})},
		{"partial", &types.AttributeValueMemberM{Value: map[string]types.AttributeValue{"int": &types.AttributeValueMemberN{Value: "12"}}}},
		{"null values", &types.AttributeValueMemberM{Value: map[string]types.AttributeValue{"string": &types.AttributeValueMemberNULL{Value: true}, "bytes": &types.AttributeValueMemberNULL{Value: true}, "int": &types.AttributeValueMemberNULL{Value: true}}}},
		{"mismatched type", &types.AttributeValueMemberM{Value: map[string]types.AttributeValue{"int": &types.AttributeValueMemberS{Value: "not-a-number"}}}},
		{"malformed number", &types.AttributeValueMemberM{Value: map[string]types.AttributeValue{"int": &types.AttributeValueMemberN{Value: "not-a-number"}}}},
		{"wrong root", &types.AttributeValueMemberS{Value: "not-a-map"}},
		{"wrong collection type", &types.AttributeValueMemberM{Value: map[string]types.AttributeValue{"strings": &types.AttributeValueMemberS{Value: "wrong"}}}},
		{"wrong fallback type", &types.AttributeValueMemberM{Value: map[string]types.AttributeValue{"custom": &types.AttributeValueMemberS{Value: "wrong"}}}},
		{"wrong collection element", &types.AttributeValueMemberM{Value: map[string]types.AttributeValue{"numbers": &types.AttributeValueMemberL{Value: []types.AttributeValue{&types.AttributeValueMemberS{Value: "wrong"}}}}}},
		{"malformed collection number", &types.AttributeValueMemberM{Value: map[string]types.AttributeValue{"numbers": &types.AttributeValueMemberL{Value: []types.AttributeValue{&types.AttributeValueMemberN{Value: "bad"}}}}}},
	}
	for _, tc := range inputs {
		t.Run(tc.name, func(t *testing.T) {
			switch tc.name {
			case "primitive":
				var ref testfixture.RefPrimitive
				var got testfixture.Primitive
				assertUnmarshalParity(t, tc.name, tc.value, &ref, &got)
			case "pointers":
				var ref testfixture.RefPointers
				var got testfixture.Pointers
				assertUnmarshalParity(t, tc.name, tc.value, &ref, &got)
			case "pointer collections":
				var ref testfixture.RefPointerCollections
				var got testfixture.PointerCollections
				assertUnmarshalParity(t, tc.name, tc.value, &ref, &got)
			case "collections":
				var ref testfixture.RefCollections
				var got testfixture.Collections
				assertUnmarshalParity(t, tc.name, tc.value, &ref, &got)
			case "embedded":
				var ref testfixture.RefEmbedded
				var got testfixture.Embedded
				assertUnmarshalParity(t, tc.name, tc.value, &ref, &got)
			case "advanced tags":
				var ref testfixture.RefAdvancedTags
				var got testfixture.AdvancedTags
				assertUnmarshalParity(t, tc.name, tc.value, &ref, &got)
			case "cross-file embedded":
				var ref testfixture.RefCrossFile
				var got testfixture.CrossFile
				assertUnmarshalParity(t, tc.name, tc.value, &ref, &got)
			case "generic embedded":
				var ref testfixture.RefGenericOuter
				var got testfixture.GenericOuter
				assertUnmarshalParity(t, tc.name, tc.value, &ref, &got)
			case "aliased import":
				var ref testfixture.RefAliasedType
				var got testfixture.AliasedType
				assertUnmarshalParity(t, tc.name, tc.value, &ref, &got)
			case "omitempty kinds":
				var ref testfixture.RefOmitKinds
				var got testfixture.OmitKinds
				assertUnmarshalParity(t, tc.name, tc.value, &ref, &got)
			case "partial":
				var ref testfixture.RefPrimitive
				var got testfixture.Primitive
				assertUnmarshalParity(t, tc.name, tc.value, &ref, &got)
			case "null values":
				var ref testfixture.RefPrimitive
				var got testfixture.Primitive
				assertUnmarshalParity(t, tc.name, tc.value, &ref, &got)
			case "mismatched type":
				var ref testfixture.RefPrimitive
				var got testfixture.Primitive
				assertUnmarshalParity(t, tc.name, tc.value, &ref, &got)
			case "malformed number":
				var ref testfixture.RefPrimitive
				var got testfixture.Primitive
				assertUnmarshalParity(t, tc.name, tc.value, &ref, &got)
			case "wrong root":
				var ref testfixture.RefPrimitive
				var got testfixture.Primitive
				assertUnmarshalParity(t, tc.name, tc.value, &ref, &got)
			case "wrong collection type":
				var ref testfixture.RefCollections
				var got testfixture.Collections
				assertUnmarshalParity(t, tc.name, tc.value, &ref, &got)
			case "wrong fallback type":
				var ref testfixture.RefCollections
				var got testfixture.Collections
				assertUnmarshalParity(t, tc.name, tc.value, &ref, &got)
			case "wrong collection element", "malformed collection number":
				var ref testfixture.RefCollections
				var got testfixture.Collections
				assertUnmarshalParity(t, tc.name, tc.value, &ref, &got)
			}
		})
	}
}

func TestGeneratedUnmarshalSetValuesMatchAttributevalue(t *testing.T) {
	input := &types.AttributeValueMemberM{Value: map[string]types.AttributeValue{
		"strings":             &types.AttributeValueMemberSS{Value: []string{"alpha", "beta"}},
		"numbers":             &types.AttributeValueMemberNS{Value: []string{"1", "2"}},
		"strings_from_number": &types.AttributeValueMemberNS{Value: []string{"3", "4"}},
		"binary":              &types.AttributeValueMemberBS{Value: [][]byte{{1, 2}, {3, 4}}},
	}}
	ref := testfixture.RefSetCollections{}
	got := testfixture.SetCollections{}
	assertUnmarshalParity(t, "string and number sets", input, &ref, &got)
	if !reflect.DeepEqual(got.StringsFromNumber, []string{"3", "4"}) {
		t.Fatalf("generated string slice decoded from number set = %v", got.StringsFromNumber)
	}
	if !reflect.DeepEqual(got.Binary, [][]byte{{1, 2}, {3, 4}}) {
		t.Fatalf("generated binary slice decoded from binary set = %v", got.Binary)
	}
}

func TestGeneratedUnmarshalCopiesBinarySetInput(t *testing.T) {
	inputBytes := [][]byte{{1, 2}, {3, 4}}
	input := &types.AttributeValueMemberM{Value: map[string]types.AttributeValue{
		"binary": &types.AttributeValueMemberBS{Value: inputBytes},
	}}
	var ref testfixture.RefSetCollections
	var got testfixture.SetCollections
	if err := attributevalue.Unmarshal(input, &ref); err != nil {
		t.Fatal(err)
	}
	if err := attributevalue.Unmarshal(input, &got); err != nil {
		t.Fatal(err)
	}
	inputBytes[0][0] = 9
	if !reflect.DeepEqual(ref.Binary, [][]byte{{1, 2}, {3, 4}}) {
		t.Fatalf("SDK reference aliases binary set input: %v", ref.Binary)
	}
	if !reflect.DeepEqual(got.Binary, [][]byte{{1, 2}, {3, 4}}) {
		t.Fatalf("generated result aliases binary set input: %v", got.Binary)
	}
}

func TestGeneratedUnmarshalNumberIntoStringMatchesAttributevalue(t *testing.T) {
	input := &types.AttributeValueMemberM{Value: map[string]types.AttributeValue{
		"string": &types.AttributeValueMemberN{Value: "42"},
	}}
	var ref testfixture.RefPrimitive
	var got testfixture.Primitive
	assertUnmarshalParity(t, "number into string", input, &ref, &got)
	if got.String != "42" {
		t.Fatalf("generated string field = %q, want %q", got.String, "42")
	}
}

func TestGeneratedUnmarshalMergesExistingMap(t *testing.T) {
	input := &types.AttributeValueMemberM{Value: map[string]types.AttributeValue{
		"numbers": &types.AttributeValueMemberM{Value: map[string]types.AttributeValue{
			"b": &types.AttributeValueMemberN{Value: "2"},
		}},
	}}
	refMap := map[string]int64{"a": 1}
	gotMap := map[string]int64{"a": 1}
	ref := testfixture.RefPointerCollections{Numbers: &refMap}
	got := testfixture.PointerCollections{Numbers: &gotMap}
	assertUnmarshalParity(t, "merge existing map", input, &ref, &got)
	if len(gotMap) != 2 || gotMap["a"] != 1 || gotMap["b"] != 2 {
		t.Fatalf("generated map after decode = %#v", gotMap)
	}
}

func TestGeneratedUnmarshalCopiesBinaryInput(t *testing.T) {
	inputBytes := []byte{1, 2, 3}
	input := &types.AttributeValueMemberM{Value: map[string]types.AttributeValue{
		"bytes": &types.AttributeValueMemberB{Value: inputBytes},
	}}
	var refBytes []byte
	var gotBytes []byte
	ref := testfixture.RefPointerCollections{Bytes: &refBytes}
	got := testfixture.PointerCollections{Bytes: &gotBytes}
	if err := attributevalue.Unmarshal(input, &ref); err != nil {
		t.Fatal(err)
	}
	if err := attributevalue.Unmarshal(input, &got); err != nil {
		t.Fatal(err)
	}
	inputBytes[0] = 9
	if !bytes.Equal(*ref.Bytes, []byte{1, 2, 3}) {
		t.Fatalf("SDK reference aliases input: %v", *ref.Bytes)
	}
	if !bytes.Equal(*got.Bytes, []byte{1, 2, 3}) {
		t.Fatalf("generated result aliases input: %v", *got.Bytes)
	}
}

func TestGeneratedUnmarshalOverflowMatchesAttributevalueError(t *testing.T) {
	input := &types.AttributeValueMemberM{Value: map[string]types.AttributeValue{
		"int8": &types.AttributeValueMemberN{Value: "128"},
	}}
	var ref testfixture.RefPrimitive
	var got testfixture.Primitive
	wantErr := attributevalue.Unmarshal(input, &ref)
	gotErr := attributevalue.Unmarshal(input, &got)
	var wantTypeErr *attributevalue.UnmarshalTypeError
	var gotTypeErr *attributevalue.UnmarshalTypeError
	if !errors.As(wantErr, &wantTypeErr) || !errors.As(gotErr, &gotTypeErr) {
		t.Fatalf("want and generated errors must both be *attributevalue.UnmarshalTypeError: want=%T %v got=%T %v", wantErr, wantErr, gotErr, gotErr)
	}
	if wantTypeErr.Value != gotTypeErr.Value || wantTypeErr.Type != gotTypeErr.Type {
		t.Fatalf("overflow errors differ: want=%#v got=%#v", wantTypeErr, gotTypeErr)
	}
}

func TestGeneratedFallbackMarshalPreservesSDKBehavior(t *testing.T) {
	when := time.Date(2025, 6, 7, 8, 9, 10, 0, time.UTC)
	ref := &testfixture.RefFallbackItem{
		Price:   testfixture.Money{Cents: 250},
		Created: &when,
		Child:   &testfixture.FallbackChild{Name: "child"},
		Count:   3,
	}
	got := &testfixture.FallbackItem{
		Price:   testfixture.Money{Cents: 250},
		Created: &when,
		Child:   &testfixture.FallbackChild{Name: "child"},
		Count:   3,
	}
	assertMarshalParity(t, "fallback pointer-receiver custom marshaler", ref, got)

	refNil := &testfixture.RefFallbackItem{Price: testfixture.Money{Cents: 250}}
	gotNil := &testfixture.FallbackItem{Price: testfixture.Money{Cents: 250}}
	assertMarshalParity(t, "fallback nil pointers", refNil, gotNil)
}

func TestGeneratedUnmarshalNullMatchesAttributevalueOnExistingValues(t *testing.T) {
	input := &types.AttributeValueMemberM{Value: map[string]types.AttributeValue{
		"string": &types.AttributeValueMemberNULL{Value: true},
		"bytes":  &types.AttributeValueMemberNULL{Value: true},
		"int":    &types.AttributeValueMemberNULL{Value: true},
	}}
	ref := testfixture.RefPrimitive{String: "old", Bytes: []byte("old"), Int: 42}
	got := testfixture.Primitive{String: "old", Bytes: []byte("old"), Int: 42}
	assertUnmarshalParity(t, "null reset", input, &ref, &got)
	ptrInput := &types.AttributeValueMemberM{Value: map[string]types.AttributeValue{"string": &types.AttributeValueMemberNULL{Value: true}}}
	refPointer := testfixture.RefPointers{String: stringPtr("old")}
	gotPointer := testfixture.Pointers{String: stringPtr("old")}
	assertUnmarshalParity(t, "null pointer reset", ptrInput, &refPointer, &gotPointer)
	collectionInput := &types.AttributeValueMemberM{Value: map[string]types.AttributeValue{"strings": &types.AttributeValueMemberNULL{Value: true}, "custom": &types.AttributeValueMemberNULL{Value: true}}}
	refCollections := testfixture.RefCollections{Strings: []string{"old"}, Custom: []testfixture.RefNested{{Name: "old"}}}
	gotCollections := testfixture.Collections{Strings: []string{"old"}, Custom: []testfixture.Nested{{Name: "old"}}}
	assertUnmarshalParity(t, "null collections reset", collectionInput, &refCollections, &gotCollections)
}

func mustMarshal(t *testing.T, v any) types.AttributeValue {
	t.Helper()
	av, err := attributevalue.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return av
}
func stringPtr(v string) *string { return &v }
func int64Ptr(v int64) *int64    { return &v }
