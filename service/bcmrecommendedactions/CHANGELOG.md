# v1.14.6 (2026-12-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.14.5 (2026-12-29)

* **Dependency Update**: Update to smithy-go v1.33.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.14.4 (2026-12-28)

* **Dependency Update**: Update to smithy-go v1.33.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.14.3 (2026-12-22)

* **Dependency Update**: Update to smithy-go v1.32.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.14.2 (2026-12-17)

* **Dependency Update**: Bump minimum Go version to 1.25.
* **Dependency Update**: Update to smithy-go v1.31.2.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.14.1 (2026-12-15)

* **Dependency Update**: Update to smithy-go v1.31.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.14.0 (2026-12-14)

* **Feature**: Add new cred caching refresh/invalidate behavior for in scope credential providers
* **Dependency Update**: Update to smithy-go v1.30.0.
* **Dependency Update**: Update to smithy-go v1.30.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.13.0 (2026-12-09)

* **Feature**: Build the legacy endpoint partition tables and region regular expressions lazily on first use instead of at package initialization, which reduces startup allocations and binary size.
* **Feature**: Reduce the size of generated schema code. This does not change client behavior or the exported API.

# v1.12.16 (2026-12-08)

* **Dependency Update**: Update to smithy-go v1.29.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.12.15 (2026-12-01)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.12.14 (2026-11-27)

* **Dependency Update**: Update smithy-go to v1.28.11
* **Dependency Update**: Updated to the latest SDK module versions

# v1.12.13 (2026-11-25)

* **Dependency Update**: Update to smithy-go v1.28.10.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.12.12 (2026-11-10)

* **Dependency Update**: Update to smithy-go v1.28.9.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.12.11 (2026-11-06)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.12.10 (2026-11-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.12.9 (2026-11-04)

* **Dependency Update**: Update to smithy-go v1.28.8.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.12.8 (2026-10-30)

* **Bug Fix**: Fix malformed JSON when serializing nil lists or maps in union members, map values, and list elements.

# v1.12.7 (2026-10-27)

* **Dependency Update**: Update to smithy-go v1.28.7.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.12.6 (2026-10-22)

* **Bug Fix**: Update smithy-go to v1.28.6
* **Dependency Update**: Updated to the latest SDK module versions

# v1.12.5 (2026-10-19)

* **Bug Fix**: Allow lists with null values to deserialize into its zero value instead of failing

# v1.12.4 (2026-10-09.2)

* **Dependency Update**: Update to smithy-go v1.28.5.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.12.3 (2026-10-08)

* **Dependency Update**: Update to smithy-go v1.28.4.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.12.2 (2026-10-06)

* No change notes available for this release.

# v1.12.1 (2026-09-24)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.12.0 (2026-09-15)

* **Feature**: Enable schema-based (de)serialization for this service.

# v1.11.0 (2026-09-09)

* **Feature**: Stop registering the `retry.MetricsHeader` middleware in generated clients. The `Amz-Sdk-Request` header is now set by the retry middleware itself.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.0 (2026-09-04)

* **Feature**: Stop registering the `spanRetryLoop` middleware in generated clients. The retry loop's tracing span is now opened by the retry middleware itself.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.9.0 (2026-08-31.2)

* **Feature**: Stop registering the `SetCredentialSourceMiddleware` middleware in generated clients. Credential source user agent features are now set when the client's middleware stack is constructed.

# v1.8.1 (2026-08-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.8.0 (2026-08-27)

* **Feature**: Support connection read timeouts in the SDK. This is currently available on an opt-in basis by setting env `AWS_ENABLE_DEFAULT_SOCKET_TIMEOUT_2026=true`.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.7.0 (2026-08-26)

* **Feature**: Stop registering the `ComputeContentLength` middleware in generated clients. `Content-Length` is now set when the request body is set via `SetStream`.
* **Dependency Update**: Update to smithy-go v1.28.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.6 (2026-08-25)

* **Dependency Update**: Update to smithy-go v1.27.10.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.5 (2026-08-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.4 (2026-08-14)

* **Dependency Update**: Update to smithy-go v1.27.8.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.3 (2026-08-10)

* **Dependency Update**: Update to smithy-go v1.27.7.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.2 (2026-08-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.1 (2026-07-31.2)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.27.6 to fix various serde issues in HTTP binding services.

# v1.6.0 (2026-07-31)

* **Feature**: Removing Smithy RPC v2 CBOR support that was added in previous SDK release.

# v1.5.2 (2026-07-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.5.1 (2026-07-28)

* **Dependency Update**: Update to smithy-go v1.27.5.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.5.0 (2026-07-23)

* **Feature**: This release adds Smithy RPC v2 CBOR as an additional protocol alongside the existing AWS JSON 1.0. The SDK will prioritize its most performant protocol.

# v1.4.0 (2026-07-21)

* **Feature**: Add an option to clients to disable clock skew
* **Dependency Update**: Updated to the latest SDK module versions

# v1.3.1 (2026-07-13)

* No change notes available for this release.

# v1.3.0 (2026-07-06)

* **Feature**: Add request serialization snapshot tests.

# v1.2.9 (2026-07-01)

* **Bug Fix**: Bump smithy-go to 1.27.3, fix JSON encorder for document.Number, endpoint host label format validation and CBOR union serialization on new serde
* **Dependency Update**: Updated to the latest SDK module versions

# v1.2.8 (2026-06-29)

* No change notes available for this release.

# v1.2.7 (2026-06-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.2.6 (2026-06-05.2)

* **Bug Fix**: Undo the initial wave of schema-serde releases due to several customer-reported regressions.

# v1.2.5 (2026-06-04)

* **Dependency Update**: Update to smithy-go v1.27.1 to fix several union-related deserialization bugs in schema-serde-enabled services.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.2.4 (2026-06-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.2.3 (2026-06-02)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.2.2 (2026-05-29)

* **Dependency Update**: Update to smithy-go v1.26.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.2.1 (2026-05-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.2.0 (2026-05-22)

* **Feature**: Adding new BDD representation of endpoint ruleset

# v1.1.7 (2026-04-29)

* **Dependency Update**: Update to smithy-go v1.25.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.1.6 (2026-04-17)

* **Dependency Update**: Bump smithy-go to 1.25.0 to support endpointBdd trait
* **Dependency Update**: Updated to the latest SDK module versions

# v1.1.5 (2026-03-26)

* **Bug Fix**: Fix a bug where a recorded clock skew could persist on the client even if the client and server clock ended up realigning.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.1.4 (2026-03-13)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.1.3 (2026-03-03)

* **Dependency Update**: Bump minimum Go version to 1.24
* **Dependency Update**: Updated to the latest SDK module versions

# v1.1.2 (2026-02-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.1.1 (2026-01-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.1.0 (2025-12-12)

* **Feature**: Added new freetier action types to RecommendedAction.type.

# v1.0.18 (2025-12-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.17 (2025-12-02)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.24.0. Notably this version of the library reduces the allocation footprint of the middleware system. We observe a ~10% reduction in allocations per SDK call with this change.

# v1.0.16 (2025-11-25)

* **Bug Fix**: Add error check for endpoint param binding during auth scheme resolution to fix panic reported in #3234

# v1.0.15 (2025-11-19.2)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.14 (2025-11-12)

* **Bug Fix**: Further reduce allocation overhead when the metrics system isn't in-use.
* **Bug Fix**: Reduce allocation overhead when the client doesn't have any HTTP interceptors configured.
* **Bug Fix**: Remove blank trace spans towards the beginning of the request that added no additional information. This conveys a slight reduction in overall allocations.

# v1.0.13 (2025-11-11)

* **Bug Fix**: Return validation error if input region is not a valid host label.

# v1.0.12 (2025-11-04)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.23.2 which should convey some passive reduction of overall allocations, especially when not using the metrics system.

# v1.0.11 (2025-10-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.10 (2025-10-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.9 (2025-10-16)

* **Dependency Update**: Bump minimum Go version to 1.23.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.8 (2025-09-26)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.7 (2025-09-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.6 (2025-09-10)

* No change notes available for this release.

# v1.0.5 (2025-09-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.4 (2025-08-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.3 (2025-08-27)

* **Dependency Update**: Update to smithy-go v1.23.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.2 (2025-08-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.1 (2025-08-20)

* **Bug Fix**: Remove unused deserialization code.

# v1.0.0 (2025-08-14)

* **Release**: New AWS service client module
* **Feature**: Initial SDK release for AWS Billing and Cost Management Recommended Actions.

