# v1.92.4 (2026-12-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.92.3 (2026-12-29)

* **Dependency Update**: Update to smithy-go v1.33.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.92.2 (2026-12-28)

* **Dependency Update**: Update to smithy-go v1.33.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.92.1 (2026-12-22)

* **Dependency Update**: Update to smithy-go v1.32.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.92.0 (2026-12-21)

* **Feature**: Introducing AWS Security Hub Extended Auto Deployment, which lets you set up an Extended plan partner product and deploy its security capabilities to the accounts in your organization from Security Hub, with deployment status in one place.

# v1.91.1 (2026-12-17)

* **Dependency Update**: Bump minimum Go version to 1.25.
* **Dependency Update**: Update to smithy-go v1.31.2.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.91.0 (2026-12-15)

* **Feature**: This release adds the UpdateSecurityHubV2 operation to change a  Security Hub plan, and adds the SecurityHubPlan parameter to the EnableSecurityHubV2 and DescribeSecurityHubV2 operations.
* **Dependency Update**: Update to smithy-go v1.31.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.90.0 (2026-12-14)

* **Feature**: Add new cred caching refresh/invalidate behavior for in scope credential providers
* **Dependency Update**: Update to smithy-go v1.30.0.
* **Dependency Update**: Update to smithy-go v1.30.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.89.0 (2026-12-09)

* **Feature**: Build the legacy endpoint partition tables and region regular expressions lazily on first use instead of at package initialization, which reduces startup allocations and binary size.
* **Feature**: Reduce the size of generated schema code. This does not change client behavior or the exported API.

# v1.88.4 (2026-12-08)

* **Dependency Update**: Update to smithy-go v1.29.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.88.3 (2026-12-01)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.88.2 (2026-11-27)

* **Dependency Update**: Update smithy-go to v1.28.11
* **Dependency Update**: Updated to the latest SDK module versions

# v1.88.1 (2026-11-25)

* **Dependency Update**: Update to smithy-go v1.28.10.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.88.0 (2026-11-17)

* **Feature**: Security Hub now supports Google Cloud. Use connector APIs to connect GCP organizations or projects and monitor their security posture. It also infers resource criticality from tags, CloudWatch metrics, and SBOM data to help you prioritize findings

# v1.87.0 (2026-11-13)

* **Feature**: New DISABLED status for Security Hub CSPM Central Configuration.

# v1.86.3 (2026-11-10)

* **Dependency Update**: Update to smithy-go v1.28.9.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.86.2 (2026-11-06)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.86.1 (2026-11-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.86.0 (2026-11-04)

* **Feature**: Release Software APIs- GetSoftwareV2, GetSoftwareStatisticsV2 and GetSoftwareResourcesV2 to list software packages with aggregated resource count, get aggregated software statistics, and find the resources that contain a specific software package.
* **Dependency Update**: Update to smithy-go v1.28.8.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.85.4 (2026-10-30)

* **Bug Fix**: Fix malformed JSON when serializing nil lists or maps in union members, map values, and list elements.

# v1.85.3 (2026-10-27)

* **Dependency Update**: Update to smithy-go v1.28.7.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.85.2 (2026-10-22)

* **Bug Fix**: Update smithy-go to v1.28.6
* **Dependency Update**: Updated to the latest SDK module versions

# v1.85.1 (2026-10-19)

* **Bug Fix**: Allow lists with null values to deserialize into its zero value instead of failing

# v1.85.0 (2026-10-13)

* **Feature**: Adds and updates APIs to support criticality. This feature allows customers to create automation rules to assign criticality to resources matching a criteria. With this release, resources and exposure findings will include the criticality.

# v1.84.1 (2026-10-09.2)

* **Dependency Update**: Update to smithy-go v1.28.5.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.84.0 (2026-10-08)

* **Feature**: Release findings export APIs - StartExportJobV2, GetExportJobV2, ListExportJobsV2, and CancelExportJobV2. This supports exporting findings from AWS Security Hub to Amazon S3 bucket.
* **Dependency Update**: Update to smithy-go v1.28.4.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.83.1 (2026-10-06)

* No change notes available for this release.

# v1.83.0 (2026-10-01)

* **Feature**: Adds GetRemediationsV2 and ListExposuresByRemediationV2 APIs. This feature allows customers to see their highest priority remediations for their Exposure findings. Remediations target key changes customers can make to resources to drive finding resolution.

# v1.82.1 (2026-09-24)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.82.0 (2026-09-15)

* **Feature**: Enable schema-based (de)serialization for this service.

# v1.81.0 (2026-09-09)

* **Feature**: Stop registering the `retry.MetricsHeader` middleware in generated clients. The `Amz-Sdk-Request` header is now set by the retry middleware itself.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.80.0 (2026-09-04)

* **Feature**: Stop registering the `spanRetryLoop` middleware in generated clients. The retry loop's tracing span is now opened by the retry middleware itself.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.79.0 (2026-08-31.2)

* **Feature**: Stop registering the `SetCredentialSourceMiddleware` middleware in generated clients. Credential source user agent features are now set when the client's middleware stack is constructed.

# v1.78.1 (2026-08-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.78.0 (2026-08-27)

* **Feature**: Support connection read timeouts in the SDK. This is currently available on an opt-in basis by setting env `AWS_ENABLE_DEFAULT_SOCKET_TIMEOUT_2026=true`.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.77.0 (2026-08-26)

* **Feature**: Stop registering the `ComputeContentLength` middleware in generated clients. `Content-Length` is now set when the request body is set via `SetStream`.
* **Dependency Update**: Update to smithy-go v1.28.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.76.4 (2026-08-25)

* **Dependency Update**: Update to smithy-go v1.27.10.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.76.3 (2026-08-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.76.2 (2026-08-14)

* **Dependency Update**: Update to smithy-go v1.27.8.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.76.1 (2026-08-10)

* **Dependency Update**: Update to smithy-go v1.27.7.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.76.0 (2026-08-06)

* **Feature**: Security Hub is adding a new public API, ListFreeTrialStatusesV2 to describe the free trial statuses of the Security Hub service and its opt-in features.

# v1.75.4 (2026-08-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.75.3 (2026-07-31.2)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.27.6 to fix various serde issues in HTTP binding services.

# v1.75.2 (2026-07-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.75.1 (2026-07-28)

* **Dependency Update**: Update to smithy-go v1.27.5.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.75.0 (2026-07-21)

* **Feature**: Add an option to clients to disable clock skew
* **Documentation**: Security Hub standard and control multicloud API documentation updates
* **Dependency Update**: Updated to the latest SDK module versions

# v1.74.0 (2026-07-14)

* **Feature**: AWS Security Hub now provides an AI inventory, giving central security teams a continuously updated, organization-wide view of AI assets and their security posture

# v1.73.1 (2026-07-13)

* No change notes available for this release.

# v1.73.0 (2026-07-07)

* **Feature**: release SecurityHub MultiCloud integration with Azure

# v1.72.0 (2026-07-06)

* **Feature**: Add request serialization snapshot tests.

# v1.71.9 (2026-07-01)

* **Bug Fix**: Bump smithy-go to 1.27.3, fix JSON encorder for document.Number, endpoint host label format validation and CBOR union serialization on new serde
* **Dependency Update**: Updated to the latest SDK module versions

# v1.71.8 (2026-06-29)

* No change notes available for this release.

# v1.71.7 (2026-06-09)

* No change notes available for this release.

# v1.71.6 (2026-06-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.71.5 (2026-06-04)

* **Dependency Update**: Update to smithy-go v1.27.1 to fix several union-related deserialization bugs in schema-serde-enabled services.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.71.4 (2026-06-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.71.3 (2026-06-02)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.71.2 (2026-05-29)

* **Dependency Update**: Update to smithy-go v1.26.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.71.1 (2026-05-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.71.0 (2026-05-21)

* **Feature**: Adding new BDD representation of endpoint ruleset

# v1.70.0 (2026-05-06)

* **Feature**: Release GenerateRecommendedPolicyV2 and GetRecommendedPolicyV2 APIs. This supports generating and retrieving policy recommendations to remediate unused permissions findings that are now being supported on Security Hub.

# v1.69.2 (2026-04-29)

* **Dependency Update**: Update to smithy-go v1.25.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.69.1 (2026-04-17)

* **Dependency Update**: Bump smithy-go to 1.25.0 to support endpointBdd trait
* **Dependency Update**: Updated to the latest SDK module versions

# v1.69.0 (2026-04-13)

* **Feature**: Provide organizational unit scoping capability for GetFindingsV2, GetFindingStatisticsV2, GetResourcesV2, GetResourcesStatisticsV2 APIs.

# v1.68.3 (2026-03-26)

* **Bug Fix**: Fix a bug where a recorded clock skew could persist on the client even if the client and server clock ended up realigning.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.68.2 (2026-03-13)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.68.1 (2026-03-03)

* **Dependency Update**: Bump minimum Go version to 1.24
* **Dependency Update**: Updated to the latest SDK module versions

# v1.68.0 (2026-02-26)

* **Feature**: Security Hub added EXTENDED PLAN integration type to DescribeProductsV2 and added metadata.product.vendor name GroupBy support to GetFindingStatisticsV2

# v1.67.5 (2026-02-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.67.4 (2026-02-16)

* No change notes available for this release.

# v1.67.3 (2026-01-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.67.2 (2025-12-11)

* No change notes available for this release.

# v1.67.1 (2025-12-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.67.0 (2025-12-02)

* **Feature**: ITSM enhancements: DRYRUN mode for testing ticket creation, ServiceNow now uses AWS Secrets Manager for credentials, ConnectorRegistrationsV2 renamed to RegisterConnectorV2, added ServiceQuotaExceededException error, and ConnectorStatus visibility in CreateConnectorV2.
* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.24.0. Notably this version of the library reduces the allocation footprint of the middleware system. We observe a ~10% reduction in allocations per SDK call with this change.

# v1.66.1 (2025-11-25)

* **Bug Fix**: Add error check for endpoint param binding during auth scheme resolution to fix panic reported in #3234

# v1.66.0 (2025-11-20)

* **Feature**: Release Findings and Resources Trends APIs- GetFindingsTrendsV2 and GetResourcesTrendsV2. This supports time-series aggregated counts with composite filtering for 1-year of historical data analysis of Findings and Resources.

# v1.65.5 (2025-11-19.2)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.65.4 (2025-11-12)

* **Bug Fix**: Further reduce allocation overhead when the metrics system isn't in-use.
* **Bug Fix**: Reduce allocation overhead when the client doesn't have any HTTP interceptors configured.
* **Bug Fix**: Remove blank trace spans towards the beginning of the request that added no additional information. This conveys a slight reduction in overall allocations.

# v1.65.3 (2025-11-11)

* **Bug Fix**: Return validation error if input region is not a valid host label.

# v1.65.2 (2025-11-04)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.23.2 which should convey some passive reduction of overall allocations, especially when not using the metrics system.

# v1.65.1 (2025-10-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.65.0 (2025-10-24)

* **Feature**: Release 3 layer filter support in GetFindingsV2, GetFindingStatisticsV2, GetResourcesV2,GetResourcesStatisticsV2, AutomationRule V2 APIs. Update filter casing in GetResourcesV2, GetResourcesStatisticsV2 APIs. Add new filters in GetFindingsV2, GetFindingStatisticsV2, AutomationRule V2 APIs.

# v1.64.6 (2025-10-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.64.5 (2025-10-16)

* **Dependency Update**: Bump minimum Go version to 1.23.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.64.4 (2025-09-26)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.64.3 (2025-09-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.64.2 (2025-09-19)

* No change notes available for this release.

# v1.64.1 (2025-09-10)

* No change notes available for this release.

# v1.64.0 (2025-09-08)

* **Feature**: This release adds the RESOURCE_NOT_FOUND error code as a possible value in responses to the following operations: BatchGetStandardsControlAssociations, BatchUpdateStandardsControlAssociations, and BatchGetSecurityControls.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.63.2 (2025-08-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.63.1 (2025-08-27)

* **Dependency Update**: Update to smithy-go v1.23.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.63.0 (2025-08-26)

* **Feature**: Remove incorrect endpoint tests

# v1.62.2 (2025-08-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.62.1 (2025-08-20)

* **Bug Fix**: Remove unused deserialization code.

# v1.62.0 (2025-08-11)

* **Feature**: Add support for configuring per-service Options via callback on global config.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.61.0 (2025-08-04)

* **Feature**: Support configurable auth scheme preferences in service clients via AWS_AUTH_SCHEME_PREFERENCE in the environment, auth_scheme_preference in the config file, and through in-code settings on LoadDefaultConfig and client constructor methods.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.60.0 (2025-08-01)

* **Feature**: Release new resource detail type CodeRepository

# v1.59.1 (2025-07-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.59.0 (2025-07-28)

* **Feature**: Add support for HTTP interceptors.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.58.2 (2025-07-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.58.1 (2025-07-18)

* No change notes available for this release.

# v1.58.0 (2025-06-17)

* **Feature**: Adds operations, structures, and exceptions required for public preview release of Security Hub V2.
* **Dependency Update**: Update to smithy-go v1.22.4.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.57.5 (2025-06-10)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.57.4 (2025-05-12)

* No change notes available for this release.

# v1.57.3 (2025-05-02)

* No change notes available for this release.

# v1.57.2 (2025-04-08)

* **Documentation**: Documentation updates for AWS Security Hub.

# v1.57.1 (2025-04-03)

* No change notes available for this release.

# v1.57.0 (2025-03-10)

* **Feature**: This release adds new StandardsControlsUpdatable field to the StandardsSubscription resource

# v1.56.1 (2025-03-04.2)

* **Bug Fix**: Add assurance test for operation order.

# v1.56.0 (2025-02-27)

* **Feature**: Track credential providers via User-Agent Feature ids
* **Dependency Update**: Updated to the latest SDK module versions

# v1.55.11 (2025-02-18)

* **Bug Fix**: Bump go version to 1.22
* **Dependency Update**: Updated to the latest SDK module versions

# v1.55.10 (2025-02-17)

* No change notes available for this release.

# v1.55.9 (2025-02-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.55.8 (2025-01-31)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.55.7 (2025-01-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.55.6 (2025-01-24)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.22.2.

# v1.55.5 (2025-01-17)

* **Bug Fix**: Fix bug where credentials weren't refreshed during retry loop.

# v1.55.4 (2025-01-15)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.55.3 (2025-01-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.55.2 (2024-12-26)

* **Documentation**: Documentation updates for AWS Security Hub

# v1.55.1 (2024-12-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.55.0 (2024-12-02)

* **Feature**: Add new Multi Domain Correlation findings.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.54.7 (2024-11-18)

* **Dependency Update**: Update to smithy-go v1.22.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.54.6 (2024-11-07)

* **Bug Fix**: Adds case-insensitive handling of error message fields in service responses

# v1.54.5 (2024-11-06)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.54.4 (2024-10-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.54.3 (2024-10-23)

* No change notes available for this release.

# v1.54.2 (2024-10-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.54.1 (2024-10-07)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.54.0 (2024-10-04)

* **Feature**: Add support for HTTP client metrics.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.53.4 (2024-10-03)

* No change notes available for this release.

# v1.53.3 (2024-09-27)

* **Documentation**: Documentation updates for AWS Security Hub

# v1.53.2 (2024-09-25)

* No change notes available for this release.

# v1.53.1 (2024-09-23)

* No change notes available for this release.

# v1.53.0 (2024-09-20)

* **Feature**: Add tracing and metrics support to service clients.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.52.5 (2024-09-17)

* **Bug Fix**: **BREAKFIX**: Only generate AccountIDEndpointMode config for services that use it. This is a compiler break, but removes no actual functionality, as no services currently use the account ID in endpoint resolution.

# v1.52.4 (2024-09-11)

* No change notes available for this release.

# v1.52.3 (2024-09-10)

* **Documentation**: Documentation update for Security Hub

# v1.52.2 (2024-09-04)

* No change notes available for this release.

# v1.52.1 (2024-09-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.52.0 (2024-08-21)

* **Feature**: Security Hub documentation and definition updates

# v1.51.4 (2024-08-15)

* **Dependency Update**: Bump minimum Go version to 1.21.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.51.3 (2024-07-10.2)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.51.2 (2024-07-10)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.51.1 (2024-06-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.51.0 (2024-06-26)

* **Feature**: Support list-of-string endpoint parameter.

# v1.50.2 (2024-06-20)

* **Documentation**: Documentation updates for Security Hub

# v1.50.1 (2024-06-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.50.0 (2024-06-18)

* **Feature**: Track usage of various AWS SDK features in user-agent string.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.49.3 (2024-06-17)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.49.2 (2024-06-07)

* **Bug Fix**: Add clock skew correction on all service clients
* **Dependency Update**: Updated to the latest SDK module versions

# v1.49.1 (2024-06-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.49.0 (2024-05-29)

* **Feature**: Add ROOT type for TargetType model

# v1.48.4 (2024-05-23)

* No change notes available for this release.

# v1.48.3 (2024-05-16)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.48.2 (2024-05-15)

* **Documentation**: Documentation-only update for AWS Security Hub
* **Dependency Update**: Updated to the latest SDK module versions

# v1.48.1 (2024-05-08)

* **Bug Fix**: GoDoc improvement

# v1.48.0 (2024-05-01)

* **Feature**: Updated CreateMembers API request with limits.

# v1.47.2 (2024-04-02)

* **Documentation**: Documentation updates for AWS Security Hub

# v1.47.1 (2024-03-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.47.0 (2024-03-22)

* **Feature**: Added new resource detail object to ASFF, including resource for LastKnownExploitAt

# v1.46.3 (2024-03-18)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.46.2 (2024-03-07)

* **Bug Fix**: Remove dependency on go-cmp.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.46.1 (2024-02-23)

* **Bug Fix**: Move all common, SDK-side middleware stack ops into the service client module to prevent cross-module compatibility issues in the future.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.46.0 (2024-02-22)

* **Feature**: Add middleware stack snapshot tests.

# v1.45.2 (2024-02-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.45.1 (2024-02-20)

* **Bug Fix**: When sourcing values for a service's `EndpointParameters`, the lack of a configured region (i.e. `options.Region == ""`) will now translate to a `nil` value for `EndpointParameters.Region` instead of a pointer to the empty string `""`. This will result in a much more explicit error when calling an operation instead of an obscure hostname lookup failure.

# v1.45.0 (2024-02-13)

* **Feature**: Bump minimum Go version to 1.20 per our language support policy.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.44.3 (2024-01-16)

* **Documentation**: Documentation updates for AWS Security Hub

# v1.44.2 (2024-01-04)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.44.1 (2023-12-20)

* No change notes available for this release.

# v1.44.0 (2023-12-11)

* **Feature**: Added new resource detail objects to ASFF, including resources for AwsDynamoDbTable, AwsEc2ClientVpnEndpoint, AwsMskCluster, AwsS3AccessPoint, AwsS3Bucket

# v1.43.5 (2023-12-08)

* **Bug Fix**: Reinstate presence of default Retryer in functional options, but still respect max attempts set therein.

# v1.43.4 (2023-12-07)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.43.3 (2023-12-06)

* **Bug Fix**: Restore pre-refactor auth behavior where all operations could technically be performed anonymously.

# v1.43.2 (2023-12-01)

* **Bug Fix**: Correct wrapping of errors in authentication workflow.
* **Bug Fix**: Correctly recognize cache-wrapped instances of AnonymousCredentials at client construction.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.43.1 (2023-11-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.43.0 (2023-11-29)

* **Feature**: Expose Options() accessor on service clients.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.42.2 (2023-11-28.2)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.42.1 (2023-11-28)

* **Bug Fix**: Respect setting RetryMaxAttempts in functional options at client construction.

# v1.42.0 (2023-11-27.2)

* **Feature**: Adds and updates APIs to support central configuration. This feature allows the Security Hub delegated administrator to configure Security Hub for their entire AWS Org across multiple regions from a home Region. With this release, findings also include account name and application metadata.

# v1.41.0 (2023-11-27)

* **Feature**: Adds and updates APIs to support customizable security controls. This feature allows Security Hub customers to provide custom parameters for security controls. With this release, findings for controls that support custom parameters will include the parameters used to generate the findings.

# v1.40.3 (2023-11-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.40.2 (2023-11-15)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.40.1 (2023-11-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.40.0 (2023-11-01)

* **Feature**: Adds support for configured endpoints via environment variables and the AWS shared configuration file.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.39.0 (2023-10-31)

* **Feature**: **BREAKING CHANGE**: Bump minimum go version to 1.19 per the revised [go version support policy](https://aws.amazon.com/blogs/developer/aws-sdk-for-go-aligns-with-go-release-policy-on-supported-runtimes/).
* **Dependency Update**: Updated to the latest SDK module versions

# v1.38.0 (2023-10-24)

* **Feature**: **BREAKFIX**: Correct nullability and default value representation of various input fields across a large number of services. Calling code that references one or more of the affected fields will need to update usage accordingly. See [2162](https://github.com/aws/aws-sdk-go-v2/issues/2162).

# v1.37.2 (2023-10-12)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.37.1 (2023-10-06)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.37.0 (2023-10-05)

* **Feature**: Added new resource detail objects to ASFF, including resources for AwsEventsEventbus, AwsEventsEndpoint, AwsDmsEndpoint, AwsDmsReplicationTask, AwsDmsReplicationInstance, AwsRoute53HostedZone, and AwsMskCluster

# v1.36.2 (2023-09-07)

* **Documentation**: Documentation updates for AWS Security Hub

# v1.36.1 (2023-08-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.36.0 (2023-08-18)

* **Feature**: Added Inspector Lambda code Vulnerability section to ASFF, including GeneratorDetails, EpssScore, ExploitAvailable, and CodeVulnerabilities.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.35.4 (2023-08-17)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.35.3 (2023-08-10)

* No change notes available for this release.

# v1.35.2 (2023-08-07)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.35.1 (2023-08-01)

* No change notes available for this release.

# v1.35.0 (2023-07-31)

* **Feature**: Adds support for smithy-modeled endpoint resolution. A new rules-based endpoint resolution will be added to the SDK which will supercede and deprecate existing endpoint resolution. Specifically, EndpointResolver will be deprecated while BaseEndpoint and EndpointResolverV2 will take its place. For more information, please see the Endpoints section in our Developer Guide.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.34.1 (2023-07-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.34.0 (2023-07-25)

* **Feature**: Add support for CONTAINS and NOT_CONTAINS comparison operators for Automation Rules string filters and map filters

# v1.33.3 (2023-07-13)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.33.2 (2023-07-05)

* **Documentation**: Documentation updates for AWS Security Hub

# v1.33.1 (2023-06-15)

* No change notes available for this release.

# v1.33.0 (2023-06-13)

* **Feature**: Add support for Security Hub Automation Rules
* **Dependency Update**: Updated to the latest SDK module versions

# v1.32.0 (2023-05-30)

* **Feature**: Added new resource detail objects to ASFF, including resources for AwsGuardDutyDetector, AwsAmazonMqBroker, AwsEventSchemasRegistry, AwsAppSyncGraphQlApi and AwsStepFunctionStateMachine.

# v1.31.1 (2023-05-26)

* No change notes available for this release.

# v1.31.0 (2023-05-04)

* **Feature**: Add support for Finding History.

# v1.30.3 (2023-04-24)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.30.2 (2023-04-10)

* No change notes available for this release.

# v1.30.1 (2023-04-07)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.30.0 (2023-03-27)

* **Feature**: Added new resource detail objects to ASFF, including resources for AwsEksCluster, AWSS3Bucket, AwsEc2RouteTable and AwsEC2Instance.

# v1.29.3 (2023-03-22)

* No change notes available for this release.

# v1.29.2 (2023-03-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.29.1 (2023-03-10)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.29.0 (2023-02-24)

* **Feature**: New Security Hub APIs and updates to existing APIs that help you consolidate control findings and enable and disable controls across all supported standards

# v1.28.5 (2023-02-22)

* **Bug Fix**: Prevent nil pointer dereference when retrieving error codes.

# v1.28.4 (2023-02-21)

* **Documentation**: Documentation updates for AWS Security Hub

# v1.28.3 (2023-02-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.28.2 (2023-02-15)

* **Announcement**: When receiving an error response in restJson-based services, an incorrect error type may have been returned based on the content of the response. This has been fixed via PR #2012 tracked in issue #1910.
* **Bug Fix**: Correct error type parsing for restJson services.

# v1.28.1 (2023-02-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.28.0 (2023-01-31)

* **Feature**: New fields have been added to the AWS Security Finding Format. Compliance.SecurityControlId is a unique identifier for a security control across standards. Compliance.AssociatedStandards contains all enabled standards in which a security control is enabled.

# v1.27.1 (2023-01-13)

* No change notes available for this release.

# v1.27.0 (2023-01-05)

* **Feature**: Add `ErrorCodeOverride` field to all error structs (aws/smithy-go#401).

# v1.26.0 (2022-12-15)

* **Feature**: Added new resource details objects to ASFF, including resources for AwsEc2LaunchTemplate, AwsSageMakerNotebookInstance, AwsWafv2WebAcl and AwsWafv2RuleGroup.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.1 (2022-12-02)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.0 (2022-11-29)

* **Feature**: Adding StandardsManagedBy field to DescribeStandards API response

# v1.24.0 (2022-11-17)

* **Feature**: Added SourceLayerArn and SourceLayerHash field for security findings.  Updated AwsLambdaFunction Resource detail

# v1.23.8 (2022-11-11)

* **Documentation**: Documentation updates for Security Hub

# v1.23.7 (2022-10-24)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.23.6 (2022-10-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.23.5 (2022-09-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.23.4 (2022-09-14)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.23.3 (2022-09-02)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.23.2 (2022-08-31)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.23.1 (2022-08-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.23.0 (2022-08-22)

* **Feature**: Added new resource details objects to ASFF, including resources for AwsBackupBackupVault, AwsBackupBackupPlan and AwsBackupRecoveryPoint. Added FixAvailable, FixedInVersion and Remediation  to Vulnerability.

# v1.22.7 (2022-08-11)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.22.6 (2022-08-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.22.5 (2022-08-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.22.4 (2022-08-01)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.22.3 (2022-07-26)

* **Documentation**: Documentation updates for AWS Security Hub

# v1.22.2 (2022-07-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.22.1 (2022-06-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.22.0 (2022-06-16)

* **Feature**: Added Threats field for security findings. Added new resource details for ECS Container, ECS Task, RDS SecurityGroup, Kinesis Stream, EC2 TransitGateway, EFS AccessPoint, CloudFormation Stack, CloudWatch Alarm, VPC Peering Connection and WAF Rules

# v1.21.4 (2022-06-10)

* No change notes available for this release.

# v1.21.3 (2022-06-07)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.21.2 (2022-05-17)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.21.1 (2022-05-06)

* **Documentation**: Documentation updates for Security Hub API reference

# v1.21.0 (2022-04-25)

* **Feature**: Security Hub now lets you opt-out of auto-enabling the defaults standards (CIS and FSBP) in accounts that are auto-enabled with Security Hub via Security Hub's integration with AWS Organizations.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.20.0 (2022-04-05)

* **Feature**: Added additional ASFF details for RdsSecurityGroup AutoScalingGroup, ElbLoadBalancer, CodeBuildProject and RedshiftCluster.

# v1.19.3 (2022-03-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.19.2 (2022-03-24)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.19.1 (2022-03-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.19.0 (2022-03-08)

* **Feature**: Updated `github.com/aws/smithy-go` to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.0 (2022-02-24)

* **Feature**: API client updated
* **Feature**: Adds RetryMaxAttempts and RetryMod to API client Options. This allows the API clients' default Retryer to be configured from the shared configuration files or environment variables. Adding a new Retry mode of `Adaptive`. `Adaptive` retry mode is an experimental mode, adding client rate limiting when throttles reponses are received from an API. See [retry.AdaptiveMode](https://pkg.go.dev/github.com/aws/aws-sdk-go-v2/aws/retry#AdaptiveMode) for more details, and configuration options.
* **Feature**: Updated `github.com/aws/smithy-go` to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.17.0 (2022-01-28)

* **Feature**: Updated to latest API model.

# v1.16.0 (2022-01-14)

* **Feature**: Updated `github.com/aws/smithy-go` to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.15.0 (2022-01-07)

* **Feature**: Updated `github.com/aws/smithy-go` to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.14.0 (2021-12-21)

* **Feature**: API Paginators now support specifying the initial starting token, and support stopping on empty string tokens.
* **Feature**: API client updated

# v1.13.2 (2021-12-02)

* **Bug Fix**: Fixes a bug that prevented aws.EndpointResolverWithOptions from being used by the service client. ([#1514](https://github.com/aws/aws-sdk-go-v2/pull/1514))
* **Dependency Update**: Updated to the latest SDK module versions

# v1.13.1 (2021-11-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.13.0 (2021-11-06)

* **Feature**: The SDK now supports configuration of FIPS and DualStack endpoints using environment variables, shared configuration, or programmatically.
* **Feature**: Updated `github.com/aws/smithy-go` to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.12.0 (2021-10-21)

* **Feature**: API client updated
* **Feature**: Updated  to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.11.0 (2021-10-11)

* **Feature**: API client updated
* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.1 (2021-09-17)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.0 (2021-09-02)

* **Feature**: API client updated

# v1.9.0 (2021-08-27)

* **Feature**: Updated `github.com/aws/smithy-go` to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.8.1 (2021-08-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.8.0 (2021-08-04)

* **Feature**: Updated to latest API model.
* **Dependency Update**: Updated `github.com/aws/smithy-go` to latest version.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.7.1 (2021-07-15)

* **Dependency Update**: Updated `github.com/aws/smithy-go` to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.7.0 (2021-06-25)

* **Feature**: API client updated
* **Feature**: Updated `github.com/aws/smithy-go` to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.0 (2021-05-20)

* **Feature**: API client updated
* **Dependency Update**: Updated to the latest SDK module versions

# v1.5.0 (2021-05-14)

* **Feature**: Constant has been added to modules to enable runtime version inspection for reporting.
* **Dependency Update**: Updated to the latest SDK module versions

