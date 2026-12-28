$version: "2"

namespace com.amazonaws.sdk.benchmark

use aws.protocols#awsQuery
use aws.api#service
use aws.auth#sigv4
use smithy.rules#endpointRuleSet

@title("AWS Query Data Plane")
@sigv4(name: "example")
@awsQuery
@xmlNamespace(uri: "https://awsquerydataplane.amazonaws.com")
@service(sdkId: "QueryDataPlane")
@endpointRuleSet({
  "version": "1.0",
  "parameters": {
    "Region": {
      "builtIn": "AWS::Region",
      "required": false,
      "documentation": "The AWS region used to dispatch the request. Unused.",
      "type": "String"
    },
    "Endpoint": {
      "builtIn": "SDK::Endpoint",
      "required": false,
      "documentation": "Override the endpoint used to send this request. Unused.",
      "type": "String"
    }
  },
  "rules": [
    {
      "conditions": [],
      "endpoint": {
        "url": "https://example.com"
      },
      "type": "endpoint"
    }
  ]
})
service AwsQueryDataPlane {
    version: "1999-12-31"
    operations: [Healthcheck]
    resources: [DynamoDBItem, CloudWatchMetric]
}
