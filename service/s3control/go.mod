module github.com/aws/aws-sdk-go-v2/service/s3control

go 1.24

require (
	github.com/aws/aws-sdk-go-v2 v1.49.0
	github.com/aws/aws-sdk-go-v2/internal/configsources v1.5.15
	github.com/aws/aws-sdk-go-v2/internal/endpoints/v2 v2.8.15
	github.com/aws/aws-sdk-go-v2/service/internal/s3shared v1.20.15
	github.com/aws/smithy-go v1.28.11
)

replace github.com/aws/aws-sdk-go-v2 => ../../

replace github.com/aws/aws-sdk-go-v2/internal/configsources => ../../internal/configsources/

replace github.com/aws/aws-sdk-go-v2/internal/endpoints/v2 => ../../internal/endpoints/v2/

replace github.com/aws/aws-sdk-go-v2/service/internal/s3shared => ../../service/internal/s3shared/
