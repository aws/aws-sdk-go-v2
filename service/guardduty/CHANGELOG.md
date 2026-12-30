# v1.104.7 (2026-12-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.104.6 (2026-12-29)

* **Dependency Update**: Update to smithy-go v1.33.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.104.5 (2026-12-28)

* **Dependency Update**: Update to smithy-go v1.33.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.104.4 (2026-12-22)

* **Dependency Update**: Update to smithy-go v1.32.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.104.3 (2026-12-17)

* **Dependency Update**: Bump minimum Go version to 1.25.
* **Dependency Update**: Update to smithy-go v1.31.2.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.104.2 (2026-12-16)

* No change notes available for this release.

# v1.104.1 (2026-12-15)

* **Dependency Update**: Update to smithy-go v1.31.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.104.0 (2026-12-14)

* **Feature**: Add new cred caching refresh/invalidate behavior for in scope credential providers
* **Dependency Update**: Update to smithy-go v1.30.0.
* **Dependency Update**: Update to smithy-go v1.30.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.103.0 (2026-12-09)

* **Feature**: Build the legacy endpoint partition tables and region regular expressions lazily on first use instead of at package initialization, which reduces startup allocations and binary size.
* **Feature**: Reduce the size of generated schema code. This does not change client behavior or the exported API.

# v1.102.4 (2026-12-08)

* **Dependency Update**: Update to smithy-go v1.29.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.102.3 (2026-12-01)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.102.2 (2026-11-27)

* **Dependency Update**: Update smithy-go to v1.28.11
* **Dependency Update**: Updated to the latest SDK module versions

# v1.102.1 (2026-11-25)

* **Dependency Update**: Update to smithy-go v1.28.10.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.102.0 (2026-11-12)

* **Feature**: Adds the ListInvestigationRecords API, which returns the step-by-step records of a completed investigation. Adds investigation scope details and an optional structured summary to GetInvestigation. Adds filter criteria and investigation type to ListInvestigations.

# v1.101.8 (2026-11-11)

* No change notes available for this release.

# v1.101.7 (2026-11-10)

* **Dependency Update**: Update to smithy-go v1.28.9.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.101.6 (2026-11-06)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.101.5 (2026-11-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.101.4 (2026-11-04)

* **Dependency Update**: Update to smithy-go v1.28.8.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.101.3 (2026-10-30)

* **Bug Fix**: Fix malformed JSON when serializing nil lists or maps in union members, map values, and list elements.

# v1.101.2 (2026-10-27)

* **Dependency Update**: Update to smithy-go v1.28.7.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.101.1 (2026-10-22)

* **Bug Fix**: Update smithy-go to v1.28.6
* **Dependency Update**: Updated to the latest SDK module versions

# v1.101.0 (2026-10-19)

* **Feature**: Adding a new Expected Bucket Owner optional field for GuardDuty publishing destination APIs
* **Bug Fix**: Fix deserialization failure when `Observations.Text` lists contains a null value.

# v1.100.0 (2026-10-14)

* **Feature**: Releasing support for Custom Detection Rule Runtime Monitoring

# v1.99.1 (2026-10-09.2)

* **Dependency Update**: Update to smithy-go v1.28.5.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.99.0 (2026-10-08)

* **Feature**: Added support for GuardDuty RDS Data Activity Monitoring
* **Feature**: Enable schema-based (de)serialization for this service.
* **Dependency Update**: Update to smithy-go v1.28.4.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.98.0 (2026-10-06)

* **Feature**: Enable schema-based (de)serialization for this service.

# v1.97.0 (2026-09-30)

* **Feature**: Enable schema-based (de)serialization for this service.
* **Feature**: GuardDuty AWS Organizations policy integration. GetDetector and GetMemberDetectors now show whether a GuardDuty policy manages a feature.

# v1.96.0 (2026-09-28)

* **Feature**: Adding awsServiceName field to GuardDuty Findings
* **Feature**: Enable schema-based (de)serialization for this service.

# v1.95.0 (2026-09-24)

* **Feature**: Enable schema-based (de)serialization for this service.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.94.0 (2026-09-21)

* **Feature**: Enable schema-based (de)serialization for this service.

# v1.93.0 (2026-09-17)

* **Feature**: This change surfaces AI Protection resources on existing public IAM attack sequences. Customers will now see which model was accessed and whether a guardrail intervened as part of the credential-compromise sequence.

# v1.92.0 (2026-09-09)

* **Feature**: Stop registering the `retry.MetricsHeader` middleware in generated clients. The `Amz-Sdk-Request` header is now set by the retry middleware itself.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.91.0 (2026-09-04)

* **Feature**: Stop registering the `spanRetryLoop` middleware in generated clients. The retry loop's tracing span is now opened by the retry middleware itself.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.90.0 (2026-09-03)

* **Feature**: Adding support for Sequence Activities in GuardDuty Findings

# v1.89.0 (2026-09-01)

* **Feature**: Amazon GuardDuty now supports custom detection rules, including APIs to manage rule associations and organization-level configurations.

# v1.88.0 (2026-08-31.2)

* **Feature**: Stop registering the `SetCredentialSourceMiddleware` middleware in generated clients. Credential source user agent features are now set when the client's middleware stack is constructed.

# v1.87.1 (2026-08-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.87.0 (2026-08-27)

* **Feature**: Support connection read timeouts in the SDK. This is currently available on an opt-in basis by setting env `AWS_ENABLE_DEFAULT_SOCKET_TIMEOUT_2026=true`.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.86.0 (2026-08-26)

* **Feature**: Stop registering the `ComputeContentLength` middleware in generated clients. `Content-Length` is now set when the request body is set via `SetStream`.
* **Dependency Update**: Update to smithy-go v1.28.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.85.8 (2026-08-25)

* **Dependency Update**: Update to smithy-go v1.27.10.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.85.7 (2026-08-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.85.6 (2026-08-14)

* **Dependency Update**: Update to smithy-go v1.27.8.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.85.5 (2026-08-10)

* **Dependency Update**: Update to smithy-go v1.27.7.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.85.4 (2026-08-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.85.3 (2026-07-31.2)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.27.6 to fix various serde issues in HTTP binding services.

# v1.85.2 (2026-07-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.85.1 (2026-07-28)

* **Dependency Update**: Update to smithy-go v1.27.5.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.85.0 (2026-07-22)

* **Feature**: Amazon GuardDuty now returns filter lifecycle metadata in GetFilter responses. The response includes createdAt and updatedAt timestamps and a version number that increments on each update, giving you visibility into when a filter was created and last modified.

# v1.84.0 (2026-07-21)

* **Feature**: Add an option to clients to disable clock skew
* **Dependency Update**: Updated to the latest SDK module versions

# v1.83.1 (2026-07-17)

* No change notes available for this release.

# v1.83.0 (2026-07-13)

* **Feature**: GuardDuty AI Protection is now publicly available. Findings include Bedrock guardrail details, model details, observation numbers, and continuous scan details. GuardrailArn and GuardrailVersion are deprecated in favor of the guardrails list.

# v1.82.0 (2026-07-09)

* **Feature**: Adding "AI Analyst" enum value for detector

# v1.81.0 (2026-07-06)

* **Feature**: Add request serialization snapshot tests.

# v1.80.2 (2026-07-01)

* **Bug Fix**: Bump smithy-go to 1.27.3, fix JSON encorder for document.Number, endpoint host label format validation and CBOR union serialization on new serde
* **Dependency Update**: Updated to the latest SDK module versions

# v1.80.1 (2026-06-29)

* No change notes available for this release.

# v1.80.0 (2026-06-22)

* **Feature**: Added AI-powered investigations that automatically analyze security findings, correlate related activity, and produce structured summaries with risk assessment, confidence scoring, MITRE technique classification, and actionable next steps.

# v1.79.3 (2026-06-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.79.2 (2026-06-04)

* **Documentation**: Remove unsupported RDS field for filter
* **Dependency Update**: Update to smithy-go v1.27.1 to fix several union-related deserialization bugs in schema-serde-enabled services.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.79.1 (2026-06-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.79.0 (2026-06-02)

* **Feature**: Amazon GuardDuty Runtime Monitoring now supports 3 new SensitiveFileModified finding types (Persistence, PrivilegeEscalation, DefenseEvasion) that detect when security-sensitive system files are modified on EC2 instances or containers, indicating potential compromise through file tampering.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.78.2 (2026-05-29)

* **Dependency Update**: Update to smithy-go v1.26.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.78.1 (2026-05-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.78.0 (2026-05-26)

* **Feature**: Add malware scan support for Continuous Backups, also known as Point-In-Time Recovery Points (PITR).

# v1.77.0 (2026-05-21)

* **Feature**: Adding new BDD representation of endpoint ruleset

# v1.76.0 (2026-05-19)

* **Feature**: Adding support for exposure and vulnerability context from AWS Security Hub in GuardDuty Extended Threat Detection attack sequence findings.

# v1.75.4 (2026-05-07)

* **Documentation**: This is a documentation update

# v1.75.3 (2026-04-29)

* **Dependency Update**: Update to smithy-go v1.25.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.75.2 (2026-04-20)

* **Documentation**: Expanded support for new suppression rule fields.

# v1.75.1 (2026-04-17)

* **Dependency Update**: Bump smithy-go to 1.25.0 to support endpointBdd trait
* **Dependency Update**: Updated to the latest SDK module versions

# v1.75.0 (2026-04-06)

* **Feature**: Migrated to Smithy. No functional changes

# v1.74.2 (2026-03-26)

* **Bug Fix**: Fix a bug where a recorded clock skew could persist on the client even if the client and server clock ended up realigning.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.74.1 (2026-03-13)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.74.0 (2026-03-05)

* **Feature**: Added MALICIOUS FILE to IndicatorType enum in MDC Sequence

# v1.73.2 (2026-03-03)

* **Dependency Update**: Bump minimum Go version to 1.24
* **Dependency Update**: Updated to the latest SDK module versions

# v1.73.1 (2026-02-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.73.0 (2026-01-22)

* **Feature**: Adding new enum value for ScanStatusReason

# v1.72.2 (2026-01-21)

* No change notes available for this release.

# v1.72.1 (2026-01-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.72.0 (2025-12-22)

* **Feature**: Make accountIds a required field in GetRemainingFreeTrialDays API to reflect service behavior.

# v1.71.0 (2025-12-17)

* **Feature**: Add support for dbiResourceId in finding.

# v1.70.1 (2025-12-12)

* No change notes available for this release.

# v1.70.0 (2025-12-09)

* **Feature**: Adding support for Ec2LaunchTemplate Version field

# v1.69.1 (2025-12-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.69.0 (2025-12-02)

* **Feature**: Adding support for extended threat detection for Amazon EC2 and Amazon ECS. Adding support for wild card suppression rules.
* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.24.0. Notably this version of the library reduces the allocation footprint of the middleware system. We observe a ~10% reduction in allocations per SDK call with this change.

# v1.68.2 (2025-11-25)

* **Bug Fix**: Add error check for endpoint param binding during auth scheme resolution to fix panic reported in #3234

# v1.68.1 (2025-11-19.2)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.68.0 (2025-11-19)

* **Feature**: Add support for scanning and viewing scan results for backup resource types

# v1.67.0 (2025-11-17)

* **Feature**: Add S3 On-Demand Object Scanning

# v1.66.2 (2025-11-12)

* **Bug Fix**: Further reduce allocation overhead when the metrics system isn't in-use.
* **Bug Fix**: Reduce allocation overhead when the client doesn't have any HTTP interceptors configured.
* **Bug Fix**: Remove blank trace spans towards the beginning of the request that added no additional information. This conveys a slight reduction in overall allocations.

# v1.66.1 (2025-11-11)

* **Bug Fix**: Return validation error if input region is not a valid host label.

# v1.66.0 (2025-11-10)

* **Feature**: Include tags filed in CreatePublishingDestinationRequest and DescribePublishingDestinationResponse.

# v1.65.4 (2025-11-04)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.23.2 which should convey some passive reduction of overall allocations, especially when not using the metrics system.

# v1.65.3 (2025-10-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.65.2 (2025-10-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.65.1 (2025-10-16)

* **Dependency Update**: Bump minimum Go version to 1.23.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.65.0 (2025-10-15)

* **Feature**: Added default pagination value for ListMalwareProtectionPlans API and updated UpdateFindingsFeedback API

# v1.64.3 (2025-10-02)

* **Documentation**: Updated descriptions for the Location parameter in CreateTrustedEntitySet and CreateThreatEntitySet.

# v1.64.2 (2025-09-26)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.64.1 (2025-09-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.64.0 (2025-09-11)

* **Feature**: Updated Java SDK implementation of entity set status in GuardDuty API.

# v1.63.4 (2025-09-10)

* No change notes available for this release.

# v1.63.3 (2025-09-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.63.2 (2025-08-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.63.1 (2025-08-27)

* **Dependency Update**: Update to smithy-go v1.23.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.63.0 (2025-08-21)

* **Feature**: Remove Pattern trait from email field
* **Dependency Update**: Updated to the latest SDK module versions

# v1.62.1 (2025-08-20)

* **Bug Fix**: Remove unused deserialization code.

# v1.62.0 (2025-08-14)

* **Feature**: Added support for entity lists.

# v1.61.0 (2025-08-11)

* **Feature**: Add support for configuring per-service Options via callback on global config.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.60.0 (2025-08-07)

* **Feature**: Added support for VPC owner account ID associated with DNS request in the GuardDuty finding.

# v1.59.0 (2025-08-04)

* **Feature**: Support configurable auth scheme preferences in service clients via AWS_AUTH_SCHEME_PREFERENCE in the environment, auth_scheme_preference in the config file, and through in-code settings on LoadDefaultConfig and client constructor methods.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.58.2 (2025-08-01)

* No change notes available for this release.

# v1.58.1 (2025-07-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.58.0 (2025-07-28)

* **Feature**: Add support for HTTP interceptors.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.57.1 (2025-07-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.57.0 (2025-07-16.2)

* **Feature**: Add expectedBucketOwner parameter to ThreatIntel and IPSet APIs.

# v1.56.0 (2025-06-27)

* **Feature**: Update JSON target for Kubernetes workload resource type.

# v1.55.0 (2025-06-17)

* **Feature**: Adding support for extended threat detection for EKS Audit Logs and EKS Runtime Monitoring.
* **Dependency Update**: Update to smithy-go v1.22.4.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.54.6 (2025-06-10)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.54.5 (2025-05-08)

* **Documentation**: Updated description of a data structure.

# v1.54.4 (2025-05-01)

* No change notes available for this release.

# v1.54.3 (2025-04-03)

* No change notes available for this release.

# v1.54.2 (2025-04-02)

* No change notes available for this release.

# v1.54.1 (2025-03-04.2)

* **Bug Fix**: Add assurance test for operation order.

# v1.54.0 (2025-02-27)

* **Feature**: Track credential providers via User-Agent Feature ids
* **Dependency Update**: Updated to the latest SDK module versions

# v1.53.1 (2025-02-25)

* No change notes available for this release.

# v1.53.0 (2025-02-20)

* **Feature**: Reduce the minimum number of required attack sequence signals from 2 to 1

# v1.52.11 (2025-02-18)

* **Bug Fix**: Bump go version to 1.22
* **Dependency Update**: Updated to the latest SDK module versions

# v1.52.10 (2025-02-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.52.9 (2025-02-04)

* No change notes available for this release.

# v1.52.8 (2025-01-31)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.52.7 (2025-01-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.52.6 (2025-01-24)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.22.2.

# v1.52.5 (2025-01-17)

* **Bug Fix**: Fix bug where credentials weren't refreshed during retry loop.

# v1.52.4 (2025-01-15)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.52.3 (2025-01-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.52.2 (2024-12-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.52.1 (2024-12-12)

* **Documentation**: Improved descriptions for certain APIs.

# v1.52.0 (2024-12-02)

* **Feature**: Add new Multi Domain Correlation findings.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.51.2 (2024-11-18)

* **Dependency Update**: Update to smithy-go v1.22.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.51.1 (2024-11-07)

* **Bug Fix**: Adds case-insensitive handling of error message fields in service responses

# v1.51.0 (2024-11-06)

* **Feature**: GuardDuty RDS Protection expands support for Amazon Aurora PostgreSQL Limitless Databases.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.50.1 (2024-10-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.50.0 (2024-10-11)

* **Feature**: Added a new field for network connection details.

# v1.49.2 (2024-10-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.49.1 (2024-10-07)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.49.0 (2024-10-04)

* **Feature**: Add support for HTTP client metrics.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.48.4 (2024-10-03)

* No change notes available for this release.

# v1.48.3 (2024-09-27)

* No change notes available for this release.

# v1.48.2 (2024-09-25)

* No change notes available for this release.

# v1.48.1 (2024-09-23)

* No change notes available for this release.

# v1.48.0 (2024-09-20)

* **Feature**: Add tracing and metrics support to service clients.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.47.0 (2024-09-18)

* **Feature**: Add `launchType` and `sourceIPs` fields to GuardDuty findings.

# v1.46.1 (2024-09-17)

* **Bug Fix**: **BREAKFIX**: Only generate AccountIDEndpointMode config for services that use it. This is a compiler break, but removes no actual functionality, as no services currently use the account ID in endpoint resolution.

# v1.46.0 (2024-09-11)

* **Feature**: Add support for new statistic types in GetFindingsStatistics.

# v1.45.6 (2024-09-04)

* No change notes available for this release.

# v1.45.5 (2024-09-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.45.4 (2024-08-15)

* **Dependency Update**: Bump minimum Go version to 1.21.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.45.3 (2024-07-10.2)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.45.2 (2024-07-10)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.45.1 (2024-06-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.45.0 (2024-06-26)

* **Feature**: Support list-of-string endpoint parameter.

# v1.44.1 (2024-06-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.44.0 (2024-06-18)

* **Feature**: Track usage of various AWS SDK features in user-agent string.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.43.1 (2024-06-17)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.43.0 (2024-06-11)

* **Feature**: Added API support for GuardDuty Malware Protection for S3.

# v1.42.6 (2024-06-07)

* **Bug Fix**: Add clock skew correction on all service clients
* **Dependency Update**: Updated to the latest SDK module versions

# v1.42.5 (2024-06-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.42.4 (2024-05-23)

* No change notes available for this release.

# v1.42.3 (2024-05-16)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.42.2 (2024-05-15)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.42.1 (2024-05-08)

* **Bug Fix**: GoDoc improvement

# v1.42.0 (2024-04-18)

* **Feature**: Added IPv6Address fields for local and remote IP addresses

# v1.41.1 (2024-03-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.41.0 (2024-03-28)

* **Feature**: Add EC2 support for GuardDuty Runtime Monitoring auto management.

# v1.40.1 (2024-03-18)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.40.0 (2024-03-08)

* **Feature**: Add RDS Provisioned and Serverless Usage types

# v1.39.2 (2024-03-07)

* **Bug Fix**: Remove dependency on go-cmp.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.39.1 (2024-02-23)

* **Bug Fix**: Move all common, SDK-side middleware stack ops into the service client module to prevent cross-module compatibility issues in the future.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.39.0 (2024-02-22)

* **Feature**: Add middleware stack snapshot tests.

# v1.38.2 (2024-02-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.38.1 (2024-02-20)

* **Bug Fix**: When sourcing values for a service's `EndpointParameters`, the lack of a configured region (i.e. `options.Region == ""`) will now translate to a `nil` value for `EndpointParameters.Region` instead of a pointer to the empty string `""`. This will result in a much more explicit error when calling an operation instead of an obscure hostname lookup failure.

# v1.38.0 (2024-02-15)

* **Feature**: Marked fields IpAddressV4, PrivateIpAddress, Email as Sensitive.

# v1.37.0 (2024-02-13)

* **Feature**: Bump minimum Go version to 1.20 per our language support policy.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.36.2 (2024-01-11)

* No change notes available for this release.

# v1.36.1 (2024-01-04)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.36.0 (2023-12-20)

* **Feature**: This release 1) introduces a new API: GetOrganizationStatistics , and 2) adds a new UsageStatisticType TOP_ACCOUNTS_BY_FEATURE for GetUsageStatistics API

# v1.35.5 (2023-12-08)

* **Bug Fix**: Reinstate presence of default Retryer in functional options, but still respect max attempts set therein.

# v1.35.4 (2023-12-07)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.35.3 (2023-12-06)

* **Bug Fix**: Restore pre-refactor auth behavior where all operations could technically be performed anonymously.

# v1.35.2 (2023-12-01)

* **Bug Fix**: Correct wrapping of errors in authentication workflow.
* **Bug Fix**: Correctly recognize cache-wrapped instances of AnonymousCredentials at client construction.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.35.1 (2023-11-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.35.0 (2023-11-29)

* **Feature**: Expose Options() accessor on service clients.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.34.2 (2023-11-28.2)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.34.1 (2023-11-28)

* **Bug Fix**: Respect setting RetryMaxAttempts in functional options at client construction.

# v1.34.0 (2023-11-27)

* **Feature**: Add support for Runtime Monitoring for ECS and ECS-EC2.

# v1.33.3 (2023-11-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.33.2 (2023-11-15)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.33.1 (2023-11-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.33.0 (2023-11-08)

* **Feature**: Added API support for new GuardDuty EKS Audit Log finding types.

# v1.32.0 (2023-11-01)

* **Feature**: Adds support for configured endpoints via environment variables and the AWS shared configuration file.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.31.0 (2023-10-31)

* **Feature**: **BREAKING CHANGE**: Bump minimum go version to 1.19 per the revised [go version support policy](https://aws.amazon.com/blogs/developer/aws-sdk-for-go-aligns-with-go-release-policy-on-supported-runtimes/).
* **Dependency Update**: Updated to the latest SDK module versions

# v1.30.0 (2023-10-24)

* **Feature**: **BREAKFIX**: Correct nullability and default value representation of various input fields across a large number of services. Calling code that references one or more of the affected fields will need to update usage accordingly. See [2162](https://github.com/aws/aws-sdk-go-v2/issues/2162).

# v1.29.0 (2023-10-17)

* **Feature**: Add domainWithSuffix finding field to dnsRequestAction

# v1.28.2 (2023-10-12)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.28.1 (2023-10-06)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.28.0 (2023-09-22)

* **Feature**: Add `EKS_CLUSTER_NAME` to filter and sort key.

# v1.27.0 (2023-09-13)

* **Feature**: Add `managementType` field to ListCoverage API response.

# v1.26.4 (2023-08-25)

* No change notes available for this release.

# v1.26.3 (2023-08-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.26.2 (2023-08-18)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.26.1 (2023-08-17)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.26.0 (2023-08-09)

* **Feature**: Added autoEnable ALL to UpdateOrganizationConfiguration and DescribeOrganizationConfiguration APIs.

# v1.25.2 (2023-08-07)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.1 (2023-08-01)

* No change notes available for this release.

# v1.25.0 (2023-07-31)

* **Feature**: Adds support for smithy-modeled endpoint resolution. A new rules-based endpoint resolution will be added to the SDK which will supercede and deprecate existing endpoint resolution. Specifically, EndpointResolver will be deprecated while BaseEndpoint and EndpointResolverV2 will take its place. For more information, please see the Endpoints section in our Developer Guide.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.24.2 (2023-07-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.24.1 (2023-07-13)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.24.0 (2023-06-26)

* **Feature**: Add support for user.extra.sessionName in Kubernetes Audit Logs Findings.

# v1.23.2 (2023-06-15)

* **Documentation**: Updated descriptions for some APIs.

# v1.23.1 (2023-06-13)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.23.0 (2023-05-08)

* **Feature**: Add AccessDeniedException 403 Error message code to support 3 Tagging related APIs

# v1.22.1 (2023-05-04)

* No change notes available for this release.

# v1.22.0 (2023-04-27)

* **Feature**: Added API support to initiate on-demand malware scan on specific resources.

# v1.21.1 (2023-04-24)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.21.0 (2023-04-20)

* **Feature**: This release adds support for the new Lambda Protection feature.

# v1.20.2 (2023-04-10)

* No change notes available for this release.

# v1.20.1 (2023-04-07)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.20.0 (2023-03-30)

* **Feature**: Added EKS Runtime Monitoring feature support to existing detector, finding APIs and introducing new Coverage APIs

# v1.19.0 (2023-03-23)

* **Feature**: Adds AutoEnableOrganizationMembers attribute to DescribeOrganizationConfiguration and UpdateOrganizationConfiguration APIs.

# v1.18.1 (2023-03-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.0 (2023-03-16)

* **Feature**: Updated 9 APIs for feature enablement to reflect expansion of GuardDuty to features. Added new APIs and updated existing APIs to support RDS Protection GA.

# v1.17.7 (2023-03-10)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.17.6 (2023-02-23)

* **Documentation**: Updated API and data types descriptions for CreateFilter, UpdateFilter, and TriggerDetails.

# v1.17.5 (2023-02-22)

* **Bug Fix**: Prevent nil pointer dereference when retrieving error codes.

# v1.17.4 (2023-02-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.17.3 (2023-02-15)

* **Announcement**: When receiving an error response in restJson-based services, an incorrect error type may have been returned based on the content of the response. This has been fixed via PR #2012 tracked in issue #1910.
* **Bug Fix**: Correct error type parsing for restJson services.

# v1.17.2 (2023-02-09)

* No change notes available for this release.

# v1.17.1 (2023-02-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.17.0 (2023-01-05)

* **Feature**: Add `ErrorCodeOverride` field to all error structs (aws/smithy-go#401).

# v1.16.6 (2022-12-16)

* **Documentation**: This release provides the valid characters for the Description and Name field.

# v1.16.5 (2022-12-15)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.16.4 (2022-12-13)

* No change notes available for this release.

# v1.16.3 (2022-12-02)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.16.2 (2022-10-24)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.16.1 (2022-10-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.16.0 (2022-10-13)

* **Feature**: Add UnprocessedDataSources to CreateDetectorResponse which specifies the data sources that couldn't be enabled during the CreateDetector request. In addition, update documentations.

# v1.15.10 (2022-10-07)

* No change notes available for this release.

# v1.15.9 (2022-09-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.15.8 (2022-09-14)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.15.7 (2022-09-02)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.15.6 (2022-08-31)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.15.5 (2022-08-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.15.4 (2022-08-11)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.15.3 (2022-08-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.15.2 (2022-08-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.15.1 (2022-08-01)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.15.0 (2022-07-26)

* **Feature**: Amazon GuardDuty introduces a new Malware Protection feature that triggers malware scan on selected EC2 instance resources, after the service detects a potentially malicious activity.

# v1.14.2 (2022-07-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.14.1 (2022-06-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.14.0 (2022-06-15)

* **Feature**: Adds finding fields available from GuardDuty Console. Adds FreeTrial related operations. Deprecates the use of various APIs related to Master Accounts and Replace them with Administrator Accounts.

# v1.13.7 (2022-06-07)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.13.6 (2022-05-17)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.13.5 (2022-04-28)

* **Documentation**: Documentation update for API description.

# v1.13.4 (2022-04-25)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.13.3 (2022-03-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.13.2 (2022-03-24)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.13.1 (2022-03-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.13.0 (2022-03-08)

* **Feature**: Updated `github.com/aws/smithy-go` to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.12.0 (2022-02-24)

* **Feature**: API client updated
* **Feature**: Adds RetryMaxAttempts and RetryMod to API client Options. This allows the API clients' default Retryer to be configured from the shared configuration files or environment variables. Adding a new Retry mode of `Adaptive`. `Adaptive` retry mode is an experimental mode, adding client rate limiting when throttles reponses are received from an API. See [retry.AdaptiveMode](https://pkg.go.dev/github.com/aws/aws-sdk-go-v2/aws/retry#AdaptiveMode) for more details, and configuration options.
* **Feature**: Updated `github.com/aws/smithy-go` to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.11.0 (2022-01-28)

* **Feature**: Updated to latest API model.

# v1.10.0 (2022-01-14)

* **Feature**: Updated `github.com/aws/smithy-go` to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.9.0 (2022-01-07)

* **Feature**: Updated `github.com/aws/smithy-go` to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.8.0 (2021-12-21)

* **Feature**: API Paginators now support specifying the initial starting token, and support stopping on empty string tokens.

# v1.7.2 (2021-12-02)

* **Bug Fix**: Fixes a bug that prevented aws.EndpointResolverWithOptions from being used by the service client. ([#1514](https://github.com/aws/aws-sdk-go-v2/pull/1514))
* **Dependency Update**: Updated to the latest SDK module versions

# v1.7.1 (2021-11-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.7.0 (2021-11-06)

* **Feature**: The SDK now supports configuration of FIPS and DualStack endpoints using environment variables, shared configuration, or programmatically.
* **Feature**: Updated `github.com/aws/smithy-go` to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.0 (2021-10-21)

* **Feature**: Updated  to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.5.2 (2021-10-11)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.5.1 (2021-09-17)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.5.0 (2021-08-27)

* **Feature**: Updated API model to latest revision.
* **Feature**: Updated `github.com/aws/smithy-go` to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.4.3 (2021-08-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.4.2 (2021-08-04)

* **Dependency Update**: Updated `github.com/aws/smithy-go` to latest version.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.4.1 (2021-07-15)

* **Dependency Update**: Updated `github.com/aws/smithy-go` to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.4.0 (2021-06-25)

* **Feature**: Updated `github.com/aws/smithy-go` to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.3.1 (2021-05-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.3.0 (2021-05-14)

* **Feature**: Constant has been added to modules to enable runtime version inspection for reporting.
* **Dependency Update**: Updated to the latest SDK module versions

