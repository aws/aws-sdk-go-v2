module github.com/aws/aws-sdk-go-v2/service/s3control

go 1.25

require (
	github.com/aws/aws-sdk-go-v2 v1.51.5
	github.com/aws/aws-sdk-go-v2/internal/configsources v1.5.23
	github.com/aws/aws-sdk-go-v2/internal/endpoints/v2 v2.8.23
	github.com/aws/aws-sdk-go-v2/service/internal/s3shared v1.21.5
	github.com/aws/smithy-go v1.33.1
)

replace github.com/aws/aws-sdk-go-v2 => ../../

replace github.com/aws/aws-sdk-go-v2/internal/configsources => ../../internal/configsources/

replace github.com/aws/aws-sdk-go-v2/internal/endpoints/v2 => ../../internal/endpoints/v2/

replace github.com/aws/aws-sdk-go-v2/service/internal/s3shared => ../../service/internal/s3shared/
