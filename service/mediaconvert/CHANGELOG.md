# v1.112.2 (2026-12-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.112.1 (2026-12-29)

* **Dependency Update**: Update to smithy-go v1.33.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.112.0 (2026-12-28)

* **Feature**: This release adds final segment fill for HLS, DASH ISO, and CMAF outputs, border width for Dynamic Multiview, Duration and EndTime settings for motion image overlays, and support for the AS-10 MXF profile.
* **Dependency Update**: Update to smithy-go v1.33.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.111.3 (2026-12-22)

* **Dependency Update**: Update to smithy-go v1.32.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.111.2 (2026-12-17)

* **Dependency Update**: Bump minimum Go version to 1.25.
* **Dependency Update**: Update to smithy-go v1.31.2.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.111.1 (2026-12-15)

* **Dependency Update**: Update to smithy-go v1.31.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.111.0 (2026-12-14)

* **Feature**: Add new cred caching refresh/invalidate behavior for in scope credential providers
* **Dependency Update**: Update to smithy-go v1.30.0.
* **Dependency Update**: Update to smithy-go v1.30.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.110.0 (2026-12-09)

* **Feature**: Build the legacy endpoint partition tables and region regular expressions lazily on first use instead of at package initialization, which reduces startup allocations and binary size.
* **Feature**: Reduce the size of generated schema code. This does not change client behavior or the exported API.

# v1.109.4 (2026-12-08)

* **Dependency Update**: Update to smithy-go v1.29.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.109.3 (2026-12-01)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.109.2 (2026-11-27)

* **Dependency Update**: Update smithy-go to v1.28.11
* **Dependency Update**: Updated to the latest SDK module versions

# v1.109.1 (2026-11-25)

* **Dependency Update**: Update to smithy-go v1.28.10.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.109.0 (2026-11-20)

* **Feature**: This release adds support for the DTS-X and DTS audio codecs, AV1 encoding improvements including Fast decode, GOP size in seconds, and temporal adaptive quantization, and Dynamic Multiview for H.264 and H.265 outputs.

# v1.108.1 (2026-11-10)

* **Dependency Update**: Update to smithy-go v1.28.9.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.108.0 (2026-11-06)

* **Feature**: Smart subtitling uses AWS Elemental Inference to generate captions from your content's audio, in embedded, burn-in, DVB-Sub, IMSC, SMI, SRT, teletext, TTML, or WebVTT outputs. Also fixes HEVC passthrough writing an incomplete codecs string to DASH and HLS manifests.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.107.5 (2026-11-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.107.4 (2026-11-04)

* **Dependency Update**: Update to smithy-go v1.28.8.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.107.3 (2026-10-30)

* **Bug Fix**: Fix malformed JSON when serializing nil lists or maps in union members, map values, and list elements.

# v1.107.2 (2026-10-27)

* **Dependency Update**: Update to smithy-go v1.28.7.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.107.1 (2026-10-22)

* **Bug Fix**: Update smithy-go to v1.28.6
* **Dependency Update**: Updated to the latest SDK module versions

# v1.107.0 (2026-10-21)

* **Feature**: Adds AV1 CBR rate control and scene change detection. New sliding window peak bitrate setting for all codecs. DASH adaptation set grouping update. Option to disable the AV1 perceptual quality filter. Support for vertical (portrait) AV1 encoding.

# v1.106.5 (2026-10-19)

* **Bug Fix**: Allow lists with null values to deserialize into its zero value instead of failing

# v1.106.4 (2026-10-09.2)

* **Dependency Update**: Update to smithy-go v1.28.5.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.106.3 (2026-10-08)

* **Dependency Update**: Update to smithy-go v1.28.4.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.106.2 (2026-10-06)

* No change notes available for this release.

# v1.106.1 (2026-09-24)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.106.0 (2026-09-23)

* **Feature**: This release adds support for SMPTE 337M audio passthrough, compositing up to five motion graphic overlays in a single output, and controlling how passthrough video is segmented in ABR outputs. It also adds 3GP, 3G2, AAC, AC-3, and E-AC-3 as supported input containers for the Probe operation.

# v1.105.0 (2026-09-15)

* **Feature**: Enable schema-based (de)serialization for this service.

# v1.104.0 (2026-09-11)

* **Feature**: Adds Dolby Vision metadata to Probe results, including profile, level, and presence of the RPU, base layer, and enhancement layer. Adds video sample and display aspect ratios. Adds the UnprocessableEntityException (HTTP 422) error to Probe for recognized but malformed or corrupt inputs.

# v1.103.0 (2026-09-09)

* **Feature**: Stop registering the `retry.MetricsHeader` middleware in generated clients. The `Amz-Sdk-Request` header is now set by the retry middleware itself.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.102.0 (2026-09-04)

* **Feature**: Stop registering the `spanRetryLoop` middleware in generated clients. The retry loop's tracing span is now opened by the retry middleware itself.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.101.0 (2026-09-01)

* **Feature**: Adds support for AAC passthrough. Adds ManifestCues option to support HLS manifest Cue marker passthrough. Adds playback device compatibility mode for DASH H.265 outputs. Adds TTML caption styling options. Adds interlace mode support for XAVC HD Intra CBG profile.

# v1.100.0 (2026-08-31.2)

* **Feature**: Stop registering the `SetCredentialSourceMiddleware` middleware in generated clients. Credential source user agent features are now set when the client's middleware stack is constructed.

# v1.99.1 (2026-08-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.99.0 (2026-08-27)

* **Feature**: Support connection read timeouts in the SDK. This is currently available on an opt-in basis by setting env `AWS_ENABLE_DEFAULT_SOCKET_TIMEOUT_2026=true`.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.98.0 (2026-08-26)

* **Feature**: Stop registering the `ComputeContentLength` middleware in generated clients. `Content-Length` is now set when the request body is set via `SetStream`.
* **Dependency Update**: Update to smithy-go v1.28.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.97.5 (2026-08-25)

* **Dependency Update**: Update to smithy-go v1.27.10.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.97.4 (2026-08-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.97.3 (2026-08-14)

* **Dependency Update**: Update to smithy-go v1.27.8.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.97.2 (2026-08-10)

* **Dependency Update**: Update to smithy-go v1.27.7.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.97.1 (2026-08-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.97.0 (2026-08-03)

* **Feature**: Updates Kantar server URL validation to accept Fifty5Blue domain. Adds support for output to S3 Glacier Instant Retrieval.

# v1.96.3 (2026-07-31.2)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.27.6 to fix various serde issues in HTTP binding services.

# v1.96.2 (2026-07-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.96.1 (2026-07-28)

* **Dependency Update**: Update to smithy-go v1.27.5.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.96.0 (2026-07-21)

* **Feature**: Add an option to clients to disable clock skew
* **Dependency Update**: Updated to the latest SDK module versions

# v1.95.1 (2026-07-13)

* No change notes available for this release.

# v1.95.0 (2026-07-06)

* **Feature**: Add request serialization snapshot tests.

# v1.94.0 (2026-07-01)

* **Feature**: Adds support for integer-second duration normalization and the option to disable explicit weighted prediction.
* **Bug Fix**: Bump smithy-go to 1.27.3, fix JSON encorder for document.Number, endpoint host label format validation and CBOR union serialization on new serde
* **Dependency Update**: Updated to the latest SDK module versions

# v1.93.2 (2026-06-29)

* No change notes available for this release.

# v1.93.1 (2026-06-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.93.0 (2026-06-05)

* **Feature**: Adds support for configurable number of Clear Lead segments at the beginning of encrypted output. Adds support for multiple trickplay variants.

# v1.92.2 (2026-06-04)

* **Dependency Update**: Update to smithy-go v1.27.1 to fix several union-related deserialization bugs in schema-serde-enabled services.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.92.1 (2026-06-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.92.0 (2026-06-02)

* **Feature**: Adding new BDD representation of endpoint ruleset
* **Dependency Update**: Updated to the latest SDK module versions

# v1.91.4 (2026-05-29)

* **Dependency Update**: Update to smithy-go v1.26.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.91.3 (2026-05-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.91.2 (2026-04-29)

* **Dependency Update**: Update to smithy-go v1.25.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.91.1 (2026-04-17)

* **Dependency Update**: Bump smithy-go to 1.25.0 to support endpointBdd trait
* **Dependency Update**: Updated to the latest SDK module versions

# v1.91.0 (2026-04-16)

* **Feature**: Adds support for Elemental Inference powered smart crop feature, enabling video verticalization

# v1.90.0 (2026-04-10)

* **Feature**: Adds support for MV-HEVC video output and clear lead for AV1 DRM output.

# v1.89.1 (2026-03-26)

* **Bug Fix**: Fix a bug where a recorded clock skew could persist on the client even if the client and server clock ended up realigning.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.89.0 (2026-03-18)

* **Feature**: This update adds additional bitrate options for Dolby AC-4 audio outputs.

# v1.88.0 (2026-03-13)

* **Feature**: This update adds support for Dolby AC-4 audio output, frame rate conversion between non-Dolby Vision inputs to Dolby Vision outputs, and clear lead CMAF HLS output.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.87.3 (2026-03-03)

* **Dependency Update**: Bump minimum Go version to 1.24
* **Dependency Update**: Updated to the latest SDK module versions

# v1.87.2 (2026-02-25)

* No change notes available for this release.

# v1.87.1 (2026-02-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.87.0 (2026-01-28)

* **Feature**: This release adds a follow source mode for audio output channel count, an AES audio frame wrapping option for MXF outputs, and an option to signal DolbyVision compatibility using the SUPPLEMENTAL-CODECS tag in HLS manifests.

# v1.86.1 (2026-01-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.86.0 (2025-12-17)

* **Feature**: Adds support for tile encoding in HEVC and audio for video overlays.

# v1.85.4 (2025-12-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.85.3 (2025-12-02)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.24.0. Notably this version of the library reduces the allocation footprint of the middleware system. We observe a ~10% reduction in allocations per SDK call with this change.

# v1.85.2 (2025-11-25)

* **Bug Fix**: Add error check for endpoint param binding during auth scheme resolution to fix panic reported in #3234

# v1.85.1 (2025-11-19.2)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.85.0 (2025-11-13)

* **Feature**: Lowers minimum duration for black video generator. Adds support for embedding and signing C2PA content credentials in DASH and CMAF HLS outputs.

# v1.84.3 (2025-11-12)

* **Bug Fix**: Further reduce allocation overhead when the metrics system isn't in-use.
* **Bug Fix**: Reduce allocation overhead when the client doesn't have any HTTP interceptors configured.
* **Bug Fix**: Remove blank trace spans towards the beginning of the request that added no additional information. This conveys a slight reduction in overall allocations.

# v1.84.2 (2025-11-11)

* **Bug Fix**: Return validation error if input region is not a valid host label.

# v1.84.1 (2025-11-04)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.23.2 which should convey some passive reduction of overall allocations, especially when not using the metrics system.

# v1.84.0 (2025-10-31)

* **Feature**: Adds SlowPalPitchCorrection to audio pitch correction settings. Enables opacity for VideoOverlays. Adds REMUX_ALL option to enable multi-rendition passthrough to VideoSelector for allow listed accounts.

# v1.83.2 (2025-10-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.83.1 (2025-10-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.83.0 (2025-10-21)

* **Feature**: This release adds the ability to set resolution for the black video generator and also adds the StartJobsQuery and GetJobsQueryResults APIs which allow asynchronous search of job history using new filters.

# v1.82.7 (2025-10-16)

* **Dependency Update**: Bump minimum Go version to 1.23.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.82.6 (2025-09-26)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.82.5 (2025-09-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.82.4 (2025-09-10)

* No change notes available for this release.

# v1.82.3 (2025-09-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.82.2 (2025-08-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.82.1 (2025-08-27)

* **Dependency Update**: Update to smithy-go v1.23.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.82.0 (2025-08-25)

* **Feature**: This release adds support for input rendition selection for HLS input, adds new Share API to enable sharing jobs with AWS Support for support investigations, and adds INCLUDE_AS_TS to iFrameOnlyManifest setting for HLS outputs.

# v1.81.0 (2025-08-21)

* **Feature**: Remove incorrect endpoint tests
* **Dependency Update**: Updated to the latest SDK module versions

# v1.80.1 (2025-08-20)

* **Bug Fix**: Remove unused deserialization code.

# v1.80.0 (2025-08-11)

* **Feature**: Add support for configuring per-service Options via callback on global config.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.79.0 (2025-08-04)

* **Feature**: Support configurable auth scheme preferences in service clients via AWS_AUTH_SCHEME_PREFERENCE in the environment, auth_scheme_preference in the config file, and through in-code settings on LoadDefaultConfig and client constructor methods.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.78.1 (2025-07-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.78.0 (2025-07-28)

* **Feature**: Add support for HTTP interceptors.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.77.1 (2025-07-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.77.0 (2025-07-18)

* **Feature**: This release adds support for TAMS server integration with MediaConvert inputs.

# v1.76.0 (2025-07-17)

* **Feature**: This release expands the range of supported audio outputs to include xHE, 192khz FLAC and the deprecation of dual mono for AC3.

# v1.75.0 (2025-06-20)

* **Feature**: This release adds a new SPECIFIED_OPTIMAL option for handling DDS when using DVB-Sub with high resolution video.

# v1.74.2 (2025-06-17)

* **Dependency Update**: Update to smithy-go v1.22.4.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.74.1 (2025-06-10)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.74.0 (2025-06-04)

* **Feature**: This release includes support for embedding and signing C2PA content credentials in MP4 outputs.

# v1.73.0 (2025-05-14)

* **Feature**: This update enables cropping for video overlays and adds a new STL to Teletext upconversion toggle to preserve styling.

# v1.72.0 (2025-05-05)

* **Feature**: This release adds an optional sidecar per-frame video quality metrics report and an ALL_PCM option for audio selectors. It also changes the data type for Probe API response fields related to video and audio bitrate from integer to double.

# v1.71.1 (2025-04-03)

* No change notes available for this release.

# v1.71.0 (2025-03-26)

* **Feature**: This release adds a configurable Quality Level setting for the top rendition of Auto ABR jobs

# v1.70.0 (2025-03-18)

* **Feature**: This release adds support for AVC passthrough, the ability to specify PTS offset without padding, and an A/V segment matching feature.

# v1.69.1 (2025-03-04.2)

* **Bug Fix**: Add assurance test for operation order.

# v1.69.0 (2025-02-28)

* **Feature**: The AWS MediaConvert Probe API allows you to analyze media files and retrieve detailed metadata about their content, format, and structure.

# v1.68.0 (2025-02-27)

* **Feature**: Track credential providers via User-Agent Feature ids
* **Dependency Update**: Updated to the latest SDK module versions

# v1.67.1 (2025-02-18)

* **Bug Fix**: Bump go version to 1.22
* **Dependency Update**: Updated to the latest SDK module versions

# v1.67.0 (2025-02-07)

* **Feature**: This release adds support for Animated GIF output, forced chroma sample positioning metadata, and Extensible Wave Container format

# v1.66.3 (2025-02-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.66.2 (2025-01-31)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.66.1 (2025-01-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.66.0 (2025-01-27)

* **Feature**: This release adds support for dynamic audio configuration and the ability to disable the deblocking filter for h265 encodes.

# v1.65.4 (2025-01-24)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.22.2.

# v1.65.3 (2025-01-17)

* **Bug Fix**: Fix bug where credentials weren't refreshed during retry loop.

# v1.65.2 (2025-01-15)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.65.1 (2025-01-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.65.0 (2025-01-02)

* **Feature**: This release adds support for the AVC3 codec and fixes an alignment issue with Japanese vertical captions.

# v1.64.1 (2024-12-23)

* No change notes available for this release.

# v1.64.0 (2024-12-19)

* **Feature**: This release adds support for inserting timecode tracks into MP4 container outputs.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.63.1 (2024-12-02)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.63.0 (2024-11-20)

* **Feature**: This release adds the ability to reconfigure concurrent job settings for existing queues and create queues with custom concurrent job settings.

# v1.62.1 (2024-11-18)

* **Dependency Update**: Update to smithy-go v1.22.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.62.0 (2024-11-13)

* **Feature**: This release adds support for ARN inputs in the Kantar credentials secrets name field and the MSPR field to the manifests for PlayReady DRM protected outputs.

# v1.61.5 (2024-11-07)

* **Bug Fix**: Adds case-insensitive handling of error message fields in service responses

# v1.61.4 (2024-11-06)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.61.3 (2024-10-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.61.2 (2024-10-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.61.1 (2024-10-07)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.61.0 (2024-10-04)

* **Feature**: Add support for HTTP client metrics.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.60.4 (2024-10-03)

* No change notes available for this release.

# v1.60.3 (2024-09-27)

* No change notes available for this release.

# v1.60.2 (2024-09-25)

* No change notes available for this release.

# v1.60.1 (2024-09-23)

* No change notes available for this release.

# v1.60.0 (2024-09-20)

* **Feature**: Add tracing and metrics support to service clients.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.59.0 (2024-09-19)

* **Feature**: This release provides support for additional DRM configurations per SPEKE Version 2.0.

# v1.58.1 (2024-09-17)

* **Bug Fix**: **BREAKFIX**: Only generate AccountIDEndpointMode config for services that use it. This is a compiler break, but removes no actual functionality, as no services currently use the account ID in endpoint resolution.

# v1.58.0 (2024-09-12)

* **Feature**: This release includes support for dynamic video overlay workflows, including picture-in-picture and squeezeback

# v1.57.6 (2024-09-04)

* No change notes available for this release.

# v1.57.5 (2024-09-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.57.4 (2024-08-15)

* **Dependency Update**: Bump minimum Go version to 1.21.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.57.3 (2024-07-10.2)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.57.2 (2024-07-10)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.57.1 (2024-06-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.57.0 (2024-06-26)

* **Feature**: Support list-of-string endpoint parameter.

# v1.56.1 (2024-06-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.56.0 (2024-06-18)

* **Feature**: Track usage of various AWS SDK features in user-agent string.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.55.0 (2024-06-17)

* **Feature**: This release includes support for creating I-frame only video segments for DASH trick play.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.54.0 (2024-06-14)

* **Feature**: This release adds the ability to search for historical job records within the management console using a search box and/or via the SDK/CLI with partial string matching search on input file name.

# v1.53.7 (2024-06-07)

* **Bug Fix**: Add clock skew correction on all service clients
* **Dependency Update**: Updated to the latest SDK module versions

# v1.53.6 (2024-06-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.53.5 (2024-05-23)

* No change notes available for this release.

# v1.53.4 (2024-05-16)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.53.3 (2024-05-15)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.53.2 (2024-05-08)

* **Bug Fix**: GoDoc improvement

# v1.53.1 (2024-04-29)

* No change notes available for this release.

# v1.53.0 (2024-04-09)

* **Feature**: This release includes support for bringing your own fonts to use for burn-in or DVB-Sub captioning workflows.

# v1.52.5 (2024-03-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.52.4 (2024-03-27)

* No change notes available for this release.

# v1.52.3 (2024-03-18)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.52.2 (2024-03-07)

* **Bug Fix**: Remove dependency on go-cmp.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.52.1 (2024-02-23)

* **Bug Fix**: Move all common, SDK-side middleware stack ops into the service client module to prevent cross-module compatibility issues in the future.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.52.0 (2024-02-22)

* **Feature**: Add middleware stack snapshot tests.

# v1.51.2 (2024-02-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.51.1 (2024-02-20)

* **Bug Fix**: When sourcing values for a service's `EndpointParameters`, the lack of a configured region (i.e. `options.Region == ""`) will now translate to a `nil` value for `EndpointParameters.Region` instead of a pointer to the empty string `""`. This will result in a much more explicit error when calling an operation instead of an obscure hostname lookup failure.

# v1.51.0 (2024-02-13)

* **Feature**: Bump minimum Go version to 1.20 per our language support policy.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.50.0 (2024-02-01)

* **Feature**: This release includes support for broadcast-mixed audio description tracks.

# v1.49.1 (2024-01-04)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.49.0 (2024-01-03)

* **Feature**: This release includes video engine updates including HEVC improvements, support for ingesting VP9 encoded video in MP4 containers, and support for user-specified 3D LUTs.

# v1.48.5 (2023-12-08)

* **Bug Fix**: Reinstate presence of default Retryer in functional options, but still respect max attempts set therein.

# v1.48.4 (2023-12-07)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.48.3 (2023-12-06)

* **Bug Fix**: Restore pre-refactor auth behavior where all operations could technically be performed anonymously.

# v1.48.2 (2023-12-01)

* **Bug Fix**: Correct wrapping of errors in authentication workflow.
* **Bug Fix**: Correctly recognize cache-wrapped instances of AnonymousCredentials at client construction.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.48.1 (2023-11-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.48.0 (2023-11-29)

* **Feature**: Expose Options() accessor on service clients.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.47.4 (2023-11-28.2)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.47.3 (2023-11-28)

* **Bug Fix**: Respect setting RetryMaxAttempts in functional options at client construction.

# v1.47.2 (2023-11-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.47.1 (2023-11-15)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.47.0 (2023-11-10)

* **Feature**: This release includes the ability to specify any input source as the primary input for corresponding follow modes, and allows users to specify fit and fill behaviors without resizing content.

# v1.46.1 (2023-11-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.46.0 (2023-11-01)

* **Feature**: Adds support for configured endpoints via environment variables and the AWS shared configuration file.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.45.0 (2023-10-31)

* **Feature**: **BREAKING CHANGE**: Bump minimum go version to 1.19 per the revised [go version support policy](https://aws.amazon.com/blogs/developer/aws-sdk-for-go-aligns-with-go-release-policy-on-supported-runtimes/).
* **Dependency Update**: Updated to the latest SDK module versions

# v1.44.0 (2023-10-24)

* **Feature**: **BREAKFIX**: Correct nullability and default value representation of various input fields across a large number of services. Calling code that references one or more of the affected fields will need to update usage accordingly. See [2162](https://github.com/aws/aws-sdk-go-v2/issues/2162).
* **Feature**: **BREAKFIX**: Correct nullability representation of APIGateway-based services.

# v1.43.2 (2023-10-12)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.43.1 (2023-10-06)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.43.0 (2023-10-03)

* **Feature**: This release adds the ability to replace video frames without modifying the audio essence.

# v1.42.0 (2023-09-22)

* **Feature**: This release supports the creation of of audio-only tracks in CMAF output groups.

# v1.41.0 (2023-08-24)

* **Feature**: This release includes additional audio channel tags in Quicktime outputs, support for film grain synthesis for AV1 outputs, ability to create audio-only FLAC outputs, and ability to specify Amazon S3 destination storage class.

# v1.40.5 (2023-08-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.40.4 (2023-08-18)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.40.3 (2023-08-17)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.40.2 (2023-08-07)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.40.1 (2023-08-01)

* No change notes available for this release.

# v1.40.0 (2023-07-31)

* **Feature**: Adds support for smithy-modeled endpoint resolution. A new rules-based endpoint resolution will be added to the SDK which will supercede and deprecate existing endpoint resolution. Specifically, EndpointResolver will be deprecated while BaseEndpoint and EndpointResolverV2 will take its place. For more information, please see the Endpoints section in our Developer Guide.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.39.2 (2023-07-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.39.1 (2023-07-26)

* **Documentation**: This release includes general updates to user documentation.

# v1.39.0 (2023-07-21)

* **Feature**: This release includes improvements to Preserve 444 handling, compatibility of HEVC sources without frame rates, and general improvements to MP4 outputs.

# v1.38.2 (2023-07-13)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.38.1 (2023-06-30)

* **Documentation**: This release includes improved color handling of overlays and general updates to user documentation.

# v1.38.0 (2023-06-21)

* **Feature**: This release introduces the bandwidth reduction filter for the HEVC encoder, increases the limits of outputs per job, and updates support for the Nagra SDK to version 1.14.7.

# v1.37.2 (2023-06-15)

* No change notes available for this release.

# v1.37.1 (2023-06-13)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.37.0 (2023-05-18)

* **Feature**: This release introduces a new MXF Profile for XDCAM which is strictly compliant with the SMPTE RDD 9 standard and improved handling of output name modifiers.

# v1.36.1 (2023-05-04)

* No change notes available for this release.

# v1.36.0 (2023-04-24)

* **Feature**: This release introduces a noise reduction pre-filter, linear interpolation deinterlace mode, video pass-through, updated default job settings, and expanded LC-AAC Stereo audio bitrate ranges.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.35.0 (2023-04-10)

* **Feature**: AWS Elemental MediaConvert SDK now supports conversion of 608 paint-on captions to pop-on captions for SCC sources.

# v1.34.1 (2023-04-07)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.34.0 (2023-03-23)

* **Feature**: AWS Elemental MediaConvert SDK now supports passthrough of ID3v2 tags for audio inputs to audio-only HLS outputs.

# v1.33.2 (2023-03-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.33.1 (2023-03-10)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.33.0 (2023-03-03)

* **Feature**: The AWS Elemental MediaConvert SDK has improved handling for different input and output color space combinations.

# v1.32.0 (2023-02-27)

* **Feature**: The AWS Elemental MediaConvert SDK has added support for HDR10 to SDR tone mapping, and animated GIF video input sources.

# v1.31.3 (2023-02-22)

* **Bug Fix**: Prevent nil pointer dereference when retrieving error codes.

# v1.31.2 (2023-02-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.31.1 (2023-02-15)

* **Announcement**: When receiving an error response in restJson-based services, an incorrect error type may have been returned based on the content of the response. This has been fixed via PR #2012 tracked in issue #1910.
* **Bug Fix**: Correct error type parsing for restJson services.

# v1.31.0 (2023-02-06)

* **Feature**: The AWS Elemental MediaConvert SDK has added improved scene change detection capabilities and a bandwidth reduction filter, along with video quality enhancements, to the AVC encoder.

# v1.30.1 (2023-02-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.30.0 (2023-01-12)

* **Feature**: The AWS Elemental MediaConvert SDK has added support for compact DASH manifest generation, audio normalization using TruePeak measurements, and the ability to clip the sample range in the color corrector.

# v1.29.0 (2023-01-05)

* **Feature**: Add `ErrorCodeOverride` field to all error structs (aws/smithy-go#401).

# v1.28.2 (2022-12-21)

* No change notes available for this release.

# v1.28.1 (2022-12-15)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.28.0 (2022-12-02)

* **Feature**: The AWS Elemental MediaConvert SDK has added support for configurable ID3 eMSG box attributes and the ability to signal them with InbandEventStream tags in DASH and CMAF outputs.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.27.0 (2022-11-07)

* **Feature**: The AWS Elemental MediaConvert SDK has added support for setting the SDR reference white point for HDR conversions and conversion of HDR10 to DolbyVision without mastering metadata.

# v1.26.2 (2022-10-24)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.26.1 (2022-10-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.26.0 (2022-10-14)

* **Feature**: MediaConvert now supports specifying the minimum percentage of the HRD buffer available at the end of each encoded video segment.

# v1.25.12 (2022-09-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.11 (2022-09-14)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.10 (2022-09-02)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.9 (2022-08-31)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.8 (2022-08-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.7 (2022-08-11)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.6 (2022-08-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.5 (2022-08-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.4 (2022-08-01)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.3 (2022-07-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.2 (2022-06-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.1 (2022-06-23)

* **Documentation**: AWS Elemental MediaConvert SDK has released support for automatic DolbyVision metadata generation when converting HDR10 to DolbyVision.

# v1.25.0 (2022-06-14)

* **Feature**: AWS Elemental MediaConvert SDK has added support for rules that constrain Automatic-ABR rendition selection when generating ABR package ladders.

# v1.24.1 (2022-06-07)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.24.0 (2022-05-24)

* **Feature**: AWS Elemental MediaConvert SDK has added support for rules that constrain Automatic-ABR rendition selection when generating ABR package ladders.

# v1.23.1 (2022-05-17)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.23.0 (2022-04-29)

* **Feature**: AWS Elemental MediaConvert SDK nows supports creation of Dolby Vision profile 8.1, the ability to generate black frames of video, and introduces audio-only DASH and CMAF support.

# v1.22.1 (2022-04-25)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.22.0 (2022-04-08)

* **Feature**: AWS Elemental MediaConvert SDK has added support for the pass-through of WebVTT styling to WebVTT outputs, pass-through of KLV metadata to supported formats, and improved filter support for processing 444/RGB content.

# v1.21.4 (2022-03-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.21.3 (2022-03-24)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.21.2 (2022-03-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.21.1 (2022-03-08.3)

* No change notes available for this release.

# v1.21.0 (2022-03-08)

* **Feature**: Updated `github.com/aws/smithy-go` to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.20.0 (2022-02-24)

* **Feature**: API client updated
* **Feature**: Adds RetryMaxAttempts and RetryMod to API client Options. This allows the API clients' default Retryer to be configured from the shared configuration files or environment variables. Adding a new Retry mode of `Adaptive`. `Adaptive` retry mode is an experimental mode, adding client rate limiting when throttles reponses are received from an API. See [retry.AdaptiveMode](https://pkg.go.dev/github.com/aws/aws-sdk-go-v2/aws/retry#AdaptiveMode) for more details, and configuration options.
* **Feature**: Updated `github.com/aws/smithy-go` to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.19.0 (2022-01-28)

* **Feature**: Updated to latest API model.

# v1.18.0 (2022-01-14)

* **Feature**: Updated `github.com/aws/smithy-go` to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.17.0 (2022-01-07)

* **Feature**: API client updated
* **Feature**: Updated `github.com/aws/smithy-go` to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.16.0 (2021-12-21)

* **Feature**: API Paginators now support specifying the initial starting token, and support stopping on empty string tokens.

# v1.15.1 (2021-12-02)

* **Bug Fix**: Fixes a bug that prevented aws.EndpointResolverWithOptions from being used by the service client. ([#1514](https://github.com/aws/aws-sdk-go-v2/pull/1514))
* **Dependency Update**: Updated to the latest SDK module versions

# v1.15.0 (2021-11-19)

* **Feature**: API client updated
* **Dependency Update**: Updated to the latest SDK module versions

# v1.14.0 (2021-11-06)

* **Feature**: The SDK now supports configuration of FIPS and DualStack endpoints using environment variables, shared configuration, or programmatically.
* **Feature**: Updated `github.com/aws/smithy-go` to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.13.0 (2021-10-21)

* **Feature**: API client updated
* **Feature**: Updated  to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.12.0 (2021-10-11)

* **Feature**: API client updated
* **Dependency Update**: Updated to the latest SDK module versions

# v1.11.0 (2021-09-24)

* **Feature**: API client updated

# v1.10.1 (2021-09-17)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.0 (2021-08-27)

* **Feature**: Updated API model to latest revision.
* **Feature**: Updated `github.com/aws/smithy-go` to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.9.1 (2021-08-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.9.0 (2021-08-04)

* **Feature**: Updated to latest API model.
* **Dependency Update**: Updated `github.com/aws/smithy-go` to latest version.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.8.0 (2021-07-15)

* **Feature**: Updated service model to latest version.
* **Dependency Update**: Updated `github.com/aws/smithy-go` to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.7.0 (2021-07-01)

* **Feature**: API client updated

# v1.6.0 (2021-06-25)

* **Feature**: Updated `github.com/aws/smithy-go` to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.5.1 (2021-05-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.5.0 (2021-05-14)

* **Feature**: Constant has been added to modules to enable runtime version inspection for reporting.
* **Feature**: Updated to latest service API model.
* **Dependency Update**: Updated to the latest SDK module versions

