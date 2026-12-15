package reflectionless

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/aws/aws-sdk-go-v2/x/tools/internal/reflectionless/internal/testfixture"
)

type avMap = map[string]types.AttributeValue

func avM(v avMap) *types.AttributeValueMemberM  { return &types.AttributeValueMemberM{Value: v} }
func avS(v string) *types.AttributeValueMemberS { return &types.AttributeValueMemberS{Value: v} }
func avN(v string) *types.AttributeValueMemberN { return &types.AttributeValueMemberN{Value: v} }

var avNull = &types.AttributeValueMemberNULL{Value: true}

func errString(err error) string {
	if err == nil {
		return "<nil>"
	}
	// Reference fixtures carry a Ref prefix; the rest of the message must match.
	return strings.ReplaceAll(fmt.Sprintf("%T: %v", err, err), "testfixture.Ref", "testfixture.")
}

func assertExactMarshalParity(t *testing.T, reference, generated any) {
	t.Helper()
	want, wantErr := attributevalue.Marshal(reference)
	got, gotErr := attributevalue.Marshal(generated)
	if errString(gotErr) != errString(wantErr) {
		t.Fatalf("marshal error\n got: %s\nwant: %s", errString(gotErr), errString(wantErr))
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("marshal mismatch\n got: %#v\nwant: %#v", got, want)
	}
}

func assertExactUnmarshalParity(t *testing.T, input types.AttributeValue, reference, generated any) {
	t.Helper()
	wantErr := attributevalue.Unmarshal(input, reference)
	gotErr := attributevalue.Unmarshal(input, generated)
	if errString(gotErr) != errString(wantErr) {
		t.Fatalf("unmarshal error\n got: %s\nwant: %s", errString(gotErr), errString(wantErr))
	}
	if !reflect.DeepEqual(canonical(reflect.ValueOf(generated)), canonical(reflect.ValueOf(reference))) {
		t.Fatalf("unmarshal mismatch\n got: %#v\nwant: %#v", generated, reference)
	}
}

func TestParityEmbeddedGeneratedStructs(t *testing.T) {
	created := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	t.Run("field fallback beside embedded struct", func(t *testing.T) {
		assertExactMarshalParity(t,
			&testfixture.RefEmbedFallback{RefEmbedBase: testfixture.RefEmbedBase{ID: "1"}, Name: "n", Created: created, Tags: []string{"a"}},
			&testfixture.EmbedFallback{EmbedBase: testfixture.EmbedBase{ID: "1"}, Name: "n", Created: created, Tags: []string{"a"}})
		input := avM(avMap{"id": avS("1"), "name": avS("n"), "created": avS("2025-01-01T00:00:00Z"), "tags": &types.AttributeValueMemberSS{Value: []string{"a"}}})
		assertExactUnmarshalParity(t, input, &testfixture.RefEmbedFallback{}, &testfixture.EmbedFallback{})
	})
	t.Run("whole struct beside embedded struct", func(t *testing.T) {
		ref := &testfixture.RefEmbedShadow{RefEmbedBase: testfixture.RefEmbedBase{ID: "1"}, RefForeignFields: testfixture.RefForeignFields{ExternalID: "x"}, Label: "l"}
		gen := &testfixture.EmbedShadow{EmbedBase: testfixture.EmbedBase{ID: "1"}, ForeignFields: testfixture.ForeignFields{ExternalID: "x"}, Label: "l"}
		assertExactMarshalParity(t, ref, gen)
		input := avM(avMap{"id": avS("1"), "external_id": avS("x"), "label": avS("l")})
		assertExactUnmarshalParity(t, input, &testfixture.RefEmbedShadow{}, &testfixture.EmbedShadow{})
		assertExactUnmarshalParity(t, avNull, &testfixture.RefEmbedShadow{Label: "old"}, &testfixture.EmbedShadow{Label: "old"})
	})
	t.Run("embedder in another file", func(t *testing.T) {
		assertExactMarshalParity(t,
			&testfixture.RefOrder{RefEmbedBase: testfixture.RefEmbedBase{ID: "1"}, Total: 5},
			&testfixture.Order{EmbedBase: testfixture.EmbedBase{ID: "1"}, Total: 5})
	})
	t.Run("embedded marshaler from another package", func(t *testing.T) {
		stamp := attributevalue.UnixTime(created)
		assertExactMarshalParity(t, &testfixture.RefStamped{UnixTime: stamp, Note: "n"}, &testfixture.Stamped{UnixTime: stamp, Note: "n"})
	})
}

func TestParityUint8Slices(t *testing.T) {
	assertExactMarshalParity(t,
		&testfixture.RefUint8Item{Data: []byte{1, 2}, Lists: [][]byte{{3}}},
		&testfixture.Uint8Item{Data: []byte{1, 2}, Lists: [][]byte{{3}}})
	input := avM(avMap{"data": &types.AttributeValueMemberB{Value: []byte{1, 2}}, "lists": &types.AttributeValueMemberBS{Value: [][]byte{{3}}}})
	assertExactUnmarshalParity(t, input, &testfixture.RefUint8Item{}, &testfixture.Uint8Item{})
}

func TestParityCaseInsensitiveNames(t *testing.T) {
	input := avM(avMap{"name": avS("ann"), "EMAIL": avS("a@x"), "kind": avS("1")})
	assertExactUnmarshalParity(t, input, &testfixture.RefFoldItem{}, &testfixture.FoldItem{})
	input = avM(avMap{"Name": avS("ann"), "KIND": avS("2")})
	assertExactUnmarshalParity(t, input, &testfixture.RefFoldItem{}, &testfixture.FoldItem{})
}

func TestParityFallbackFieldsStayAddressable(t *testing.T) {
	assertExactMarshalParity(t,
		&testfixture.RefListing{Price: testfixture.Price{Amount: testfixture.Money{Cents: 250}}, Pair: [2]testfixture.Money{{Cents: 1}, {Cents: 2}}},
		&testfixture.Listing{Price: testfixture.Price{Amount: testfixture.Money{Cents: 250}}, Pair: [2]testfixture.Money{{Cents: 1}, {Cents: 2}}})
}

func TestParityNilCustomSetType(t *testing.T) {
	assertExactMarshalParity(t, &testfixture.RefSetTypeItem{}, &testfixture.SetTypeItem{})
	assertExactMarshalParity(t, &testfixture.RefSetTypeItem{Tags: testfixture.StringSet{"a"}}, &testfixture.SetTypeItem{Tags: testfixture.StringSet{"a"}})
}

func TestParityDecodeFallbacks(t *testing.T) {
	tests := []struct {
		name      string
		input     types.AttributeValue
		reference any
		generated any
	}{
		{"number into map of strings", avM(avMap{"labels": avM(avMap{"size": avN("42")})}), &testfixture.RefScalars{}, &testfixture.Scalars{}},
		{"NULL into value with Unmarshaler", avM(avMap{"state": avNull}), &testfixture.RefTicket{}, &testfixture.Ticket{}},
		{"merge into populated nested struct", avM(avMap{"child": avM(avMap{"b": avS("new")})}),
			&testfixture.RefParentItem{Child: testfixture.RefPair{A: "keep", B: "old"}},
			&testfixture.ParentItem{Child: testfixture.Pair{A: "keep", B: "old"}}},
		{"string into int", avM(avMap{"count": avS("five")}), &testfixture.RefScalars{}, &testfixture.Scalars{}},
		{"number into bool", avM(avMap{"flag": avN("1")}), &testfixture.RefScalars{}, &testfixture.Scalars{}},
		{"overflowing list element", avM(avMap{"nums": &types.AttributeValueMemberL{Value: []types.AttributeValue{avN("1"), avN("1e400")}}}), &testfixture.RefScalars{}, &testfixture.Scalars{}},
		{"string in number list", avM(avMap{"nums": &types.AttributeValueMemberL{Value: []types.AttributeValue{avS("x")}}}), &testfixture.RefScalars{}, &testfixture.Scalars{}},
		{"non-map root", avS("x"), &testfixture.RefScalars{}, &testfixture.Scalars{}},
		{"number list into bytes", avM(avMap{"data": &types.AttributeValueMemberL{Value: []types.AttributeValue{avN("1"), avN("2")}}}), &testfixture.RefScalars{}, &testfixture.Scalars{}},
		{"empty list into populated slice", avM(avMap{"tags": &types.AttributeValueMemberL{}}),
			&testfixture.RefScalars{Tags: []string{"old"}}, &testfixture.Scalars{Tags: []string{"old"}}},
		{"empty set into populated slice", avM(avMap{"tags": &types.AttributeValueMemberSS{}, "nums": &types.AttributeValueMemberNS{}}),
			&testfixture.RefScalars{Tags: []string{"old"}, Nums: []int{1}}, &testfixture.Scalars{Tags: []string{"old"}, Nums: []int{1}}},
		{"sets into slices", avM(avMap{"tags": &types.AttributeValueMemberSS{Value: []string{"a", "b"}}, "nums": &types.AttributeValueMemberNS{Value: []string{"1", "2"}}}),
			&testfixture.RefScalars{}, &testfixture.Scalars{}},
		{"number set into strings", avM(avMap{"tags": &types.AttributeValueMemberNS{Value: []string{"3"}}}), &testfixture.RefScalars{}, &testfixture.Scalars{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assertExactUnmarshalParity(t, tc.input, tc.reference, tc.generated)
		})
	}
}

func writeGenerateSources(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, contents := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(contents), 0600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestGenerateRejectsPromotedHandWrittenMarshaler(t *testing.T) {
	dir := writeGenerateSources(t, map[string]string{
		"base.go": `package p
import "github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
type Base struct { Value string }
func (b *Base) MarshalDynamoDBAttributeValue() (types.AttributeValue, error) {
	return &types.AttributeValueMemberN{Value: b.Value}, nil
}
`,
		"model.go": "package p\ntype Outer struct {\n\tBase\n\tOther string\n}\n",
	})
	err := Generate(Options{Source: filepath.Join(dir, "model.go")})
	if err == nil || !strings.Contains(err.Error(), "Outer embeds Base, which declares MarshalDynamoDBAttributeValue") {
		t.Fatalf("expected promoted marshaler error, got %v", err)
	}
}

func TestGenerateRejectsUncoveredEmbedder(t *testing.T) {
	files := map[string]string{
		"model.go": "package p\ntype Base struct { ID string }\n",
		"order.go": "package p\ntype Order struct {\n\tBase\n\tTotal int\n}\n",
	}
	dir := writeGenerateSources(t, files)
	err := Generate(Options{Source: filepath.Join(dir, "model.go")})
	if err == nil || !strings.Contains(err.Error(), "Order (order.go) embeds Base") {
		t.Fatalf("expected embedder error, got %v", err)
	}

	files["order.go"] = "package p\n//go:generate reflectionless\ntype Order struct {\n\tBase\n\tTotal int\n}\n"
	dir = writeGenerateSources(t, files)
	if err := Generate(Options{Source: filepath.Join(dir, "model.go")}); err != nil {
		t.Fatalf("covered embedder: %v", err)
	}

	files["order.go"] = `package p
import "github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
type Order struct {
	Base
	Total int
}
func (*Order) MarshalDynamoDBAttributeValue() (types.AttributeValue, error) { return nil, nil }
`
	dir = writeGenerateSources(t, files)
	if err := Generate(Options{Source: filepath.Join(dir, "model.go")}); err == nil || !strings.Contains(err.Error(), "Order (order.go) embeds Base") {
		t.Fatalf("embedder with only one hand-written method should be rejected, got %v", err)
	}

	methods := "package p\nimport \"github.com/aws/aws-sdk-go-v2/service/dynamodb/types\"\n" +
		"func (*Order) MarshalDynamoDBAttributeValue() (types.AttributeValue, error) { return nil, nil }\n" +
		"func (*Order) UnmarshalDynamoDBAttributeValue(types.AttributeValue) error { return nil }\n"
	files["order.go"] = "package p\ntype Order struct {\n\tBase\n\tTotal int\n}\n"
	for _, conditional := range []map[string]string{
		{"order_methods_test.go": methods},
		{"order_methods_linux.go": methods},
		{"order_methods.go": "//go:build integration\n\n" + methods},
	} {
		for name := range conditional {
			dir = writeGenerateSources(t, map[string]string{"model.go": files["model.go"], "order.go": files["order.go"], name: conditional[name]})
			if err := Generate(Options{Source: filepath.Join(dir, "model.go")}); err == nil || !strings.Contains(err.Error(), "Order (order.go) embeds Base") {
				t.Errorf("methods only in %s should not cover Order, got %v", name, err)
			}
		}
	}
	dir = writeGenerateSources(t, map[string]string{"model.go": files["model.go"], "order.go": files["order.go"], "order_methods.go": methods})
	if err := Generate(Options{Source: filepath.Join(dir, "model.go")}); err != nil {
		t.Errorf("methods in an unconstrained file should cover Order: %v", err)
	}

	files["order.go"] = "package p\n//go:generate reflectionless -target streams\ntype Order struct {\n\tBase\n\tTotal int\n}\n"
	dir = writeGenerateSources(t, files)
	if err := Generate(Options{Source: filepath.Join(dir, "model.go")}); err == nil {
		t.Fatal("embedder covered for another target should be rejected")
	}
}

func TestGenerateRejectsGeneratedEmbedBesideForeignEmbed(t *testing.T) {
	dir := writeGenerateSources(t, map[string]string{
		"model.go": "package p\nimport \"time\"\ntype Base struct { ID string }\ntype Item struct {\n\tBase\n\ttime.Time\n}\n",
	})
	err := Generate(Options{Source: filepath.Join(dir, "model.go")})
	if err == nil || !strings.Contains(err.Error(), "Item embeds Base, which has generated dynamodb methods") {
		t.Fatalf("expected embedded generated struct error, got %v", err)
	}
}
