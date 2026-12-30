# v1.45.6 (2026-12-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.45.5 (2026-12-29)

* **Dependency Update**: Update to smithy-go v1.33.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.45.4 (2026-12-28)

* **Dependency Update**: Update to smithy-go v1.33.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.45.3 (2026-12-22)

* **Dependency Update**: Update to smithy-go v1.32.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.45.2 (2026-12-17)

* **Dependency Update**: Bump minimum Go version to 1.25.
* **Dependency Update**: Update to smithy-go v1.31.2.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.45.1 (2026-12-15)

* **Dependency Update**: Update to smithy-go v1.31.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.45.0 (2026-12-14)

* **Feature**: Add new cred caching refresh/invalidate behavior for in scope credential providers
* **Dependency Update**: Update to smithy-go v1.30.0.
* **Dependency Update**: Update to smithy-go v1.30.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.44.1 (2026-12-10)

* No change notes available for this release.

# v1.44.0 (2026-12-09)

* **Feature**: Build the legacy endpoint partition tables and region regular expressions lazily on first use instead of at package initialization, which reduces startup allocations and binary size.
* **Feature**: Reduce the size of generated schema code. This does not change client behavior or the exported API.

# v1.43.9 (2026-12-08)

* **Dependency Update**: Update to smithy-go v1.29.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.43.8 (2026-12-01)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.43.7 (2026-11-27)

* **Dependency Update**: Update smithy-go to v1.28.11
* **Dependency Update**: Updated to the latest SDK module versions

# v1.43.6 (2026-11-25)

* **Dependency Update**: Update to smithy-go v1.28.10.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.43.5 (2026-11-10)

* **Dependency Update**: Update to smithy-go v1.28.9.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.43.4 (2026-11-06)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.43.3 (2026-11-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.43.2 (2026-11-04)

* **Dependency Update**: Update to smithy-go v1.28.8.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.43.1 (2026-10-30)

* **Bug Fix**: Fix malformed JSON when serializing nil lists or maps in union members, map values, and list elements.

# v1.43.0 (2026-10-27)

* **Feature**: Enable schema-based (de)serialization for this service.
* **Dependency Update**: Update to smithy-go v1.28.7.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.42.6 (2026-10-22)

* **Bug Fix**: Update smithy-go to v1.28.6
* **Dependency Update**: Updated to the latest SDK module versions

# v1.42.5 (2026-10-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.42.4 (2026-10-09.2)

* **Dependency Update**: Update to smithy-go v1.28.5.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.42.3 (2026-10-08)

* **Dependency Update**: Update to smithy-go v1.28.4.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.42.2 (2026-10-06)

* No change notes available for this release.

# v1.42.1 (2026-09-24)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.42.0 (2026-09-09)

* **Feature**: Stop registering the `retry.MetricsHeader` middleware in generated clients. The `Amz-Sdk-Request` header is now set by the retry middleware itself.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.41.0 (2026-09-04)

* **Feature**: Stop registering the `spanRetryLoop` middleware in generated clients. The retry loop's tracing span is now opened by the retry middleware itself.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.40.0 (2026-08-31.2)

* **Feature**: Stop registering the `SetCredentialSourceMiddleware` middleware in generated clients. Credential source user agent features are now set when the client's middleware stack is constructed.

# v1.39.1 (2026-08-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.39.0 (2026-08-27)

* **Feature**: Support connection read timeouts in the SDK. This is currently available on an opt-in basis by setting env `AWS_ENABLE_DEFAULT_SOCKET_TIMEOUT_2026=true`.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.38.0 (2026-08-26)

* **Feature**: Stop registering the `ComputeContentLength` middleware in generated clients. `Content-Length` is now set when the request body is set via `SetStream`.
* **Dependency Update**: Update to smithy-go v1.28.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.37.8 (2026-08-25)

* **Dependency Update**: Update to smithy-go v1.27.10.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.37.7 (2026-08-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.37.6 (2026-08-14)

* **Dependency Update**: Update to smithy-go v1.27.8.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.37.5 (2026-08-10)

* **Dependency Update**: Update to smithy-go v1.27.7.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.37.4 (2026-08-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.37.3 (2026-07-31.2)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.27.6 to fix various serde issues in HTTP binding services.

# v1.37.2 (2026-07-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.37.1 (2026-07-28)

* **Dependency Update**: Update to smithy-go v1.27.5.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.37.0 (2026-07-21)

* **Feature**: Add an option to clients to disable clock skew
* **Dependency Update**: Updated to the latest SDK module versions

# v1.36.1 (2026-07-13)

* No change notes available for this release.

# v1.36.0 (2026-07-06)

* **Feature**: Add request serialization snapshot tests.

# v1.35.7 (2026-07-01)

* **Bug Fix**: Bump smithy-go to 1.27.3, fix JSON encorder for document.Number, endpoint host label format validation and CBOR union serialization on new serde
* **Dependency Update**: Updated to the latest SDK module versions

# v1.35.6 (2026-06-29)

* No change notes available for this release.

# v1.35.5 (2026-06-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.35.4 (2026-06-05.2)

* **Bug Fix**: Undo the initial wave of schema-serde releases due to several customer-reported regressions.

# v1.35.3 (2026-06-04)

* **Dependency Update**: Update to smithy-go v1.27.1 to fix several union-related deserialization bugs in schema-serde-enabled services.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.35.2 (2026-06-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.35.1 (2026-06-02)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.35.0 (2026-05-29)

* **Feature**: Adding new BDD representation of endpoint ruleset
* **Dependency Update**: Update to smithy-go v1.26.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.34.9 (2026-05-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.34.8 (2026-04-29)

* **Dependency Update**: Update to smithy-go v1.25.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.34.7 (2026-04-17)

* **Dependency Update**: Bump smithy-go to 1.25.0 to support endpointBdd trait
* **Dependency Update**: Updated to the latest SDK module versions

# v1.34.6 (2026-03-26)

* **Bug Fix**: Fix a bug where a recorded clock skew could persist on the client even if the client and server clock ended up realigning.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.34.5 (2026-03-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.34.4 (2026-03-13)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.34.3 (2026-03-03)

* **Dependency Update**: Bump minimum Go version to 1.24
* **Dependency Update**: Updated to the latest SDK module versions

# v1.34.2 (2026-02-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.34.1 (2026-01-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.34.0 (2025-12-19)

* **Feature**: It is a internal bug fix for region expansion

# v1.33.17 (2025-12-09)

* No change notes available for this release.

# v1.33.16 (2025-12-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.33.15 (2025-12-02)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.24.0. Notably this version of the library reduces the allocation footprint of the middleware system. We observe a ~10% reduction in allocations per SDK call with this change.

# v1.33.14 (2025-11-25)

* **Bug Fix**: Add error check for endpoint param binding during auth scheme resolution to fix panic reported in #3234

# v1.33.13 (2025-11-19.2)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.33.12 (2025-11-12)

* **Bug Fix**: Further reduce allocation overhead when the metrics system isn't in-use.
* **Bug Fix**: Reduce allocation overhead when the client doesn't have any HTTP interceptors configured.
* **Bug Fix**: Remove blank trace spans towards the beginning of the request that added no additional information. This conveys a slight reduction in overall allocations.

# v1.33.11 (2025-11-11)

* **Bug Fix**: Return validation error if input region is not a valid host label.

# v1.33.10 (2025-11-04)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.23.2 which should convey some passive reduction of overall allocations, especially when not using the metrics system.

# v1.33.9 (2025-10-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.33.8 (2025-10-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.33.7 (2025-10-16)

* **Dependency Update**: Bump minimum Go version to 1.23.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.33.6 (2025-09-26)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.33.5 (2025-09-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.33.4 (2025-09-10)

* No change notes available for this release.

# v1.33.3 (2025-09-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.33.2 (2025-08-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.33.1 (2025-08-27)

* **Dependency Update**: Update to smithy-go v1.23.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.33.0 (2025-08-25)

* **Feature**: The Amazon Q Business GetDocumentContent operation now supports retrieval of the extracted text content in JSON format.

# v1.32.2 (2025-08-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.32.1 (2025-08-20)

* **Bug Fix**: Remove unused deserialization code.

# v1.32.0 (2025-08-11)

* **Feature**: Add support for configuring per-service Options via callback on global config.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.31.0 (2025-08-06)

* **Feature**: Amazon Q Business now supports the GetDocumentContent() API that enables customers to securely access the source documents through clickable citation links at query time

# v1.30.0 (2025-08-04)

* **Feature**: Support configurable auth scheme preferences in service clients via AWS_AUTH_SCHEME_PREFERENCE in the environment, auth_scheme_preference in the config file, and through in-code settings on LoadDefaultConfig and client constructor methods.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.29.1 (2025-07-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.29.0 (2025-07-28)

* **Feature**: Add support for HTTP interceptors.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.28.1 (2025-07-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.28.0 (2025-07-01)

* **Feature**: New ChatResponseConfiguration to Customize Q Business chat responses for specific use cases and communication needs. Updated Boosting capability allowing admins to provide preference on date attributes for recency and/or provide a preferred data source.

# v1.27.0 (2025-06-26)

* **Feature**: Added support for App level authentication for QBusiness DataAccessor using AWS IAM Identity center Trusted Token issuer

# v1.26.3 (2025-06-17)

* **Dependency Update**: Update to smithy-go v1.22.4.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.26.2 (2025-06-10)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.26.1 (2025-06-06)

* No change notes available for this release.

# v1.26.0 (2025-04-29)

* **Feature**: Add support for anonymous user access for Q Business applications

# v1.25.0 (2025-04-21)

* **Feature**: The CheckDocumentAccess API for Amazon Q Business is a self-service debugging API that allows administrators to verify document access permissions and review Access Control List (ACL) configurations.

# v1.24.0 (2025-04-10)

* **Feature**: Adds functionality to enable/disable a new Q Business Hallucination Reduction feature. If enabled, Q Business will detect and attempt to remove Hallucinations from certain Chat requests.

# v1.23.2 (2025-04-03)

* No change notes available for this release.

# v1.23.1 (2025-03-04.2)

* **Bug Fix**: Add assurance test for operation order.

# v1.23.0 (2025-03-04)

* **Feature**: Adds support for the ingestion of audio and video files by Q Business, which can be configured with the mediaExtractionConfiguration parameter.

# v1.22.0 (2025-02-27)

* **Feature**: This release supports deleting attachments from conversations.
* **Feature**: Track credential providers via User-Agent Feature ids
* **Dependency Update**: Updated to the latest SDK module versions

# v1.21.3 (2025-02-18)

* **Bug Fix**: Bump go version to 1.22
* **Dependency Update**: Updated to the latest SDK module versions

# v1.21.2 (2025-02-14)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.21.1 (2025-02-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.21.0 (2025-02-04)

* **Feature**: Adds functionality to enable/disable a new Q Business Chat orchestration feature. If enabled, Q Business can orchestrate over datasources and plugins without the need for customers to select specific chat modes.

# v1.20.1 (2025-01-31)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.20.0 (2025-01-30)

* **Feature**: Added APIs to manage QBusiness user subscriptions
* **Dependency Update**: Updated to the latest SDK module versions

# v1.19.7 (2025-01-24)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.22.2.

# v1.19.6 (2025-01-17)

* **Bug Fix**: Fix bug where credentials weren't refreshed during retry loop.

# v1.19.5 (2025-01-15)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.19.4 (2025-01-14)

* No change notes available for this release.

# v1.19.3 (2025-01-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.19.2 (2025-01-08)

* No change notes available for this release.

# v1.19.1 (2024-12-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.19.0 (2024-12-05)

* **Feature**: This release removes the deprecated UserId and UserGroups fields from SearchRelevantContent api's request parameters.

# v1.18.0 (2024-12-03.2)

* **Feature**: Amazon Q Business now supports customization options for your web experience, 11 new Plugins, and QuickSight support. Amazon Q index allows software providers to enrich their native generative AI experiences with their customer's enterprise knowledge and user context spanning multiple applications.

# v1.17.0 (2024-12-02)

* **Feature**: Amazon Q Business now supports capabilities to extract insights and answer questions from visual elements embedded within documents, a browser extension for Google Chrome, Mozilla Firefox, and Microsoft Edge, and attachments across conversations.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.16.1 (2024-11-18)

* **Dependency Update**: Update to smithy-go v1.22.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.16.0 (2024-11-08)

* **Feature**: Adds S3 path option to pass group member list for PutGroup API.

# v1.15.3 (2024-11-07)

* **Bug Fix**: Adds case-insensitive handling of error message fields in service responses

# v1.15.2 (2024-11-06)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.15.1 (2024-10-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.15.0 (2024-10-24)

* **Feature**: Add a new field in chat response. This field can be used to support nested schemas in array fields

# v1.14.0 (2024-10-15)

* **Feature**: Amazon Q Business now supports embedding the Amazon Q Business web experience on third-party websites.

# v1.13.2 (2024-10-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.13.1 (2024-10-07)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.13.0 (2024-10-04)

* **Feature**: Add support for HTTP client metrics.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.12.4 (2024-10-03)

* No change notes available for this release.

# v1.12.3 (2024-09-27)

* No change notes available for this release.

# v1.12.2 (2024-09-25)

* No change notes available for this release.

# v1.12.1 (2024-09-23)

* No change notes available for this release.

# v1.12.0 (2024-09-20)

* **Feature**: Add tracing and metrics support to service clients.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.11.3 (2024-09-17)

* **Bug Fix**: **BREAKFIX**: Only generate AccountIDEndpointMode config for services that use it. This is a compiler break, but removes no actual functionality, as no services currently use the account ID in endpoint resolution.

# v1.11.2 (2024-09-04)

* No change notes available for this release.

# v1.11.1 (2024-09-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.11.0 (2024-08-23)

* **Feature**: Amazon QBusiness: Enable support for SAML and OIDC federation through AWS IAM Identity Provider integration.

# v1.10.4 (2024-08-22)

* No change notes available for this release.

# v1.10.3 (2024-08-15)

* **Dependency Update**: Bump minimum Go version to 1.21.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.2 (2024-07-10.2)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.1 (2024-07-10)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.0 (2024-07-05)

* **Feature**: Add personalization to Q Applications. Customers can enable or disable personalization when creating or updating a Q application with the personalization configuration.

# v1.9.1 (2024-06-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.9.0 (2024-06-26)

* **Feature**: Support list-of-string endpoint parameter.

# v1.8.0 (2024-06-24)

* **Feature**: Allow enable/disable Q Apps when creating/updating a Q application; Return the Q Apps enablement information when getting a Q application.

# v1.7.1 (2024-06-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.7.0 (2024-06-18)

* **Feature**: Track usage of various AWS SDK features in user-agent string.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.7 (2024-06-17)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.6 (2024-06-07)

* **Bug Fix**: Add clock skew correction on all service clients
* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.5 (2024-06-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.4 (2024-05-23)

* No change notes available for this release.

# v1.6.3 (2024-05-16)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.2 (2024-05-15)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.1 (2024-05-08)

* **Bug Fix**: GoDoc improvement

# v1.6.0 (2024-04-30)

* **Feature**: This is a general availability (GA) release of Amazon Q Business. Q Business enables employees in an enterprise to get comprehensive answers to complex questions and take actions through a unified, intuitive web-based chat experience - using an enterprise's existing content, data, and systems.

# v1.5.0 (2024-04-17)

* **Feature**: This release adds support for IAM Identity Center (IDC) as the identity gateway for Q Business. It also allows users to provide an explicit intent for Q Business to identify how the Chat request should be handled.

# v1.4.4 (2024-03-29)

* **Dependency Update**: Updated to the latest SDK module versions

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

# v1.3.0 (2024-02-14)

* **Feature**: This release adds the metadata-boosting feature, which allows customers to easily fine-tune the underlying ranking of retrieved RAG passages in order to optimize Q&A answer relevance. It also adds new feedback reasons for the PutFeedback API.

# v1.2.0 (2024-02-13)

* **Feature**: Bump minimum Go version to 1.20 per our language support policy.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.1.7 (2024-01-04)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.1.6 (2023-12-20)

* No change notes available for this release.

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
* **Feature**: Amazon Q - a generative AI powered application that your employees can use to ask questions and get answers from knowledge spread across disparate content repositories, summarize reports, write articles, take actions, and much more - all within their company's connected content repositories.
* **Dependency Update**: Updated to the latest SDK module versions

