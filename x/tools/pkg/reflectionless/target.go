package reflectionless

import (
	"bytes"
	"strings"
)

func streamsVariant(source []byte) []byte {
	replacements := [][2]string{
		{"UnmarshalDynamoDBAttributeValue", "UnmarshalDynamoDBStreamsAttributeValue"},
		{"MarshalDynamoDBAttributeValue", "MarshalDynamoDBStreamsAttributeValue"},
		{"types.", "streamtypes."},
		{"attributevalue.", "streamsattributevalue."},
		{"\"github.com/aws/aws-sdk-go-v2/service/dynamodb/types\"", "streamtypes \"github.com/aws/aws-sdk-go-v2/service/dynamodbstreams/types\""},
		{"\"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue\"", "streamsattributevalue \"github.com/aws/aws-sdk-go-v2/feature/dynamodbstreams/attributevalue\""},
	}
	for _, pair := range replacements {
		source = bytes.ReplaceAll(source, []byte(pair[0]), []byte(pair[1]))
	}
	return source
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
