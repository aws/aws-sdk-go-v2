package reflectionless

import (
	"bytes"
	"strings"
)

type generationTarget struct {
	name                           string
	typesQualifier                 string
	attributeValueQualifier        string
	typesImportPath                string
	attributeValueImportPath       string
	marshalMethod, unmarshalMethod string
}

func targetConfig(target string) generationTarget {
	if target == "streams" {
		return generationTarget{
			name: "streams", typesQualifier: "streamtypes",
			attributeValueQualifier:  "streamsattributevalue",
			typesImportPath:          "github.com/aws/aws-sdk-go-v2/service/dynamodbstreams/types",
			attributeValueImportPath: "github.com/aws/aws-sdk-go-v2/feature/dynamodbstreams/attributevalue",
			marshalMethod:            "MarshalDynamoDBStreamsAttributeValue", unmarshalMethod: "UnmarshalDynamoDBStreamsAttributeValue",
		}
	}
	return generationTarget{
		name: "dynamodb", typesQualifier: "types", attributeValueQualifier: "attributevalue",
		typesImportPath:          "github.com/aws/aws-sdk-go-v2/service/dynamodb/types",
		attributeValueImportPath: "github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue",
		marshalMethod:            "MarshalDynamoDBAttributeValue", unmarshalMethod: "UnmarshalDynamoDBAttributeValue",
	}
}

func mergeGenerated(base, addition []byte) []byte {
	baseFunc := bytes.Index(base, []byte("\nfunc ("))
	addFunc := bytes.Index(addition, []byte("\nfunc ("))
	if baseFunc < 0 || addFunc < 0 {
		return append(base, addition...)
	}
	importBlock := addition[bytes.Index(addition, []byte("\nimport "))+1 : addFunc+1]
	methods := addition[addFunc+1:]
	var unique bytes.Buffer
	for _, line := range strings.Split(string(importBlock), "\n") {
		if strings.TrimSpace(line) == "" || bytes.Contains(base, []byte(line)) {
			continue
		}
		unique.WriteString(line)
		unique.WriteByte('\n')
	}
	base = append(base[:baseFunc+1], append(unique.Bytes(), base[baseFunc+1:]...)...)
	return append(append(base, '\n'), methods...)
}
