# v1.56.1 (2026-12-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.56.0 (2026-12-29)

* **Feature**: This feature adds an option to MediaPackage v2 TS origin endpoints to write the SAMPLE-AES audio setup information and transport stream timestamp in a single ID3 tag in packed audio segments
* **Dependency Update**: Update to smithy-go v1.33.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.55.4 (2026-12-28)

* **Dependency Update**: Update to smithy-go v1.33.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.55.3 (2026-12-22)

* **Dependency Update**: Update to smithy-go v1.32.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.55.2 (2026-12-17)

* **Dependency Update**: Bump minimum Go version to 1.25.
* **Dependency Update**: Update to smithy-go v1.31.2.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.55.1 (2026-12-15)

* **Dependency Update**: Update to smithy-go v1.31.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.55.0 (2026-12-14)

* **Feature**: Add new cred caching refresh/invalidate behavior for in scope credential providers
* **Dependency Update**: Update to smithy-go v1.30.0.
* **Dependency Update**: Update to smithy-go v1.30.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.54.0 (2026-12-09)

* **Feature**: Build the legacy endpoint partition tables and region regular expressions lazily on first use instead of at package initialization, which reduces startup allocations and binary size.
* **Feature**: Reduce the size of generated schema code. This does not change client behavior or the exported API.

# v1.53.4 (2026-12-08)

* **Dependency Update**: Update to smithy-go v1.29.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.53.3 (2026-12-01)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.53.2 (2026-11-27)

* **Dependency Update**: Update smithy-go to v1.28.11
* **Dependency Update**: Updated to the latest SDK module versions

# v1.53.1 (2026-11-25)

* **Dependency Update**: Update to smithy-go v1.28.10.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.53.0 (2026-11-11)

* **Feature**: This release adds the BandwidthReportingMode setting to DASH manifest configurations, which lets you choose whether the bandwidth attribute of video Representations in the DASH manifest reports the average (default) or peak bitrate of the video track.

# v1.52.5 (2026-11-10)

* **Dependency Update**: Update to smithy-go v1.28.9.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.52.4 (2026-11-06)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.52.3 (2026-11-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.52.2 (2026-11-04)

* **Dependency Update**: Update to smithy-go v1.28.8.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.52.1 (2026-10-30)

* **Bug Fix**: Fix malformed JSON when serializing nil lists or maps in union members, map values, and list elements.

# v1.52.0 (2026-10-27)

* **Feature**: Enable schema-based (de)serialization for this service.
* **Dependency Update**: Update to smithy-go v1.28.7.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.51.4 (2026-10-22)

* **Bug Fix**: Update smithy-go to v1.28.6
* **Dependency Update**: Updated to the latest SDK module versions

# v1.51.3 (2026-10-09.2)

* **Dependency Update**: Update to smithy-go v1.28.5.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.51.2 (2026-10-08)

* **Dependency Update**: Update to smithy-go v1.28.4.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.51.1 (2026-10-06)

* No change notes available for this release.

# v1.51.0 (2026-10-02)

* **Feature**: Dynamic Multiview enables viewers to watch multiple live video streams in a single combined output. Static filter configuration allows users to configure endpoints with layouts and sources without using query parameters. The number of sources per multiview channel has been increased to 50.

# v1.50.1 (2026-09-24)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.50.0 (2026-09-23)

* **Feature**: This release adds support for signalling start and end in the ContentKeyPeriod element in key request from MediaPackageV2

# v1.49.0 (2026-09-09)

* **Feature**: Dynamic Multiview enables viewers to watch multiple live video streams in a single combined output. Viewers can select from 6 preset tiled layouts. Create MediaPackage channels with Input Type MULTIVIEW and configure Available Layouts and Available Sources. See the API Documentation for details.
* **Feature**: Stop registering the `retry.MetricsHeader` middleware in generated clients. The `Amz-Sdk-Request` header is now set by the retry middleware itself.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.48.0 (2026-09-04)

* **Feature**: Stop registering the `spanRetryLoop` middleware in generated clients. The retry loop's tracing span is now opened by the retry middleware itself.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.47.0 (2026-08-31.2)

* **Feature**: Stop registering the `SetCredentialSourceMiddleware` middleware in generated clients. Credential source user agent features are now set when the client's middleware stack is constructed.

# v1.46.1 (2026-08-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.46.0 (2026-08-27)

* **Feature**: Support connection read timeouts in the SDK. This is currently available on an opt-in basis by setting env `AWS_ENABLE_DEFAULT_SOCKET_TIMEOUT_2026=true`.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.45.0 (2026-08-26)

* **Feature**: Stop registering the `ComputeContentLength` middleware in generated clients. `Content-Length` is now set when the request body is set via `SetStream`.
* **Dependency Update**: Update to smithy-go v1.28.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.44.4 (2026-08-25)

* **Dependency Update**: Update to smithy-go v1.27.10.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.44.3 (2026-08-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.44.2 (2026-08-14)

* **Dependency Update**: Update to smithy-go v1.27.8.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.44.1 (2026-08-10)

* **Dependency Update**: Update to smithy-go v1.27.7.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.44.0 (2026-08-07)

* **Feature**: StreamNameOutputMode - a new optional field on MediaPackageV2 OriginEndpoints that lets customers choose whether egress manifests use numeric stream indices (default) or encoder-assigned stream names from the input

# v1.43.4 (2026-08-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.43.3 (2026-07-31.2)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.27.6 to fix various serde issues in HTTP binding services.

# v1.43.2 (2026-07-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.43.1 (2026-07-28)

* **Dependency Update**: Update to smithy-go v1.27.5.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.43.0 (2026-07-23)

* **Feature**: This release adds support for non-epoch-locked CMAF ingest in MediaPackageV2 channels.

# v1.42.0 (2026-07-21)

* **Feature**: Add an option to clients to disable clock skew
* **Dependency Update**: Updated to the latest SDK module versions

# v1.41.1 (2026-07-13)

* No change notes available for this release.

# v1.41.0 (2026-07-06)

* **Feature**: Add request serialization snapshot tests.

# v1.40.2 (2026-07-01)

* **Bug Fix**: Bump smithy-go to 1.27.3, fix JSON encorder for document.Number, endpoint host label format validation and CBOR union serialization on new serde
* **Dependency Update**: Updated to the latest SDK module versions

# v1.40.1 (2026-06-29)

* No change notes available for this release.

# v1.40.0 (2026-06-08)

* **Feature**: Adds support for DASH Audio Timeline Patternization. This enables your DASH manifests to templatize the repeating patterns that emerge in audio segment timelines. This compacts the total timeline length, utilizing the repeat notation, such that manifests don't grow indefinitely long.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.39.6 (2026-06-05.2)

* **Bug Fix**: Undo the initial wave of schema-serde releases due to several customer-reported regressions.

# v1.39.5 (2026-06-04)

* **Dependency Update**: Update to smithy-go v1.27.1 to fix several union-related deserialization bugs in schema-serde-enabled services.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.39.4 (2026-06-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.39.3 (2026-06-02)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.39.2 (2026-05-29)

* **Dependency Update**: Update to smithy-go v1.26.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.39.1 (2026-05-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.39.0 (2026-05-26)

* **Feature**: Adding new BDD representation of endpoint ruleset

# v1.38.0 (2026-05-15)

* **Feature**: This release adds support for AvailabilityStartTimeConfiguration in MediaPackageV2 DASH manifests

# v1.37.0 (2026-04-29)

* **Feature**: This feature adds configuration for specifying SCTE marker handling and allow greater control over generated manifest and segment URIs
* **Dependency Update**: Update to smithy-go v1.25.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.36.2 (2026-04-17)

* **Dependency Update**: Bump smithy-go to 1.25.0 to support endpointBdd trait
* **Dependency Update**: Updated to the latest SDK module versions

# v1.36.1 (2026-03-26)

* **Bug Fix**: Fix a bug where a recorded clock skew could persist on the client even if the client and server clock ended up realigning.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.36.0 (2026-03-24)

* **Feature**: Reduces the minimum allowed value for startOverWindowSeconds from 60 to 0, allowing customers to effectively disable the start-over window.

# v1.35.5 (2026-03-13)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.35.4 (2026-03-03)

* **Dependency Update**: Bump minimum Go version to 1.24
* **Dependency Update**: Updated to the latest SDK module versions

# v1.35.3 (2026-02-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.35.2 (2026-01-22)

* No change notes available for this release.

# v1.35.1 (2026-01-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.35.0 (2025-12-17)

* **Feature**: This release adds support for SPEKE V2 content key encryption in MediaPackage v2 Origin Endpoints.

# v1.34.3 (2025-12-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.34.2 (2025-12-02)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.24.0. Notably this version of the library reduces the allocation footprint of the middleware system. We observe a ~10% reduction in allocations per SDK call with this change.

# v1.34.1 (2025-11-25)

* **Bug Fix**: Add error check for endpoint param binding during auth scheme resolution to fix panic reported in #3234

# v1.34.0 (2025-11-21)

* **Feature**: Adds support for excluding session key tags from HLS multivariant playlists

# v1.33.1 (2025-11-19.2)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.33.0 (2025-11-17)

* **Feature**: Add support for SCTE messages in Segment file output

# v1.32.5 (2025-11-12)

* **Bug Fix**: Further reduce allocation overhead when the metrics system isn't in-use.
* **Bug Fix**: Reduce allocation overhead when the client doesn't have any HTTP interceptors configured.
* **Bug Fix**: Remove blank trace spans towards the beginning of the request that added no additional information. This conveys a slight reduction in overall allocations.

# v1.32.4 (2025-11-11)

* **Bug Fix**: Return validation error if input region is not a valid host label.

# v1.32.3 (2025-11-04)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.23.2 which should convey some passive reduction of overall allocations, especially when not using the metrics system.

# v1.32.2 (2025-10-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.32.1 (2025-10-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.32.0 (2025-10-16)

* **Feature**: Update endpoint ruleset parameters casing
* **Dependency Update**: Bump minimum Go version to 1.23.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.31.3 (2025-09-26)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.31.2 (2025-09-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.31.1 (2025-09-10)

* No change notes available for this release.

# v1.31.0 (2025-09-09)

* **Feature**: Added CUE tag SCTE output to MediaPackageV2 HLS and LL-HLS manifests.

# v1.30.3 (2025-09-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.30.2 (2025-08-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.30.1 (2025-08-27)

* **Dependency Update**: Update to smithy-go v1.23.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.30.0 (2025-08-21)

* **Feature**: Remove incorrect endpoint tests
* **Dependency Update**: Updated to the latest SDK module versions

# v1.29.1 (2025-08-20)

* **Bug Fix**: Remove unused deserialization code.

# v1.29.0 (2025-08-11)

* **Feature**: Add support for configuring per-service Options via callback on global config.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.28.0 (2025-08-04)

* **Feature**: Support configurable auth scheme preferences in service clients via AWS_AUTH_SCHEME_PREFERENCE in the environment, auth_scheme_preference in the config file, and through in-code settings on LoadDefaultConfig and client constructor methods.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.27.1 (2025-07-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.27.0 (2025-07-28)

* **Feature**: Add support for HTTP interceptors.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.26.0 (2025-07-25)

* **Feature**: This release adds support for specifying a preferred input for channels using CMAF ingest.

# v1.25.1 (2025-07-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.0 (2025-07-16.2)

* **Feature**: This release adds support for CDN Authentication using Static Headers in MediaPackage v2.

# v1.24.0 (2025-07-03)

* **Feature**: This release adds support for Microsoft Smooth Streaming (MSS) and allows users to exclude DRM segment Metadata in MediaPackage v2 Origin Endpoints

# v1.23.2 (2025-06-17)

* **Dependency Update**: Update to smithy-go v1.22.4.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.23.1 (2025-06-10)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.23.0 (2025-05-19)

* **Feature**: This release adds support for DVB-DASH, EBU-TT-D subtitle format, and non-compacted manifests for DASH in MediaPackage v2 Origin Endpoints.

# v1.22.2 (2025-04-03)

* No change notes available for this release.

# v1.22.1 (2025-03-28)

* No change notes available for this release.

# v1.22.0 (2025-03-13)

* **Feature**: This release adds the ResetChannelState and ResetOriginEndpointState operation to reset MediaPackage V2 channel and origin endpoint. This release also adds a new field, UrlEncodeChildManifest, for HLS/LL-HLS to allow URL-encoding child manifest query string based on the requirements of AWS SigV4.

# v1.21.1 (2025-03-04.2)

* **Bug Fix**: Add assurance test for operation order.

# v1.21.0 (2025-02-27)

* **Feature**: Track credential providers via User-Agent Feature ids
* **Dependency Update**: Updated to the latest SDK module versions

# v1.20.11 (2025-02-18)

* **Bug Fix**: Bump go version to 1.22
* **Dependency Update**: Updated to the latest SDK module versions

# v1.20.10 (2025-02-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.20.9 (2025-01-31)

* **Dependency Update**: Switch to code-generated waiter matchers, removing the dependency on go-jmespath.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.20.8 (2025-01-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.20.7 (2025-01-24)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.22.2.

# v1.20.6 (2025-01-17)

* **Bug Fix**: Fix bug where credentials weren't refreshed during retry loop.

# v1.20.5 (2025-01-15)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.20.4 (2025-01-14)

* **Bug Fix**: Fix issue where waiters were not failing on unmatched errors as they should. This may have breaking behavioral changes for users in fringe cases. See [this announcement](https://github.com/aws/aws-sdk-go-v2/discussions/2954) for more information.

# v1.20.3 (2025-01-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.20.2 (2024-12-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.20.1 (2024-12-02)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.20.0 (2024-11-20)

* **Feature**: MediaPackage v2 now supports the Media Quality Confidence Score (MQCS) published from MediaLive. Customers can control input switching based on the MQCS and publishing HTTP Headers for the MQCS via the API.

# v1.19.3 (2024-11-18)

* **Dependency Update**: Update to smithy-go v1.22.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.19.2 (2024-11-07)

* **Bug Fix**: Adds case-insensitive handling of error message fields in service responses

# v1.19.1 (2024-11-06)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.19.0 (2024-10-28)

* **Feature**: MediaPackage V2 Live to VOD Harvester is a MediaPackage V2 feature, which is used to export content from an origin endpoint to a S3 bucket.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.2 (2024-10-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.1 (2024-10-07)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.0 (2024-10-04)

* **Feature**: Add support for HTTP client metrics.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.17.0 (2024-10-03)

* **Feature**: Added support for ClipStartTime on the FilterConfiguration object on OriginEndpoint manifest settings objects. Added support for EXT-X-START tags on produced HLS child playlists.

# v1.16.3 (2024-09-27)

* No change notes available for this release.

# v1.16.2 (2024-09-25)

* No change notes available for this release.

# v1.16.1 (2024-09-23)

* No change notes available for this release.

# v1.16.0 (2024-09-20)

* **Feature**: Add tracing and metrics support to service clients.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.15.5 (2024-09-17)

* **Bug Fix**: **BREAKFIX**: Only generate AccountIDEndpointMode config for services that use it. This is a compiler break, but removes no actual functionality, as no services currently use the account ID in endpoint resolution.

# v1.15.4 (2024-09-10)

* No change notes available for this release.

# v1.15.3 (2024-09-04)

* No change notes available for this release.

# v1.15.2 (2024-09-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.15.1 (2024-08-15)

* **Dependency Update**: Bump minimum Go version to 1.21.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.15.0 (2024-07-24)

* **Feature**: This release adds support for Irdeto DRM encryption in DASH manifests.

# v1.14.3 (2024-07-10.2)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.14.2 (2024-07-10)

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

# v1.12.1 (2024-06-17)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.12.0 (2024-06-13)

* **Feature**: This release adds support for CMAF ingest (DASH-IF live media ingest protocol interface 1)

# v1.11.6 (2024-06-07)

* **Bug Fix**: Add clock skew correction on all service clients
* **Dependency Update**: Updated to the latest SDK module versions

# v1.11.5 (2024-06-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.11.4 (2024-05-23)

* No change notes available for this release.

# v1.11.3 (2024-05-16)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.11.2 (2024-05-15)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.11.1 (2024-05-08)

* **Bug Fix**: GoDoc improvement

# v1.11.0 (2024-04-16)

* **Feature**: Dash v2 is a MediaPackage V2 feature to support egressing on DASH manifest format.

# v1.10.2 (2024-03-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.1 (2024-03-18)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.0 (2024-03-11)

* **Feature**: This release enables customers to safely update their MediaPackage v2 channel groups, channels and origin endpoints using entity tags.

# v1.9.2 (2024-03-07)

* **Bug Fix**: Remove dependency on go-cmp.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.9.1 (2024-02-23)

* **Bug Fix**: Move all common, SDK-side middleware stack ops into the service client module to prevent cross-module compatibility issues in the future.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.9.0 (2024-02-22)

* **Feature**: Add middleware stack snapshot tests.

# v1.8.2 (2024-02-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.8.1 (2024-02-20)

* **Bug Fix**: When sourcing values for a service's `EndpointParameters`, the lack of a configured region (i.e. `options.Region == ""`) will now translate to a `nil` value for `EndpointParameters.Region` instead of a pointer to the empty string `""`. This will result in a much more explicit error when calling an operation instead of an obscure hostname lookup failure.

# v1.8.0 (2024-02-13)

* **Feature**: Bump minimum Go version to 1.20 per our language support policy.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.7.7 (2024-01-04)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.7.6 (2023-12-28)

* No change notes available for this release.

# v1.7.5 (2023-12-08)

* **Bug Fix**: Reinstate presence of default Retryer in functional options, but still respect max attempts set therein.

# v1.7.4 (2023-12-07)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.7.3 (2023-12-06)

* **Bug Fix**: Restore pre-refactor auth behavior where all operations could technically be performed anonymously.

# v1.7.2 (2023-12-01)

* **Bug Fix**: Correct wrapping of errors in authentication workflow.
* **Bug Fix**: Correctly recognize cache-wrapped instances of AnonymousCredentials at client construction.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.7.1 (2023-11-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.7.0 (2023-11-29)

* **Feature**: Expose Options() accessor on service clients.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.5 (2023-11-28.2)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.4 (2023-11-28)

* **Bug Fix**: Respect setting RetryMaxAttempts in functional options at client construction.

# v1.6.3 (2023-11-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.2 (2023-11-15)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.1 (2023-11-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.0 (2023-11-01)

* **Feature**: Adds support for configured endpoints via environment variables and the AWS shared configuration file.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.5.0 (2023-10-31)

* **Feature**: **BREAKING CHANGE**: Bump minimum go version to 1.19 per the revised [go version support policy](https://aws.amazon.com/blogs/developer/aws-sdk-for-go-aligns-with-go-release-policy-on-supported-runtimes/).
* **Dependency Update**: Updated to the latest SDK module versions

# v1.4.0 (2023-10-30)

* **Feature**: This feature allows customers to create a combination of manifest filtering, startover and time delay configuration that applies to all egress requests by default.

# v1.3.1 (2023-10-26)

* No change notes available for this release.

# v1.3.0 (2023-10-16)

* **Feature**: This release allows customers to manage MediaPackage v2 resource using CloudFormation.

# v1.2.2 (2023-10-12)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.2.1 (2023-10-06)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.2.0 (2023-09-18)

* **Announcement**: [BREAKFIX] Change in MaxResults datatype from value to pointer type in cognito-sync service.
* **Feature**: Adds several endpoint ruleset changes across all models: smaller rulesets, removed non-unique regional endpoints, fixes FIPS and DualStack endpoints, and make region not required in SDK::Endpoint. Additional breakfix to cognito-sync field.

# v1.1.5 (2023-08-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.1.4 (2023-08-18)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.1.3 (2023-08-17)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.1.2 (2023-08-07)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.1.1 (2023-08-01)

* No change notes available for this release.

# v1.1.0 (2023-07-31)

* **Feature**: Adds support for smithy-modeled endpoint resolution. A new rules-based endpoint resolution will be added to the SDK which will supercede and deprecate existing endpoint resolution. Specifically, EndpointResolver will be deprecated while BaseEndpoint and EndpointResolverV2 will take its place. For more information, please see the Endpoints section in our Developer Guide.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.6 (2023-07-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.5 (2023-07-18)

* No change notes available for this release.

# v1.0.4 (2023-07-13)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.3 (2023-06-15)

* No change notes available for this release.

# v1.0.2 (2023-06-13)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.1 (2023-05-23)

* No change notes available for this release.

# v1.0.0 (2023-05-19)

* **Release**: New AWS service client module
* **Feature**: Adds support for the MediaPackage Live v2 API

