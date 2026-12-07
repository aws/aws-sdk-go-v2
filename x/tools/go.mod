module github.com/aws/aws-sdk-go-v2/x/tools

go 1.24

require (
	github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue v1.21.26
	github.com/aws/aws-sdk-go-v2/feature/dynamodbstreams/attributevalue v1.20.26
	github.com/aws/aws-sdk-go-v2/service/dynamodb v1.74.4
	github.com/aws/aws-sdk-go-v2/service/dynamodbstreams v1.48.3
)

require github.com/aws/smithy-go v1.28.11 // indirect

replace github.com/aws/aws-sdk-go-v2 => ../../

replace github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue => ../../feature/dynamodb/attributevalue/

replace github.com/aws/aws-sdk-go-v2/feature/dynamodbstreams/attributevalue => ../../feature/dynamodbstreams/attributevalue/

replace github.com/aws/aws-sdk-go-v2/internal/configsources => ../../internal/configsources/

replace github.com/aws/aws-sdk-go-v2/internal/endpoints/v2 => ../../internal/endpoints/v2/

replace github.com/aws/aws-sdk-go-v2/service/dynamodb => ../../service/dynamodb/

replace github.com/aws/aws-sdk-go-v2/service/dynamodbstreams => ../../service/dynamodbstreams/

replace github.com/aws/aws-sdk-go-v2/service/internal/accept-encoding => ../../service/internal/accept-encoding/

replace github.com/aws/aws-sdk-go-v2/service/internal/endpoint-discovery => ../../service/internal/endpoint-discovery/
