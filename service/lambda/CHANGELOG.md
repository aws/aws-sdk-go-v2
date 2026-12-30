# v1.122.5 (2026-12-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.122.4 (2026-12-29)

* **Dependency Update**: Update to smithy-go v1.33.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.122.3 (2026-12-28)

* **Dependency Update**: Update to smithy-go v1.33.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.122.2 (2026-12-22)

* **Dependency Update**: Update to smithy-go v1.32.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.122.1 (2026-12-17)

* **Dependency Update**: Bump minimum Go version to 1.25.
* **Dependency Update**: Update to smithy-go v1.31.2.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.122.0 (2026-12-16)

* **Feature**: AWS Lambda durable functions now supports stopping durable executions in bulk. The new StopDurableExecutionsByFunction API starts a background job that you can track with GetDurableExecutionJob and ListDurableExecutionJobs and cancel with CancelDurableExecutionJob.

# v1.121.1 (2026-12-15)

* **Dependency Update**: Update to smithy-go v1.31.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.121.0 (2026-12-14)

* **Feature**: Add new cred caching refresh/invalidate behavior for in scope credential providers
* **Dependency Update**: Update to smithy-go v1.30.0.
* **Dependency Update**: Update to smithy-go v1.30.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.120.1 (2026-12-10)

* No change notes available for this release.

# v1.120.0 (2026-12-09)

* **Feature**: Adds the CreateLayer, GetLayer, UpdateLayer, and DeleteLayer APIs to manage Lambda layers as resources. You can tag layers and use tags for attribute-based access control (ABAC) on layers and layer versions. ListLayers now supports filtering by layer state.
* **Feature**: Build the legacy endpoint partition tables and region regular expressions lazily on first use instead of at package initialization, which reduces startup allocations and binary size.
* **Feature**: Reduce the size of generated schema code. This does not change client behavior or the exported API.

# v1.119.0 (2026-12-08)

* **Feature**: Added ResourceConflictException to the RemovePermission API error list, returned when concurrent policy updates conflict. Added InvalidParameterValueException to the GetAccountSettings API error list, returned when a request is malformed.
* **Dependency Update**: Update to smithy-go v1.29.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.118.3 (2026-12-01)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.118.2 (2026-11-27)

* **Dependency Update**: Update smithy-go to v1.28.11
* **Dependency Update**: Updated to the latest SDK module versions

# v1.118.1 (2026-11-25)

* **Dependency Update**: Update to smithy-go v1.28.10.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.118.0 (2026-11-19)

* **Feature**: Increase function timeout limit to 30 minutes for Lambda Event Functions.

# v1.117.0 (2026-11-17)

* **Feature**: AWS Lambda durable functions now supports pausing, resuming, and deleting durable executions with the new PauseDurableExecution, ResumeDurableExecution, and DeleteDurableExecution APIs.

# v1.116.0 (2026-11-16)

* **Feature**: Adds support for GPU instances on Lambda Managed Instances in the CreateFunction and UpdateFunctionConfiguration APIs. Lambda Event Functions on Lambda Managed Instances can now set the accelerator memory using the new AcceleratorConfig parameter and run on capacity providers with GPU instances.

# v1.115.0 (2026-11-13)

* **Feature**: Adds support for customer-managed runtimes in the CreateFunction and UpdateFunctionConfiguration APIs. Functions can now use a customer-managed runtime and receive its updates automatically, or pin to a specific runtime version using the existing runtime controls.

# v1.114.4 (2026-11-10)

* **Dependency Update**: Update to smithy-go v1.28.9.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.114.3 (2026-11-06)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.114.2 (2026-11-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.114.1 (2026-11-04)

* **Dependency Update**: Update to smithy-go v1.28.8.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.114.0 (2026-10-30)

* **Feature**: Adds ConsumptionMode to SelfManagedKafkaEventSourceConfig, letting Lambda event source mappings consume self-managed Apache Kafka topics as a queue. Set ConsumptionMode to Queue when creating an event source mapping.
* **Bug Fix**: Fix malformed JSON when serializing nil lists or maps in union members, map values, and list elements.

# v1.113.4 (2026-10-27)

* **Dependency Update**: Update to smithy-go v1.28.7.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.113.3 (2026-10-22)

* **Bug Fix**: Update smithy-go to v1.28.6
* **Documentation**: AWS Lambda durable functions now supports payloads up to 1 MB for checkpoints, callback completion, and error details.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.113.2 (2026-10-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.113.1 (2026-10-19)

* **Bug Fix**: Allow lists with null values to deserialize into its zero value instead of failing

# v1.113.0 (2026-10-14)

* **Feature**: AWS Lambda now supports an optional X-Ray trace header for chained invocations in durable executions, enabling child invocations to be linked to the initiating span.

# v1.112.2 (2026-10-12)

* **Documentation**: Doc updates to reposition Lambda Functions as Lambda Event Functions

# v1.112.1 (2026-10-09.2)

* **Dependency Update**: Update to smithy-go v1.28.5.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.112.0 (2026-10-08)

* **Feature**: AWS Lambda now supports OAuth 2.0 (OAUTHBEARER), IAM, and IAM with OAUTHBEARER authentication for self-managed Apache Kafka event source mappings, including optional OAuth scope, audience, logical cluster, and identity pool parameters. OAuth 2.0 is also available for Confluent Schema Registry.
* **Feature**: Enable schema-based (de)serialization for this service.
* **Dependency Update**: Update to smithy-go v1.28.4.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.111.0 (2026-10-06)

* **Feature**: Enable schema-based (de)serialization for this service.

# v1.110.0 (2026-09-24)

* **Feature**: Enable schema-based (de)serialization for this service.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.109.0 (2026-09-21)

* **Feature**: Enable schema-based (de)serialization for this service.

# v1.108.0 (2026-09-09)

* **Feature**: Stop registering the `retry.MetricsHeader` middleware in generated clients. The `Amz-Sdk-Request` header is now set by the retry middleware itself.
* **Feature**: Updates documentation for lambda function timeout.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.107.0 (2026-09-04)

* **Feature**: Stop registering the `spanRetryLoop` middleware in generated clients. The retry loop's tracing span is now opened by the retry middleware itself.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.106.0 (2026-09-01)

* **Feature**: AWS Lambda now provides configurable control over S3 direct access, allowing you to explicitly enable or disable how functions stream file reads directly from S3 buckets. This gives you flexibility to tune data access behavior based on your workload requirements, independent of memory size.

# v1.105.0 (2026-08-31.2)

* **Feature**: Stop registering the `SetCredentialSourceMiddleware` middleware in generated clients. Credential source user agent features are now set when the client's middleware stack is constructed.

# v1.104.1 (2026-08-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.104.0 (2026-08-27)

* **Feature**: Support connection read timeouts in the SDK. This is currently available on an opt-in basis by setting env `AWS_ENABLE_DEFAULT_SOCKET_TIMEOUT_2026=true`.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.103.0 (2026-08-26)

* **Feature**: Stop registering the `ComputeContentLength` middleware in generated clients. `Content-Length` is now set when the request body is set via `SetStream`.
* **Dependency Update**: Update to smithy-go v1.28.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.102.1 (2026-08-25)

* **Dependency Update**: Update to smithy-go v1.27.10.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.102.0 (2026-08-20)

* **Feature**: Adds support for full JSON resource-based policies, enabling customers to create, retrieve, update, and delete function resource policies as complete JSON documents.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.101.4 (2026-08-14)

* **Dependency Update**: Update to smithy-go v1.27.8.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.101.3 (2026-08-10)

* **Dependency Update**: Update to smithy-go v1.27.7.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.101.2 (2026-08-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.101.1 (2026-07-31.2)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.27.6 to fix various serde issues in HTTP binding services.

# v1.101.0 (2026-07-30)

* **Feature**: Add Python3.15 (python3.15) and NodeJs 26 (nodejs26.x) support to AWS Lambda

# v1.100.2 (2026-07-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.100.1 (2026-07-28)

* **Dependency Update**: Update to smithy-go v1.27.5.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.100.0 (2026-07-21)

* **Feature**: Add an option to clients to disable clock skew
* **Dependency Update**: Updated to the latest SDK module versions

# v1.99.0 (2026-07-14)

* **Feature**: AWS Lambda now returns a new DependencyError value in StateReasonCode and LastUpdateStatusReasonCode to provide more actionable information when a function reaches a failed state due to an error from an upstream dependency or service.

# v1.98.0 (2026-07-13)

* **Feature**: Add Java 8, 11 and 17 on AL2023 (java8.al2023, java11.al2023, java17.al2023) support to AWS Lambda.

# v1.97.0 (2026-07-10)

* **Feature**: Added TelemetryConfig support for Managed Instances Capacity Provider, enabling customers to configure system log level and custom log group for managed instance logging.

# v1.96.0 (2026-07-07)

* **Feature**: AWS Lambda Durable Functions now supports customer managed KMS keys. This allows customers to configure a KMS key in Durable Config to have all their durable execution data encrypted.

# v1.95.0 (2026-07-06)

* **Feature**: Add request serialization snapshot tests.

# v1.94.1 (2026-07-01)

* **Bug Fix**: Bump smithy-go to 1.27.3, fix JSON encorder for document.Number, endpoint host label format validation and CBOR union serialization on new serde
* **Dependency Update**: Updated to the latest SDK module versions

# v1.94.0 (2026-06-29)

* **Feature**: Lambda now supports self-managed S3 buckets for Lambda code storage giving you the option for Lambda to reference a copy of your source code from your own S3 buckets. This allows you to maintain a single copy of your source code and manage your own code storage limits.

# v1.93.0 (2026-06-18)

* **Feature**: Converging and fixing existing documentation gaps in Lambda SDK

# v1.92.3 (2026-06-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.92.2 (2026-06-04)

* **Dependency Update**: Update to smithy-go v1.27.1 to fix several union-related deserialization bugs in schema-serde-enabled services.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.92.1 (2026-06-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.92.0 (2026-06-02)

* **Feature**: Adds configuration for tag propagation to Lambda-managed resources.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.91.0 (2026-06-01)

* **Feature**: Adding new BDD representation of endpoint ruleset

# v1.90.3 (2026-05-29)

* **Dependency Update**: Update to smithy-go v1.26.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.90.2 (2026-05-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.90.1 (2026-04-29)

* **Dependency Update**: Update to smithy-go v1.25.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.90.0 (2026-04-22)

* **Feature**: Add Ruby 4.0 (ruby4.0) support to AWS Lambda.

# v1.89.1 (2026-04-17)

* **Dependency Update**: Bump smithy-go to 1.25.0 to support endpointBdd trait
* **Dependency Update**: Updated to the latest SDK module versions

# v1.89.0 (2026-04-07)

* **Feature**: Launching Lambda integration with S3 Files as a new file system configuration.

# v1.88.5 (2026-03-26)

* **Bug Fix**: Fix a bug where a recorded clock skew could persist on the client even if the client and server clock ended up realigning.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.88.4 (2026-03-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.88.3 (2026-03-13)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.88.2 (2026-03-03)

* **Dependency Update**: Bump minimum Go version to 1.24
* **Dependency Update**: Updated to the latest SDK module versions

# v1.88.1 (2026-02-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.88.0 (2026-01-28)

* **Feature**: We are launching ESM Metrics and logging for Kafka ESM to allow customers to monitor Kafka event processing using CloudWatch Metrics and Logs.

# v1.87.1 (2026-01-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.87.0 (2025-12-11)

* **Feature**: Add Dotnet 10 (dotnet10) support to AWS Lambda.

# v1.86.2 (2025-12-09)

* No change notes available for this release.

# v1.86.1 (2025-12-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.86.0 (2025-12-04)

* **Feature**: Add DisallowedByVpcEncryptionControl to the LastUpdateStatusReasonCode and StateReasonCode enums to represent failures caused by VPC Encryption Controls.

# v1.85.0 (2025-12-02)

* **Feature**: Launching Lambda durable functions - a new feature to build reliable multi-step applications and AI workflows natively within the Lambda developer experience.
* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.24.0. Notably this version of the library reduces the allocation footprint of the middleware system. We observe a ~10% reduction in allocations per SDK call with this change.

# v1.84.0 (2025-12-01)

* **Feature**: Launching Lambda Managed Instances - a new feature to run Lambda on EC2.

# v1.83.1 (2025-11-25)

* **Bug Fix**: Add error check for endpoint param binding during auth scheme resolution to fix panic reported in #3234

# v1.83.0 (2025-11-21)

* **Feature**: Launching Enhanced Error Handling and ESM Grouping capabilities for Kafka ESMs

# v1.82.1 (2025-11-19.2)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.82.0 (2025-11-19)

* **Feature**: Added support for creating and invoking Tenant Isolated functions in AWS Lambda APIs.

# v1.81.3 (2025-11-12)

* **Bug Fix**: Further reduce allocation overhead when the metrics system isn't in-use.
* **Bug Fix**: Reduce allocation overhead when the client doesn't have any HTTP interceptors configured.
* **Bug Fix**: Remove blank trace spans towards the beginning of the request that added no additional information. This conveys a slight reduction in overall allocations.

# v1.81.2 (2025-11-11)

* **Bug Fix**: Return validation error if input region is not a valid host label.

# v1.81.1 (2025-11-04)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.23.2 which should convey some passive reduction of overall allocations, especially when not using the metrics system.

# v1.81.0 (2025-10-31)

* **Feature**: Add Python3.14 (python3.14) and Java 25 (java25) support to AWS Lambda

# v1.80.1 (2025-10-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.80.0 (2025-10-28)

* **Feature**: Added SerializedRequestEntityTooLargeException to Lambda Invoke API

# v1.79.0 (2025-10-23)

* **Feature**: Add NodeJs 24 (nodejs24.x) support to AWS Lambda.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.78.2 (2025-10-22)

* No change notes available for this release.

# v1.78.1 (2025-10-16)

* **Dependency Update**: Bump minimum Go version to 1.23.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.78.0 (2025-10-10)

* **Feature**: Add InvokedViaFunctionUrl context key to limit invocations to only FURL invokes.

# v1.77.6 (2025-09-26)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.77.5 (2025-09-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.77.4 (2025-09-10)

* No change notes available for this release.

# v1.77.3 (2025-09-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.77.2 (2025-08-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.77.1 (2025-08-27)

* **Dependency Update**: Update to smithy-go v1.23.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.77.0 (2025-08-25)

* **Feature**: Remove incorrect endpoint tests

# v1.76.2 (2025-08-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.76.1 (2025-08-20)

* **Bug Fix**: Remove unused deserialization code.

# v1.76.0 (2025-08-11)

* **Feature**: Add support for configuring per-service Options via callback on global config.
* **Documentation**: Doc-only update for Lambda that updates the maximum payload size for response streaming invocations to 200 MB.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.75.0 (2025-08-04)

* **Feature**: Support configurable auth scheme preferences in service clients via AWS_AUTH_SCHEME_PREFERENCE in the environment, auth_scheme_preference in the config file, and through in-code settings on LoadDefaultConfig and client constructor methods.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.74.1 (2025-07-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.74.0 (2025-07-28)

* **Feature**: Add support for HTTP interceptors.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.73.0 (2025-07-22)

* **Feature**: This release migrated the model to Smithy keeping all features unchanged.

# v1.72.1 (2025-07-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.72.0 (2025-06-19)

* **Feature**: Support Schema Registry feature for Kafka Event Source Mapping. Customers can now configure a Schema Registry to enable schema validation and filtering for Avro, Protobuf, and JSON-formatted events in Lambda for Kafka Event Source.

# v1.71.5 (2025-06-17)

* **Dependency Update**: Update to smithy-go v1.22.4.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.71.4 (2025-06-10)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.71.3 (2025-06-06)

* No change notes available for this release.

# v1.71.2 (2025-04-10)

* No change notes available for this release.

# v1.71.1 (2025-04-03)

* No change notes available for this release.

# v1.71.0 (2025-03-19)

* **Feature**: Add Ruby 3.4 (ruby3.4) support to AWS Lambda.

# v1.70.1 (2025-03-04.2)

* **Bug Fix**: Add assurance test for operation order.

# v1.70.0 (2025-02-27)

* **Feature**: Track credential providers via User-Agent Feature ids
* **Dependency Update**: Updated to the latest SDK module versions

# v1.69.14 (2025-02-18)

* **Bug Fix**: Bump go version to 1.22
* **Dependency Update**: Updated to the latest SDK module versions

# v1.69.13 (2025-02-14)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.69.12 (2025-02-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.69.11 (2025-02-04)

* No change notes available for this release.

# v1.69.10 (2025-01-31)

* **Dependency Update**: Switch to code-generated waiter matchers, removing the dependency on go-jmespath.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.69.9 (2025-01-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.69.8 (2025-01-24)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.22.2.

# v1.69.7 (2025-01-17)

* **Bug Fix**: Fix bug where credentials weren't refreshed during retry loop.

# v1.69.6 (2025-01-15)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.69.5 (2025-01-14)

* **Bug Fix**: Fix issue where waiters were not failing on unmatched errors as they should. This may have breaking behavioral changes for users in fringe cases. See [this announcement](https://github.com/aws/aws-sdk-go-v2/discussions/2954) for more information.

# v1.69.4 (2025-01-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.69.3 (2025-01-08)

* No change notes available for this release.

# v1.69.2 (2024-12-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.69.1 (2024-12-02)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.69.0 (2024-11-22)

* **Feature**: Add ProvisionedPollerConfig to Lambda event-source-mapping API.

# v1.68.0 (2024-11-21)

* **Feature**: Adds support for metrics for event source mappings for AWS Lambda

# v1.67.0 (2024-11-20)

* **Feature**: Add Node 22.x (node22.x) support to AWS Lambda

# v1.66.1 (2024-11-18)

* **Dependency Update**: Update to smithy-go v1.22.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.66.0 (2024-11-11)

* **Feature**: Add Python 3.13 (python3.13) support to AWS Lambda

# v1.65.0 (2024-11-08)

* **Feature**: This release adds support for using AWS KMS customer managed keys to encrypt AWS Lambda .zip deployment packages.

# v1.64.3 (2024-11-07)

* **Bug Fix**: Adds case-insensitive handling of error message fields in service responses

# v1.64.2 (2024-11-06)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.64.1 (2024-10-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.64.0 (2024-10-25)

* **Feature**: Add TagsError field in Lambda GetFunctionResponse. The TagsError field contains details related to errors retrieving tags.

# v1.63.2 (2024-10-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.63.1 (2024-10-07)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.63.0 (2024-10-04)

* **Feature**: Add support for HTTP client metrics.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.62.2 (2024-10-03)

* No change notes available for this release.

# v1.62.1 (2024-09-27)

* No change notes available for this release.

# v1.62.0 (2024-09-26)

* **Feature**: Reverting Lambda resource-based policy and block public access APIs.

# v1.61.2 (2024-09-25)

* No change notes available for this release.

# v1.61.1 (2024-09-23)

* No change notes available for this release.

# v1.61.0 (2024-09-20)

* **Feature**: Add tracing and metrics support to service clients.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.60.0 (2024-09-19)

* **Feature**: Tagging support for Lambda event source mapping, and code signing configuration resources.

# v1.59.0 (2024-09-17)

* **Feature**: Support for JSON resource-based policies and block public access
* **Bug Fix**: **BREAKFIX**: Only generate AccountIDEndpointMode config for services that use it. This is a compiler break, but removes no actual functionality, as no services currently use the account ID in endpoint resolution.

# v1.58.3 (2024-09-04)

* No change notes available for this release.

# v1.58.2 (2024-09-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.58.1 (2024-08-22)

* No change notes available for this release.

# v1.58.0 (2024-08-21)

* **Feature**: Release FilterCriteria encryption for Lambda EventSourceMapping,  enabling customers to encrypt their filter criteria using a customer-owned KMS key.

# v1.57.0 (2024-08-19)

* **Feature**: Release Lambda FunctionRecursiveConfig, enabling customers to turn recursive loop detection on or off on individual functions. This release adds two new APIs, GetFunctionRecursionConfig and PutFunctionRecursionConfig.

# v1.56.4 (2024-08-15)

* **Dependency Update**: Bump minimum Go version to 1.21.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.56.3 (2024-07-10.2)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.56.2 (2024-07-10)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.56.1 (2024-06-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.56.0 (2024-06-26)

* **Feature**: Support list-of-string endpoint parameter.

# v1.55.1 (2024-06-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.55.0 (2024-06-18)

* **Feature**: Track usage of various AWS SDK features in user-agent string.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.54.7 (2024-06-17)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.54.6 (2024-06-07)

* **Bug Fix**: Add clock skew correction on all service clients
* **Dependency Update**: Updated to the latest SDK module versions

# v1.54.5 (2024-06-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.54.4 (2024-05-23)

* No change notes available for this release.

# v1.54.3 (2024-05-16)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.54.2 (2024-05-15)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.54.1 (2024-05-08)

* **Bug Fix**: GoDoc improvement

# v1.54.0 (2024-04-03)

* **Feature**: Add Ruby 3.3 (ruby3.3) support to AWS Lambda

# v1.53.4 (2024-03-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.53.3 (2024-03-18)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.53.2 (2024-03-07)

* **Bug Fix**: Remove dependency on go-cmp.
* **Documentation**: Documentation updates for AWS Lambda
* **Dependency Update**: Updated to the latest SDK module versions

# v1.53.1 (2024-02-23)

* **Bug Fix**: Move all common, SDK-side middleware stack ops into the service client module to prevent cross-module compatibility issues in the future.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.53.0 (2024-02-22)

* **Feature**: Add middleware stack snapshot tests.

# v1.52.1 (2024-02-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.52.0 (2024-02-20)

* **Feature**: Add .NET 8 (dotnet8) Runtime support to AWS Lambda.
* **Bug Fix**: When sourcing values for a service's `EndpointParameters`, the lack of a configured region (i.e. `options.Region == ""`) will now translate to a `nil` value for `EndpointParameters.Region` instead of a pointer to the empty string `""`. This will result in a much more explicit error when calling an operation instead of an obscure hostname lookup failure.

# v1.51.0 (2024-02-16)

* **Feature**: Add new ClientOptions field to waiter config which allows you to extend the config for operation calls made by waiters.
* **Documentation**: Documentation-only updates for Lambda to clarify a number of existing actions and properties.

# v1.50.0 (2024-02-13)

* **Feature**: Bump minimum Go version to 1.20 per our language support policy.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.49.7 (2024-01-04)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.49.6 (2023-12-20)

* No change notes available for this release.

# v1.49.5 (2023-12-08)

* **Bug Fix**: Reinstate presence of default Retryer in functional options, but still respect max attempts set therein.

# v1.49.4 (2023-12-07)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.49.3 (2023-12-06)

* **Bug Fix**: Restore pre-refactor auth behavior where all operations could technically be performed anonymously.

# v1.49.2 (2023-12-01)

* **Bug Fix**: Correct wrapping of errors in authentication workflow.
* **Bug Fix**: Correctly recognize cache-wrapped instances of AnonymousCredentials at client construction.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.49.1 (2023-11-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.49.0 (2023-11-29)

* **Feature**: Expose Options() accessor on service clients.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.48.3 (2023-11-28.2)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.48.2 (2023-11-28)

* **Bug Fix**: Respect setting RetryMaxAttempts in functional options at client construction.

# v1.48.1 (2023-11-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.48.0 (2023-11-16)

* **Feature**: Adds support for logging configuration in Lambda Functions. Customers will have more control how their function logs are captured and to which cloud watch log group they are delivered also.

# v1.47.0 (2023-11-15)

* **Feature**: Add Java 21 (java21) support to AWS Lambda
* **Dependency Update**: Updated to the latest SDK module versions

# v1.46.0 (2023-11-14)

* **Feature**: Add Python 3.12 (python3.12) support to AWS Lambda

# v1.45.0 (2023-11-09.2)

* **Feature**: Add Custom runtime on Amazon Linux 2023 (provided.al2023) support to AWS Lambda.

# v1.44.1 (2023-11-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.44.0 (2023-11-08)

* **Feature**: Add Node 20 (nodejs20.x) support to AWS Lambda.

# v1.43.0 (2023-11-01)

* **Feature**: Adds support for configured endpoints via environment variables and the AWS shared configuration file.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.42.0 (2023-10-31)

* **Feature**: **BREAKING CHANGE**: Bump minimum go version to 1.19 per the revised [go version support policy](https://aws.amazon.com/blogs/developer/aws-sdk-for-go-aligns-with-go-release-policy-on-supported-runtimes/).
* **Dependency Update**: Updated to the latest SDK module versions

# v1.41.0 (2023-10-24)

* **Feature**: **BREAKFIX**: Correct nullability and default value representation of various input fields across a large number of services. Calling code that references one or more of the affected fields will need to update usage accordingly. See [2162](https://github.com/aws/aws-sdk-go-v2/issues/2162).

# v1.40.0 (2023-10-12)

* **Feature**: Adds support for Lambda functions to access Dual-Stack subnets over IPv6, via an opt-in flag in CreateFunction and UpdateFunctionConfiguration APIs
* **Dependency Update**: Updated to the latest SDK module versions

# v1.39.6 (2023-10-06)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.39.5 (2023-08-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.39.4 (2023-08-18)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.39.3 (2023-08-17)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.39.2 (2023-08-07)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.39.1 (2023-08-01)

* No change notes available for this release.

# v1.39.0 (2023-07-31)

* **Feature**: Adds support for smithy-modeled endpoint resolution. A new rules-based endpoint resolution will be added to the SDK which will supercede and deprecate existing endpoint resolution. Specifically, EndpointResolver will be deprecated while BaseEndpoint and EndpointResolverV2 will take its place. For more information, please see the Endpoints section in our Developer Guide.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.38.1 (2023-07-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.38.0 (2023-07-25)

* **Feature**: Add Python 3.11 (python3.11) support to AWS Lambda

# v1.37.1 (2023-07-13)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.37.0 (2023-06-28)

* **Feature**: Surface ResourceConflictException in DeleteEventSourceMapping

# v1.36.0 (2023-06-20)

* **Feature**: This release adds RecursiveInvocationException to the Invoke API and InvokeWithResponseStream API.

# v1.35.2 (2023-06-15)

* No change notes available for this release.

# v1.35.1 (2023-06-13)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.35.0 (2023-06-05)

* **Feature**: Add Ruby 3.2 (ruby3.2) Runtime support to AWS Lambda.

# v1.34.1 (2023-05-04)

* No change notes available for this release.

# v1.34.0 (2023-04-27)

* **Feature**: Add Java 17 (java17) support to AWS Lambda

# v1.33.1 (2023-04-24)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.33.0 (2023-04-17)

* **Feature**: Add Python 3.10 (python3.10) support to AWS Lambda

# v1.32.0 (2023-04-14)

* **Feature**: This release adds SnapStart related exceptions to InvokeWithResponseStream API. IAM access related documentation is also added for this API.

# v1.31.1 (2023-04-10)

* No change notes available for this release.

# v1.31.0 (2023-04-07)

* **Feature**: This release adds a new Lambda InvokeWithResponseStream API to support streaming Lambda function responses. The release also adds a new InvokeMode parameter to Function Url APIs to control whether the response will be streamed or buffered.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.30.2 (2023-03-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.30.1 (2023-03-10)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.30.0 (2023-02-27)

* **Feature**: This release adds the ability to create ESMs with Document DB change streams as event source. For more information see  https://docs.aws.amazon.com/lambda/latest/dg/with-documentdb.html.

# v1.29.4 (2023-02-22)

* **Bug Fix**: Prevent nil pointer dereference when retrieving error codes.

# v1.29.3 (2023-02-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.29.2 (2023-02-15)

* **Announcement**: When receiving an error response in restJson-based services, an incorrect error type may have been returned based on the content of the response. This has been fixed via PR #2012 tracked in issue #1910.
* **Bug Fix**: Correct error type parsing for restJson services.

# v1.29.1 (2023-02-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.29.0 (2023-01-23)

* **Feature**: Release Lambda RuntimeManagementConfig, enabling customers to better manage runtime updates to their Lambda functions. This release adds two new APIs, GetRuntimeManagementConfig and PutRuntimeManagementConfig, as well as support on existing Create/Get/Update function APIs.

# v1.28.0 (2023-01-12)

* **Feature**: Add support for MaximumConcurrency parameter for SQS event source. Customers can now limit the maximum concurrent invocations for their SQS Event Source Mapping.

# v1.27.0 (2023-01-05)

* **Feature**: Add `ErrorCodeOverride` field to all error structs (aws/smithy-go#401).

# v1.26.2 (2022-12-15)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.26.1 (2022-12-02)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.26.0 (2022-11-29)

* **Feature**: Adds support for Lambda SnapStart, which helps improve the startup performance of functions. Customers can now manage SnapStart based functions via CreateFunction and UpdateFunctionConfiguration APIs

# v1.25.1 (2022-11-22)

* No change notes available for this release.

# v1.25.0 (2022-11-17)

* **Feature**: Add Node 18 (nodejs18.x) support to AWS Lambda.

# v1.24.11 (2022-11-16)

* No change notes available for this release.

# v1.24.10 (2022-11-10)

* No change notes available for this release.

# v1.24.9 (2022-11-02)

* No change notes available for this release.

# v1.24.8 (2022-10-24)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.24.7 (2022-10-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.24.6 (2022-09-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.24.5 (2022-09-14)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.24.4 (2022-09-02)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.24.3 (2022-08-31)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.24.2 (2022-08-30)

* No change notes available for this release.

# v1.24.1 (2022-08-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.24.0 (2022-08-17)

* **Feature**: Added support for customization of Consumer Group ID for MSK and Kafka Event Source Mappings.

# v1.23.8 (2022-08-11)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.23.7 (2022-08-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.23.6 (2022-08-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.23.5 (2022-08-01)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.23.4 (2022-07-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.23.3 (2022-06-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.23.2 (2022-06-07)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.23.1 (2022-05-17)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.23.0 (2022-05-12)

* **Feature**: Lambda releases NodeJs 16 managed runtime to be available in all commercial regions.

# v1.22.1 (2022-04-25)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.22.0 (2022-04-06)

* **Feature**: This release adds new APIs for creating and managing Lambda Function URLs and adds a new FunctionUrlAuthType parameter to the AddPermission API. Customers can use Function URLs to create built-in HTTPS endpoints on their functions.

# v1.21.1 (2022-03-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.21.0 (2022-03-24)

* **Feature**: Adds support for increased ephemeral storage (/tmp) up to 10GB for Lambda functions. Customers can now provision up to 10 GB of ephemeral storage per function instance, a 20x increase over the previous limit of 512 MB.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.20.1 (2022-03-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.20.0 (2022-03-11)

* **Feature**: Adds PrincipalOrgID support to AddPermission API. Customers can use it to manage permissions to lambda functions at AWS Organizations level.

# v1.19.0 (2022-03-08)

* **Feature**: Updated `github.com/aws/smithy-go` to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.0 (2022-02-24)

* **Feature**: API client updated
* **Feature**: Adds RetryMaxAttempts and RetryMod to API client Options. This allows the API clients' default Retryer to be configured from the shared configuration files or environment variables. Adding a new Retry mode of `Adaptive`. `Adaptive` retry mode is an experimental mode, adding client rate limiting when throttles reponses are received from an API. See [retry.AdaptiveMode](https://pkg.go.dev/github.com/aws/aws-sdk-go-v2/aws/retry#AdaptiveMode) for more details, and configuration options.
* **Feature**: Updated `github.com/aws/smithy-go` to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.17.1 (2022-01-28)

* **Bug Fix**: Updates SDK API client deserialization to pre-allocate byte slice and string response payloads, [#1565](https://github.com/aws/aws-sdk-go-v2/pull/1565). Thanks to [Tyson Mote](https://github.com/tysonmote) for submitting this PR.

# v1.17.0 (2022-01-14)

* **Feature**: Updated `github.com/aws/smithy-go` to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.16.0 (2022-01-07)

* **Feature**: API client updated
* **Feature**: Updated `github.com/aws/smithy-go` to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.15.0 (2021-12-21)

* **Feature**: API Paginators now support specifying the initial starting token, and support stopping on empty string tokens.
* **Feature**: Updated to latest service endpoints

# v1.14.1 (2021-12-02)

* **Bug Fix**: Fixes a bug that prevented aws.EndpointResolverWithOptions from being used by the service client. ([#1514](https://github.com/aws/aws-sdk-go-v2/pull/1514))
* **Dependency Update**: Updated to the latest SDK module versions

# v1.14.0 (2021-11-30)

* **Feature**: API client updated

# v1.13.0 (2021-11-19)

* **Feature**: API client updated
* **Dependency Update**: Updated to the latest SDK module versions

# v1.12.0 (2021-11-12)

* **Feature**: Waiters now have a `WaitForOutput` method, which can be used to retrieve the output of the successful wait operation. Thank you to [Andrew Haines](https://github.com/haines) for contributing this feature.

# v1.11.0 (2021-11-06)

* **Feature**: The SDK now supports configuration of FIPS and DualStack endpoints using environment variables, shared configuration, or programmatically.
* **Feature**: Updated `github.com/aws/smithy-go` to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.0 (2021-10-21)

* **Feature**: API client updated
* **Feature**: Updated  to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.9.1 (2021-10-11)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.9.0 (2021-09-30)

* **Feature**: API client updated

# v1.8.1 (2021-09-17)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.8.0 (2021-08-27)

* **Feature**: Updated `github.com/aws/smithy-go` to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.7.0 (2021-08-19)

* **Feature**: API client updated
* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.0 (2021-08-04)

* **Feature**: Updated to latest API model.
* **Dependency Update**: Updated `github.com/aws/smithy-go` to latest version.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.5.0 (2021-07-15)

* **Feature**: Updated service model to latest version.
* **Dependency Update**: Updated `github.com/aws/smithy-go` to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.4.0 (2021-06-25)

* **Feature**: Updated `github.com/aws/smithy-go` to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.3.1 (2021-05-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.3.0 (2021-05-14)

* **Feature**: Constant has been added to modules to enable runtime version inspection for reporting.
* **Dependency Update**: Updated to the latest SDK module versions

