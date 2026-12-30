package attributevalue_test

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/feature/dynamodbstreams/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodbstreams/types"
)

func caseS(v string) types.AttributeValue {
	return &types.AttributeValueMemberS{Value: v}
}

// Attributes whose names differ only by case must not make struct decoding
// depend on map iteration order: the exact-case attribute wins, and with no
// exact-case attribute the lexicographically last name wins.
func TestUnmarshalMapCaseCollidingAttributes(t *testing.T) {
	type Item struct {
		Name string
	}

	cases := map[string]struct {
		item map[string]types.AttributeValue
		want string
	}{
		"exact beats lower": {
			item: map[string]types.AttributeValue{"Name": caseS("exact"), "name": caseS("lower")},
			want: "exact",
		},
		"exact beats upper": {
			item: map[string]types.AttributeValue{"Name": caseS("exact"), "NAME": caseS("upper")},
			want: "exact",
		},
		"exact beats both folds": {
			item: map[string]types.AttributeValue{"Name": caseS("exact"), "name": caseS("lower"), "NAME": caseS("upper")},
			want: "exact",
		},
		"no exact is deterministic": {
			item: map[string]types.AttributeValue{"NAME": caseS("upper"), "name": caseS("lower")},
			want: "lower",
		},
		"single fold still decodes": {
			item: map[string]types.AttributeValue{"nAmE": caseS("fold")},
			want: "fold",
		},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			for i := 0; i < 200; i++ {
				var out Item
				if err := attributevalue.UnmarshalMap(c.item, &out); err != nil {
					t.Fatalf("UnmarshalMap: %v", err)
				}
				if out.Name != c.want {
					t.Fatalf("iteration %d: got %q, want %q", i, out.Name, c.want)
				}
			}
		})
	}
}

// The exact match is against the field's attribute name, including a
// dynamodbav tag name, not the Go field name.
func TestUnmarshalMapCaseCollidingAttributesTagged(t *testing.T) {
	type Item struct {
		FullName string `dynamodbav:"name"`
	}

	item := map[string]types.AttributeValue{
		"name": caseS("tag-exact"),
		"Name": caseS("fold"),
	}
	for i := 0; i < 200; i++ {
		var out Item
		if err := attributevalue.UnmarshalMap(item, &out); err != nil {
			t.Fatalf("UnmarshalMap: %v", err)
		}
		if out.FullName != "tag-exact" {
			t.Fatalf("iteration %d: got %q, want %q", i, out.FullName, "tag-exact")
		}
	}
}

// A shadowed case-insensitive attribute is not decoded at all, so its type
// cannot fail decoding of the exact attribute.
func TestUnmarshalMapCaseShadowedAttributeNotDecoded(t *testing.T) {
	type Item struct {
		Name string
	}

	item := map[string]types.AttributeValue{
		"Name": caseS("exact"),
		"name": &types.AttributeValueMemberN{Value: "42"},
	}
	var out Item
	if err := attributevalue.UnmarshalMap(item, &out); err != nil {
		t.Fatalf("UnmarshalMap: %v", err)
	}
	if out.Name != "exact" {
		t.Fatalf("got %q, want %q", out.Name, "exact")
	}
}

// The rule applies at every nesting level, including structs inside lists.
func TestUnmarshalMapCaseCollidingAttributesNested(t *testing.T) {
	type Inner struct {
		Name string
	}
	type Outer struct {
		Inner Inner
		Items []Inner
	}

	inner := map[string]types.AttributeValue{
		"Name": caseS("exact"),
		"name": caseS("lower"),
	}
	item := map[string]types.AttributeValue{
		"Inner": &types.AttributeValueMemberM{Value: inner},
		"Items": &types.AttributeValueMemberL{Value: []types.AttributeValue{
			&types.AttributeValueMemberM{Value: inner},
		}},
	}
	for i := 0; i < 200; i++ {
		var out Outer
		if err := attributevalue.UnmarshalMap(item, &out); err != nil {
			t.Fatalf("UnmarshalMap: %v", err)
		}
		if out.Inner.Name != "exact" || len(out.Items) != 1 || out.Items[0].Name != "exact" {
			t.Fatalf("iteration %d: got %+v", i, out)
		}
	}
}
