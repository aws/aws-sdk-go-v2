# v1.73.6 (2026-12-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.73.5 (2026-12-29)

* **Dependency Update**: Update to smithy-go v1.33.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.73.4 (2026-12-28)

* **Dependency Update**: Update to smithy-go v1.33.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.73.3 (2026-12-22)

* **Dependency Update**: Update to smithy-go v1.32.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.73.2 (2026-12-17)

* **Dependency Update**: Bump minimum Go version to 1.25.
* **Dependency Update**: Update to smithy-go v1.31.2.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.73.1 (2026-12-15)

* **Dependency Update**: Update to smithy-go v1.31.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.73.0 (2026-12-14)

* **Feature**: Add new cred caching refresh/invalidate behavior for in scope credential providers
* **Dependency Update**: Update to smithy-go v1.30.0.
* **Dependency Update**: Update to smithy-go v1.30.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.72.0 (2026-12-09)

* **Feature**: Build the legacy endpoint partition tables and region regular expressions lazily on first use instead of at package initialization, which reduces startup allocations and binary size.
* **Feature**: Reduce the size of generated schema code. This does not change client behavior or the exported API.

# v1.71.1 (2026-12-08)

* **Dependency Update**: Update to smithy-go v1.29.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.71.0 (2026-12-01)

* **Feature**: Adds support for identity-enhanced retrieval in Amazon Bedrock Knowledge Bases. CreateKnowledgeBase and UpdateKnowledgeBase now accept userContextModeForRetrieval and trustedIdentitySources to control which end-user identity is used for document access filtering.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.70.3 (2026-11-27)

* **Dependency Update**: Update smithy-go to v1.28.11
* **Dependency Update**: Updated to the latest SDK module versions

# v1.70.2 (2026-11-25)

* **Dependency Update**: Update to smithy-go v1.28.10.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.70.1 (2026-11-10)

* **Dependency Update**: Update to smithy-go v1.28.9.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.70.0 (2026-11-06)

* **Feature**: Add support for configuring searchability for metadata fields via UpdateKnowledgeBase request for Managed Knowledge Base. Once a field is marked as searchable it can be queried via query text and is factored into Managed Knowledge Base's ranking algorithm.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.69.5 (2026-11-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.69.4 (2026-11-04)

* **Dependency Update**: Update to smithy-go v1.28.8.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.69.3 (2026-10-30)

* **Bug Fix**: Fix malformed JSON when serializing nil lists or maps in union members, map values, and list elements.

# v1.69.2 (2026-10-27)

* **Dependency Update**: Update to smithy-go v1.28.7.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.69.1 (2026-10-22)

* **Bug Fix**: Update smithy-go to v1.28.6
* **Dependency Update**: Updated to the latest SDK module versions

# v1.69.0 (2026-10-19)

* **Feature**: Adds Retrieval Instructions for Amazon Bedrock Knowledge Bases. Create, get, update, delete, list, and version customer-authored instructions that guide how a knowledge base retrieves and answers, with content review before use.
* **Bug Fix**: Allow lists with null values to deserialize into its zero value instead of failing

# v1.68.3 (2026-10-09.2)

* **Dependency Update**: Update to smithy-go v1.28.5.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.68.2 (2026-10-08)

* **Dependency Update**: Update to smithy-go v1.28.4.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.68.1 (2026-10-06)

* No change notes available for this release.

# v1.68.0 (2026-10-01)

* **Feature**: Adds an optional textReadyAt field to ListIngestionJobs and GetIngestionJob for Managed Knowledge Bases data source sync jobs. The field denotes the timestamp at which all the documents in the scope of a sync job had their text content indexed and are available for retrieval.

# v1.67.0 (2026-09-25)

* **Feature**: Adds support for calling VPC configuration API's in Bedrock. These configurations allow the use of On Prem connectors in Bedrock Managed Knowledge bases

# v1.66.1 (2026-09-24)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.66.0 (2026-09-15)

* **Feature**: Enable schema-based (de)serialization for this service.

# v1.65.0 (2026-09-10)

* **Feature**: TwelveLabs Marengo 3.0 is now an embedding model option in Amazon Bedrock Managed Knowledge Base. Create multimodal embeddings for video, audio, and image content that capture visual scenes, speech, and video cues, not just transcribed text.

# v1.64.0 (2026-09-09)

* **Feature**: Stop registering the `retry.MetricsHeader` middleware in generated clients. The `Amz-Sdk-Request` header is now set by the retry middleware itself.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.63.0 (2026-09-04)

* **Feature**: Stop registering the `spanRetryLoop` middleware in generated clients. The retry loop's tracing span is now opened by the retry middleware itself.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.62.0 (2026-08-31.2)

* **Feature**: Stop registering the `SetCredentialSourceMiddleware` middleware in generated clients. Credential source user agent features are now set when the client's middleware stack is constructed.

# v1.61.0 (2026-08-28.2)

* **Feature**: Adds an optional syncSchedule field to CreateDataSource and UpdateDataSource for Managed Knowledge Bases data source connectors, so a data source can sync automatically on a daily, weekly, or monthly schedule.

# v1.60.1 (2026-08-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.60.0 (2026-08-27)

* **Feature**: Support connection read timeouts in the SDK. This is currently available on an opt-in basis by setting env `AWS_ENABLE_DEFAULT_SOCKET_TIMEOUT_2026=true`.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.59.0 (2026-08-26)

* **Feature**: Stop registering the `ComputeContentLength` middleware in generated clients. `Content-Length` is now set when the request body is set via `SetStream`.
* **Dependency Update**: Update to smithy-go v1.28.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.58.8 (2026-08-25)

* **Dependency Update**: Update to smithy-go v1.27.10.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.58.7 (2026-08-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.58.6 (2026-08-14)

* **Dependency Update**: Update to smithy-go v1.27.8.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.58.5 (2026-08-10)

* **Dependency Update**: Update to smithy-go v1.27.7.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.58.4 (2026-08-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.58.3 (2026-07-31.2)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.27.6 to fix various serde issues in HTTP binding services.

# v1.58.2 (2026-07-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.58.1 (2026-07-28)

* **Dependency Update**: Update to smithy-go v1.27.5.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.58.0 (2026-07-21)

* **Feature**: Add an option to clients to disable clock skew
* **Dependency Update**: Updated to the latest SDK module versions

# v1.57.1 (2026-07-13)

* No change notes available for this release.

# v1.57.0 (2026-07-06)

* **Feature**: Add request serialization snapshot tests.

# v1.56.2 (2026-07-01)

* **Bug Fix**: Bump smithy-go to 1.27.3, fix JSON encorder for document.Number, endpoint host label format validation and CBOR union serialization on new serde
* **Dependency Update**: Updated to the latest SDK module versions

# v1.56.1 (2026-06-29)

* No change notes available for this release.

# v1.56.0 (2026-06-19)

* **Feature**: Add support for metadata-only retrieval on GetFlow, GetFlowVersion, and GetPrompt APIs.

# v1.55.0 (2026-06-17)

* **Feature**: Launching Bedrock Managed Knowledge Bases. Added support for resource-based policies on Knowledge Base resources, enabling cross-account access for Managed Knowledge Bases.

# v1.54.6 (2026-06-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.54.5 (2026-06-04)

* **Dependency Update**: Update to smithy-go v1.27.1 to fix several union-related deserialization bugs in schema-serde-enabled services.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.54.4 (2026-06-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.54.3 (2026-06-02)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.54.2 (2026-05-29)

* **Dependency Update**: Update to smithy-go v1.26.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.54.1 (2026-05-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.54.0 (2026-05-21)

* **Feature**: Adding new BDD representation of endpoint ruleset

# v1.53.2 (2026-04-29)

* **Dependency Update**: Update to smithy-go v1.25.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.53.1 (2026-04-17)

* **Dependency Update**: Bump smithy-go to 1.25.0 to support endpointBdd trait
* **Dependency Update**: Updated to the latest SDK module versions

# v1.53.0 (2026-04-03)

* **Feature**: Added strict parameter to ToolSpecification to allow users to enforce strict JSON schema adherence for tool input schemas.

# v1.52.7 (2026-03-26)

* **Bug Fix**: Fix a bug where a recorded clock skew could persist on the client even if the client and server clock ended up realigning.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.52.6 (2026-03-13)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.52.5 (2026-03-03)

* **Dependency Update**: Bump minimum Go version to 1.24
* **Dependency Update**: Updated to the latest SDK module versions

# v1.52.4 (2026-02-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.52.3 (2026-01-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.52.2 (2025-12-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.52.1 (2025-12-02)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.24.0. Notably this version of the library reduces the allocation footprint of the middleware system. We observe a ~10% reduction in allocations per SDK call with this change.

# v1.52.0 (2025-12-01)

* **Feature**: Support audio and video ingestion on Bedrock Knowledge Bases.

# v1.51.5 (2025-11-25)

* **Bug Fix**: Add error check for endpoint param binding during auth scheme resolution to fix panic reported in #3234

# v1.51.4 (2025-11-19.2)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.51.3 (2025-11-12)

* **Bug Fix**: Further reduce allocation overhead when the metrics system isn't in-use.
* **Bug Fix**: Reduce allocation overhead when the client doesn't have any HTTP interceptors configured.
* **Bug Fix**: Remove blank trace spans towards the beginning of the request that added no additional information. This conveys a slight reduction in overall allocations.

# v1.51.2 (2025-11-11)

* **Bug Fix**: Return validation error if input region is not a valid host label.

# v1.51.1 (2025-11-04)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.23.2 which should convey some passive reduction of overall allocations, especially when not using the metrics system.

# v1.51.0 (2025-10-30)

* **Feature**: Update endpoint ruleset parameters casing
* **Dependency Update**: Updated to the latest SDK module versions

# v1.50.8 (2025-10-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.50.7 (2025-10-16)

* **Dependency Update**: Bump minimum Go version to 1.23.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.50.6 (2025-09-26)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.50.5 (2025-09-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.50.4 (2025-09-10)

* No change notes available for this release.

# v1.50.3 (2025-09-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.50.2 (2025-08-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.50.1 (2025-08-27)

* **Dependency Update**: Update to smithy-go v1.23.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.50.0 (2025-08-25)

* **Feature**: Remove incorrect endpoint tests

# v1.49.2 (2025-08-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.49.1 (2025-08-20)

* **Bug Fix**: Remove unused deserialization code.

# v1.49.0 (2025-08-15)

* **Feature**: This release adds support for saving Bedrock Flows while node configuration is still in progress, even if the Flow is not yet able to be invoked

# v1.48.0 (2025-08-11)

* **Feature**: Add support for configuring per-service Options via callback on global config.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.47.0 (2025-08-04)

* **Feature**: Support configurable auth scheme preferences in service clients via AWS_AUTH_SCHEME_PREFERENCE in the environment, auth_scheme_preference in the config file, and through in-code settings on LoadDefaultConfig and client constructor methods.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.46.1 (2025-07-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.46.0 (2025-07-28)

* **Feature**: Add support for HTTP interceptors.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.45.1 (2025-07-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.45.0 (2025-07-15)

* **Feature**: Add support for S3 Vectors as a vector store.

# v1.44.2 (2025-06-17)

* **Dependency Update**: Update to smithy-go v1.22.4.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.44.1 (2025-06-10)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.44.0 (2025-06-02)

* **Feature**: This release adds the Agent Lifecycle Paused State feature to Amazon Bedrock agents. By using an agent's alias, you can temporarily suspend agent operations during maintenance, updates, or other situations.

# v1.43.0 (2025-05-15)

* **Feature**: Amazon Bedrock Flows introduces DoWhile loops nodes, parallel node executions, and enhancements to knowledge base nodes.

# v1.42.0 (2025-04-30)

* **Feature**: Features:    Add inline code node to prompt flow

# v1.41.0 (2025-04-03)

* **Feature**: Added optional "customMetadataField" for Amazon Aurora knowledge bases, allowing single-column metadata. Also added optional "textIndexName" for MongoDB Atlas knowledge bases, enabling hybrid search support.

# v1.40.0 (2025-03-25)

* **Feature**: Adding support for Amazon OpenSearch Managed clusters as a vector database in Knowledge Bases for Amazon Bedrock

# v1.39.0 (2025-03-10)

* **Feature**: Add support for computer use tools

# v1.38.0 (2025-03-07)

* **Feature**: Introduces support for Neptune Analytics as a vector data store and adds Context Enrichment Configurations, enabling use cases such as GraphRAG.

# v1.37.1 (2025-03-04.2)

* **Bug Fix**: Add assurance test for operation order.

# v1.37.0 (2025-02-27)

* **Feature**: Track credential providers via User-Agent Feature ids
* **Dependency Update**: Updated to the latest SDK module versions

# v1.36.0 (2025-02-21)

* **Feature**: Introduce a new parameter which represents the user-agent header value used by the Bedrock Knowledge Base Web Connector.

# v1.35.1 (2025-02-18)

* **Bug Fix**: Bump go version to 1.22
* **Dependency Update**: Updated to the latest SDK module versions

# v1.35.0 (2025-02-12)

* **Feature**: This releases adds the additionalModelRequestFields field to the CreateAgent and UpdateAgent operations. Use additionalModelRequestFields to specify  additional inference parameters for a model beyond the base inference parameters.

# v1.34.3 (2025-02-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.34.2 (2025-01-31)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.34.1 (2025-01-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.34.0 (2025-01-27)

* **Feature**: Add support for the prompt caching feature for Bedrock Prompt Management

# v1.33.4 (2025-01-24)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.22.2.

# v1.33.3 (2025-01-17)

* **Bug Fix**: Fix bug where credentials weren't refreshed during retry loop.

# v1.33.2 (2025-01-15)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.33.1 (2025-01-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.33.0 (2024-12-20)

* **Feature**: Support for custom user agent and max web pages crawled for web connector. Support app only credentials for SharePoint connector. Increase agents memory duration limit to 365 days. Support to specify max number of session summaries to include in agent invocation context.

# v1.32.1 (2024-12-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.32.0 (2024-12-04)

* **Feature**: This release introduces the ability to generate SQL using natural language, through a new GenerateQuery API (with native integration into Knowledge Bases); ability to ingest and retrieve images through Bedrock Data Automation; and ability to create a Knowledge Base backed by Kendra GenAI Index.

# v1.31.0 (2024-12-03.2)

* **Feature**: Releasing SDK for Multi-Agent Collaboration.

# v1.30.0 (2024-12-02)

* **Feature**: This release introduces APIs to upload documents directly into a Knowledge Base
* **Dependency Update**: Updated to the latest SDK module versions

# v1.29.0 (2024-11-27)

* **Feature**: Add support for specifying embeddingDataType, either FLOAT32 or BINARY

# v1.28.0 (2024-11-26)

* **Feature**: Custom Orchestration API release for AWSBedrockAgents.

# v1.27.1 (2024-11-18)

* **Dependency Update**: Update to smithy-go v1.22.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.27.0 (2024-11-07)

* **Feature**: Add prompt support for chat template configuration and agent generative AI resource. Add support for configuring an optional guardrail in Prompt and Knowledge Base nodes in Prompt Flows. Add API to validate flow definition
* **Bug Fix**: Adds case-insensitive handling of error message fields in service responses

# v1.26.1 (2024-11-06)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.26.0 (2024-11-01)

* **Feature**: Amazon Bedrock Knowledge Bases now supports using application inference profiles to increase throughput and improve resilience.

# v1.25.1 (2024-10-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.0 (2024-10-25)

* **Feature**: Add support of new model types for Bedrock Agents, Adding inference profile support for Flows and Prompt Management, Adding new field to configure additional inference configurations for Flows and Prompt Management

# v1.24.0 (2024-10-17)

* **Feature**: Removing support for topK property in PromptModelInferenceConfiguration object, Making PromptTemplateConfiguration property as required, Limiting the maximum PromptVariant to 1

# v1.23.2 (2024-10-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.23.1 (2024-10-07)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.23.0 (2024-10-04)

* **Feature**: Add support for HTTP client metrics.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.22.1 (2024-10-03)

* No change notes available for this release.

# v1.22.0 (2024-10-01)

* **Feature**: This release adds support to stop an ongoing ingestion job using the StopIngestionJob API in Agents for Amazon Bedrock.

# v1.21.2 (2024-09-27)

* No change notes available for this release.

# v1.21.1 (2024-09-25)

* No change notes available for this release.

# v1.21.0 (2024-09-23)

* **Feature**: Amazon Bedrock Prompt Flows and Prompt Management now supports using inference profiles to increase throughput and improve resilience.

# v1.20.0 (2024-09-20)

* **Feature**: Add tracing and metrics support to service clients.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.19.1 (2024-09-17)

* **Bug Fix**: **BREAKFIX**: Only generate AccountIDEndpointMode config for services that use it. This is a compiler break, but removes no actual functionality, as no services currently use the account ID in endpoint resolution.

# v1.19.0 (2024-09-11)

* **Feature**: Amazon Bedrock Knowledge Bases now supports using inference profiles to increase throughput and improve resilience.

# v1.18.0 (2024-09-04)

* **Feature**: Add support for user metadata inside PromptVariant.

# v1.17.1 (2024-09-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.17.0 (2024-08-23)

* **Feature**: Releasing the support for Action User Confirmation.

# v1.16.1 (2024-08-15)

* **Dependency Update**: Bump minimum Go version to 1.21.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.16.0 (2024-07-10.2)

* **Feature**: Introduces new data sources and chunking strategies for Knowledge bases, advanced parsing logic using FMs, session summary generation, and code interpretation (preview) for Claude V3 Sonnet and Haiku models. Also introduces Prompt Flows (preview) to link prompts, foundational models, and resources.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.15.0 (2024-07-10)

* **Feature**: Introduces new data sources and chunking strategies for Knowledge bases, advanced parsing logic using FMs, session summary generation, and code interpretation (preview) for Claude V3 Sonnet and Haiku models. Also introduces Prompt Flows (preview) to link prompts, foundational models, and resources.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.14.1 (2024-06-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.14.0 (2024-06-26)

* **Feature**: Support list-of-string endpoint parameter.

# v1.13.1 (2024-06-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.13.0 (2024-06-18)

* **Feature**: Track usage of various AWS SDK features in user-agent string.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.12.3 (2024-06-17)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.12.2 (2024-06-07)

* **Bug Fix**: Add clock skew correction on all service clients
* **Dependency Update**: Updated to the latest SDK module versions

# v1.12.1 (2024-06-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.12.0 (2024-05-30)

* **Feature**: With this release, Knowledge bases for Bedrock adds support for Titan Text Embedding v2.

# v1.11.1 (2024-05-23)

* No change notes available for this release.

# v1.11.0 (2024-05-20)

* **Feature**: This release adds support for using Guardrails with Bedrock Agents.

# v1.10.3 (2024-05-16)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.2 (2024-05-15)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.1 (2024-05-08)

* **Bug Fix**: GoDoc improvement

# v1.10.0 (2024-05-03)

* **Feature**: This release adds support for using Provisioned Throughput with Bedrock Agents.

# v1.9.0 (2024-05-01)

* **Feature**: This release adds support for using MongoDB Atlas as a vector store when creating a knowledge base.

# v1.8.0 (2024-04-23)

* **Feature**: Introducing the ability to create multiple data sources per knowledge base, specify S3 buckets as data sources from external accounts, and exposing levers to define the deletion behavior of the underlying vector store data.

# v1.7.0 (2024-04-22)

* **Feature**: Releasing the support for simplified configuration and return of control

# v1.6.0 (2024-04-16)

* **Feature**: For Create Agent API, the agentResourceRoleArn parameter is no longer required.

# v1.5.1 (2024-03-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.5.0 (2024-03-27)

* **Feature**: This changes introduces metadata documents statistics and also updates the documentation for bedrock agent.

# v1.4.3 (2024-03-18)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.4.2 (2024-03-07)

* **Bug Fix**: Remove dependency on go-cmp.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.4.1 (2024-02-23)

* **Bug Fix**: Move all common, SDK-side middleware stack ops into the service client module to prevent cross-module compatibility issues in the future.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.4.0 (2024-02-22)

* **Feature**: Add middleware stack snapshot tests.

# v1.3.2 (2024-02-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.3.1 (2024-02-20)

* **Bug Fix**: When sourcing values for a service's `EndpointParameters`, the lack of a configured region (i.e. `options.Region == ""`) will now translate to a `nil` value for `EndpointParameters.Region` instead of a pointer to the empty string `""`. This will result in a much more explicit error when calling an operation instead of an obscure hostname lookup failure.

# v1.3.0 (2024-02-13)

* **Feature**: Bump minimum Go version to 1.20 per our language support policy.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.2.1 (2024-01-04)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.2.0 (2023-12-21)

* **Feature**: This release introduces Amazon Aurora as a vector store on Knowledge Bases for Amazon Bedrock

# v1.1.5 (2023-12-08)

* **Bug Fix**: Reinstate presence of default Retryer in functional options, but still respect max attempts set therein.

# v1.1.4 (2023-12-07)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.1.3 (2023-12-06)

* **Bug Fix**: Restore pre-refactor auth behavior where all operations could technically be performed anonymously.

# v1.1.2 (2023-12-01)

* **Bug Fix**: Correct wrapping of errors in authentication workflow.
* **Bug Fix**: Correctly recognize cache-wrapped instances of AnonymousCredentials at client construction.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.1.1 (2023-11-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.1.0 (2023-11-29)

* **Feature**: Expose Options() accessor on service clients.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0 (2023-11-28.2)

* **Release**: New AWS service client module
* **Feature**: This release introduces Agents for Amazon Bedrock
* **Dependency Update**: Updated to the latest SDK module versions

