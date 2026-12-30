# v1.27.6 (2026-12-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.27.5 (2026-12-29)

* **Dependency Update**: Update to smithy-go v1.33.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.27.4 (2026-12-28)

* **Dependency Update**: Update to smithy-go v1.33.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.27.3 (2026-12-22)

* **Dependency Update**: Update to smithy-go v1.32.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.27.2 (2026-12-17)

* **Dependency Update**: Bump minimum Go version to 1.25.
* **Dependency Update**: Update to smithy-go v1.31.2.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.27.1 (2026-12-15)

* **Dependency Update**: Update to smithy-go v1.31.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.27.0 (2026-12-14)

* **Feature**: Add new cred caching refresh/invalidate behavior for in scope credential providers
* **Dependency Update**: Update to smithy-go v1.30.0.
* **Dependency Update**: Update to smithy-go v1.30.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.26.0 (2026-12-09)

* **Feature**: Build the legacy endpoint partition tables and region regular expressions lazily on first use instead of at package initialization, which reduces startup allocations and binary size.
* **Feature**: Reduce the size of generated schema code. This does not change client behavior or the exported API.

# v1.25.10 (2026-12-08)

* **Dependency Update**: Update to smithy-go v1.29.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.9 (2026-12-01)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.8 (2026-11-27)

* **Dependency Update**: Update smithy-go to v1.28.11
* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.7 (2026-11-25)

* **Dependency Update**: Update to smithy-go v1.28.10.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.6 (2026-11-10)

* **Dependency Update**: Update to smithy-go v1.28.9.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.5 (2026-11-06)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.4 (2026-11-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.3 (2026-11-04)

* **Dependency Update**: Update to smithy-go v1.28.8.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.2 (2026-10-30)

* **Bug Fix**: Fix malformed JSON when serializing nil lists or maps in union members, map values, and list elements.

# v1.25.1 (2026-10-27)

* **Dependency Update**: Update to smithy-go v1.28.7.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.0 (2026-10-22)

* **Feature**: Enable schema-based (de)serialization for this service.
* **Bug Fix**: Update smithy-go to v1.28.6
* **Dependency Update**: Updated to the latest SDK module versions

# v1.24.0 (2026-10-20)

* **Feature**: Enable schema-based (de)serialization for this service.

# v1.23.4 (2026-10-09.2)

* **Dependency Update**: Update to smithy-go v1.28.5.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.23.3 (2026-10-08)

* **Dependency Update**: Update to smithy-go v1.28.4.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.23.2 (2026-10-06)

* No change notes available for this release.

# v1.23.1 (2026-09-24)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.23.0 (2026-09-09)

* **Feature**: Stop registering the `retry.MetricsHeader` middleware in generated clients. The `Amz-Sdk-Request` header is now set by the retry middleware itself.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.22.0 (2026-09-04)

* **Feature**: Stop registering the `spanRetryLoop` middleware in generated clients. The retry loop's tracing span is now opened by the retry middleware itself.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.21.0 (2026-08-31.2)

* **Feature**: Stop registering the `SetCredentialSourceMiddleware` middleware in generated clients. Credential source user agent features are now set when the client's middleware stack is constructed.

# v1.20.1 (2026-08-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.20.0 (2026-08-27)

* **Feature**: Support connection read timeouts in the SDK. This is currently available on an opt-in basis by setting env `AWS_ENABLE_DEFAULT_SOCKET_TIMEOUT_2026=true`.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.19.0 (2026-08-26)

* **Feature**: Stop registering the `ComputeContentLength` middleware in generated clients. `Content-Length` is now set when the request body is set via `SetStream`.
* **Dependency Update**: Update to smithy-go v1.28.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.8 (2026-08-25)

* **Dependency Update**: Update to smithy-go v1.27.10.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.7 (2026-08-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.6 (2026-08-14)

* **Dependency Update**: Update to smithy-go v1.27.8.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.5 (2026-08-10)

* **Dependency Update**: Update to smithy-go v1.27.7.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.4 (2026-08-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.3 (2026-07-31.2)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.27.6 to fix various serde issues in HTTP binding services.

# v1.18.2 (2026-07-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.1 (2026-07-28)

* **Dependency Update**: Update to smithy-go v1.27.5.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.0 (2026-07-21)

* **Feature**: Add an option to clients to disable clock skew
* **Dependency Update**: Updated to the latest SDK module versions

# v1.17.1 (2026-07-13)

* No change notes available for this release.

# v1.17.0 (2026-07-06)

* **Feature**: Add request serialization snapshot tests.

# v1.16.8 (2026-07-01)

* **Bug Fix**: Bump smithy-go to 1.27.3, fix JSON encorder for document.Number, endpoint host label format validation and CBOR union serialization on new serde
* **Dependency Update**: Updated to the latest SDK module versions

# v1.16.7 (2026-06-29)

* No change notes available for this release.

# v1.16.6 (2026-06-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.16.5 (2026-06-05.2)

* **Bug Fix**: Undo the initial wave of schema-serde releases due to several customer-reported regressions.

# v1.16.4 (2026-06-04)

* **Dependency Update**: Update to smithy-go v1.27.1 to fix several union-related deserialization bugs in schema-serde-enabled services.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.16.3 (2026-06-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.16.2 (2026-06-02)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.16.1 (2026-05-29)

* **Dependency Update**: Update to smithy-go v1.26.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.16.0 (2026-05-28)

* **Feature**: AWS Control Catalog - Added GovernedProviders response field and inclusion filter to GetControl and ListControls APIs to identify and filter by cloud provider. Added ParameterRequirementSummary response field indicating parameter requirements.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.15.0 (2026-05-26)

* **Feature**: Adding new BDD representation of endpoint ruleset

# v1.14.11 (2026-04-29)

* **Dependency Update**: Update to smithy-go v1.25.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.14.10 (2026-04-17)

* **Dependency Update**: Bump smithy-go to 1.25.0 to support endpointBdd trait
* **Dependency Update**: Updated to the latest SDK module versions

# v1.14.9 (2026-03-26)

* **Bug Fix**: Fix a bug where a recorded clock skew could persist on the client even if the client and server clock ended up realigning.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.14.8 (2026-03-13)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.14.7 (2026-03-03)

* **Dependency Update**: Bump minimum Go version to 1.24
* **Dependency Update**: Updated to the latest SDK module versions

# v1.14.6 (2026-02-23)

* **Documentation**: Updated ExemptedPrincipalArns parameter documentation for improved accuracy
* **Dependency Update**: Updated to the latest SDK module versions

# v1.14.5 (2026-01-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.14.4 (2025-12-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.14.3 (2025-12-02)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.24.0. Notably this version of the library reduces the allocation footprint of the middleware system. We observe a ~10% reduction in allocations per SDK call with this change.

# v1.14.2 (2025-11-25)

* **Bug Fix**: Add error check for endpoint param binding during auth scheme resolution to fix panic reported in #3234

# v1.14.1 (2025-11-19.2)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.14.0 (2025-11-13)

* **Feature**: Added support for related control mappings with new RELATED_CONTROL mapping type in ListControlMappings API.

# v1.13.12 (2025-11-12)

* **Bug Fix**: Further reduce allocation overhead when the metrics system isn't in-use.
* **Bug Fix**: Reduce allocation overhead when the client doesn't have any HTTP interceptors configured.
* **Bug Fix**: Remove blank trace spans towards the beginning of the request that added no additional information. This conveys a slight reduction in overall allocations.

# v1.13.11 (2025-11-11)

* **Bug Fix**: Return validation error if input region is not a valid host label.

# v1.13.10 (2025-11-04)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.23.2 which should convey some passive reduction of overall allocations, especially when not using the metrics system.

# v1.13.9 (2025-10-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.13.8 (2025-10-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.13.7 (2025-10-16)

* **Dependency Update**: Bump minimum Go version to 1.23.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.13.6 (2025-09-26)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.13.5 (2025-09-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.13.4 (2025-09-10)

* No change notes available for this release.

# v1.13.3 (2025-09-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.13.2 (2025-08-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.13.1 (2025-08-27)

* **Dependency Update**: Update to smithy-go v1.23.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.13.0 (2025-08-26)

* **Feature**: Remove incorrect endpoint tests

# v1.12.2 (2025-08-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.12.1 (2025-08-20)

* **Bug Fix**: Remove unused deserialization code.

# v1.12.0 (2025-08-11)

* **Feature**: Add support for configuring per-service Options via callback on global config.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.11.0 (2025-08-04)

* **Feature**: Support configurable auth scheme preferences in service clients via AWS_AUTH_SCHEME_PREFERENCE in the environment, auth_scheme_preference in the config file, and through in-code settings on LoadDefaultConfig and client constructor methods.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.1 (2025-07-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.0 (2025-07-28)

* **Feature**: Add support for HTTP interceptors.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.9.2 (2025-07-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.9.1 (2025-06-17)

* **Dependency Update**: Update to smithy-go v1.22.4.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.9.0 (2025-06-11)

* **Feature**: Introduced ListControlMappings API that retrieves control mappings. Added control aliases and governed resources fields in GetControl and ListControls APIs. New filtering capability in ListControls API, with implementation identifiers and implementation types.

# v1.8.1 (2025-06-10)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.8.0 (2025-04-09)

* **Feature**: The GetControl API now surfaces a control's Severity, CreateTime, and Identifier for a control's Implementation. The ListControls API now surfaces a control's Behavior, Severity, CreateTime, and Identifier for a control's Implementation.

# v1.7.3 (2025-04-03)

* No change notes available for this release.

# v1.7.2 (2025-03-20)

* **Documentation**: Add ExemptAssumeRoot parameter to adapt for new AWS AssumeRoot capability.

# v1.7.1 (2025-03-04.2)

* **Bug Fix**: Add assurance test for operation order.

# v1.7.0 (2025-02-27)

* **Feature**: Track credential providers via User-Agent Feature ids
* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.12 (2025-02-18)

* **Bug Fix**: Bump go version to 1.22
* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.11 (2025-02-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.10 (2025-01-31)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.9 (2025-01-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.8 (2025-01-24)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.22.2.

# v1.6.7 (2025-01-17)

* **Bug Fix**: Fix bug where credentials weren't refreshed during retry loop.

# v1.6.6 (2025-01-15)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.5 (2025-01-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.4 (2024-12-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.3 (2024-12-11)

* **Documentation**: Minor documentation updates to the content of ImplementationDetails object part of the Control Catalog GetControl API

# v1.6.2 (2024-12-02)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.1 (2024-11-18)

* **Dependency Update**: Update to smithy-go v1.22.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.0 (2024-11-08)

* **Feature**: AWS Control Catalog GetControl public API returns additional data in output, including Implementation and Parameters

# v1.5.5 (2024-11-07)

* **Bug Fix**: Adds case-insensitive handling of error message fields in service responses

# v1.5.4 (2024-11-06)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.5.3 (2024-10-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.5.2 (2024-10-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.5.1 (2024-10-07)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.5.0 (2024-10-04)

* **Feature**: Add support for HTTP client metrics.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.4.4 (2024-10-03)

* No change notes available for this release.

# v1.4.3 (2024-09-27)

* No change notes available for this release.

# v1.4.2 (2024-09-25)

* No change notes available for this release.

# v1.4.1 (2024-09-23)

* No change notes available for this release.

# v1.4.0 (2024-09-20)

* **Feature**: Add tracing and metrics support to service clients.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.3.4 (2024-09-17)

* **Bug Fix**: **BREAKFIX**: Only generate AccountIDEndpointMode config for services that use it. This is a compiler break, but removes no actual functionality, as no services currently use the account ID in endpoint resolution.

# v1.3.3 (2024-09-04)

* No change notes available for this release.

# v1.3.2 (2024-09-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.3.1 (2024-08-15)

* **Dependency Update**: Bump minimum Go version to 1.21.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.3.0 (2024-08-01)

* **Feature**: AWS Control Tower provides two new public APIs controlcatalog:ListControls and controlcatalog:GetControl under controlcatalog service namespace, which enable customers to programmatically retrieve control metadata of available controls.

# v1.2.3 (2024-07-10.2)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.2.2 (2024-07-10)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.2.1 (2024-06-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.2.0 (2024-06-26)

* **Feature**: Support list-of-string endpoint parameter.

# v1.1.1 (2024-06-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.1.0 (2024-06-18)

* **Feature**: Track usage of various AWS SDK features in user-agent string.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.7 (2024-06-17)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.6 (2024-06-07)

* **Bug Fix**: Add clock skew correction on all service clients
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.5 (2024-06-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.4 (2024-05-23)

* No change notes available for this release.

# v1.0.3 (2024-05-16)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.2 (2024-05-15)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.1 (2024-05-08)

* **Bug Fix**: GoDoc improvement

# v1.0.0 (2024-04-08)

* **Release**: New AWS service client module
* **Feature**: This is the initial SDK release for AWS Control Catalog, a central catalog for AWS managed controls. This release includes 3 new APIs - ListDomains, ListObjectives, and ListCommonControls - that vend high-level data to categorize controls across the AWS platform.

