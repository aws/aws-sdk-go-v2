module github.com/aws/aws-sdk-go-v2/service/dynamodb

go 1.25

require (
	github.com/aws/aws-sdk-go-v2 v1.51.0
	github.com/aws/aws-sdk-go-v2/internal/configsources v1.5.18
	github.com/aws/aws-sdk-go-v2/internal/endpoints/v2 v2.8.18
	github.com/aws/aws-sdk-go-v2/service/internal/accept-encoding v1.13.30
	github.com/aws/aws-sdk-go-v2/service/internal/endpoint-discovery v1.13.18
	github.com/aws/smithy-go v1.31.0
)

replace github.com/aws/aws-sdk-go-v2 => ../../

replace github.com/aws/aws-sdk-go-v2/internal/configsources => ../../internal/configsources/

replace github.com/aws/aws-sdk-go-v2/internal/endpoints/v2 => ../../internal/endpoints/v2/

replace github.com/aws/aws-sdk-go-v2/service/internal/accept-encoding => ../../service/internal/accept-encoding/

replace github.com/aws/aws-sdk-go-v2/service/internal/endpoint-discovery => ../../service/internal/endpoint-discovery/
