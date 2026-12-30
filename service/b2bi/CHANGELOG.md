# v1.0.0-preview.154 (2026-12-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.153 (2026-12-29)

* **Dependency Update**: Update to smithy-go v1.33.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.152 (2026-12-28)

* **Dependency Update**: Update to smithy-go v1.33.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.151 (2026-12-22)

* **Dependency Update**: Update to smithy-go v1.32.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.150 (2026-12-17)

* **Dependency Update**: Bump minimum Go version to 1.25.
* **Dependency Update**: Update to smithy-go v1.31.2.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.149 (2026-12-15)

* **Dependency Update**: Update to smithy-go v1.31.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.148 (2026-12-14)

* **Feature**: Add new cred caching refresh/invalidate behavior for in scope credential providers
* **Dependency Update**: Update to smithy-go v1.30.0.
* **Dependency Update**: Update to smithy-go v1.30.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.147 (2026-12-09)

* **Feature**: Build the legacy endpoint partition tables and region regular expressions lazily on first use instead of at package initialization, which reduces startup allocations and binary size.
* **Feature**: Reduce the size of generated schema code. This does not change client behavior or the exported API.

# v1.0.0-preview.146 (2026-12-08)

* **Dependency Update**: Update to smithy-go v1.29.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.145 (2026-12-01)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.144 (2026-11-27)

* **Dependency Update**: Update smithy-go to v1.28.11
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.143 (2026-11-25)

* **Dependency Update**: Update to smithy-go v1.28.10.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.142 (2026-11-10)

* **Dependency Update**: Update to smithy-go v1.28.9.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.141 (2026-11-06)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.140 (2026-11-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.139 (2026-11-04)

* **Dependency Update**: Update to smithy-go v1.28.8.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.138 (2026-10-30)

* **Bug Fix**: Fix malformed JSON when serializing nil lists or maps in union members, map values, and list elements.

# v1.0.0-preview.137 (2026-10-27)

* **Dependency Update**: Update to smithy-go v1.28.7.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.136 (2026-10-22)

* **Bug Fix**: Update smithy-go to v1.28.6
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.135 (2026-10-19)

* **Bug Fix**: Allow lists with null values to deserialize into its zero value instead of failing

# v1.0.0-preview.134 (2026-10-09.2)

* **Dependency Update**: Update to smithy-go v1.28.5.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.133 (2026-10-08)

* **Dependency Update**: Update to smithy-go v1.28.4.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.132 (2026-10-06)

* No change notes available for this release.

# v1.0.0-preview.131 (2026-09-24)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.130 (2026-09-15)

* **Feature**: Enable schema-based (de)serialization for this service.

# v1.0.0-preview.129 (2026-09-09)

* **Feature**: Stop registering the `retry.MetricsHeader` middleware in generated clients. The `Amz-Sdk-Request` header is now set by the retry middleware itself.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.128 (2026-09-04)

* **Feature**: Stop registering the `spanRetryLoop` middleware in generated clients. The retry loop's tracing span is now opened by the retry middleware itself.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.127 (2026-08-31.2)

* **Feature**: Stop registering the `SetCredentialSourceMiddleware` middleware in generated clients. Credential source user agent features are now set when the client's middleware stack is constructed.

# v1.0.0-preview.126 (2026-08-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.125 (2026-08-27)

* **Feature**: Support connection read timeouts in the SDK. This is currently available on an opt-in basis by setting env `AWS_ENABLE_DEFAULT_SOCKET_TIMEOUT_2026=true`.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.124 (2026-08-26)

* **Feature**: Stop registering the `ComputeContentLength` middleware in generated clients. `Content-Length` is now set when the request body is set via `SetStream`.
* **Dependency Update**: Update to smithy-go v1.28.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.123 (2026-08-25)

* **Dependency Update**: Update to smithy-go v1.27.10.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.122 (2026-08-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.121 (2026-08-14)

* **Dependency Update**: Update to smithy-go v1.27.8.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.120 (2026-08-10)

* **Dependency Update**: Update to smithy-go v1.27.7.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.119 (2026-08-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.118 (2026-07-31.2)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.27.6 to fix various serde issues in HTTP binding services.

# v1.0.0-preview.117 (2026-07-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.116 (2026-07-28)

* **Dependency Update**: Update to smithy-go v1.27.5.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.115 (2026-07-21)

* **Feature**: Add an option to clients to disable clock skew
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.114 (2026-07-13)

* No change notes available for this release.

# v1.0.0-preview.113 (2026-07-06)

* **Feature**: Add request serialization snapshot tests.

# v1.0.0-preview.112 (2026-07-01)

* **Bug Fix**: Bump smithy-go to 1.27.3, fix JSON encorder for document.Number, endpoint host label format validation and CBOR union serialization on new serde
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.111 (2026-06-29)

* No change notes available for this release.

# v1.0.0-preview.110 (2026-06-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.109 (2026-06-05.2)

* **Bug Fix**: Undo the initial wave of schema-serde releases due to several customer-reported regressions.

# v1.0.0-preview.108 (2026-06-04)

* **Dependency Update**: Update to smithy-go v1.27.1 to fix several union-related deserialization bugs in schema-serde-enabled services.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.107 (2026-06-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.106 (2026-06-02)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.105 (2026-05-29)

* **Dependency Update**: Update to smithy-go v1.26.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.104 (2026-05-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.103 (2026-05-22)

* **Feature**: Adding new BDD representation of endpoint ruleset

# v1.0.0-preview.102 (2026-04-29)

* **Dependency Update**: Update to smithy-go v1.25.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.101 (2026-04-17)

* **Dependency Update**: Bump smithy-go to 1.25.0 to support endpointBdd trait
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.100 (2026-03-26)

* **Bug Fix**: Fix a bug where a recorded clock skew could persist on the client even if the client and server clock ended up realigning.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.99 (2026-03-13)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.98 (2026-03-03)

* **Dependency Update**: Bump minimum Go version to 1.24
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.97 (2026-02-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.96 (2026-01-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.95 (2025-12-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.94 (2025-12-02)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.24.0. Notably this version of the library reduces the allocation footprint of the middleware system. We observe a ~10% reduction in allocations per SDK call with this change.

# v1.0.0-preview.93 (2025-11-25)

* **Bug Fix**: Add error check for endpoint param binding during auth scheme resolution to fix panic reported in #3234

# v1.0.0-preview.92 (2025-11-19.2)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.91 (2025-11-12)

* **Bug Fix**: Further reduce allocation overhead when the metrics system isn't in-use.
* **Bug Fix**: Reduce allocation overhead when the client doesn't have any HTTP interceptors configured.
* **Bug Fix**: Remove blank trace spans towards the beginning of the request that added no additional information. This conveys a slight reduction in overall allocations.

# v1.0.0-preview.90 (2025-11-11)

* **Bug Fix**: Return validation error if input region is not a valid host label.

# v1.0.0-preview.89 (2025-11-04)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.23.2 which should convey some passive reduction of overall allocations, especially when not using the metrics system.

# v1.0.0-preview.88 (2025-10-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.87 (2025-10-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.86 (2025-10-16)

* **Dependency Update**: Bump minimum Go version to 1.23.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.85 (2025-09-26)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.84 (2025-09-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.83 (2025-09-10)

* No change notes available for this release.

# v1.0.0-preview.82 (2025-09-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.81 (2025-08-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.80 (2025-08-27)

* **Dependency Update**: Update to smithy-go v1.23.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.79 (2025-08-25)

* **Feature**: Updated APIs to support custom validation rules.

# v1.0.0-preview.78 (2025-08-22)

* **Feature**: Remove incorrect endpoint tests

# v1.0.0-preview.77 (2025-08-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.76 (2025-08-20)

* **Bug Fix**: Remove unused deserialization code.

# v1.0.0-preview.75 (2025-08-11)

* **Feature**: Add support for configuring per-service Options via callback on global config.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.74 (2025-08-04)

* **Feature**: Support configurable auth scheme preferences in service clients via AWS_AUTH_SCHEME_PREFERENCE in the environment, auth_scheme_preference in the config file, and through in-code settings on LoadDefaultConfig and client constructor methods.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.73 (2025-07-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.72 (2025-07-28)

* **Feature**: Add support for HTTP interceptors.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.71 (2025-07-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.70 (2025-06-30)

* **Feature**: Updated APIs to support inbound EDI split capabilities and additional Partnership-level configurations of generated EDI files' contents and format.

# v1.0.0-preview.69 (2025-06-17)

* **Dependency Update**: Update to smithy-go v1.22.4.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.68 (2025-06-10)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.67 (2025-04-03)

* No change notes available for this release.

# v1.0.0-preview.66 (2025-03-04.2)

* **Bug Fix**: Add assurance test for operation order.

# v1.0.0-preview.65 (2025-02-27)

* **Feature**: Track credential providers via User-Agent Feature ids
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.64 (2025-02-18)

* **Bug Fix**: Bump go version to 1.22
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.63 (2025-02-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.62 (2025-01-31)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.61 (2025-01-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.60 (2025-01-24)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.22.2.

# v1.0.0-preview.59 (2025-01-17)

* **Bug Fix**: Fix bug where credentials weren't refreshed during retry loop.

# v1.0.0-preview.58 (2025-01-15)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.57 (2025-01-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.56 (2024-12-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.55 (2024-12-02)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.54 (2024-11-19)

* **Feature**: Add new X12 transactions sets and versions

# v1.0.0-preview.53 (2024-11-18)

* **Dependency Update**: Update to smithy-go v1.22.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.52 (2024-11-13)

* **Feature**: This release adds a GenerateMapping API to allow generation of JSONata or XSLT transformer code based on input and output samples.

# v1.0.0-preview.51 (2024-11-07)

* **Bug Fix**: Adds case-insensitive handling of error message fields in service responses

# v1.0.0-preview.50 (2024-11-06)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.49 (2024-10-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.48 (2024-10-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.47 (2024-10-07)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.46 (2024-10-04)

* **Feature**: Add support for HTTP client metrics.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.45 (2024-10-03)

* No change notes available for this release.

# v1.0.0-preview.44 (2024-10-02)

* **Feature**: Added and updated APIs to support outbound EDI transformations

# v1.0.0-preview.43 (2024-09-27)

* No change notes available for this release.

# v1.0.0-preview.42 (2024-09-25)

* No change notes available for this release.

# v1.0.0-preview.41 (2024-09-23)

* No change notes available for this release.

# v1.0.0-preview.40 (2024-09-20)

* **Feature**: Add tracing and metrics support to service clients.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.39 (2024-09-17)

* **Bug Fix**: **BREAKFIX**: Only generate AccountIDEndpointMode config for services that use it. This is a compiler break, but removes no actual functionality, as no services currently use the account ID in endpoint resolution.

# v1.0.0-preview.38 (2024-09-04)

* No change notes available for this release.

# v1.0.0-preview.37 (2024-09-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.36 (2024-08-15)

* **Dependency Update**: Bump minimum Go version to 1.21.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.35 (2024-07-10.2)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.34 (2024-07-10)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.33 (2024-06-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.32 (2024-06-26)

* **Feature**: Support list-of-string endpoint parameter.

# v1.0.0-preview.31 (2024-06-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.30 (2024-06-18)

* **Feature**: Track usage of various AWS SDK features in user-agent string.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.29 (2024-06-17)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.28 (2024-06-07)

* **Feature**: Added exceptions to B2Bi List operations and ConflictException to B2Bi StartTransformerJob operation. Also made capabilities field explicitly required when creating a Partnership.
* **Bug Fix**: Add clock skew correction on all service clients
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.27 (2024-06-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.26 (2024-05-23)

* No change notes available for this release.

# v1.0.0-preview.25 (2024-05-16)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.24 (2024-05-15)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.23 (2024-05-08)

* **Bug Fix**: GoDoc improvement

# v1.0.0-preview.22 (2024-05-07)

* **Documentation**: Documentation update to clarify the MappingTemplate definition.

# v1.0.0-preview.21 (2024-04-04)

* **Feature**: Adding support for X12 5010 HIPAA EDI version and associated transaction sets.

# v1.0.0-preview.20 (2024-03-29)

* **Feature**: Supporting new EDI X12 transaction sets for X12 versions 4010, 4030, and 5010.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.19 (2024-03-18)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.18 (2024-03-07)

* **Bug Fix**: Remove dependency on go-cmp.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.17 (2024-02-23)

* **Bug Fix**: Move all common, SDK-side middleware stack ops into the service client module to prevent cross-module compatibility issues in the future.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.16 (2024-02-22)

* **Feature**: Add middleware stack snapshot tests.

# v1.0.0-preview.15 (2024-02-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.14 (2024-02-20)

* **Bug Fix**: When sourcing values for a service's `EndpointParameters`, the lack of a configured region (i.e. `options.Region == ""`) will now translate to a `nil` value for `EndpointParameters.Region` instead of a pointer to the empty string `""`. This will result in a much more explicit error when calling an operation instead of an obscure hostname lookup failure.

# v1.0.0-preview.13 (2024-02-15)

* **Bug Fix**: Correct failure to determine the error type in awsJson services that could occur when errors were modeled with a non-string `code` field.

# v1.0.0-preview.12 (2024-02-13)

* **Feature**: Bump minimum Go version to 1.20 per our language support policy.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.11 (2024-01-18)

* **Feature**: Increasing TestMapping inputFileContent file size limit to 5MB and adding file size limit 250KB for TestParsing input file. This release also includes exposing InternalServerException for Tag APIs.

# v1.0.0-preview.10 (2024-01-04)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.9 (2023-12-14)

* **Documentation**: Documentation updates for AWS B2B Data Interchange

# v1.0.0-preview.8 (2023-12-08)

* **Bug Fix**: Reinstate presence of default Retryer in functional options, but still respect max attempts set therein.

# v1.0.0-preview.7 (2023-12-07)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.6 (2023-12-06)

* **Bug Fix**: Restore pre-refactor auth behavior where all operations could technically be performed anonymously.

# v1.0.0-preview.5 (2023-12-01)

* **Bug Fix**: Correct wrapping of errors in authentication workflow.
* **Bug Fix**: Correctly recognize cache-wrapped instances of AnonymousCredentials at client construction.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.4 (2023-11-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.3 (2023-11-29)

* **Feature**: Expose Options() accessor on service clients.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.2 (2023-11-28.2)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0-preview.1 (2023-11-28)

* No change notes available for this release.

# v1.0.0-preview (2023-11-27.2)

* **Feature**: This is the initial SDK release for AWS B2B Data Interchange.

