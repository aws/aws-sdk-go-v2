# v1.108.6 (2026-12-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.108.5 (2026-12-29)

* **Dependency Update**: Update to smithy-go v1.33.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.108.4 (2026-12-28)

* **Dependency Update**: Update to smithy-go v1.33.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.108.3 (2026-12-22)

* **Dependency Update**: Update to smithy-go v1.32.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.108.2 (2026-12-17)

* **Dependency Update**: Bump minimum Go version to 1.25.
* **Dependency Update**: Update to smithy-go v1.31.2.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.108.1 (2026-12-15)

* **Dependency Update**: Update to smithy-go v1.31.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.108.0 (2026-12-14)

* **Feature**: Add new cred caching refresh/invalidate behavior for in scope credential providers
* **Feature**: Adds the PlatformVersionUpdate update type and the PreviousPlatformVersion update parameter to the Amazon EKS ListUpdates and DescribeUpdate APIs.
* **Dependency Update**: Update to smithy-go v1.30.0.
* **Dependency Update**: Update to smithy-go v1.30.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.107.1 (2026-12-10)

* No change notes available for this release.

# v1.107.0 (2026-12-09)

* **Feature**: Adds support for worker node Certificate Authorities (CA) cluster insights.
* **Feature**: Build the legacy endpoint partition tables and region regular expressions lazily on first use instead of at package initialization, which reduces startup allocations and binary size.
* **Feature**: Reduce the size of generated schema code. This does not change client behavior or the exported API.

# v1.106.1 (2026-12-08)

* **Dependency Update**: Update to smithy-go v1.29.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.106.0 (2026-12-01.2)

* **Feature**: Adds workload identity support for EKS Pod Identity associations. Use the new workloadIdentityConfig field to give each workload a SPIFFE ID in addition to its IAM role permissions. The SPIFFE ID is delivered in the workload's AWS credentials, or as an X.509 certificate or JWT.

# v1.105.9 (2026-12-01)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.105.8 (2026-11-27)

* **Dependency Update**: Update smithy-go to v1.28.11
* **Dependency Update**: Updated to the latest SDK module versions

# v1.105.7 (2026-11-25)

* **Dependency Update**: Update to smithy-go v1.28.10.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.105.6 (2026-11-10)

* **Dependency Update**: Update to smithy-go v1.28.9.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.105.5 (2026-11-06)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.105.4 (2026-11-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.105.3 (2026-11-04)

* **Dependency Update**: Update to smithy-go v1.28.8.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.105.2 (2026-10-30)

* **Bug Fix**: Fix malformed JSON when serializing nil lists or maps in union members, map values, and list elements.

# v1.105.1 (2026-10-27)

* **Dependency Update**: Update to smithy-go v1.28.7.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.105.0 (2026-10-26)

* **Feature**: This release adds support for EKS management of Gateway API CRDs (Custom Resource Definitions)

# v1.104.3 (2026-10-22)

* **Bug Fix**: Update smithy-go to v1.28.6
* **Dependency Update**: Updated to the latest SDK module versions

# v1.104.2 (2026-10-19)

* **Bug Fix**: Allow lists with null values to deserialize into its zero value instead of failing

# v1.104.1 (2026-10-09.2)

* **Dependency Update**: Update to smithy-go v1.28.5.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.104.0 (2026-10-08)

* **Feature**: Configurations support for EKS ACK Capabilities, including EnableCrossNamespace and DisableServices configuration.
* **Feature**: Enable schema-based (de)serialization for this service.
* **Dependency Update**: Update to smithy-go v1.28.4.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.103.0 (2026-10-06)

* **Feature**: Enable schema-based (de)serialization for this service.

# v1.102.0 (2026-09-28)

* **Feature**: An optional customer provided prefix used to construct the hostname of the Argo CD server endpoint for EKS Argo CD Capability.
* **Feature**: Enable schema-based (de)serialization for this service.

# v1.101.0 (2026-09-24)

* **Feature**: Enable schema-based (de)serialization for this service.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.100.0 (2026-09-21)

* **Feature**: Enable schema-based (de)serialization for this service.

# v1.99.0 (2026-09-09)

* **Feature**: Stop registering the `retry.MetricsHeader` middleware in generated clients. The `Amz-Sdk-Request` header is now set by the retry middleware itself.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.98.0 (2026-09-04)

* **Feature**: Stop registering the `spanRetryLoop` middleware in generated clients. The retry loop's tracing span is now opened by the retry middleware itself.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.97.0 (2026-09-03)

* **Feature**: Deprecate EncryptionConfig resources field. Amazon EKS encrypts all Kubernetes API data with envelope encryption by default for clusters running Kubernetes version 1.28 or higher, so this field no longer affects which resources are encrypted.

# v1.96.0 (2026-08-31.2)

* **Feature**: Stop registering the `SetCredentialSourceMiddleware` middleware in generated clients. Credential source user agent features are now set when the client's middleware stack is constructed.

# v1.95.1 (2026-08-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.95.0 (2026-08-27)

* **Feature**: Support connection read timeouts in the SDK. This is currently available on an opt-in basis by setting env `AWS_ENABLE_DEFAULT_SOCKET_TIMEOUT_2026=true`.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.94.0 (2026-08-26)

* **Feature**: Stop registering the `ComputeContentLength` middleware in generated clients. `Content-Length` is now set when the request body is set via `SetStream`.
* **Dependency Update**: Update to smithy-go v1.28.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.93.0 (2026-08-25)

* **Feature**: This feature would give customers the ability to tune TerminatedPodGcThreshold configuration in an Amazon EKS cluster.
* **Dependency Update**: Update to smithy-go v1.27.10.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.92.1 (2026-08-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.92.0 (2026-08-19)

* **Feature**: Adds support for EKS cluster certificate authorities (CA)

# v1.91.1 (2026-08-14)

* **Dependency Update**: Update to smithy-go v1.27.8.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.91.0 (2026-08-11)

* **Feature**: This feature would give customers the ability to selectively tune certain configurations of Kubernetes control plane components in an Amazon EKS cluster.

# v1.90.5 (2026-08-10)

* **Dependency Update**: Update to smithy-go v1.27.7.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.90.4 (2026-08-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.90.3 (2026-07-31.2)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.27.6 to fix various serde issues in HTTP binding services.

# v1.90.2 (2026-07-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.90.1 (2026-07-28)

* **Dependency Update**: Update to smithy-go v1.27.5.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.90.0 (2026-07-21)

* **Feature**: Add an option to clients to disable clock skew
* **Dependency Update**: Updated to the latest SDK module versions

# v1.89.1 (2026-07-13)

* No change notes available for this release.

# v1.89.0 (2026-07-06)

* **Feature**: Add request serialization snapshot tests.

# v1.88.1 (2026-07-01)

* **Bug Fix**: Bump smithy-go to 1.27.3, fix JSON encorder for document.Number, endpoint host label format validation and CBOR union serialization on new serde
* **Dependency Update**: Updated to the latest SDK module versions

# v1.88.0 (2026-06-30)

* **Feature**: Adds Kubernetes version rollback support, including the CancelUpdate operation to cancel an in-progress VersionRollback update, the RollbackConfig structure with a timeoutMinutes field, and the Cancellation structure surfaced via the new cancellation field on the Update object.

# v1.87.1 (2026-06-29)

* No change notes available for this release.

# v1.87.0 (2026-06-18)

* **Feature**: Adds support for configurable control plane egress routing in Amazon EKS, allowing you to route control plane egress traffic through your VPC and control how the control plane reaches resources in your network such as webhook servers and OIDC providers.

# v1.86.0 (2026-06-12)

* **Feature**: Patches missing enum values for EKS updates

# v1.85.0 (2026-06-11)

* **Feature**: Introduce new CreateCluster parameters for Amazon EKS local clusters on AWS Outposts. Added etcdInstanceType for configuring the EC2 instance type for dedicated etcd instances, and spreadLevel for configuring the placement group spread level for Kubernetes control plane and etcd instances.

# v1.84.6 (2026-06-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.84.5 (2026-06-04)

* **Dependency Update**: Update to smithy-go v1.27.1 to fix several union-related deserialization bugs in schema-serde-enabled services.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.84.4 (2026-06-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.84.3 (2026-06-02)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.84.2 (2026-05-29)

* **Dependency Update**: Update to smithy-go v1.26.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.84.1 (2026-05-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.84.0 (2026-05-21)

* **Feature**: Adding new BDD representation of endpoint ruleset

# v1.83.0 (2026-04-30)

* **Feature**: Vended logs update param for capability vended logs feature

# v1.82.2 (2026-04-29)

* **Dependency Update**: Update to smithy-go v1.25.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.82.1 (2026-04-17)

* **Dependency Update**: Bump smithy-go to 1.25.0 to support endpointBdd trait
* **Dependency Update**: Updated to the latest SDK module versions

# v1.82.0 (2026-04-07)

* **Feature**: EKS MNG WarmPool feature to support ASG WarmPool feature.

# v1.81.2 (2026-03-26)

* **Bug Fix**: Fix a bug where a recorded clock skew could persist on the client even if the client and server clock ended up realigning.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.81.1 (2026-03-13)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.81.0 (2026-03-11)

* **Feature**: Adds support for a new tier in controlPlaneScalingConfig on EKS Clusters.

# v1.80.2 (2026-03-03)

* **Dependency Update**: Bump minimum Go version to 1.24
* **Dependency Update**: Updated to the latest SDK module versions

# v1.80.1 (2026-02-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.80.0 (2026-02-11)

* **Feature**: This release adds support for Windows Server 2025 in Amazon EKS Managed Node Groups.

# v1.79.0 (2026-02-10.2)

* **Feature**: Introducing an optional policy field, an IAM policy applied to pod identity associations in addition to IAM role policies. When specified, pod permissions are the intersection of IAM role policies and the policy field, ensuring the principle of least privilege.

# v1.78.0 (2026-02-10)

* **Feature**: Amazon EKS adds a new DescribeUpdate update type, VendedLogsUpdate, to support an integration between EKS Auto Mode and Amazon CloudWatch Vended Logs.

# v1.77.1 (2026-02-04)

* **Documentation**: Update delete cluster description

# v1.77.0 (2026-01-14)

* **Feature**: Added support for BOTTLEROCKET NVIDIA FIPS AMIs to AMI types in US regions.

# v1.76.4 (2026-01-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.76.3 (2025-12-09)

* No change notes available for this release.

# v1.76.2 (2025-12-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.76.1 (2025-12-02)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.24.0. Notably this version of the library reduces the allocation footprint of the middleware system. We observe a ~10% reduction in allocations per SDK call with this change.

# v1.76.0 (2025-12-01)

* **Feature**: This release adds support for EKS Capabilities

# v1.75.1 (2025-11-25)

* **Bug Fix**: Add error check for endpoint param binding during auth scheme resolution to fix panic reported in #3234

# v1.75.0 (2025-11-21)

* **Feature**: Adds support for controlPlaneScalingConfig on EKS Clusters.

# v1.74.10 (2025-11-19.2)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.74.9 (2025-11-12)

* **Bug Fix**: Further reduce allocation overhead when the metrics system isn't in-use.
* **Bug Fix**: Reduce allocation overhead when the client doesn't have any HTTP interceptors configured.
* **Bug Fix**: Remove blank trace spans towards the beginning of the request that added no additional information. This conveys a slight reduction in overall allocations.

# v1.74.8 (2025-11-11)

* **Bug Fix**: Return validation error if input region is not a valid host label.

# v1.74.7 (2025-11-04)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.23.2 which should convey some passive reduction of overall allocations, especially when not using the metrics system.

# v1.74.6 (2025-10-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.74.5 (2025-10-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.74.4 (2025-10-22)

* No change notes available for this release.

# v1.74.3 (2025-10-16)

* **Dependency Update**: Bump minimum Go version to 1.23.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.74.2 (2025-09-26)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.74.1 (2025-09-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.74.0 (2025-09-22)

* **Feature**: Adds support for RepairConfig overrides and configurations in EKS Managed Node Groups.

# v1.73.3 (2025-09-10)

* No change notes available for this release.

# v1.73.2 (2025-09-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.73.1 (2025-08-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.73.0 (2025-08-27)

* **Feature**: Add support for on-demand refresh of EKS cluster insights
* **Dependency Update**: Update to smithy-go v1.23.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.72.0 (2025-08-25)

* **Feature**: Remove incorrect endpoint tests

# v1.71.1 (2025-08-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.71.0 (2025-08-20)

* **Feature**: EKS Add-ons Custom Namespace Support
* **Bug Fix**: Remove unused deserialization code.

# v1.70.0 (2025-08-11)

* **Feature**: Add support for configuring per-service Options via callback on global config.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.69.0 (2025-08-05)

* **Feature**: Add support for deletion protection on EKS clusters

# v1.68.0 (2025-08-04)

* **Feature**: Support configurable auth scheme preferences in service clients via AWS_AUTH_SCHEME_PREFERENCE in the environment, auth_scheme_preference in the config file, and through in-code settings on LoadDefaultConfig and client constructor methods.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.67.1 (2025-07-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.67.0 (2025-07-28)

* **Feature**: Add support for HTTP interceptors.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.66.2 (2025-07-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.66.1 (2025-06-17)

* **Dependency Update**: Update to smithy-go v1.22.4.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.66.0 (2025-06-11)

* **Feature**: Release for EKS Pod Identity Cross Account feature and disableSessionTags flag.

# v1.65.2 (2025-06-10)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.65.1 (2025-06-06)

* No change notes available for this release.

# v1.65.0 (2025-06-02)

* **Feature**: Add support for filtering ListInsights API calls on MISCONFIGURATION insight category

# v1.64.0 (2025-04-16)

* **Feature**: Added support for new AL2023 ARM64 NVIDIA AMIs to the supported AMITypes.

# v1.63.2 (2025-04-10)

* No change notes available for this release.

# v1.63.1 (2025-04-03)

* No change notes available for this release.

# v1.63.0 (2025-03-31)

* **Feature**: Add support for updating RemoteNetworkConfig for hybrid nodes on EKS UpdateClusterConfig API

# v1.62.0 (2025-03-27)

* **Feature**: Added support for BOTTLEROCKET FIPS AMIs to AMI types in US regions.

# v1.61.0 (2025-03-25)

* **Feature**: Added support to override upgrade-blocking readiness checks via force flag when updating a cluster.

# v1.60.1 (2025-03-04.2)

* **Bug Fix**: Add assurance test for operation order.

# v1.60.0 (2025-02-28)

* **Feature**: Adding licenses to EKS Anywhere Subscription operations response.

# v1.59.0 (2025-02-27)

* **Feature**: Track credential providers via User-Agent Feature ids
* **Dependency Update**: Updated to the latest SDK module versions

# v1.58.1 (2025-02-18)

* **Bug Fix**: Bump go version to 1.22
* **Dependency Update**: Updated to the latest SDK module versions

# v1.58.0 (2025-02-07)

* **Feature**: Introduce versionStatus field to take place of status field in EKS DescribeClusterVersions API

# v1.57.4 (2025-02-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.57.3 (2025-02-04)

* No change notes available for this release.

# v1.57.2 (2025-01-31)

* **Dependency Update**: Switch to code-generated waiter matchers, removing the dependency on go-jmespath.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.57.1 (2025-01-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.57.0 (2025-01-24)

* **Feature**: Adds support for UpdateStrategies in EKS Managed Node Groups.
* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.22.2.

# v1.56.5 (2025-01-17)

* **Bug Fix**: Fix bug where credentials weren't refreshed during retry loop.

# v1.56.4 (2025-01-15)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.56.3 (2025-01-14)

* **Bug Fix**: Fix issue where waiters were not failing on unmatched errors as they should. This may have breaking behavioral changes for users in fringe cases. See [this announcement](https://github.com/aws/aws-sdk-go-v2/discussions/2954) for more information.

# v1.56.2 (2025-01-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.56.1 (2025-01-08)

* No change notes available for this release.

# v1.56.0 (2024-12-23)

* **Feature**: This release adds support for DescribeClusterVersions API that provides important information about Kubernetes versions along with end of support dates

# v1.55.0 (2024-12-20)

* **Feature**: This release expands the catalog of upgrade insight checks

# v1.54.1 (2024-12-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.54.0 (2024-12-13)

* **Feature**: Add NodeRepairConfig in CreateNodegroupRequest and UpdateNodegroupConfigRequest

# v1.53.0 (2024-12-02)

* **Feature**: Added support for Auto Mode Clusters, Hybrid Nodes, and specifying computeTypes in the DescribeAddonVersions API.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.52.1 (2024-11-18)

* **Dependency Update**: Update to smithy-go v1.22.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.52.0 (2024-11-08)

* **Feature**: Adds new error code `Ec2InstanceTypeDoesNotExist` for Amazon EKS managed node groups

# v1.51.3 (2024-11-07)

* **Bug Fix**: Adds case-insensitive handling of error message fields in service responses

# v1.51.2 (2024-11-06)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.51.1 (2024-10-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.51.0 (2024-10-21)

* **Feature**: This release adds support for Amazon Application Recovery Controller (ARC) zonal shift and zonal autoshift with EKS that enhances the resiliency of multi-AZ cluster environments

# v1.50.2 (2024-10-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.50.1 (2024-10-07)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.50.0 (2024-10-04)

* **Feature**: Add support for HTTP client metrics.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.49.4 (2024-10-03)

* No change notes available for this release.

# v1.49.3 (2024-09-27)

* No change notes available for this release.

# v1.49.2 (2024-09-25)

* No change notes available for this release.

# v1.49.1 (2024-09-23)

* No change notes available for this release.

# v1.49.0 (2024-09-20)

* **Feature**: Add tracing and metrics support to service clients.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.48.5 (2024-09-17)

* **Bug Fix**: **BREAKFIX**: Only generate AccountIDEndpointMode config for services that use it. This is a compiler break, but removes no actual functionality, as no services currently use the account ID in endpoint resolution.

# v1.48.4 (2024-09-04)

* No change notes available for this release.

# v1.48.3 (2024-09-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.48.2 (2024-08-22)

* No change notes available for this release.

# v1.48.1 (2024-08-15)

* **Dependency Update**: Bump minimum Go version to 1.21.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.48.0 (2024-08-12)

* **Feature**: Added support for new AL2023 GPU AMIs to the supported AMITypes.

# v1.47.0 (2024-07-25)

* **Feature**: This release adds support for EKS cluster to manage extended support.

# v1.46.2 (2024-07-10.2)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.46.1 (2024-07-10)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.46.0 (2024-07-01)

* **Feature**: Updates EKS managed node groups to support EC2 Capacity Blocks for ML

# v1.45.1 (2024-06-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.45.0 (2024-06-26)

* **Feature**: Added support for disabling unmanaged addons during cluster creation.
* **Feature**: Support list-of-string endpoint parameter.

# v1.44.1 (2024-06-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.44.0 (2024-06-18)

* **Feature**: This release adds support to surface async fargate customer errors from async path to customer through describe-fargate-profile API response.
* **Feature**: Track usage of various AWS SDK features in user-agent string.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.43.2 (2024-06-17)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.43.1 (2024-06-07)

* **Bug Fix**: Add clock skew correction on all service clients
* **Dependency Update**: Updated to the latest SDK module versions

# v1.43.0 (2024-06-03)

* **Feature**: Adds support for EKS add-ons pod identity associations integration
* **Dependency Update**: Updated to the latest SDK module versions

# v1.42.5 (2024-05-23)

* No change notes available for this release.

# v1.42.4 (2024-05-16)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.42.3 (2024-05-15)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.42.2 (2024-05-08)

* **Bug Fix**: GoDoc improvement

# v1.42.1 (2024-03-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.42.0 (2024-03-28)

* **Feature**: Add multiple customer error code to handle customer caused failure when managing EKS node groups

# v1.41.2 (2024-03-18)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.41.1 (2024-03-07)

* **Bug Fix**: Remove dependency on go-cmp.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.41.0 (2024-02-29)

* **Feature**: Added support for new AL2023 AMIs to the supported AMITypes.

# v1.40.1 (2024-02-23)

* **Bug Fix**: Move all common, SDK-side middleware stack ops into the service client module to prevent cross-module compatibility issues in the future.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.40.0 (2024-02-22)

* **Feature**: Add middleware stack snapshot tests.

# v1.39.2 (2024-02-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.39.1 (2024-02-20)

* **Bug Fix**: When sourcing values for a service's `EndpointParameters`, the lack of a configured region (i.e. `options.Region == ""`) will now translate to a `nil` value for `EndpointParameters.Region` instead of a pointer to the empty string `""`. This will result in a much more explicit error when calling an operation instead of an obscure hostname lookup failure.

# v1.39.0 (2024-02-16)

* **Feature**: Add new ClientOptions field to waiter config which allows you to extend the config for operation calls made by waiters.

# v1.38.0 (2024-02-13)

* **Feature**: Bump minimum Go version to 1.20 per our language support policy.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.37.1 (2024-01-04)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.37.0 (2023-12-20)

* **Feature**: Add support for cluster insights, new EKS capability that surfaces potentially upgrade impacting issues.

# v1.36.0 (2023-12-18)

* **Feature**: Add support for EKS Cluster Access Management.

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

* **Feature**: This release adds support for EKS Pod Identity feature. EKS Pod Identity makes it easy for customers to obtain IAM permissions for the applications running in their EKS clusters.

# v1.33.2 (2023-11-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.33.1 (2023-11-15)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.33.0 (2023-11-09.2)

* **Feature**: Adding EKS Anywhere subscription related operations.

# v1.32.1 (2023-11-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.32.0 (2023-11-01)

* **Feature**: Adds support for configured endpoints via environment variables and the AWS shared configuration file.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.31.0 (2023-10-31)

* **Feature**: **BREAKING CHANGE**: Bump minimum go version to 1.19 per the revised [go version support policy](https://aws.amazon.com/blogs/developer/aws-sdk-for-go-aligns-with-go-release-policy-on-supported-runtimes/).
* **Dependency Update**: Updated to the latest SDK module versions

# v1.30.0 (2023-10-24)

* **Feature**: Added support for Cluster Subnet and Security Group mutability.

# v1.29.7 (2023-10-12)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.29.6 (2023-10-06)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.29.5 (2023-08-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.29.4 (2023-08-18)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.29.3 (2023-08-17)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.29.2 (2023-08-07)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.29.1 (2023-08-01)

* No change notes available for this release.

# v1.29.0 (2023-07-31)

* **Feature**: Adds support for smithy-modeled endpoint resolution. A new rules-based endpoint resolution will be added to the SDK which will supercede and deprecate existing endpoint resolution. Specifically, EndpointResolver will be deprecated while BaseEndpoint and EndpointResolverV2 will take its place. For more information, please see the Endpoints section in our Developer Guide.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.28.1 (2023-07-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.28.0 (2023-07-27)

* **Feature**: Add multiple customer error code to handle customer caused failure when managing EKS node groups

# v1.27.15 (2023-07-13)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.27.14 (2023-06-15)

* No change notes available for this release.

# v1.27.13 (2023-06-13)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.27.12 (2023-05-04)

* No change notes available for this release.

# v1.27.11 (2023-04-24)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.27.10 (2023-04-10)

* No change notes available for this release.

# v1.27.9 (2023-04-07)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.27.8 (2023-03-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.27.7 (2023-03-14)

* No change notes available for this release.

# v1.27.6 (2023-03-10)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.27.5 (2023-02-22)

* **Bug Fix**: Prevent nil pointer dereference when retrieving error codes.

# v1.27.4 (2023-02-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.27.3 (2023-02-15)

* **Announcement**: When receiving an error response in restJson-based services, an incorrect error type may have been returned based on the content of the response. This has been fixed via PR #2012 tracked in issue #1910.
* **Bug Fix**: Correct error type parsing for restJson services.

# v1.27.2 (2023-02-08)

* No change notes available for this release.

# v1.27.1 (2023-02-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.27.0 (2023-01-05)

* **Feature**: Add `ErrorCodeOverride` field to all error structs (aws/smithy-go#401).

# v1.26.0 (2022-12-15)

* **Feature**: Add support for Windows managed nodes groups.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.0 (2022-12-07)

* **Feature**: Adds support for EKS add-ons configurationValues fields and DescribeAddonConfiguration function

# v1.24.1 (2022-12-02)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.24.0 (2022-11-29)

* **Feature**: Adds support for additional EKS add-ons metadata and filtering fields

# v1.23.0 (2022-11-16)

* **Feature**: Adds support for customer-provided placement groups for Kubernetes control plane instances when creating local EKS clusters on Outposts

# v1.22.4 (2022-11-07)

* No change notes available for this release.

# v1.22.3 (2022-10-24)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.22.2 (2022-10-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.22.1 (2022-09-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.22.0 (2022-09-14)

* **Feature**: Adding support for local Amazon EKS clusters on Outposts
* **Feature**: Adds support for EKS Addons ResolveConflicts "preserve" flag. Also adds new update failed status for EKS Addons.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.21.11 (2022-09-02)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.21.10 (2022-08-31)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.21.9 (2022-08-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.21.8 (2022-08-11)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.21.7 (2022-08-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.21.6 (2022-08-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.21.5 (2022-08-01)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.21.4 (2022-07-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.21.3 (2022-06-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.21.2 (2022-06-07)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.21.1 (2022-05-17)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.21.0 (2022-05-10)

* **Feature**: Adds BOTTLEROCKET_ARM_64_NVIDIA and BOTTLEROCKET_x86_64_NVIDIA AMI types to EKS managed nodegroups

# v1.20.7 (2022-05-03)

* No change notes available for this release.

# v1.20.6 (2022-04-25)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.20.5 (2022-04-12)

* No change notes available for this release.

# v1.20.4 (2022-03-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.20.3 (2022-03-24)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.20.2 (2022-03-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.20.1 (2022-03-08.3)

* No change notes available for this release.

# v1.20.0 (2022-03-08)

* **Feature**: Updated `github.com/aws/smithy-go` to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.19.0 (2022-02-24)

* **Feature**: API client updated
* **Feature**: Adds RetryMaxAttempts and RetryMod to API client Options. This allows the API clients' default Retryer to be configured from the shared configuration files or environment variables. Adding a new Retry mode of `Adaptive`. `Adaptive` retry mode is an experimental mode, adding client rate limiting when throttles reponses are received from an API. See [retry.AdaptiveMode](https://pkg.go.dev/github.com/aws/aws-sdk-go-v2/aws/retry#AdaptiveMode) for more details, and configuration options.
* **Feature**: Updated `github.com/aws/smithy-go` to latest version
* **Dependency Update**: Updated to the latest SDK module versions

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

# v1.15.0 (2021-11-30)

* **Feature**: API client updated

# v1.14.0 (2021-11-19)

* **Feature**: API client updated
* **Dependency Update**: Updated to the latest SDK module versions

# v1.13.0 (2021-11-12)

* **Feature**: Waiters now have a `WaitForOutput` method, which can be used to retrieve the output of the successful wait operation. Thank you to [Andrew Haines](https://github.com/haines) for contributing this feature.

# v1.12.0 (2021-11-06)

* **Feature**: The SDK now supports configuration of FIPS and DualStack endpoints using environment variables, shared configuration, or programmatically.
* **Feature**: Updated `github.com/aws/smithy-go` to latest version
* **Feature**: Updated service to latest API model.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.11.0 (2021-10-21)

* **Feature**: Updated  to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.2 (2021-10-11)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.1 (2021-09-17)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.0 (2021-09-10)

* **Feature**: API client updated

# v1.9.0 (2021-08-27)

* **Feature**: Updated API model to latest revision.
* **Feature**: Updated `github.com/aws/smithy-go` to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.8.2 (2021-08-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.8.1 (2021-08-04)

* **Dependency Update**: Updated `github.com/aws/smithy-go` to latest version.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.8.0 (2021-07-15)

* **Feature**: Updated service model to latest version.
* **Dependency Update**: Updated `github.com/aws/smithy-go` to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.7.0 (2021-06-25)

* **Feature**: Updated `github.com/aws/smithy-go` to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.0 (2021-06-11)

* **Feature**: Updated to latest API model.

# v1.5.0 (2021-05-20)

* **Feature**: API client updated
* **Dependency Update**: Updated to the latest SDK module versions

# v1.4.0 (2021-05-14)

* **Feature**: Constant has been added to modules to enable runtime version inspection for reporting.
* **Feature**: Updated to latest service API model.
* **Dependency Update**: Updated to the latest SDK module versions

