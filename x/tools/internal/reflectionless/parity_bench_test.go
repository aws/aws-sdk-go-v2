package reflectionless

import (
	"runtime"
	"testing"

	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/aws/aws-sdk-go-v2/x/tools/internal/reflectionless/internal/testfixture"
)

var benchmarkAttributeValue types.AttributeValue
var benchmarkError error

type marshalBenchmarkCase struct {
	name      string
	reference any
	generated any
}

func BenchmarkMarshalParity(b *testing.B) {
	primitiveRef := &testfixture.RefPrimitive{String: "partition-key", Bool: true, Bytes: []byte{1, 2, 3, 4}, Int: 42, Int8: 8, Int16: 16, Int32: 32, Int64: 64, Uint: 7, Uint8: 8, Uint16: 16, Uint32: 32, Uint64: 64, Float32: 1.25, Float64: 2.5}
	primitiveGen := &testfixture.Primitive{String: primitiveRef.String, Bool: primitiveRef.Bool, Bytes: primitiveRef.Bytes, Int: primitiveRef.Int, Int8: primitiveRef.Int8, Int16: primitiveRef.Int16, Int32: primitiveRef.Int32, Int64: primitiveRef.Int64, Uint: primitiveRef.Uint, Uint8: primitiveRef.Uint8, Uint16: primitiveRef.Uint16, Uint32: primitiveRef.Uint32, Uint64: primitiveRef.Uint64, Float32: primitiveRef.Float32, Float64: primitiveRef.Float64}
	collectionsRef := &testfixture.RefCollections{Strings: []string{"alpha", "beta", "gamma"}, Numbers: []int64{1, 2, 3, 4}, Flags: map[string]bool{"enabled": true, "archived": false}, Scores: map[string]float64{"a": 1.5, "b": 2.5}, Custom: []testfixture.RefNested{{Name: "one", Count: 1}, {Name: "two", Count: 2}}}
	collectionsGen := &testfixture.Collections{Strings: collectionsRef.Strings, Numbers: collectionsRef.Numbers, Flags: collectionsRef.Flags, Scores: collectionsRef.Scores, Custom: []testfixture.Nested{{Name: "one", Count: 1}, {Name: "two", Count: 2}}}
	nestedRef := &testfixture.RefNested{Name: "nested", Count: 42}
	nestedGen := &testfixture.Nested{Name: "nested", Count: 42}
	benchMarshalCases(b, []marshalBenchmarkCase{
		{name: "Primitive", reference: primitiveRef, generated: primitiveGen},
		{name: "CollectionsFallback", reference: collectionsRef, generated: collectionsGen},
		{name: "NestedRecord", reference: nestedRef, generated: nestedGen},
	})
}

func benchMarshalCases(b *testing.B, cases []marshalBenchmarkCase) {
	b.Helper()
	for _, tc := range cases {
		b.Run(tc.name+"/attributevalue", func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				benchmarkAttributeValue, benchmarkError = attributevalue.Marshal(tc.reference)
				if benchmarkError != nil {
					b.Fatal(benchmarkError)
				}
			}
		})
		b.Run(tc.name+"/reflectionless", func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				benchmarkAttributeValue, benchmarkError = attributevalue.Marshal(tc.generated)
				if benchmarkError != nil {
					b.Fatal(benchmarkError)
				}
			}
		})
	}
}

func BenchmarkUnmarshalParity(b *testing.B) {
	primitiveRef := &testfixture.RefPrimitive{String: "partition-key", Bool: true, Bytes: []byte{1, 2, 3, 4}, Int: 42, Int8: 8, Int16: 16, Int32: 32, Int64: 64, Uint: 7, Uint8: 8, Uint16: 16, Uint32: 32, Uint64: 64, Float32: 1.25, Float64: 2.5}
	collectionsRef := &testfixture.RefCollections{Strings: []string{"alpha", "beta", "gamma"}, Numbers: []int64{1, 2, 3, 4}, Flags: map[string]bool{"enabled": true, "archived": false}, Scores: map[string]float64{"a": 1.5, "b": 2.5}, Custom: []testfixture.RefNested{{Name: "one", Count: 1}, {Name: "two", Count: 2}}}
	nestedRef := &testfixture.RefNested{Name: "nested", Count: 42}

	primitiveInput := mustBenchmarkMarshal(b, primitiveRef)
	collectionsInput := mustBenchmarkMarshal(b, collectionsRef)
	nestedInput := mustBenchmarkMarshal(b, nestedRef)
	benchUnmarshalCase(b, "Primitive", func() {
		var out testfixture.RefPrimitive
		benchmarkError = attributevalue.Unmarshal(primitiveInput, &out)
		runtime.KeepAlive(out)
	}, func() {
		var out testfixture.Primitive
		benchmarkError = attributevalue.Unmarshal(primitiveInput, &out)
		runtime.KeepAlive(out)
	})
	benchUnmarshalCase(b, "CollectionsFallback", func() {
		var out testfixture.RefCollections
		benchmarkError = attributevalue.Unmarshal(collectionsInput, &out)
		runtime.KeepAlive(out)
	}, func() {
		var out testfixture.Collections
		benchmarkError = attributevalue.Unmarshal(collectionsInput, &out)
		runtime.KeepAlive(out)
	})
	benchUnmarshalCase(b, "NestedRecord", func() {
		var out testfixture.RefNested
		benchmarkError = attributevalue.Unmarshal(nestedInput, &out)
		runtime.KeepAlive(out)
	}, func() {
		var out testfixture.Nested
		benchmarkError = attributevalue.Unmarshal(nestedInput, &out)
		runtime.KeepAlive(out)
	})
}

func BenchmarkCollectionParity(b *testing.B) {
	strings := []string{"alpha", "beta", "gamma"}
	numbers := map[string]int64{"one": 1, "two": 2, "three": 3}
	bytes := []byte{1, 2, 3, 4, 5, 6}
	cases := []struct {
		name string
		ref  *testfixture.RefPointerCollections
		gen  *testfixture.PointerCollections
	}{
		{"Slice", &testfixture.RefPointerCollections{Strings: &strings}, &testfixture.PointerCollections{Strings: &strings}},
		{"Map", &testfixture.RefPointerCollections{Numbers: &numbers}, &testfixture.PointerCollections{Numbers: &numbers}},
		{"Binary", &testfixture.RefPointerCollections{Bytes: &bytes}, &testfixture.PointerCollections{Bytes: &bytes}},
	}

	for _, tc := range cases {
		b.Run("Marshal/"+tc.name+"/attributevalue", func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				benchmarkAttributeValue, benchmarkError = attributevalue.Marshal(tc.ref)
				if benchmarkError != nil {
					b.Fatal(benchmarkError)
				}
			}
		})
		b.Run("Marshal/"+tc.name+"/reflectionless", func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				benchmarkAttributeValue, benchmarkError = attributevalue.Marshal(tc.gen)
				if benchmarkError != nil {
					b.Fatal(benchmarkError)
				}
			}
		})

		input := mustBenchmarkMarshal(b, tc.ref)
		benchUnmarshalCase(b, tc.name, func() {
			var out testfixture.RefPointerCollections
			benchmarkError = attributevalue.Unmarshal(input, &out)
			runtime.KeepAlive(out)
		}, func() {
			var out testfixture.PointerCollections
			benchmarkError = attributevalue.Unmarshal(input, &out)
			runtime.KeepAlive(out)
		})
	}
}

func benchUnmarshalCase(b *testing.B, name string, reference, generated func()) {
	b.Run("Unmarshal/"+name+"/attributevalue", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			reference()
			if benchmarkError != nil {
				b.Fatal(benchmarkError)
			}
		}
	})
	b.Run("Unmarshal/"+name+"/reflectionless", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			generated()
			if benchmarkError != nil {
				b.Fatal(benchmarkError)
			}
		}
	})
}

func mustBenchmarkMarshal(b *testing.B, value any) types.AttributeValue {
	b.Helper()
	input, err := attributevalue.Marshal(value)
	if err != nil {
		b.Fatal(err)
	}
	return input
}
