module github.com/aws/aws-sdk-go-v2/service/bedrockagentruntime

go 1.25

require (
	github.com/aws/aws-sdk-go-v2 v1.51.2
	github.com/aws/aws-sdk-go-v2/aws/protocol/eventstream v1.8.2
	github.com/aws/aws-sdk-go-v2/internal/configsources v1.5.20
	github.com/aws/aws-sdk-go-v2/internal/endpoints/v2 v2.8.20
	github.com/aws/smithy-go v1.32.0
)

replace github.com/aws/aws-sdk-go-v2 => ../../

replace github.com/aws/aws-sdk-go-v2/aws/protocol/eventstream => ../../aws/protocol/eventstream/

replace github.com/aws/aws-sdk-go-v2/internal/configsources => ../../internal/configsources/

replace github.com/aws/aws-sdk-go-v2/internal/endpoints/v2 => ../../internal/endpoints/v2/
