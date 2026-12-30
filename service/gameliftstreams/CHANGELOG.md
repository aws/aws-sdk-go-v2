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

# v1.26.1 (2026-12-10)

* No change notes available for this release.

# v1.26.0 (2026-12-09)

* **Feature**: Build the legacy endpoint partition tables and region regular expressions lazily on first use instead of at package initialization, which reduces startup allocations and binary size.
* **Feature**: Reduce the size of generated schema code. This does not change client behavior or the exported API.

# v1.25.4 (2026-12-08)

* **Dependency Update**: Update to smithy-go v1.29.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.3 (2026-12-01)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.2 (2026-11-27)

* **Dependency Update**: Update smithy-go to v1.28.11
* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.1 (2026-11-25)

* **Dependency Update**: Update to smithy-go v1.28.10.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.0 (2026-11-12)

* **Feature**: Adds support for ApplicationStartedAt on stream sessions, a timestamp that indicates when the application launched for the stream session, returned by GetStreamSession and StartStreamSession. Also added streamingStartedAt and streamingEndedAt.

# v1.24.6 (2026-11-10)

* **Dependency Update**: Update to smithy-go v1.28.9.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.24.5 (2026-11-06)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.24.4 (2026-11-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.24.3 (2026-11-04)

* **Dependency Update**: Update to smithy-go v1.28.8.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.24.2 (2026-10-30)

* **Bug Fix**: Fix malformed JSON when serializing nil lists or maps in union members, map values, and list elements.

# v1.24.1 (2026-10-27)

* **Dependency Update**: Update to smithy-go v1.28.7.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.24.0 (2026-10-22)

* **Feature**: Enable schema-based (de)serialization for this service.
* **Bug Fix**: Update smithy-go to v1.28.6
* **Dependency Update**: Updated to the latest SDK module versions

# v1.23.0 (2026-10-20)

* **Feature**: Enable schema-based (de)serialization for this service.

# v1.22.4 (2026-10-09.2)

* **Dependency Update**: Update to smithy-go v1.28.5.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.22.3 (2026-10-08)

* **Dependency Update**: Update to smithy-go v1.28.4.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.22.2 (2026-10-06)

* No change notes available for this release.

# v1.22.1 (2026-09-24)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.22.0 (2026-09-09)

* **Feature**: Stop registering the `retry.MetricsHeader` middleware in generated clients. The `Amz-Sdk-Request` header is now set by the retry middleware itself.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.21.0 (2026-09-04)

* **Feature**: Stop registering the `spanRetryLoop` middleware in generated clients. The retry loop's tracing span is now opened by the retry middleware itself.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.20.0 (2026-08-31.2)

* **Feature**: Stop registering the `SetCredentialSourceMiddleware` middleware in generated clients. Credential source user agent features are now set when the client's middleware stack is constructed.

# v1.19.1 (2026-08-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.19.0 (2026-08-27)

* **Feature**: Support connection read timeouts in the SDK. This is currently available on an opt-in basis by setting env `AWS_ENABLE_DEFAULT_SOCKET_TIMEOUT_2026=true`.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.0 (2026-08-26)

* **Feature**: Stop registering the `ComputeContentLength` middleware in generated clients. `Content-Length` is now set when the request body is set via `SetStream`.
* **Dependency Update**: Update to smithy-go v1.28.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.17.6 (2026-08-25)

* **Dependency Update**: Update to smithy-go v1.27.10.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.17.5 (2026-08-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.17.4 (2026-08-14)

* **Dependency Update**: Update to smithy-go v1.27.8.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.17.3 (2026-08-10)

* **Dependency Update**: Update to smithy-go v1.27.7.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.17.2 (2026-08-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.17.1 (2026-07-31.2)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.27.6 to fix various serde issues in HTTP binding services.

# v1.17.0 (2026-07-29)

* **Feature**: Adds ListApplicationShaderCaches API to retrieve shader cache metadata for applications and adds stream URLs, which give end users temporary, unauthenticated access to a stream session in their browser. Includes CreateStreamUrl, GetStreamUrl, ListStreamUrls, and RevokeStreamUrl operations.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.16.1 (2026-07-28)

* **Dependency Update**: Update to smithy-go v1.27.5.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.16.0 (2026-07-23)

* **Feature**: GameLift Streams now supports configuring a custom aspect ratio per stream session to accommodate different player devices. Supported aspect ratios include landscape, portrait, and square - delivering a full-screen experience without letterboxing or cropping.

# v1.15.0 (2026-07-21)

* **Feature**: Add an option to clients to disable clock skew
* **Dependency Update**: Updated to the latest SDK module versions

# v1.14.0 (2026-07-17)

* **Feature**: Amazon GameLift Streams now supports assigning an IAM role to a stream session, enabling your application to securely access resources in your AWS account, such as Amazon S3 buckets and DynamoDB tables.

# v1.13.1 (2026-07-13)

* No change notes available for this release.

# v1.13.0 (2026-07-06)

* **Feature**: Add request serialization snapshot tests.

# v1.12.0 (2026-07-01)

* **Feature**: Added CreateStreamSessionAdminShell API operation to enable customers to establish secure terminal connections to the live runtime environment of streaming sessions for troubleshooting purposes.
* **Bug Fix**: Bump smithy-go to 1.27.3, fix JSON encorder for document.Number, endpoint host label format validation and CBOR union serialization on new serde
* **Dependency Update**: Updated to the latest SDK module versions

# v1.11.13 (2026-06-29)

* No change notes available for this release.

# v1.11.12 (2026-06-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.11.11 (2026-06-05.2)

* **Bug Fix**: Undo the initial wave of schema-serde releases due to several customer-reported regressions.

# v1.11.10 (2026-06-04)

* **Dependency Update**: Update to smithy-go v1.27.1 to fix several union-related deserialization bugs in schema-serde-enabled services.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.11.9 (2026-06-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.11.8 (2026-06-02)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.11.7 (2026-05-29)

* **Dependency Update**: Update to smithy-go v1.26.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.11.6 (2026-05-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.11.5 (2026-05-22)

* **Documentation**: Added new Gen6 stream classes based on the EC2 G6e instance family. These classes are designed for streaming high-fidelity, graphically demanding games and applications that benefit from additional GPU memory and performance.

# v1.11.4 (2026-04-29)

* **Dependency Update**: Update to smithy-go v1.25.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.11.3 (2026-04-27)

* **Documentation**: Adds Proton 10.0-4 to the list of runtime environment options available when creating an Amazon GameLift Streams application

# v1.11.2 (2026-04-17)

* **Dependency Update**: Bump smithy-go to 1.25.0 to support endpointBdd trait
* **Dependency Update**: Updated to the latest SDK module versions

# v1.11.1 (2026-03-26)

* **Bug Fix**: Fix a bug where a recorded clock skew could persist on the client even if the client and server clock ended up realigning.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.11.0 (2026-03-13)

* **Feature**: Feature launch that enables customers to connect streaming sessions to their own VPCs running in AWS.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.0 (2026-03-06)

* **Feature**: Added new Gen6 stream classes based on the EC2 G6f instance family. These stream classes provide cost-optimized options for streaming well-optimized or lower-fidelity games on Windows environments.

# v1.9.3 (2026-03-03)

* **Dependency Update**: Bump minimum Go version to 1.24
* **Dependency Update**: Updated to the latest SDK module versions

# v1.9.2 (2026-02-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.9.1 (2026-01-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.9.0 (2025-12-17)

* **Feature**: Added new stream group operation parameters for scale-on-demand capacity with automatic prewarming. Added new Gen6 stream classes based on the EC2 G6 instance family. Added new StartStreamSession parameter for exposure of real-time performance stats to clients.

# v1.8.9 (2025-12-09)

* No change notes available for this release.

# v1.8.8 (2025-12-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.8.7 (2025-12-02)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.24.0. Notably this version of the library reduces the allocation footprint of the middleware system. We observe a ~10% reduction in allocations per SDK call with this change.

# v1.8.6 (2025-11-25)

* **Bug Fix**: Add error check for endpoint param binding during auth scheme resolution to fix panic reported in #3234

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

# v1.8.0 (2025-10-28)

* **Feature**: Add stream group expiration date and expired status

# v1.7.0 (2025-10-24)

* **Feature**: Add status reasons for TERMINATED stream sessions

# v1.6.9 (2025-10-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.8 (2025-10-17)

* **Documentation**: Updates documentation to clarify valid application binaries for an Amazon GameLift Streams application and provide descriptions of stream session error status reasons

# v1.6.7 (2025-10-16)

* **Dependency Update**: Bump minimum Go version to 1.23.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.6 (2025-09-26)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.5 (2025-09-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.4 (2025-09-10)

* No change notes available for this release.

# v1.6.3 (2025-09-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.2 (2025-08-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.1 (2025-08-27)

* **Dependency Update**: Update to smithy-go v1.23.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.0 (2025-08-21)

* **Feature**: The default application in a stream group can now be changed at any time using UpdateStreamGroup to update the DefaultApplicationIdentifier.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.5.1 (2025-08-20)

* **Bug Fix**: Remove unused deserialization code.

# v1.5.0 (2025-08-11)

* **Feature**: Add support for configuring per-service Options via callback on global config.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.4.0 (2025-08-08)

* **Feature**: Removed incorrect endpoint tests

# v1.3.1 (2025-08-07)

* **Documentation**: Adds Proton 9.0-2 to the list of runtime environment options available when creating an Amazon GameLift Streams application

# v1.3.0 (2025-08-04)

* **Feature**: Support configurable auth scheme preferences in service clients via AWS_AUTH_SCHEME_PREFERENCE in the environment, auth_scheme_preference in the config file, and through in-code settings on LoadDefaultConfig and client constructor methods.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.2.1 (2025-07-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.2.0 (2025-07-28)

* **Feature**: Add support for HTTP interceptors.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.1.5 (2025-07-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.1.4 (2025-06-17)

* **Dependency Update**: Update to smithy-go v1.22.4.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.1.3 (2025-06-10)

* **Documentation**: Documentation updates for Amazon GameLift Streams to address formatting errors, correct resource ID examples, and update links to other guides
* **Dependency Update**: Updated to the latest SDK module versions

# v1.1.2 (2025-06-06)

* No change notes available for this release.

# v1.1.1 (2025-04-03)

* No change notes available for this release.

# v1.1.0 (2025-03-25)

* **Feature**: Minor updates to improve developer experience.

# v1.0.1 (2025-03-06)

* No change notes available for this release.

# v1.0.0 (2025-03-05)

* **Release**: New AWS service client module
* **Feature**: New Service: Amazon GameLift Streams delivers low-latency game streaming from AWS global infrastructure to virtually any device with a browser at up to 1080p resolution and 60 fps.

