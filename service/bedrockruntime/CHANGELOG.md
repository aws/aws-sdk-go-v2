# v1.66.6 (2026-12-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.66.5 (2026-12-29)

* **Dependency Update**: Update to smithy-go v1.33.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.66.4 (2026-12-28)

* **Dependency Update**: Update to smithy-go v1.33.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.66.3 (2026-12-22)

* **Dependency Update**: Update to smithy-go v1.32.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.66.2 (2026-12-17)

* **Dependency Update**: Bump minimum Go version to 1.25.
* **Dependency Update**: Update to smithy-go v1.31.2.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.66.1 (2026-12-15)

* **Dependency Update**: Update to smithy-go v1.31.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.66.0 (2026-12-14)

* **Feature**: Add new cred caching refresh/invalidate behavior for in scope credential providers
* **Dependency Update**: Update to smithy-go v1.30.0.
* **Dependency Update**: Update to smithy-go v1.30.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.65.0 (2026-12-09)

* **Feature**: Build the legacy endpoint partition tables and region regular expressions lazily on first use instead of at package initialization, which reduces startup allocations and binary size.
* **Feature**: Reduce the size of generated schema code. This does not change client behavior or the exported API.

# v1.64.4 (2026-12-08)

* **Dependency Update**: Update to smithy-go v1.29.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.64.3 (2026-12-01)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.64.2 (2026-11-27)

* **Dependency Update**: Update smithy-go to v1.28.11
* **Dependency Update**: Updated to the latest SDK module versions

# v1.64.1 (2026-11-25)

* **Dependency Update**: Update to smithy-go v1.28.10.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.64.0 (2026-11-20)

* **Feature**: Amazon Bedrock Runtime adds an optional projectIdentifier parameter to InvokeModel, InvokeModelWithResponseStream, Converse, and ConverseStream, allowing requests to specify a project by ID or ARN.

# v1.63.13 (2026-11-10)

* **Dependency Update**: Update to smithy-go v1.28.9.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.63.12 (2026-11-06)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.63.11 (2026-11-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.63.10 (2026-11-04)

* **Dependency Update**: Update to smithy-go v1.28.8.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.63.9 (2026-10-30)

* **Bug Fix**: Fix malformed JSON when serializing nil lists or maps in union members, map values, and list elements.

# v1.63.8 (2026-10-27)

* **Dependency Update**: Update to smithy-go v1.28.7.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.63.7 (2026-10-22)

* **Bug Fix**: Update smithy-go to v1.28.6
* **Dependency Update**: Updated to the latest SDK module versions

# v1.63.6 (2026-10-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.63.5 (2026-10-19)

* **Bug Fix**: Allow lists with null values to deserialize into its zero value instead of failing

# v1.63.4 (2026-10-09.2)

* **Dependency Update**: Update to smithy-go v1.28.5.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.63.3 (2026-10-08)

* **Dependency Update**: Update to smithy-go v1.28.4.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.63.2 (2026-10-06)

* No change notes available for this release.

# v1.63.1 (2026-09-24)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.63.0 (2026-09-15)

* **Feature**: Enable schema-based (de)serialization for this service.

# v1.62.0 (2026-09-09)

* **Feature**: Stop registering the `retry.MetricsHeader` middleware in generated clients. The `Amz-Sdk-Request` header is now set by the retry middleware itself.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.61.0 (2026-09-04)

* **Feature**: Stop registering the `spanRetryLoop` middleware in generated clients. The retry loop's tracing span is now opened by the retry middleware itself.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.60.0 (2026-08-31.2)

* **Feature**: Stop registering the `SetCredentialSourceMiddleware` middleware in generated clients. Credential source user agent features are now set when the client's middleware stack is constructed.

# v1.59.1 (2026-08-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.59.0 (2026-08-27)

* **Feature**: Support connection read timeouts in the SDK. This is currently available on an opt-in basis by setting env `AWS_ENABLE_DEFAULT_SOCKET_TIMEOUT_2026=true`.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.58.0 (2026-08-26)

* **Feature**: Stop registering the `ComputeContentLength` middleware in generated clients. `Content-Length` is now set when the request body is set via `SetStream`.
* **Dependency Update**: Update to smithy-go v1.28.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.57.5 (2026-08-25)

* **Dependency Update**: Update to smithy-go v1.27.10.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.57.4 (2026-08-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.57.3 (2026-08-14)

* **Dependency Update**: Update to smithy-go v1.27.8.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.57.2 (2026-08-10)

* **Dependency Update**: Update to smithy-go v1.27.7.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.57.1 (2026-08-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.57.0 (2026-07-31.2)

* **Feature**: Added support for mid-conversation tool changes in the Amazon Bedrock Converse and ConverseStream APIs
* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.27.6 to fix various serde issues in HTTP binding services.

# v1.56.2 (2026-07-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.56.1 (2026-07-28)

* **Dependency Update**: Update to smithy-go v1.27.5.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.56.0 (2026-07-21)

* **Feature**: Add an option to clients to disable clock skew
* **Dependency Update**: Updated to the latest SDK module versions

# v1.55.1 (2026-07-13)

* No change notes available for this release.

# v1.55.0 (2026-07-06)

* **Feature**: Add request serialization snapshot tests.

# v1.54.2 (2026-07-01)

* **Bug Fix**: Bump smithy-go to 1.27.3, fix JSON encorder for document.Number, endpoint host label format validation and CBOR union serialization on new serde
* **Dependency Update**: Updated to the latest SDK module versions

# v1.54.1 (2026-06-29)

* No change notes available for this release.

# v1.54.0 (2026-06-15)

* **Feature**: InvokeGuardrailChecks API evaluates prompts and responses against safety checks (content filters, prompt attacks, sensitive info) without creating guardrail resources. It's a detect-only API, returning numeric scores so you can build adaptive logic as per your application.

# v1.53.5 (2026-06-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.53.4 (2026-06-04)

* **Dependency Update**: Update to smithy-go v1.27.1 to fix several union-related deserialization bugs in schema-serde-enabled services.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.53.3 (2026-06-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.53.2 (2026-06-02)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.53.1 (2026-05-29)

* **Dependency Update**: Update to smithy-go v1.26.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.53.0 (2026-05-28)

* **Feature**: Support system role in message
* **Dependency Update**: Updated to the latest SDK module versions

# v1.52.0 (2026-05-21)

* **Feature**: Adding new BDD representation of endpoint ruleset

# v1.51.0 (2026-05-20)

* **Feature**: Supporting Request Metadata for Invoke Model and Invoke Model with Response Stream

# v1.50.6 (2026-04-29)

* **Dependency Update**: Update to smithy-go v1.25.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.50.5 (2026-04-17)

* **Dependency Update**: Bump smithy-go to 1.25.0 to support endpointBdd trait
* **Dependency Update**: Updated to the latest SDK module versions

# v1.50.4 (2026-03-26)

* **Bug Fix**: Fix a bug where a recorded clock skew could persist on the client even if the client and server clock ended up realigning.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.50.3 (2026-03-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.50.2 (2026-03-13)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.50.1 (2026-03-03)

* **Dependency Update**: Bump minimum Go version to 1.24
* **Dependency Update**: Updated to the latest SDK module versions

# v1.50.0 (2026-02-23)

* **Feature**: Support bedrockruntime#InvokeModelWithBidirectionalStream by changing event stream code generation
* **Dependency Update**: Updated to the latest SDK module versions

# v1.49.0 (2026-02-04)

* **Feature**: Added support for structured outputs to Converse and ConverseStream APIs.

# v1.48.0 (2026-01-20)

* **Feature**: Added support for extended prompt caching with one hour TTL.

# v1.47.2 (2026-01-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.47.1 (2025-12-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.47.0 (2025-12-02)

* **Feature**: Adds support for Audio Blocks and Streaming Image Output plus new Stop Reasons of malformed_model_output and malformed_tool_use.
* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.24.0. Notably this version of the library reduces the allocation footprint of the middleware system. We observe a ~10% reduction in allocations per SDK call with this change.

# v1.46.0 (2025-11-26)

* **Feature**: Bedrock Runtime Reserved Service Support

# v1.45.1 (2025-11-25)

* **Bug Fix**: Add error check for endpoint param binding during auth scheme resolution to fix panic reported in #3234

# v1.45.0 (2025-11-21)

* **Feature**: Add support to automatically enforce safeguards across accounts within an AWS Organization.

# v1.44.1 (2025-11-19.2)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.44.0 (2025-11-19)

* **Feature**: This release includes support for Search Results.

# v1.43.0 (2025-11-18)

* **Feature**: Amazon Bedrock Runtime Service Tier Support Launch

# v1.42.4 (2025-11-12)

* **Bug Fix**: Further reduce allocation overhead when the metrics system isn't in-use.
* **Bug Fix**: Reduce allocation overhead when the client doesn't have any HTTP interceptors configured.
* **Bug Fix**: Remove blank trace spans towards the beginning of the request that added no additional information. This conveys a slight reduction in overall allocations.

# v1.42.3 (2025-11-11)

* **Bug Fix**: Return validation error if input region is not a valid host label.

# v1.42.2 (2025-11-04)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.23.2 which should convey some passive reduction of overall allocations, especially when not using the metrics system.

# v1.42.1 (2025-10-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.42.0 (2025-10-29)

* **Feature**: Add support for system tool and web citation response.

# v1.41.2 (2025-10-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.41.1 (2025-10-16)

* **Dependency Update**: Bump minimum Go version to 1.23.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.41.0 (2025-09-29)

* **Feature**: New stop reason for Converse and ConverseStream

# v1.40.3 (2025-09-26)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.40.2 (2025-09-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.40.1 (2025-09-10)

* No change notes available for this release.

# v1.40.0 (2025-09-08)

* **Feature**: Emit user-agent business metrics for use of env-based bearer tokens.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.39.0 (2025-08-29)

* **Feature**: Fixed stop sequence limit for converse API.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.38.0 (2025-08-28)

* **Feature**: Remove incorrect endpoint tests

# v1.37.2 (2025-08-27)

* **Bug Fix**: Ensure document.Interface values with maps serialize keys in a stable order. This should improve prompt cache hit rates with various inputs.
* **Dependency Update**: Update to smithy-go v1.23.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.37.1 (2025-08-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.37.0 (2025-08-20)

* **Feature**: Launch CountTokens API to allow token counting
* **Bug Fix**: Remove unused deserialization code.

# v1.36.0 (2025-08-11)

* **Feature**: Add support for configuring per-service Options via callback on global config.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.35.0 (2025-08-07)

* **Feature**: Support configurable bearer token through the environment via AWS_BEARER_TOKEN_BEDROCK.

# v1.34.0 (2025-08-05)

* **Feature**: This release adds support for Automated Reasoning checks output models for the Amazon Bedrock Guardrails ApplyGuardrail API.

# v1.33.0 (2025-08-04)

* **Feature**: Support configurable auth scheme preferences in service clients via AWS_AUTH_SCHEME_PREFERENCE in the environment, auth_scheme_preference in the config file, and through in-code settings on LoadDefaultConfig and client constructor methods.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.32.1 (2025-07-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.32.0 (2025-07-28)

* **Feature**: Add support for HTTP interceptors.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.31.1 (2025-07-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.31.0 (2025-06-30)

* **Feature**: Add API Key and document citations support for Bedrock Runtime APIs

# v1.30.2 (2025-06-17)

* **Dependency Update**: Update to smithy-go v1.22.4.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.30.1 (2025-06-10)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.30.0 (2025-04-25)

* **Feature**: You can now reference images and documents stored in Amazon S3 when using InvokeModel and Converse APIs with Amazon Nova Lite and Nova Pro. This enables direct integration of S3-stored multimedia assets in your model requests without manual downloading or base64 encoding.

# v1.29.0 (2025-04-07)

* **Feature**: New options for how to handle harmful content detected by Amazon Bedrock Guardrails.

# v1.28.1 (2025-04-03)

* No change notes available for this release.

# v1.28.0 (2025-03-31)

* **Feature**: Add Prompt Caching support to Converse and ConverseStream APIs

# v1.27.0 (2025-03-28)

* **Feature**: Launching Multi-modality Content Filter for Amazon Bedrock Guardrails.

# v1.26.1 (2025-03-04.2)

* **Bug Fix**: Add assurance test for operation order.

# v1.26.0 (2025-02-27)

* **Feature**: Track credential providers via User-Agent Feature ids
* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.0 (2025-02-24)

* **Feature**: This release adds Reasoning Content support to Converse and ConverseStream APIs

# v1.24.6 (2025-02-18)

* **Bug Fix**: Bump go version to 1.22
* **Dependency Update**: Updated to the latest SDK module versions

# v1.24.5 (2025-02-14)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.24.4 (2025-02-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.24.3 (2025-01-31)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.24.2 (2025-01-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.24.1 (2025-01-24)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.22.2.

# v1.24.0 (2025-01-17)

* **Feature**: Allow hyphens in tool name for Converse and ConverseStream APIs
* **Bug Fix**: Fix bug where credentials weren't refreshed during retry loop.

# v1.23.3 (2025-01-15)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.23.2 (2025-01-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.23.1 (2024-12-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.23.0 (2024-12-04)

* **Feature**: Added support for Intelligent Prompt Router in Invoke, InvokeStream, Converse and ConverseStream. Add support for Bedrock Guardrails image content filter. New Bedrock Marketplace feature enabling a wider range of bedrock compatible models with self-hosted capability.

# v1.22.0 (2024-12-03.2)

* **Feature**: Added support for Async Invoke Operations Start, List and Get. Support for invocation logs with `requestMetadata` field in Converse, ConverseStream, Invoke and InvokeStream. Video content blocks in Converse/ConverseStream accept raw bytes or S3 URI.

# v1.21.0 (2024-12-03)

* **Feature**: Add an API parameter that allows customers to set performance configuration for invoking a model.

# v1.20.2 (2024-12-02)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.20.1 (2024-11-18)

* **Dependency Update**: Update to smithy-go v1.22.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.20.0 (2024-11-07)

* **Feature**: Add Prompt management support to Bedrock runtime APIs: Converse, ConverseStream, InvokeModel, InvokeModelWithStreamingResponse
* **Bug Fix**: Adds case-insensitive handling of error message fields in service responses

# v1.19.4 (2024-11-06)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.19.3 (2024-10-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.19.2 (2024-10-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.19.1 (2024-10-07)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.19.0 (2024-10-04)

* **Feature**: Add support for HTTP client metrics.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.1 (2024-10-03)

* No change notes available for this release.

# v1.18.0 (2024-10-02)

* **Feature**: Added new fields to Amazon Bedrock Guardrails trace

# v1.17.3 (2024-09-27)

* No change notes available for this release.

# v1.17.2 (2024-09-25)

* No change notes available for this release.

# v1.17.1 (2024-09-23)

* No change notes available for this release.

# v1.17.0 (2024-09-20)

* **Feature**: Add tracing and metrics support to service clients.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.16.3 (2024-09-17)

* **Bug Fix**: **BREAKFIX**: Only generate AccountIDEndpointMode config for services that use it. This is a compiler break, but removes no actual functionality, as no services currently use the account ID in endpoint resolution.

# v1.16.2 (2024-09-04)

* No change notes available for this release.

# v1.16.1 (2024-09-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.16.0 (2024-08-29)

* **Feature**: Add support for imported-model in invokeModel and InvokeModelWithResponseStream.

# v1.15.1 (2024-08-15)

* **Dependency Update**: Bump minimum Go version to 1.21.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.15.0 (2024-07-25)

* **Feature**: Provides ServiceUnavailableException error message

# v1.14.0 (2024-07-10.2)

* **Feature**: Add support for contextual grounding check and ApplyGuardrail API for Guardrails for Amazon Bedrock.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.13.0 (2024-07-10)

* **Feature**: Add support for contextual grounding check and ApplyGuardrail API for Guardrails for Amazon Bedrock.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.12.1 (2024-06-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.12.0 (2024-06-26)

* **Feature**: Support list-of-string endpoint parameter.

# v1.11.0 (2024-06-20)

* **Feature**: This release adds document support to Converse and ConverseStream APIs

# v1.10.1 (2024-06-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.0 (2024-06-18)

* **Feature**: This release adds support for using Guardrails with the Converse and ConverseStream APIs.
* **Feature**: Track usage of various AWS SDK features in user-agent string.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.9.3 (2024-06-17)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.9.2 (2024-06-07)

* **Bug Fix**: Add clock skew correction on all service clients
* **Dependency Update**: Updated to the latest SDK module versions

# v1.9.1 (2024-06-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.9.0 (2024-05-30)

* **Feature**: This release adds Converse and ConverseStream APIs to Bedrock Runtime

# v1.8.4 (2024-05-23)

* No change notes available for this release.

# v1.8.3 (2024-05-16)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.8.2 (2024-05-15)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.8.1 (2024-05-08)

* **Bug Fix**: GoDoc improvement

# v1.8.0 (2024-04-23)

* **Feature**: This release introduces Guardrails for Amazon Bedrock.

# v1.7.4 (2024-03-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.7.3 (2024-03-18)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.7.2 (2024-03-07)

* **Bug Fix**: Remove dependency on go-cmp.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.7.1 (2024-02-23)

* **Bug Fix**: Move all common, SDK-side middleware stack ops into the service client module to prevent cross-module compatibility issues in the future.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.7.0 (2024-02-22)

* **Feature**: Add middleware stack snapshot tests.

# v1.6.2 (2024-02-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.1 (2024-02-20)

* **Bug Fix**: When sourcing values for a service's `EndpointParameters`, the lack of a configured region (i.e. `options.Region == ""`) will now translate to a `nil` value for `EndpointParameters.Region` instead of a pointer to the empty string `""`. This will result in a much more explicit error when calling an operation instead of an obscure hostname lookup failure.

# v1.6.0 (2024-02-13)

* **Feature**: Bump minimum Go version to 1.20 per our language support policy.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.5.6 (2024-01-04)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.5.5 (2023-12-08)

* **Bug Fix**: Reinstate presence of default Retryer in functional options, but still respect max attempts set therein.

# v1.5.4 (2023-12-07)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.5.3 (2023-12-06)

* **Bug Fix**: Restore pre-refactor auth behavior where all operations could technically be performed anonymously.

# v1.5.2 (2023-12-01)

* **Bug Fix**: Correct wrapping of errors in authentication workflow.
* **Bug Fix**: Correctly recognize cache-wrapped instances of AnonymousCredentials at client construction.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.5.1 (2023-11-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.5.0 (2023-11-29)

* **Feature**: Expose Options() accessor on service clients.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.4.0 (2023-11-28.2)

* **Feature**: This release adds support for minor versions/aliases for invoke model identifier.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.3.4 (2023-11-28)

* **Bug Fix**: Respect setting RetryMaxAttempts in functional options at client construction.

# v1.3.3 (2023-11-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.3.2 (2023-11-15)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.3.1 (2023-11-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.3.0 (2023-11-01)

* **Feature**: Adds support for configured endpoints via environment variables and the AWS shared configuration file.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.2.0 (2023-10-31)

* **Feature**: **BREAKING CHANGE**: Bump minimum go version to 1.19 per the revised [go version support policy](https://aws.amazon.com/blogs/developer/aws-sdk-for-go-aligns-with-go-release-policy-on-supported-runtimes/).
* **Dependency Update**: Updated to the latest SDK module versions

# v1.1.2 (2023-10-12)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.1.1 (2023-10-06)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.1.0 (2023-10-02)

* **Feature**: Add model timeout exception for InvokeModelWithResponseStream API and update validator for invoke model identifier.

# v1.0.0 (2023-09-28)

* **Release**: New AWS service client module
* **Feature**: Run Inference: Added support to run the inference on models.  Includes set of APIs for running inference in streaming and non-streaming mode.

