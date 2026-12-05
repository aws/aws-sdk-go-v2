package reflectionless

import (
	"strings"
	"testing"
)

func TestStreamsVariant(t *testing.T) {
	got := string(streamsVariant([]byte("types.X attributevalue.Y MarshalDynamoDBAttributeValue UnmarshalDynamoDBAttributeValue")))
	if !strings.Contains(got, "streamtypes.X") || !strings.Contains(got, "streamsattributevalue.Y") || !strings.Contains(got, "MarshalDynamoDBStreamsAttributeValue") || !strings.Contains(got, "UnmarshalDynamoDBStreamsAttributeValue") {
		t.Fatal(got)
	}
}

func TestMergeGenerated(t *testing.T) {
	if got := string(mergeGenerated([]byte("base"), []byte("add"))); got != "baseadd" {
		t.Fatal(got)
	}
	base := []byte("package p\nimport \"one\"\n\nfunc (x T) A() {}\n")
	addition := []byte("package p\nimport \"one\"\nimport \"two\"\n\nfunc (x T) B() {}\n")
	got := string(mergeGenerated(base, addition))
	if !strings.Contains(got, "import \"two\"") || !strings.Contains(got, "func (x T) B()") {
		t.Fatalf("merged: %s", got)
	}
}
