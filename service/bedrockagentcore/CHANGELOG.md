# v1.67.1 (2026-12-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.67.0 (2026-12-29)

* **Feature**: Adds a completionCode parameter to CompleteResourceTokenAuth. Pass back the single-use code that is appended to the authorization redirect, so that completing a session requires having received that redirect rather than only knowing the session URI.
* **Dependency Update**: Update to smithy-go v1.33.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.66.1 (2026-12-28)

* **Dependency Update**: Update to smithy-go v1.33.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.66.0 (2026-12-22)

* **Feature**: Deprecates the legacy Amazon Bedrock AgentCore Registry SearchRegistryRecords operation, which reached end of support on 2026-10-30. Use AWS Agent Registry instead.
* **Dependency Update**: Update to smithy-go v1.32.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.65.1 (2026-12-17)

* **Dependency Update**: Bump minimum Go version to 1.25.
* **Dependency Update**: Update to smithy-go v1.31.2.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.65.0 (2026-12-15)

* **Feature**: Adds enableScopeDiscovery to the shared OAuth credential provider configuration. Scope discovery isn't supported for outbound authentication from a harness to a gateway.
* **Dependency Update**: Update to smithy-go v1.31.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.64.0 (2026-12-14)

* **Feature**: Add new cred caching refresh/invalidate behavior for in scope credential providers
* **Dependency Update**: Update to smithy-go v1.30.0.
* **Dependency Update**: Update to smithy-go v1.30.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.63.0 (2026-12-09)

* **Feature**: Build the legacy endpoint partition tables and region regular expressions lazily on first use instead of at package initialization, which reduces startup allocations and binary size.
* **Feature**: Reduce the size of generated schema code. This does not change client behavior or the exported API.

# v1.62.2 (2026-12-08)

* **Dependency Update**: Update to smithy-go v1.29.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.62.1 (2026-12-01)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.62.0 (2026-11-30)

* **Feature**: Amazon Bedrock AgentCore payments now supports traditional commerce. Your shopping agent or app can take buyer-approved payments through your own Payment Service Provider, with AgentCore handling credentials, buyer approval, and the audit trail.

# v1.61.2 (2026-11-27)

* **Dependency Update**: Update smithy-go to v1.28.11
* **Dependency Update**: Updated to the latest SDK module versions

# v1.61.1 (2026-11-25)

* **Dependency Update**: Update to smithy-go v1.28.10.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.61.0 (2026-11-24)

* **Feature**: Adds the optional userLocation parameter to InvokeWebSearch. Specify a two-letter ISO 3166-1 alpha-2 country code to refine web search results for that country. InvokeWebSearch also accepts search queries in languages other than English.

# v1.60.0 (2026-11-19)

* **Feature**: Adds the AWS Billing x402 payment type to ProcessPayment. Agents can purchase x402-enabled AWS Marketplace products and have the charges billed to the AWS account, without a wallet. Requests use the service-managed payment instrument ID aws.agentcorepayments.awsbilling.v1.

# v1.59.0 (2026-11-17)

* **Feature**: Adds support for continuous insights and automatic dataset generation

# v1.58.0 (2026-11-11)

* **Feature**: Support SigV4 request signing (cryptographically signed) in the Bedrock AgentCore Harness MCP connector tool.

# v1.57.1 (2026-11-10)

* **Dependency Update**: Update to smithy-go v1.28.9.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.57.0 (2026-11-09)

* **Feature**: Adds the InvokeWebSearch API, which searches the web using the AWS-managed web search and returns ranked results with a text extract from each page. Results can be filtered by domain and by publication time.

# v1.56.4 (2026-11-06)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.56.3 (2026-11-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.56.2 (2026-11-04)

* **Dependency Update**: Update to smithy-go v1.28.8.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.56.1 (2026-10-30)

* **Bug Fix**: Fix malformed JSON when serializing nil lists or maps in union members, map values, and list elements.

# v1.56.0 (2026-10-29)

* **Feature**: Adds AgentCore Runtime session endpoint support, including sessionEndpointUrl on the InvokeAgentRuntime response

# v1.55.1 (2026-10-27)

* **Dependency Update**: Update to smithy-go v1.28.7.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.55.0 (2026-10-22)

* **Feature**: Adds the dimension name to evaluation results and batch evaluation summaries. For multi-dimensional LLM-as-a-Judge evaluators, each result and summary now identifies which dimension it corresponds to.
* **Feature**: Enable schema-based (de)serialization for this service.
* **Bug Fix**: Update smithy-go to v1.28.6
* **Dependency Update**: Updated to the latest SDK module versions

# v1.54.0 (2026-10-21)

* **Feature**: Enable schema-based (de)serialization for this service.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.53.0 (2026-10-20)

* **Feature**: Enable schema-based (de)serialization for this service.

# v1.52.0 (2026-10-19)

* **Feature**: Adds the Builtin.FailureAnalysis evaluator for batch evaluations. GetBatchEvaluation now returns insightResults that group session failures into insights with root causes and suggested fixes.

# v1.51.0 (2026-10-12)

* **Feature**: AgentCore Memory now supports Long-Term Memory Time-to-Live on Batch APIs.

# v1.50.4 (2026-10-09.2)

* **Dependency Update**: Update to smithy-go v1.28.5.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.50.3 (2026-10-08)

* **Dependency Update**: Update to smithy-go v1.28.4.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.50.2 (2026-10-06)

* No change notes available for this release.

# v1.50.1 (2026-09-24)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.50.0 (2026-09-21)

* **Feature**: Amazon Bedrock AgentCore Harness now supports lifecycle hooks for invocations and tool calls, with Lambda, SNS, and EventBridge targets. This release also adds apiBase for custom OpenAI-compatible endpoints.

# v1.49.0 (2026-09-17)

* **Feature**: Batch evaluation now supports evaluating specific traces within a session. Each session can specify up to 100 trace IDs to evaluate.

# v1.48.0 (2026-09-09)

* **Feature**: Stop registering the `retry.MetricsHeader` middleware in generated clients. The `Amz-Sdk-Request` header is now set by the retry middleware itself.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.47.0 (2026-09-04)

* **Feature**: Stop registering the `spanRetryLoop` middleware in generated clients. The retry loop's tracing span is now opened by the retry middleware itself.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.46.0 (2026-09-03)

* **Feature**: Adds log group name prefix trace source selection, custom or source log group result destinations, and metrics namespace customization

# v1.45.0 (2026-09-02)

* **Feature**: Batch evaluation now supports up to 10 CloudWatch log groups per CloudWatchLogsSource

# v1.44.0 (2026-08-31.2)

* **Feature**: Stop registering the `SetCredentialSourceMiddleware` middleware in generated clients. Credential source user agent features are now set when the client's middleware stack is constructed.

# v1.43.0 (2026-08-28.2)

* **Feature**: AgentCore Memory now supports direct ingestion into long-term memory via IngestData API

# v1.42.1 (2026-08-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.42.0 (2026-08-27)

* **Feature**: Support connection read timeouts in the SDK. This is currently available on an opt-in basis by setting env `AWS_ENABLE_DEFAULT_SOCKET_TIMEOUT_2026=true`.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.41.0 (2026-08-26)

* **Feature**: Stop registering the `ComputeContentLength` middleware in generated clients. `Content-Length` is now set when the request body is set via `SetStream`.
* **Dependency Update**: Update to smithy-go v1.28.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.40.2 (2026-08-25)

* **Dependency Update**: Update to smithy-go v1.27.10.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.40.1 (2026-08-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.40.0 (2026-08-19)

* **Feature**: AgentCore Memory now supports Flexible Namespaces and Non-Conversational Payloads in CreateEvent API

# v1.39.0 (2026-08-14)

* **Feature**: Add support for the Machine Payments Protocol (MPP) and x402 upto scheme payments protocol in Amazon Bedrock AgentCore Payments. Customers can now pay for MPP-gated resources and also pay services which requires upto scheme in x402
* **Dependency Update**: Update to smithy-go v1.27.8.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.38.0 (2026-08-11)

* **Feature**: Adding online eval arn as input for recommendation API

# v1.37.1 (2026-08-10)

* **Dependency Update**: Update to smithy-go v1.27.7.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.37.0 (2026-08-06)

* **Feature**: Add support for capacity provider sessions in Amazon Bedrock AgentCore. Customers can now delete an active session running on a runtime instance launched through their capacity provider.

# v1.36.4 (2026-08-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.36.3 (2026-07-31.2)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.27.6 to fix various serde issues in HTTP binding services.

# v1.36.2 (2026-07-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.36.1 (2026-07-28)

* **Dependency Update**: Update to smithy-go v1.27.5.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.36.0 (2026-07-23)

* **Feature**: Adds support for the Bring Your Own Storage(BYOS) feature in AgentCore Browser and Code Interpreter. Enables mounting S3Files and EFS File Systems via Access points.

# v1.35.0 (2026-07-21)

* **Feature**: Add an option to clients to disable clock skew
* **Dependency Update**: Updated to the latest SDK module versions

# v1.34.0 (2026-07-20)

* **Feature**: Add W3C trace context headers (traceparent, tracestate, baggage) and X-Amzn-Trace-Id to InvokeHarness request for end-to-end observability propagation. Add toolResultMetadata to the streaming content block delta for MCP tool result meta delivery without oversized SSE frames.

# v1.33.1 (2026-07-13)

* No change notes available for this release.

# v1.33.0 (2026-07-06)

* **Feature**: Add request serialization snapshot tests.

# v1.32.2 (2026-07-01)

* **Bug Fix**: Bump smithy-go to 1.27.3, fix JSON encorder for document.Number, endpoint host label format validation and CBOR union serialization on new serde
* **Dependency Update**: Updated to the latest SDK module versions

# v1.32.1 (2026-06-29)

* No change notes available for this release.

# v1.32.0 (2026-06-22)

* **Feature**: Adds an optional extractionMode field to CreateEvent. SKIP retains the event in short-term memory but excludes it from long-term memory extraction.

# v1.31.0 (2026-06-17)

* **Feature**: AgentCore Harness service will be Generally Available at NYS 2026 with this Treb release. Harness will support invoking specific endpoints via the qualifier parameter, AWS Skills for pre-built agent capabilities, and improved validation for skill git source URLs.

# v1.30.0 (2026-06-12)

* **Feature**: Added tagging and CMK support across optimization, an explanation field in recommendation output, and an insights feature to identify failure patterns, extract user intents, and summarize execution behavior

# v1.29.0 (2026-06-09)

* **Feature**: Add RetryableConflictException (HTTP 409) to InvokeAgentRuntimeCommand and GetAgentCard to prevent orphaned VMs during concurrent session access. The SDK automatically retries this exception with backoff. Enforcement is not yet active and will be enabled in a future service update.

# v1.28.6 (2026-06-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.28.5 (2026-06-05.2)

* **Bug Fix**: Undo the initial wave of schema-serde releases due to several customer-reported regressions.

# v1.28.4 (2026-06-04)

* **Dependency Update**: Update to smithy-go v1.27.1 to fix several union-related deserialization bugs in schema-serde-enabled services.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.28.3 (2026-06-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.28.2 (2026-06-02)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.28.1 (2026-05-29)

* **Dependency Update**: Update to smithy-go v1.26.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.28.0 (2026-05-28)

* **Feature**: Added Harness support for LiteLLM model configuration for third-party model providers. Added S3 and Git skill source types. Added Responses API format for OpenAI and Bedrock models. Added runtimeUserId and runtimeClientError to InvokeHarness.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.27.0 (2026-05-26)

* **Feature**: Adding new BDD representation of endpoint ruleset

# v1.26.0 (2026-05-19)

* **Feature**: Add RetryableConflictException (HTTP 409) to InvokeAgentRuntime and StopRuntimeSession to prevent orphaned VMs during concurrent session access. The SDK automatically retries this exception with backoff. Enforcement is not yet active and will be enabled in a future service update.

# v1.25.0 (2026-05-07)

* **Feature**: Launching AgentCore payments - a capability that provides secure, instant microtransaction payments for AI agents to access paid APIs, MCP servers, and content. It handles payment processing for x402 protocol, payment limits, and 3P wallet integrations with Coinbase CDP and Stripe (Privy).

# v1.24.0 (2026-04-30)

* **Feature**: AgentCore Identity now supports on-behalf-of token exchange OAuth2. AgentCore Memory now supports metadata for LongTerm Memory Records.

# v1.23.0 (2026-04-29)

* **Feature**: Adds batch evaluation for running evaluators against multiple agent sessions with server-side orchestration, AI-powered recommendations for optimizing system prompts and tool descriptions, and AB testing with controlled traffic splitting and statistical significance reporting
* **Dependency Update**: Update to smithy-go v1.25.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.22.0 (2026-04-22)

* **Feature**: Adds support for Amazon Bedrock AgentCore Harness data plane APIs, enabling customers to invoke managed agent loops and execute commands on live agent sessions with streaming responses.

# v1.21.1 (2026-04-17)

* **Dependency Update**: Bump smithy-go to 1.25.0 to support endpointBdd trait
* **Dependency Update**: Updated to the latest SDK module versions

# v1.21.0 (2026-04-16)

* **Feature**: Introducing NamespacePath in AgentCore Memory to support hierarchical prefix based memory record retrieval.

# v1.20.0 (2026-04-09)

* **Feature**: Introducing support for SearchRegistryRecords API on AgentCoreRegistry

# v1.19.0 (2026-04-07)

* **Feature**: This release includes support for 1) InvokeBrowser API, enabling OS-level control of AgentCore Browser Tool sessions through mouse actions, keyboard input, and screenshots. 2) Added documentation noting that empty sessions are automatically deleted after one day in the ListSessions API.

# v1.18.0 (2026-04-01)

* **Feature**: Added the ability to filter out empty sessions when listing sessions. Customers can now retrieve only sessions that still contain events, eliminating the need to check each session individually. No changes required for existing integrations.

# v1.17.0 (2026-03-30)

* **Feature**: Adds Ground Truth support for AgentCore Evaluations (Evaluate)

# v1.16.0 (2026-03-27)

* **Feature**: Adding AgentCore Code Interpreter Node.js Runtime Support with an optional runtime field

# v1.15.2 (2026-03-26)

* **Bug Fix**: Fix a bug where a recorded clock skew could persist on the client even if the client and server clock ended up realigning.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.15.1 (2026-03-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.15.0 (2026-03-19)

* **Feature**: This release includes SDK support for the following new features on AgentCore Built In Tools.  1. Enterprise Policies for AgentCore Browser Tool. 2. Root CA Configuration Support for AgentCore Browser Tool and Code Interpreter. 3. API changes to AgentCore Browser Profile APIs

# v1.14.0 (2026-03-16)

* **Feature**: Provide support to perform deterministic operations on agent runtime through shell command executions via the new InvokeAgentRuntimeCommand API

# v1.13.3 (2026-03-13)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.13.2 (2026-03-03)

* **Dependency Update**: Bump minimum Go version to 1.24
* **Dependency Update**: Updated to the latest SDK module versions

# v1.13.1 (2026-02-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.13.0 (2026-02-10.2)

* **Feature**: Added AgentCore browser proxy configuration support, allowing routing of browser traffic through HTTP and HTTPS proxy servers with authentication and bypass rules.

# v1.12.0 (2026-02-05)

* **Feature**: Support Browser profile persistence (cookies and local storage) across sessions for AgentCore Browser.

# v1.11.0 (2026-01-21)

* **Feature**: Supports custom browser extensions for AgentCore Browser and increased message payloads up to 100KB per message in an Event for AgentCore Memory

# v1.10.2 (2026-01-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.1 (2025-12-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.0 (2025-12-02)

* **Feature**: Support for AgentCore Evaluations and Episodic memory strategy for AgentCore Memory.
* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.24.0. Notably this version of the library reduces the allocation footprint of the middleware system. We observe a ~10% reduction in allocations per SDK call with this change.

# v1.9.1 (2025-11-25)

* **Bug Fix**: Add error check for endpoint param binding during auth scheme resolution to fix panic reported in #3234

# v1.9.0 (2025-11-20)

* **Feature**: Bedrock AgentCore Memory release for redriving memory extraction jobs (StartMemoryExtractionJob and ListMemoryExtractionJob)

# v1.8.5 (2025-11-19.2)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.8.4 (2025-11-12)

* **Bug Fix**: Further reduce allocation overhead when the metrics system isn't in-use.
* **Bug Fix**: Reduce allocation overhead when the client doesn't have any HTTP interceptors configured.
* **Bug Fix**: Remove blank trace spans towards the beginning of the request that added no additional information. This conveys a slight reduction in overall allocations.

# v1.8.3 (2025-11-11)

* **Bug Fix**: Return validation error if input region is not a valid host label.

# v1.8.2 (2025-11-04)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.23.2 which should convey some passive reduction of overall allocations, especially when not using the metrics system.

# v1.8.1 (2025-10-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.8.0 (2025-10-23)

* **Feature**: Fixing the service documentation name
* **Dependency Update**: Updated to the latest SDK module versions

# v1.7.1 (2025-10-16)

* **Dependency Update**: Bump minimum Go version to 1.23.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.7.0 (2025-10-13)

* **Feature**: Updated InvokeAgentRuntime API to accept account id optionally and added CompleteResourceTokenAuth API.

# v1.6.0 (2025-10-10)

* **Feature**: Bedrock AgentCore release for Runtime, and Memory.

# v1.5.0 (2025-10-06)

* **Feature**: Add support for batch memory management, agent card retrieval and session termination

# v1.4.5 (2025-09-26)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.4.4 (2025-09-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.4.3 (2025-09-10)

* No change notes available for this release.

# v1.4.2 (2025-09-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.4.1 (2025-08-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.4.0 (2025-08-27)

* **Feature**: Remove incorrect endpoint tests
* **Dependency Update**: Update to smithy-go v1.23.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.3.2 (2025-08-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.3.1 (2025-08-20)

* **Bug Fix**: Remove unused deserialization code.

# v1.3.0 (2025-08-11)

* **Feature**: Add support for configuring per-service Options via callback on global config.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.2.0 (2025-08-04)

* **Feature**: Remove superfluous field from API
* **Feature**: Support configurable auth scheme preferences in service clients via AWS_AUTH_SCHEME_PREFERENCE in the environment, auth_scheme_preference in the config file, and through in-code settings on LoadDefaultConfig and client constructor methods.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.1.1 (2025-07-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.1.0 (2025-07-28)

* **Feature**: Add support for HTTP interceptors.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.1 (2025-07-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0 (2025-07-16.2)

* **Release**: New AWS service client module
* **Feature**: Initial release of Amazon Bedrock AgentCore SDK including Runtime, Built-In Tools, Memory, Gateway and Identity.

