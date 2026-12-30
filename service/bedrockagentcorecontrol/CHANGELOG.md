# v1.93.0 (2026-12-30)

* **Feature**: Prompt Caching support for custom evaluators
* **Dependency Update**: Updated to the latest SDK module versions

# v1.92.0 (2026-12-29)

* **Feature**: Amazon Bedrock AgentCore Gateway Lambda targets now support an optional propagatedHeadersEncoding setting which now optionally passes propagated headers and query parameters as strings to strongly typed functions.
* **Dependency Update**: Update to smithy-go v1.33.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.91.1 (2026-12-28)

* **Dependency Update**: Update to smithy-go v1.33.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.91.0 (2026-12-22)

* **Feature**: Deprecates the legacy Amazon Bedrock AgentCore Registry operations for registries and registry records, which reached end of support on 2026-10-30. Use AWS Agent Registry instead.
* **Dependency Update**: Update to smithy-go v1.32.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.90.1 (2026-12-17)

* **Dependency Update**: Bump minimum Go version to 1.25.
* **Dependency Update**: Update to smithy-go v1.31.2.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.90.0 (2026-12-16)

* **Feature**: You can now configure when AgentCore Identity refreshes access tokens for custom OAuth2 credential providers based on the configured refreshBeforeExpirySeconds value.

# v1.89.0 (2026-12-15)

* **Feature**: Adds listingFailureMode to gateway MCP configurations to skip targets that fail during list operations. Adds enableScopeDiscovery to discover the OAuth scopes that an MCP server target requires.
* **Dependency Update**: Update to smithy-go v1.31.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.88.0 (2026-12-14)

* **Feature**: Add new cred caching refresh/invalidate behavior for in scope credential providers
* **Dependency Update**: Update to smithy-go v1.30.0.
* **Dependency Update**: Update to smithy-go v1.30.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.87.0 (2026-12-09)

* **Feature**: Build the legacy endpoint partition tables and region regular expressions lazily on first use instead of at package initialization, which reduces startup allocations and binary size.
* **Feature**: Reduce the size of generated schema code. This does not change client behavior or the exported API.

# v1.86.1 (2026-12-08)

* **Dependency Update**: Update to smithy-go v1.29.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.86.0 (2026-12-01.2)

* **Feature**: Amazon Bedrock AgentCore adds IAM for agents support in Gateway and Runtime, third-party guardrail providers in Policy, and a quarantineStatus field in Runtime.

# v1.85.1 (2026-12-01)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.85.0 (2026-11-30)

* **Feature**: Amazon Bedrock AgentCore payments now supports traditional commerce. Your shopping agent or app can take buyer-approved payments through your own Payment Service Provider, with AgentCore handling credentials, buyer approval, and the audit trail. The CPU configurations for Runtime now have x86

# v1.84.2 (2026-11-27)

* **Dependency Update**: Update smithy-go to v1.28.11
* **Dependency Update**: Updated to the latest SDK module versions

# v1.84.1 (2026-11-25)

* **Dependency Update**: Update to smithy-go v1.28.10.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.84.0 (2026-11-20)

* **Feature**: Adds responseInterceptionMode and responseStreamingConfiguration to gateway interceptor configurations. Set responseInterceptionMode to STREAM to have the response interceptor process streaming responses from HTTP and inference targets in batches of events.

# v1.83.0 (2026-11-19)

* **Feature**: Adds AWS Billing payments to ProcessPayment. Agents can pay x402 sellers that accept AWS Marketplace billing, and the charge goes on the buyer's AWS bill. Adds support for nested virtualization in Runtime Instances. When you turn on nested virtualization, Runtime launches instances with KVM enabled.

# v1.82.0 (2026-11-18)

* **Feature**: Adds s3BucketMount to mount an Amazon S3 bucket as a file system in AgentCore Runtime, with an optional per-session key prefix and adds operatingSystemConfiguration with a Linux privilegeMode (STANDARD or PRIVILEGED) to the capacity provider configuration

# v1.81.0 (2026-11-17)

* **Feature**: Adds support for agent insight stores that help frame insight evaluators, and dataset source support for batch evaluation

# v1.80.0 (2026-11-11)

* **Feature**: Adds private certificate authority (CA) support for AgentCore Identity custom OAuth2.0 credential providers and custom JWT authorizers, enabling connections to IdPs with private CAs. Support SigV4 request signing (cryptographically signed) in the Bedrock AgentCore Harness MCP connector tool.

# v1.79.0 (2026-11-10)

* **Feature**: Amazon Bedrock AgentCore Gateway now supports domainOverride so JWT-authorized gateways can advertise your public domain in OAuth discovery behind a proxy or custom domain. AgentCore Runtime adds warmup lifecycle hooks and specifying runtime memory via hooksConfiguration and resourceConfigurations.
* **Dependency Update**: Update to smithy-go v1.28.9.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.78.1 (2026-11-06)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.78.0 (2026-11-05)

* **Feature**: Adds support for OAuth2 Authorization Server Metadata (RFC 8414) discovery URLs in custom JWT authorizer and OAuth2 credential provider configurations.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.77.2 (2026-11-04)

* **Dependency Update**: Update to smithy-go v1.28.8.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.77.1 (2026-10-30)

* **Bug Fix**: Fix malformed JSON when serializing nil lists or maps in union members, map values, and list elements.

# v1.77.0 (2026-10-29)

* **Feature**: Adds Session Endpoint Feature on AgentCore Runtime

# v1.76.0 (2026-10-27)

* **Feature**: Adds the ResetTokenVaultKeyMaterial API, which restores a token vault whose customer managed key was deleted by moving it to an AWS owned key. The reset permanently deletes the stored OAuth 2.0 tokens, users must consent again. Adds on-behalf-of token exchange client authentication override option.
* **Dependency Update**: Update to smithy-go v1.28.7.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.75.0 (2026-10-22)

* **Feature**: Adds model-based routing and fallback to AgentCore Gateway rules. Rules can match the requested model, route to a specific model, and fall back across inference targets with an optional circuit breaker. Adds multi-dimensional rating scales for AgentCore Evaluations LLM-as-a-Judge evaluators.
* **Feature**: Enable schema-based (de)serialization for this service.
* **Bug Fix**: Update smithy-go to v1.28.6
* **Dependency Update**: Updated to the latest SDK module versions

# v1.74.0 (2026-10-20)

* **Feature**: Enable schema-based (de)serialization for this service.

# v1.73.0 (2026-10-12)

* **Feature**: AgentCore Memory now supports configuring Long-Term Memory Time-to-Live (TTL) on Memory Strategies.

# v1.72.3 (2026-10-09.2)

* **Dependency Update**: Update to smithy-go v1.28.5.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.72.2 (2026-10-08)

* **Dependency Update**: Update to smithy-go v1.28.4.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.72.1 (2026-10-06)

* No change notes available for this release.

# v1.72.0 (2026-09-30)

* **Feature**: This release adds support for private certificate authorities on Amazon Bedrock AgentCore Gateway targets. The new certificateConfigurations parameter on CreateGatewayTarget and UpdateGatewayTarget references a PEM-encoded CA certificate in Amazon S3 or AWS Secrets Manager.

# v1.71.0 (2026-09-28)

* **Feature**: Amazon Bedrock AgentCore Gateway now supports returning the complete MCP tools list in a single response by disabling pagination for the tools list operation. This feature is available in limited preview.

# v1.70.0 (2026-09-25)

* **Feature**: Amazon Bedrock AgentCore Payments now supports credential rotation for payment connectors, letting you rotate API and wallet secrets for Quick Create payment auths from the console. This release also adds Type and Creation type columns to the payment managers views.

# v1.69.1 (2026-09-24)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.69.0 (2026-09-21)

* **Feature**: Amazon Bedrock AgentCore Harness now supports lifecycle hooks for invocations and tool calls, with Lambda, SNS, and EventBridge targets. This release also adds apiBase for custom OpenAI-compatible endpoints

# v1.68.0 (2026-09-16)

* **Feature**: Adds support for a new DELETE FAILED status for Bedrock AgentCore Runtimes and Bedrock AgentCore Runtime Endpoints.

# v1.67.0 (2026-09-15)

* **Feature**: Amazon Bedrock AgentCore Runtime now supports specifying the platform version of an agent runtime through the new platformVersion field on CreateAgentRuntime, UpdateAgentRuntime, and GetAgentRuntime.

# v1.66.0 (2026-09-09)

* **Feature**: Stop registering the `retry.MetricsHeader` middleware in generated clients. The `Amz-Sdk-Request` header is now set by the retry middleware itself.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.65.0 (2026-09-04)

* **Feature**: Stop registering the `spanRetryLoop` middleware in generated clients. The retry loop's tracing span is now opened by the retry middleware itself.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.64.0 (2026-09-03)

* **Feature**: AgentCore Identity adds Consent Portal APIs to manage portals that let end users grant OAuth authorization for agents to access resources. AgentCore Evaluation adds trace source selection by log group prefix, custom or source log group result destinations, and metrics namespace customization.

# v1.63.0 (2026-09-01)

* **Feature**: Online evaluation configurations now support up to 25 evaluators. CloudWatch Logs data sources for online evaluation now support up to 10 log groups.

# v1.62.0 (2026-08-31.2)

* **Feature**: Stop registering the `SetCredentialSourceMiddleware` middleware in generated clients. Credential source user agent features are now set when the client's middleware stack is constructed.

# v1.61.1 (2026-08-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.61.0 (2026-08-27)

* **Feature**: Support connection read timeouts in the SDK. This is currently available on an opt-in basis by setting env `AWS_ENABLE_DEFAULT_SOCKET_TIMEOUT_2026=true`.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.60.0 (2026-08-26)

* **Feature**: Stop registering the `ComputeContentLength` middleware in generated clients. `Content-Length` is now set when the request body is set via `SetStream`.
* **Dependency Update**: Update to smithy-go v1.28.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.59.1 (2026-08-25)

* **Dependency Update**: Update to smithy-go v1.27.10.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.59.0 (2026-08-21)

* **Feature**: Update Dataset schema to THIRDPARTYEVALUATIONV1

# v1.58.1 (2026-08-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.58.0 (2026-08-19)

* **Feature**: AgentCore Memory now supports Flexible Namespaces

# v1.57.0 (2026-08-17)

* **Feature**: Adds implementations of third-party evaluators, both managed-as-a-service and as templates within custom evaluators.

# v1.56.0 (2026-08-14)

* **Feature**: Adds AgentCore Payments support for CMK, Marketplace Subscriptions and QuickCreate
* **Dependency Update**: Update to smithy-go v1.27.8.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.55.1 (2026-08-10)

* **Dependency Update**: Update to smithy-go v1.27.7.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.55.0 (2026-08-06)

* **Feature**: Add support for Gateway rate limits and Runtime instances in Amazon Bedrock AgentCore. Customers can now configure rate limits scoped to control request rates, token consumption rates, and active connection rates. Customers can now create capacity providers to launch runtimes on their EC2 instances.

# v1.54.0 (2026-08-05)

* **Feature**: Adding support for fine-grained access control for AgentCore Memory through managed AgentCore Gateway HTTP Connectors.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.53.1 (2026-07-31.2)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.27.6 to fix various serde issues in HTTP binding services.

# v1.53.0 (2026-07-30)

* **Feature**: Adds support for configuring models through the OpenResponses API for custom evaluators. CreateEvaluator and UpdateEvaluator now accept an OpenResponses model configuration for LLM-as-a-Judge evaluations.

# v1.52.1 (2026-07-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.52.0 (2026-07-28)

* **Feature**: AgentCore Identity now supports Private Key JWT client authentication for OAuth 2.0 credential providers. Agents can authenticate to identity provider token endpoints with a JWT client assertion signed by a customer-managed AWS KMS asymmetric key, eliminating the need for client secrets.
* **Dependency Update**: Update to smithy-go v1.27.5.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.51.0 (2026-07-23)

* **Feature**: Adds support for the Bring Your Own Storage(BYOS) feature in AgentCore Browser and Code Interpreter. Enables mounting S3Files and EFS File Systems via Access points.

# v1.50.0 (2026-07-21)

* **Feature**: Add an option to clients to disable clock skew
* **Dependency Update**: Updated to the latest SDK module versions

# v1.49.0 (2026-07-20)

* **Feature**: This release adds support for specifying a connector version on Gateway targets to pin the connector's tool schema. It also introduces web-search connector version 1.2.0, which adds agent-side domain filtering, published date range filtering, and admin-side domain allowlisting.

# v1.48.0 (2026-07-15)

* **Feature**: Fix HarnessEndpointArn pattern to match the actual service-emitted ARN format ('harness-endpoint' instead of 'endpoint'). Add additionalParams to Gemini model configuration for passing provider-specific parameters through to the model unchanged.

# v1.47.1 (2026-07-13)

* No change notes available for this release.

# v1.47.0 (2026-07-08)

* **Feature**: AgentCore Gateway now supports mapping allowed scopes to separate advertised scopes on the inbound authorizer.

# v1.46.0 (2026-07-06)

* **Feature**: Add request serialization snapshot tests.

# v1.45.2 (2026-07-01)

* **Bug Fix**: Bump smithy-go to 1.27.3, fix JSON encorder for document.Number, endpoint host label format validation and CBOR union serialization on new serde
* **Dependency Update**: Updated to the latest SDK module versions

# v1.45.1 (2026-06-29)

* No change notes available for this release.

# v1.45.0 (2026-06-17)

* **Feature**: AgentCore Gateway now supports inference targets to LLM providers (direct config or built-in connectors), HTTP passthrough targets with session stickiness, runtime target API schemas, AWS WAF web ACL association with configurable fail-open or fail-close modes, and interceptor payload filtering.

# v1.44.0 (2026-06-12)

* **Feature**: Added tagging and CMK support for optimizations and an insights feature to identify failure patterns, extract user intents, and summarize execution behavior

# v1.43.0 (2026-06-11)

* **Feature**: Supports deterministic metadata for AgentCore Memory

# v1.42.6 (2026-06-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.42.5 (2026-06-05.2)

* **Bug Fix**: Undo the initial wave of schema-serde releases due to several customer-reported regressions.

# v1.42.4 (2026-06-04.2)

* **Bug Fix**: Fixed a schema-serde bug where required, default-value input members weren't serialized.

# v1.42.3 (2026-06-04)

* **Dependency Update**: Update to smithy-go v1.27.1 to fix several union-related deserialization bugs in schema-serde-enabled services.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.42.2 (2026-06-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.42.1 (2026-06-02)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.42.0 (2026-05-29)

* **Feature**: Reference your own AWS Secrets Manager secrets when configuring credential providers, giving you control over encryption, rotation, and access policies instead of using service-managed secrets.
* **Dependency Update**: Update to smithy-go v1.26.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.41.0 (2026-05-28)

* **Feature**: Added Harness support for LiteLLM model configuration for third-party model providers. Added S3 and Git skill source types. Added Responses API format for OpenAI and Bedrock models. Added runtimeUserId parameter to InvokeHarness for end-user identification.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.40.0 (2026-05-26)

* **Feature**: Adding new BDD representation of endpoint ruleset

# v1.39.0 (2026-05-21)

* **Feature**: Adds dataset management APIs for creating, versioning, and managing evaluation datasets.

# v1.38.0 (2026-05-13)

* **Feature**: Adds support for read-only summary APIs for Policy Engine, Policy, and Policy Generation resources, enabling metadata retrieval without KMS decryption for AWS Config integration.

# v1.37.0 (2026-05-07)

* **Feature**: Launching AgentCore payments - a capability that provides secure, instant microtransaction payments for AI agents to access paid APIs, MCP servers, and content. It handles payment processing for x402 protocol, payment limits, and 3P wallet integrations with Coinbase CDP and Stripe (Privy).

# v1.36.0 (2026-05-06)

* **Feature**: Adds support for bring-your-own file system in AgentCore Runtime. Developers can mount Amazon S3 Files and Amazon EFS access points directly into agent sessions using filesystemConfigurations.

# v1.35.0 (2026-05-04)

* **Feature**: Amazon Bedrock AgentCore gateways now support MCP Sessions and response streaming from MCP targets. Session timeouts can be set between 15 minutes and 8 hours, and response streaming enables forwarding stream events sent by MCP targets to gateway users.

# v1.34.0 (2026-04-30)

* **Feature**: AgentCore Identity now supports on-behalf-of token exchange OAuth2. AgentCore Memory now supports metadata for LongTerm Memory Records.

# v1.33.0 (2026-04-29)

* **Feature**: Adds configuration bundles for versioned, immutable agent configuration snapshots with branch-based lineage
* **Dependency Update**: Update to smithy-go v1.25.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.32.0 (2026-04-24)

* **Feature**: Added support for configuring identity providers and inbound authorizers within a private VPC for AWS Bedrock AgentCore, enabling secure network connection without public internet access

# v1.31.0 (2026-04-22)

* **Feature**: Adds support for Amazon Bedrock AgentCore Harness control plane APIs, enabling customers to create, manage, and configure managed agent loops with customizable models, tools, memory, and isolated execution environments.

# v1.30.0 (2026-04-20)

* **Feature**: Supporting listingMode for AgentCore Gateway MCP server targets

# v1.29.1 (2026-04-17)

* **Dependency Update**: Bump smithy-go to 1.25.0 to support endpointBdd trait
* **Dependency Update**: Updated to the latest SDK module versions

# v1.29.0 (2026-04-09)

* **Feature**: Initial release for CRUDL in AgentCore Registry Service

# v1.28.1 (2026-04-03)

* **Documentation**: Documentation Update for Adds support for three-legged (Authorization Code grant type) OAuth along with predefined MCP tool schema configuration for Amazon Bedrock AgentCore gateway MCP server targets.

# v1.28.0 (2026-04-02)

* **Feature**: Adds support for three-legged (Authorization Code grant type) OAuth along with predefined MCP tool schema configuration for Amazon Bedrock AgentCore gateway MCP server targets.

# v1.27.0 (2026-04-01)

* **Feature**: Adds support for VPC egress private endpoints for Amazon Bedrock AgentCore gateway targets, enabling private connectivity through managed VPC Lattice resources. Also adds IAM credential provider for gateway targets, enabling IAM-based authentication to target endpoints

# v1.26.0 (2026-03-27)

* **Feature**: Adds support for custom code-based evaluators using customer-managed Lambda functions.

# v1.25.1 (2026-03-26)

* **Bug Fix**: Fix a bug where a recorded clock skew could persist on the client even if the client and server clock ended up realigning.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.0 (2026-03-24)

* **Feature**: Adds SDK support for 1) Persist session state in AgentCore Runtime via filesystemConfigurations in CreateAgentRuntime, UpdateAgentRuntime, and GetAgentRuntime APIs, 2) Optional name-based filtering on AgentCore ListBrowserProfiles API.

# v1.24.0 (2026-03-19)

* **Feature**: Adds support for the following new features. 1. Enterprise Policies support for AgentCore Browser Tool. 2. Root CA Configuration support for AgentCore Browser Tool and Code Interpreter.

# v1.23.0 (2026-03-17)

* **Feature**: Deprecating namespaces field and adding namespaceTemplates.

# v1.22.1 (2026-03-13)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.22.0 (2026-03-10)

* **Feature**: Adding first class support for AG-UI protocol in AgentCore Runtime.

# v1.21.0 (2026-03-06)

* **Feature**: Adds support for streaming memory records in AgentCore Memory

# v1.20.0 (2026-03-03)

* **Feature**: Support for AgentCore Policy GA
* **Dependency Update**: Bump minimum Go version to 1.24
* **Dependency Update**: Updated to the latest SDK module versions

# v1.19.1 (2026-02-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.19.0 (2026-02-05)

* **Feature**: Support Browser profile persistence (cookies and local storage) across sessions for AgentCore Browser.

# v1.18.0 (2026-02-02)

* **Feature**: Adds tagging support for AgentCore Evaluations (evaluator and online evaluation config)

# v1.17.0 (2026-01-09)

* **Feature**: Adds optional field "view" to GetMemory API input to give customers control over whether CMK encrypted data such as strategy decryption or override prompts is returned or not.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.16.0 (2025-12-18)

* **Feature**: Feature to support header exchanges between Bedrock AgentCore Gateway Targets and client, along with propagating query parameter to the configured targets.

# v1.15.2 (2025-12-15)

* **Documentation**: This release updates broken links for AgentCore Policy APIs in the AWS CLI and SDK resources.

# v1.15.1 (2025-12-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.15.0 (2025-12-02)

* **Feature**: Supports AgentCore Evaluations, Policy, Episodic Memory Strategy, Resource Based Policy for Runtime and Gateway APIs, API Gateway Rest API Targets and enhances JWT authorizer.
* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.24.0. Notably this version of the library reduces the allocation footprint of the middleware system. We observe a ~10% reduction in allocations per SDK call with this change.

# v1.14.1 (2025-11-25)

* **Bug Fix**: Add error check for endpoint param binding during auth scheme resolution to fix panic reported in #3234

# v1.14.0 (2025-11-21)

* **Feature**: Support for agentcore gateway interceptor configurations and NONE authorizer type

# v1.13.4 (2025-11-19.2)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.13.3 (2025-11-12)

* **Bug Fix**: Further reduce allocation overhead when the metrics system isn't in-use.
* **Bug Fix**: Reduce allocation overhead when the client doesn't have any HTTP interceptors configured.
* **Bug Fix**: Remove blank trace spans towards the beginning of the request that added no additional information. This conveys a slight reduction in overall allocations.

# v1.13.2 (2025-11-11)

* **Bug Fix**: Return validation error if input region is not a valid host label.

# v1.13.1 (2025-11-04)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.23.2 which should convey some passive reduction of overall allocations, especially when not using the metrics system.

# v1.13.0 (2025-11-03)

* **Feature**: Adds support for direct code deploy with CreateAgentRuntime and UpdateAgentRuntime

# v1.12.0 (2025-10-30)

* **Feature**: Web-Bot-Auth support for AgentCore Browser tool to help reduce captcha challenges.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.11.0 (2025-10-23)

* **Feature**: Fixing the service documentation name
* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.1 (2025-10-16)

* **Dependency Update**: Bump minimum Go version to 1.23.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.0 (2025-10-13)

* **Feature**: Updated http status code in control plane apis of agentcore runtime, tools and identity. Additional included provider types for AgentCore Identity

# v1.9.0 (2025-10-10)

* **Feature**: Bedrock AgentCore release for Gateway, and Memory including Self-Managed Strategies support for Memory.

# v1.8.0 (2025-10-08)

* **Feature**: Adding support for authorizer type AWS_IAM to AgentCore Control Gateway.

# v1.7.0 (2025-10-06)

* **Feature**: Add support for VM lifecycle configuration parameters and A2A protocol

# v1.6.0 (2025-09-30)

* **Feature**: Tagging support for AgentCore Gateway

# v1.5.2 (2025-09-26)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.5.1 (2025-09-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.5.0 (2025-09-19)

* **Feature**: Add tagging and VPC support to AgentCore Runtime, Code Interpreter, and Browser resources. Add support for configuring request headers in Runtime. Fix AgentCore Runtime shape names.

# v1.4.4 (2025-09-10)

* No change notes available for this release.

# v1.4.3 (2025-09-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.4.2 (2025-08-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.4.1 (2025-08-27)

* **Dependency Update**: Update to smithy-go v1.23.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.4.0 (2025-08-26)

* **Feature**: Remove incorrect endpoint tests

# v1.3.2 (2025-08-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.3.1 (2025-08-20)

* **Bug Fix**: Remove unused deserialization code.

# v1.3.0 (2025-08-11)

* **Feature**: Add support for configuring per-service Options via callback on global config.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.2.0 (2025-08-04)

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

