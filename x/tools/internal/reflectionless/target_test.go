package reflectionless

import (
	"strings"
	"testing"
)

func TestTargetConfig(t *testing.T) {
	for name, want := range map[string]generationTarget{
		"dynamodb": {name: "dynamodb", typesQualifier: "types", attributeValueQualifier: "attributevalue", typesImportPath: "github.com/aws/aws-sdk-go-v2/service/dynamodb/types", attributeValueImportPath: "github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue", marshalMethod: "MarshalDynamoDBAttributeValue", unmarshalMethod: "UnmarshalDynamoDBAttributeValue"},
		"streams":  {name: "streams", typesQualifier: "streamtypes", attributeValueQualifier: "streamsattributevalue", typesImportPath: "github.com/aws/aws-sdk-go-v2/service/dynamodbstreams/types", attributeValueImportPath: "github.com/aws/aws-sdk-go-v2/feature/dynamodbstreams/attributevalue", marshalMethod: "MarshalDynamoDBStreamsAttributeValue", unmarshalMethod: "UnmarshalDynamoDBStreamsAttributeValue"},
	} {
		if got := targetConfig(name); got != want {
			t.Errorf("targetConfig(%q) = %#v, want %#v", name, got, want)
		}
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
