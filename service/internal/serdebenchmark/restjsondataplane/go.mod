module github.com/aws/aws-sdk-go-v2/service/internal/serdebenchmark/restjsondataplane

go 1.25

require (
	github.com/aws/aws-sdk-go-v2 v1.51.0
	github.com/aws/aws-sdk-go-v2/internal/configsources v1.5.18
	github.com/aws/aws-sdk-go-v2/internal/endpoints/v2 v2.8.18
	github.com/aws/aws-sdk-go-v2/service/internal/checksum v1.11.19
	github.com/aws/smithy-go v1.31.1
)

require github.com/aws/aws-sdk-go-v2/service/internal/presigned-url v1.14.18 // indirect

replace github.com/aws/aws-sdk-go-v2 => ../../../../

replace github.com/aws/aws-sdk-go-v2/internal/configsources => ../../../../internal/configsources/

replace github.com/aws/aws-sdk-go-v2/internal/endpoints/v2 => ../../../../internal/endpoints/v2/

replace github.com/aws/aws-sdk-go-v2/service/internal/checksum => ../../../../service/internal/checksum/

replace github.com/aws/aws-sdk-go-v2/service/internal/presigned-url => ../../../../service/internal/presigned-url/
