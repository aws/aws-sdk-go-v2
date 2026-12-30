# v1.81.6 (2026-12-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.81.5 (2026-12-29)

* **Dependency Update**: Update to smithy-go v1.33.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.81.4 (2026-12-28)

* **Dependency Update**: Update to smithy-go v1.33.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.81.3 (2026-12-22)

* **Dependency Update**: Update to smithy-go v1.32.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.81.2 (2026-12-17)

* **Dependency Update**: Bump minimum Go version to 1.25.
* **Dependency Update**: Update to smithy-go v1.31.2.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.81.1 (2026-12-15)

* **Dependency Update**: Update to smithy-go v1.31.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.81.0 (2026-12-14)

* **Feature**: Add new cred caching refresh/invalidate behavior for in scope credential providers
* **Dependency Update**: Update to smithy-go v1.30.0.
* **Dependency Update**: Update to smithy-go v1.30.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.80.1 (2026-12-10)

* No change notes available for this release.

# v1.80.0 (2026-12-09)

* **Feature**: Build the legacy endpoint partition tables and region regular expressions lazily on first use instead of at package initialization, which reduces startup allocations and binary size.
* **Feature**: Reduce the size of generated schema code. This does not change client behavior or the exported API.

# v1.79.5 (2026-12-08)

* **Dependency Update**: Update to smithy-go v1.29.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.79.4 (2026-12-01)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.79.3 (2026-11-27)

* **Dependency Update**: Update smithy-go to v1.28.11
* **Dependency Update**: Updated to the latest SDK module versions

# v1.79.2 (2026-11-25)

* **Dependency Update**: Update to smithy-go v1.28.10.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.79.1 (2026-11-10)

* **Dependency Update**: Update to smithy-go v1.28.9.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.79.0 (2026-11-09)

* **Feature**: Adds support for additional Amazon EKS security context settings in AWS Batch. Pod-level settings include fsGroup, runAsUser, runAsGroup, runAsNonRoot, and seccompProfile. Container-level settings add Linux capabilities and seccompProfile to existing runAsUser, runAsGroup, and runAsNonRoot support.

# v1.78.10 (2026-11-06)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.78.9 (2026-11-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.78.8 (2026-11-04)

* **Dependency Update**: Update to smithy-go v1.28.8.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.78.7 (2026-10-30)

* **Bug Fix**: Fix malformed JSON when serializing nil lists or maps in union members, map values, and list elements.

# v1.78.6 (2026-10-27)

* **Dependency Update**: Update to smithy-go v1.28.7.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.78.5 (2026-10-22)

* **Bug Fix**: Update smithy-go to v1.28.6
* **Dependency Update**: Updated to the latest SDK module versions

# v1.78.4 (2026-10-19)

* **Bug Fix**: Allow lists with null values to deserialize into its zero value instead of failing

# v1.78.3 (2026-10-09.2)

* **Dependency Update**: Update to smithy-go v1.28.5.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.78.2 (2026-10-08)

* **Dependency Update**: Update to smithy-go v1.28.4.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.78.1 (2026-10-06)

* No change notes available for this release.

# v1.78.0 (2026-09-30)

* **Feature**: AWS Batch adds support for Amazon EKS access entries on EKS compute environments through the new accessEntry setting in CreateComputeEnvironment and UpdateComputeEnvironment.

# v1.77.1 (2026-09-24)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.77.0 (2026-09-15)

* **Feature**: Enable schema-based (de)serialization for this service.

# v1.76.0 (2026-09-11)

* **Feature**: Added new bulk job APIs (CancelJobs, TerminateJobs, TerminateServiceJobs) and new fields on ListJobs and ListServiceJobs responses. This allows customers to cancel or terminate multiple jobs in a single request. ListJobs and ListServiceJobs responses now include isCancelled and isTerminated fields.

# v1.75.0 (2026-09-09)

* **Feature**: Stop registering the `retry.MetricsHeader` middleware in generated clients. The `Amz-Sdk-Request` header is now set by the retry middleware itself.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.74.0 (2026-09-04)

* **Feature**: Stop registering the `spanRetryLoop` middleware in generated clients. The retry loop's tracing span is now opened by the retry middleware itself.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.73.0 (2026-08-31.2)

* **Feature**: Stop registering the `SetCredentialSourceMiddleware` middleware in generated clients. Credential source user agent features are now set when the client's middleware stack is constructed.

# v1.72.1 (2026-08-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.72.0 (2026-08-27)

* **Feature**: Support connection read timeouts in the SDK. This is currently available on an opt-in basis by setting env `AWS_ENABLE_DEFAULT_SOCKET_TIMEOUT_2026=true`.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.71.0 (2026-08-26)

* **Feature**: Stop registering the `ComputeContentLength` middleware in generated clients. `Content-Length` is now set when the request body is set via `SetStream`.
* **Dependency Update**: Update to smithy-go v1.28.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.70.2 (2026-08-25)

* **Dependency Update**: Update to smithy-go v1.27.10.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.70.1 (2026-08-24)

* **Documentation**: Doc Update, Add note that UpdatePolicy applies only to EC2 managed compute environments

# v1.70.0 (2026-08-20)

* **Feature**: AWS Batch now supports a new compute environment type that provides fully managed EC2 capacity with broader compute flexibility than Fargate, including GPU instances, bare metal, and specific instance type selection, without infrastructure management overhead.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.69.0 (2026-08-19)

* **Feature**: AWS Batch now supports managing CloudWatch Container Insights on compute environments via CreateComputeEnvironment and UpdateComputeEnvironment.

# v1.68.7 (2026-08-18)

* **Documentation**: Update AWS Batch documentation with newer Fargate Supported configurations, notes, and fix broken Docker link re-directs.

# v1.68.6 (2026-08-14)

* **Dependency Update**: Update to smithy-go v1.27.8.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.68.5 (2026-08-10)

* **Dependency Update**: Update to smithy-go v1.27.7.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.68.4 (2026-08-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.68.3 (2026-07-31.2)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.27.6 to fix various serde issues in HTTP binding services.

# v1.68.2 (2026-07-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.68.1 (2026-07-28)

* **Dependency Update**: Update to smithy-go v1.27.5.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.68.0 (2026-07-21)

* **Feature**: Add an option to clients to disable clock skew
* **Dependency Update**: Updated to the latest SDK module versions

# v1.67.1 (2026-07-13)

* No change notes available for this release.

# v1.67.0 (2026-07-06)

* **Feature**: Add request serialization snapshot tests.

# v1.66.2 (2026-07-01)

* **Bug Fix**: Bump smithy-go to 1.27.3, fix JSON encorder for document.Number, endpoint host label format validation and CBOR union serialization on new serde
* **Dependency Update**: Updated to the latest SDK module versions

# v1.66.1 (2026-06-29)

* No change notes available for this release.

# v1.66.0 (2026-06-18)

* **Feature**: Adds Support for ordered allocation strategies- BEST-FIT-PROGRESSIVE-ORDERED or SPOT-CAPACITY-OPTIMIZED-PRIORITIZED

# v1.65.6 (2026-06-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.65.5 (2026-06-04)

* **Dependency Update**: Update to smithy-go v1.27.1 to fix several union-related deserialization bugs in schema-serde-enabled services.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.65.4 (2026-06-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.65.3 (2026-06-02)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.65.2 (2026-05-29)

* **Dependency Update**: Update to smithy-go v1.26.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.65.1 (2026-05-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.65.0 (2026-05-26)

* **Feature**: Increase the maximum value of jobExecutionTimeoutMinutes to support longer job timeouts during compute environment infrastructure updates.

# v1.64.3 (2026-05-21)

* **Documentation**: Clarified CreateComputeEnvironment parameter requirements - serviceRole is required for UNMANAGED compute environments, allocationStrategy is required for EKS compute environments, and compute environments must be created in the ENABLED state.

# v1.64.2 (2026-05-13)

* **Documentation**: Adds a billing callout to docs regarding using the CE Scale Down Delay feature

# v1.64.1 (2026-04-29)

* **Dependency Update**: Update to smithy-go v1.25.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.64.0 (2026-04-22)

* **Feature**: Support of S3Files volume type, container start and stop timeouts.

# v1.63.3 (2026-04-17)

* **Dependency Update**: Bump smithy-go to 1.25.0 to support endpointBdd trait
* **Dependency Update**: Updated to the latest SDK module versions

# v1.63.2 (2026-03-26)

* **Bug Fix**: Fix a bug where a recorded clock skew could persist on the client even if the client and server clock ended up realigning.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.63.1 (2026-03-25)

* **Documentation**: Documentation-only update for AWS Batch.

# v1.63.0 (2026-03-23)

* **Feature**: AWS Batch AMI Visibility feature support. Adds read-only batchImageStatus to Ec2Configuration to provide visibility on the status of Batch-vended AMIs used by Compute Environments.

# v1.62.0 (2026-03-19)

* **Feature**: AWS Batch now supports quota management, enabling administrators to allocate shared compute resources across teams and projects through quota shares with capacity limits, resource-sharing strategies, and priority-based preemption - currently available for SageMaker Training job queues.

# v1.61.2 (2026-03-13)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.61.1 (2026-03-03)

* **Dependency Update**: Bump minimum Go version to 1.24
* **Dependency Update**: Updated to the latest SDK module versions

# v1.61.0 (2026-02-27)

* **Feature**: This feature allows customers to specify the minimum time (in minutes) that AWS Batch keeps instances running in a compute environment after all jobs on the instance complete

# v1.60.2 (2026-02-25)

* **Documentation**: AWS Batch documentation update for service job capacity units.

# v1.60.1 (2026-02-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.60.0 (2026-02-11)

* **Feature**: Add support for listing jobs by share identifier and getting snapshots of active capacity utilization by job queue and share.

# v1.59.0 (2026-02-03)

* **Feature**: AWS Batch Array Job Visibility feature support. Includes new statusSummaryLastUpdatedAt for array job parent DescribeJobs responses for the last time the statusSummary was updated. Includes both statusSummary and statusSummaryLastUpdatedAt in ListJobs responses for array job parents.

# v1.58.12 (2026-01-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.58.11 (2025-12-09)

* No change notes available for this release.

# v1.58.10 (2025-12-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.58.9 (2025-12-02)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.24.0. Notably this version of the library reduces the allocation footprint of the middleware system. We observe a ~10% reduction in allocations per SDK call with this change.

# v1.58.8 (2025-11-25)

* **Bug Fix**: Add error check for endpoint param binding during auth scheme resolution to fix panic reported in #3234

# v1.58.7 (2025-11-19.2)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.58.6 (2025-11-12)

* **Bug Fix**: Further reduce allocation overhead when the metrics system isn't in-use.
* **Bug Fix**: Reduce allocation overhead when the client doesn't have any HTTP interceptors configured.
* **Bug Fix**: Remove blank trace spans towards the beginning of the request that added no additional information. This conveys a slight reduction in overall allocations.

# v1.58.5 (2025-11-11)

* **Bug Fix**: Return validation error if input region is not a valid host label.
* **Documentation**: Documentation-only update: update API and doc descriptions per EKS ImageType default value switch from AL2 to AL2023.

# v1.58.4 (2025-11-04)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.23.2 which should convey some passive reduction of overall allocations, especially when not using the metrics system.

# v1.58.3 (2025-10-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.58.2 (2025-10-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.58.1 (2025-10-22)

* No change notes available for this release.

# v1.58.0 (2025-10-16)

* **Feature**: Update endpoint ruleset parameters casing
* **Dependency Update**: Bump minimum Go version to 1.23.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.57.10 (2025-09-26)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.57.9 (2025-09-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.57.8 (2025-09-22)

* **Documentation**: Starting in JAN 2026, AWS Batch will change the default AMI for new Amazon ECS compute environments from Amazon Linux 2 to Amazon Linux 2023. We recommend migrating AWS Batch Amazon ECS compute environments to Amazon Linux 2023 to maintain optimal performance and security.

# v1.57.7 (2025-09-10)

* No change notes available for this release.

# v1.57.6 (2025-09-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.57.5 (2025-08-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.57.4 (2025-08-27)

* **Documentation**: Added ECS_AL2023_NVIDIA as an option for Ec2Configuration.imageType.
* **Dependency Update**: Update to smithy-go v1.23.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.57.3 (2025-08-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.57.2 (2025-08-20)

* **Bug Fix**: Remove unused deserialization code.

# v1.57.1 (2025-08-18)

* **Documentation**: Added default_x86_64 and default_arm64 as values to the instanceTypes field.

# v1.57.0 (2025-08-11)

* **Feature**: Add support for configuring per-service Options via callback on global config.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.56.1 (2025-08-07)

* **Documentation**: This feature allows customers to use AWS Batch with Linux with ARM64 CPU Architecture with Fargate Spot compute support.

# v1.56.0 (2025-08-04)

* **Feature**: Support configurable auth scheme preferences in service clients via AWS_AUTH_SCHEME_PREFERENCE in the environment, auth_scheme_preference in the config file, and through in-code settings on LoadDefaultConfig and client constructor methods.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.55.2 (2025-07-31)

* No change notes available for this release.

# v1.55.1 (2025-07-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.55.0 (2025-07-29)

* **Feature**: AWS Batch for SageMaker Training jobs feature support.  Includes new APIs for service job submission (e.g., SubmitServiceJob) and managing service environments (e.g., CreateServiceEnvironment) that enable queueing SageMaker Training jobs.

# v1.54.0 (2025-07-28)

* **Feature**: Add support for HTTP interceptors.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.53.1 (2025-07-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.53.0 (2025-06-24)

* **Feature**: Add userdataType to LaunchTemplateSpecification and LaunchTemplateSpecificationOverride.

# v1.52.6 (2025-06-17)

* **Dependency Update**: Update to smithy-go v1.22.4.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.52.5 (2025-06-10)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.52.4 (2025-06-06)

* No change notes available for this release.

# v1.52.3 (2025-04-25)

* No change notes available for this release.

# v1.52.2 (2025-04-10)

* No change notes available for this release.

# v1.52.1 (2025-04-03)

* No change notes available for this release.

# v1.52.0 (2025-03-27)

* **Feature**: This release will enable two features: Firelens log driver, and Execute Command on Batch jobs on ECS. Both features will be passed through to ECS.

# v1.51.1 (2025-03-04.2)

* **Bug Fix**: Add assurance test for operation order.

# v1.51.0 (2025-02-27)

* **Feature**: Track credential providers via User-Agent Feature ids
* **Dependency Update**: Updated to the latest SDK module versions

# v1.50.0 (2025-02-26)

* **Feature**: AWS Batch: Resource Aware Scheduling feature support

# v1.49.13 (2025-02-18)

* **Bug Fix**: Bump go version to 1.22
* **Documentation**: This documentation-only update corrects some typos.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.49.12 (2025-02-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.49.11 (2025-02-04)

* No change notes available for this release.

# v1.49.10 (2025-01-31)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.49.9 (2025-01-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.49.8 (2025-01-24)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.22.2.

# v1.49.7 (2025-01-21)

* **Documentation**: Documentation-only update: clarified the description of the shareDecaySeconds parameter of the FairsharePolicy data type, clarified the description of the priority parameter of the JobQueueDetail data type.

# v1.49.6 (2025-01-17)

* **Bug Fix**: Fix bug where credentials weren't refreshed during retry loop.

# v1.49.5 (2025-01-15)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.49.4 (2025-01-14)

* No change notes available for this release.

# v1.49.3 (2025-01-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.49.2 (2025-01-08)

* No change notes available for this release.

# v1.49.1 (2024-12-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.49.0 (2024-12-17)

* **Feature**: This feature allows AWS Batch on Amazon EKS to support configuration of Pod Annotations, overriding Namespace on which the Batch job's Pod runs on, and allows Subpath and Persistent Volume claim to be set for AWS Batch on Amazon EKS jobs.

# v1.48.2 (2024-12-02)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.48.1 (2024-11-18)

* **Dependency Update**: Update to smithy-go v1.22.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.48.0 (2024-11-08)

* **Feature**: This feature allows override LaunchTemplates to be specified in an AWS Batch Compute Environment.

# v1.47.2 (2024-11-07)

* **Bug Fix**: Adds case-insensitive handling of error message fields in service responses

# v1.47.1 (2024-11-06)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.47.0 (2024-10-31)

* **Feature**: Add `podNamespace` to `EksAttemptDetail` and `containerID` to `EksAttemptContainerDetail`.

# v1.46.3 (2024-10-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.46.2 (2024-10-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.46.1 (2024-10-07)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.46.0 (2024-10-04)

* **Feature**: Add support for HTTP client metrics.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.45.4 (2024-10-03)

* No change notes available for this release.

# v1.45.3 (2024-09-27)

* No change notes available for this release.

# v1.45.2 (2024-09-25)

* No change notes available for this release.

# v1.45.1 (2024-09-23)

* No change notes available for this release.

# v1.45.0 (2024-09-20)

* **Feature**: Add tracing and metrics support to service clients.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.44.4 (2024-09-17)

* **Bug Fix**: **BREAKFIX**: Only generate AccountIDEndpointMode config for services that use it. This is a compiler break, but removes no actual functionality, as no services currently use the account ID in endpoint resolution.

# v1.44.3 (2024-09-04)

* No change notes available for this release.

# v1.44.2 (2024-09-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.44.1 (2024-08-22)

* No change notes available for this release.

# v1.44.0 (2024-08-16)

* **Feature**: Improvements of integration between AWS Batch and EC2.

# v1.43.1 (2024-08-15)

* **Dependency Update**: Bump minimum Go version to 1.21.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.43.0 (2024-07-10.2)

* **Feature**: This feature allows AWS Batch Jobs with EKS container orchestration type to be run as Multi-Node Parallel Jobs.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.42.0 (2024-07-10)

* **Feature**: This feature allows AWS Batch Jobs with EKS container orchestration type to be run as Multi-Node Parallel Jobs.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.41.1 (2024-06-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.41.0 (2024-06-26)

* **Feature**: Support list-of-string endpoint parameter.

# v1.40.1 (2024-06-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.40.0 (2024-06-18)

* **Feature**: Track usage of various AWS SDK features in user-agent string.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.39.0 (2024-06-17)

* **Feature**: Add v2 smoke tests and smithy smokeTests trait for SDK testing.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.38.1 (2024-06-07)

* **Bug Fix**: Add clock skew correction on all service clients
* **Dependency Update**: Updated to the latest SDK module versions

# v1.38.0 (2024-06-03)

* **Feature**: This release adds support for the AWS Batch GetJobQueueSnapshot API operation.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.37.4 (2024-05-23)

* No change notes available for this release.

# v1.37.3 (2024-05-16)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.37.2 (2024-05-15)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.37.1 (2024-05-08)

* **Bug Fix**: GoDoc improvement

# v1.37.0 (2024-04-11)

* **Feature**: This release adds the task properties field to attempt details and the name field on EKS container detail.

# v1.36.1 (2024-03-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.36.0 (2024-03-27)

* **Feature**: This feature allows AWS Batch to support configuration of imagePullSecrets and allowPrivilegeEscalation for jobs running on EKS

# v1.35.1 (2024-03-18)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.35.0 (2024-03-08)

* **Feature**: This release adds JobStateTimeLimitActions setting to the Job Queue API. It allows you to configure an action Batch can take for a blocking job in front of the queue after the defined period of time. The new parameter applies for ECS, EKS, and FARGATE Job Queues.

# v1.34.1 (2024-03-07)

* **Bug Fix**: Remove dependency on go-cmp.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.34.0 (2024-02-28)

* **Feature**: This release adds Batch support for configuration of multicontainer jobs in ECS, Fargate, and EKS. This support is available for all types of jobs, including both array jobs and multi-node parallel jobs.

# v1.33.1 (2024-02-23)

* **Bug Fix**: Move all common, SDK-side middleware stack ops into the service client module to prevent cross-module compatibility issues in the future.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.33.0 (2024-02-22)

* **Feature**: Add middleware stack snapshot tests.

# v1.32.2 (2024-02-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.32.1 (2024-02-20)

* **Bug Fix**: When sourcing values for a service's `EndpointParameters`, the lack of a configured region (i.e. `options.Region == ""`) will now translate to a `nil` value for `EndpointParameters.Region` instead of a pointer to the empty string `""`. This will result in a much more explicit error when calling an operation instead of an obscure hostname lookup failure.

# v1.32.0 (2024-02-13)

* **Feature**: Bump minimum Go version to 1.20 per our language support policy.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.31.0 (2024-02-09)

* **Feature**: This feature allows Batch to support configuration of repository credentials for jobs running on ECS

# v1.30.7 (2024-01-04)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.30.6 (2023-12-20)

* No change notes available for this release.

# v1.30.5 (2023-12-08)

* **Bug Fix**: Reinstate presence of default Retryer in functional options, but still respect max attempts set therein.

# v1.30.4 (2023-12-07)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.30.3 (2023-12-06)

* **Bug Fix**: Restore pre-refactor auth behavior where all operations could technically be performed anonymously.

# v1.30.2 (2023-12-01)

* **Bug Fix**: Correct wrapping of errors in authentication workflow.
* **Bug Fix**: Correctly recognize cache-wrapped instances of AnonymousCredentials at client construction.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.30.1 (2023-11-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.30.0 (2023-11-29)

* **Feature**: Expose Options() accessor on service clients.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.29.5 (2023-11-28.2)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.29.4 (2023-11-28)

* **Bug Fix**: Respect setting RetryMaxAttempts in functional options at client construction.

# v1.29.3 (2023-11-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.29.2 (2023-11-15)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.29.1 (2023-11-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.29.0 (2023-11-01)

* **Feature**: Adds support for configured endpoints via environment variables and the AWS shared configuration file.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.28.0 (2023-10-31)

* **Feature**: **BREAKING CHANGE**: Bump minimum go version to 1.19 per the revised [go version support policy](https://aws.amazon.com/blogs/developer/aws-sdk-for-go-aligns-with-go-release-policy-on-supported-runtimes/).
* **Dependency Update**: Updated to the latest SDK module versions

# v1.27.0 (2023-10-24)

* **Feature**: **BREAKFIX**: Correct nullability and default value representation of various input fields across a large number of services. Calling code that references one or more of the affected fields will need to update usage accordingly. See [2162](https://github.com/aws/aws-sdk-go-v2/issues/2162).

# v1.26.7 (2023-10-12)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.26.6 (2023-10-06)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.26.5 (2023-08-23)

* No change notes available for this release.

# v1.26.4 (2023-08-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.26.3 (2023-08-18)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.26.2 (2023-08-17)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.26.1 (2023-08-07)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.26.0 (2023-08-01)

* **Feature**: This release adds support for price capacity optimized allocation strategy for Spot Instances.

# v1.25.0 (2023-07-31)

* **Feature**: Adds support for smithy-modeled endpoint resolution. A new rules-based endpoint resolution will be added to the SDK which will supercede and deprecate existing endpoint resolution. Specifically, EndpointResolver will be deprecated while BaseEndpoint and EndpointResolverV2 will take its place. For more information, please see the Endpoints section in our Developer Guide.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.24.2 (2023-07-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.24.1 (2023-07-13)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.24.0 (2023-07-03)

* **Feature**: This feature allows customers to use AWS Batch with Linux with ARM64 CPU Architecture and X86_64 CPU Architecture with Windows OS on Fargate Platform.

# v1.23.8 (2023-06-15)

* No change notes available for this release.

# v1.23.7 (2023-06-13)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.23.6 (2023-06-01)

* No change notes available for this release.

# v1.23.5 (2023-05-04)

* No change notes available for this release.

# v1.23.4 (2023-04-24)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.23.3 (2023-04-14)

* No change notes available for this release.

# v1.23.2 (2023-04-10)

* No change notes available for this release.

# v1.23.1 (2023-04-07)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.23.0 (2023-03-30)

* **Feature**: This feature allows Batch on EKS to support configuration of Pod Labels through Metadata for Batch on EKS Jobs.

# v1.22.0 (2023-03-23)

* **Feature**: This feature allows Batch to support configuration of ephemeral storage size for jobs running on FARGATE

# v1.21.7 (2023-03-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.21.6 (2023-03-10)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.21.5 (2023-02-22)

* **Bug Fix**: Prevent nil pointer dereference when retrieving error codes.

# v1.21.4 (2023-02-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.21.3 (2023-02-15)

* **Announcement**: When receiving an error response in restJson-based services, an incorrect error type may have been returned based on the content of the response. This has been fixed via PR #2012 tracked in issue #1910.
* **Bug Fix**: Correct error type parsing for restJson services.

# v1.21.2 (2023-02-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.21.1 (2023-01-09)

* No change notes available for this release.

# v1.21.0 (2023-01-05)

* **Feature**: Add `ErrorCodeOverride` field to all error structs (aws/smithy-go#401).

# v1.20.0 (2022-12-20)

* **Feature**: Adds isCancelled and isTerminated to DescribeJobs response.

# v1.19.3 (2022-12-15)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.19.2 (2022-12-02)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.19.1 (2022-11-16)

* **Documentation**: Documentation updates related to Batch on EKS

# v1.19.0 (2022-10-24)

* **Feature**: This release adds support for AWS Batch on Amazon EKS.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.17 (2022-10-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.16 (2022-09-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.15 (2022-09-14)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.14 (2022-09-02)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.13 (2022-08-31)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.12 (2022-08-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.11 (2022-08-11)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.10 (2022-08-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.9 (2022-08-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.8 (2022-08-01)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.7 (2022-07-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.6 (2022-06-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.5 (2022-06-07)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.4 (2022-05-27)

* No change notes available for this release.

# v1.18.3 (2022-05-18)

* **Documentation**: Documentation updates for AWS Batch.

# v1.18.2 (2022-05-17)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.1 (2022-04-25)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.0 (2022-04-14)

* **Feature**: Enables configuration updates for compute environments with BEST_FIT_PROGRESSIVE and SPOT_CAPACITY_OPTIMIZED allocation strategies.

# v1.17.1 (2022-03-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.17.0 (2022-03-25)

* **Feature**: Bug Fix: Fixed a bug where shapes were marked as unboxed and were not serialized and sent over the wire, causing an API error from the service.
* This is a breaking change, and has been accepted due to the API operation not being usable due to the members modeled as unboxed (aka value) types. The update changes the members to boxed (aka pointer) types so that the zero value of the members can be handled correctly by the SDK and service. Your application will fail to compile with the updated module. To workaround this you'll need to update your application to use pointer types for the members impacted.

# v1.16.2 (2022-03-24)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.16.1 (2022-03-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.16.0 (2022-03-08)

* **Feature**: Updated `github.com/aws/smithy-go` to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.15.0 (2022-02-24)

* **Feature**: API client updated
* **Feature**: Adds RetryMaxAttempts and RetryMod to API client Options. This allows the API clients' default Retryer to be configured from the shared configuration files or environment variables. Adding a new Retry mode of `Adaptive`. `Adaptive` retry mode is an experimental mode, adding client rate limiting when throttles reponses are received from an API. See [retry.AdaptiveMode](https://pkg.go.dev/github.com/aws/aws-sdk-go-v2/aws/retry#AdaptiveMode) for more details, and configuration options.
* **Feature**: Updated `github.com/aws/smithy-go` to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.14.0 (2022-01-14)

* **Feature**: Updated `github.com/aws/smithy-go` to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.13.0 (2022-01-07)

* **Feature**: Updated `github.com/aws/smithy-go` to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.12.0 (2021-12-21)

* **Feature**: API Paginators now support specifying the initial starting token, and support stopping on empty string tokens.

# v1.11.1 (2021-12-02)

* **Bug Fix**: Fixes a bug that prevented aws.EndpointResolverWithOptions from being used by the service client. ([#1514](https://github.com/aws/aws-sdk-go-v2/pull/1514))
* **Dependency Update**: Updated to the latest SDK module versions

# v1.11.0 (2021-11-19)

* **Feature**: API client updated
* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.0 (2021-11-12)

* **Feature**: Updated service to latest API model.

# v1.9.0 (2021-11-06)

* **Feature**: The SDK now supports configuration of FIPS and DualStack endpoints using environment variables, shared configuration, or programmatically.
* **Feature**: Updated `github.com/aws/smithy-go` to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.8.0 (2021-10-21)

* **Feature**: Updated  to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.7.2 (2021-10-11)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.7.1 (2021-09-17)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.7.0 (2021-08-27)

* **Feature**: Updated API model to latest revision.
* **Feature**: Updated `github.com/aws/smithy-go` to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.1 (2021-08-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.0 (2021-08-04)

* **Feature**: Updated to latest API model.
* **Dependency Update**: Updated `github.com/aws/smithy-go` to latest version.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.5.1 (2021-07-15)

* **Dependency Update**: Updated `github.com/aws/smithy-go` to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.5.0 (2021-06-25)

* **Feature**: Updated `github.com/aws/smithy-go` to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.4.1 (2021-05-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.4.0 (2021-05-14)

* **Feature**: Constant has been added to modules to enable runtime version inspection for reporting.
* **Dependency Update**: Updated to the latest SDK module versions

