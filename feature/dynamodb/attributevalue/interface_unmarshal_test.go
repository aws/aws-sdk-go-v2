package attributevalue

import (
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

type testShape interface{ Area() float64 }

type testSquare struct{ Side float64 }

func (s *testSquare) Area() float64 { return s.Side * s.Side }

func TestUnmarshalNilNonEmptyInterfaceReturnsError(t *testing.T) {
	cases := map[string]types.AttributeValue{
		"M":    &types.AttributeValueMemberM{Value: map[string]types.AttributeValue{"Side": &types.AttributeValueMemberN{Value: "2"}}},
		"L":    &types.AttributeValueMemberL{Value: []types.AttributeValue{&types.AttributeValueMemberN{Value: "1"}}},
		"S":    &types.AttributeValueMemberS{Value: "x"},
		"N":    &types.AttributeValueMemberN{Value: "1"},
		"BOOL": &types.AttributeValueMemberBOOL{Value: true},
		"B":    &types.AttributeValueMemberB{Value: []byte("x")},
		"SS":   &types.AttributeValueMemberSS{Value: []string{"x"}},
		"NS":   &types.AttributeValueMemberNS{Value: []string{"1"}},
		"BS":   &types.AttributeValueMemberBS{Value: [][]byte{[]byte("x")}},
	}

	for name, av := range cases {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("Unmarshal panicked: %v", r)
				}
			}()

			var out testShape
			err := Unmarshal(av, &out)
			var typeErr *UnmarshalTypeError
			if !errors.As(err, &typeErr) {
				t.Fatalf("got err %v (%T), want *UnmarshalTypeError", err, err)
			}
			if typeErr.Value != name {
				t.Errorf("UnmarshalTypeError.Value = %q, want %q", typeErr.Value, name)
			}
			if out != nil {
				t.Errorf("out = %#v, want nil", out)
			}

			type item struct {
				ID    string
				Shape testShape
			}
			var it item
			err = UnmarshalMap(map[string]types.AttributeValue{
				"ID":    &types.AttributeValueMemberS{Value: "1"},
				"Shape": av,
			}, &it)
			if !errors.As(err, &typeErr) {
				t.Fatalf("UnmarshalMap: got err %v (%T), want *UnmarshalTypeError", err, err)
			}
		})
	}
}

func TestUnmarshalNonNilNonEmptyInterface(t *testing.T) {
	var out testShape = &testSquare{}
	err := UnmarshalMap(map[string]types.AttributeValue{
		"Side": &types.AttributeValueMemberN{Value: "3"},
	}, &out)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := out.Area(); got != 9 {
		t.Errorf("Area() = %v, want 9", got)
	}
}

func TestUnmarshalNilEmptyInterfaceStillDecodes(t *testing.T) {
	var out interface{}
	if err := Unmarshal(&types.AttributeValueMemberS{Value: "x"}, &out); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out != "x" {
		t.Errorf("out = %#v, want x", out)
	}
}
