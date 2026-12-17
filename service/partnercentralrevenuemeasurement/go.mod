module github.com/aws/aws-sdk-go-v2/service/partnercentralrevenuemeasurement

go 1.25

require (
	github.com/aws/aws-sdk-go-v2 v1.51.0
	github.com/aws/aws-sdk-go-v2/internal/configsources v1.5.18
	github.com/aws/aws-sdk-go-v2/internal/endpoints/v2 v2.8.18
	github.com/aws/aws-sdk-go-v2/internal/v4a v1.5.18
	github.com/aws/smithy-go v1.31.1
)

replace github.com/aws/aws-sdk-go-v2 => ../../

replace github.com/aws/aws-sdk-go-v2/internal/configsources => ../../internal/configsources/

replace github.com/aws/aws-sdk-go-v2/internal/endpoints/v2 => ../../internal/endpoints/v2/

replace github.com/aws/aws-sdk-go-v2/internal/v4a => ../../internal/v4a/
