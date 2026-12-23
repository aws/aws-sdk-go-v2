module github.com/aws/aws-sdk-go-v2/service/internal/checksum

go 1.25

require (
	github.com/aws/aws-sdk-go-v2 v1.51.2
	github.com/aws/aws-sdk-go-v2/service/internal/presigned-url v1.14.20
	github.com/aws/smithy-go v1.32.1
)

replace github.com/aws/aws-sdk-go-v2 => ../../../

replace github.com/aws/aws-sdk-go-v2/service/internal/presigned-url => ../../../service/internal/presigned-url/
