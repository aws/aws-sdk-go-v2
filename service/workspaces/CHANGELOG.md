# v1.92.2 (2026-12-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.92.1 (2026-12-29)

* **Dependency Update**: Update to smithy-go v1.33.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.92.0 (2026-12-28)

* **Feature**: This release adds support for IAM roles for WorkSpaces. Use the new ModifyWorkspaceIamProperties API to set the IAM role for a WorkSpace or the default role for a directory, and the new IamProperties member to set a role when you create a WorkSpace.
* **Dependency Update**: Update to smithy-go v1.33.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.91.1 (2026-12-22)

* **Dependency Update**: Update to smithy-go v1.32.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.91.0 (2026-12-21)

* **Feature**: Adds SelectedSnapshotTimestamp to RestoreWorkspace and RebuildWorkspaces, so customers can restore or rebuild a WorkSpace from a specific snapshot. DescribeWorkspaceSnapshots now returns when each snapshot expires and how it differs from the current WorkSpace.

# v1.90.2 (2026-12-17)

* **Dependency Update**: Bump minimum Go version to 1.25.
* **Dependency Update**: Update to smithy-go v1.31.2.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.90.1 (2026-12-15)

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

# v1.88.1 (2026-12-08)

* **Dependency Update**: Update to smithy-go v1.29.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.88.0 (2026-12-07)

* **Feature**: Adds an optional AgenticManagementMode to agentic persona configurations, so customers can choose whether Amazon or the customer manages the agent on WorkSpaces created from them. If omitted, the persona configuration is Amazon managed.

# v1.87.1 (2026-12-01)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.87.0 (2026-11-29)

* **Feature**: Amazon WorkSpaces adds agentic WorkSpaces - WorkSpaces with a built-in AI agent that you configure with models, MCP connectors, contexts, and enforced policies

# v1.86.2 (2026-11-27)

* **Dependency Update**: Update smithy-go to v1.28.11
* **Dependency Update**: Updated to the latest SDK module versions

# v1.86.1 (2026-11-25)

* **Dependency Update**: Update to smithy-go v1.28.10.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.86.0 (2026-11-17)

* **Feature**: Added the NestedVirtualization and EnableEndUserAdvisor self-service permissions. Use them with ModifySelfservicePermissions to turn nested virtualization and End User Advisor on or off for a directory, and view the settings with DescribeWorkspaceDirectories. End User Advisor is on by default.

# v1.85.0 (2026-11-16)

* **Feature**: Adds the WorkspaceOsUserMode parameter to RegisterWorkspaceDirectory and DescribeWorkspaceDirectories, so customers can register an IAM Identity Center directory whose WorkSpaces use local operating system users instead of joining a domain.

# v1.84.0 (2026-11-11)

* **Feature**: This release adds Smithy RPC v2 CBOR as an additional protocol alongside the existing AWS JSON 1.1. The SDK will prioritize its most performant protocol.

# v1.83.3 (2026-11-10)

* **Dependency Update**: Update to smithy-go v1.28.9.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.83.2 (2026-11-06)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.83.1 (2026-11-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.83.0 (2026-11-04)

* **Feature**: Add Ubuntu 24.04, Ubuntu 26.04, RHEL 9, RHEL10, Rocky 9 and Rocky 10 to OperatingSystemName and documentation update for WorkspaceProperties Protocols.
* **Dependency Update**: Update to smithy-go v1.28.8.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.82.3 (2026-10-30)

* **Bug Fix**: Fix malformed JSON when serializing nil lists or maps in union members, map values, and list elements.

# v1.82.2 (2026-10-27)

* **Dependency Update**: Update to smithy-go v1.28.7.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.82.1 (2026-10-22)

* **Bug Fix**: Update smithy-go to v1.28.6
* **Dependency Update**: Updated to the latest SDK module versions

# v1.82.0 (2026-10-19)

* **Feature**: Adds optional imageValidationMode enum to ImportCustomWorkspaceImageRequest. This allows customers to opt-in to having prevalidation run in the service account instead of customer account.
* **Bug Fix**: Allow lists with null values to deserialize into its zero value instead of failing

# v1.81.4 (2026-10-09.2)

* **Dependency Update**: Update to smithy-go v1.28.5.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.81.3 (2026-10-08)

* **Dependency Update**: Update to smithy-go v1.28.4.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.81.2 (2026-10-06)

* No change notes available for this release.

# v1.81.1 (2026-09-24)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.81.0 (2026-09-15)

* **Feature**: Added support for 4 new graphics-optimized compute types - Graphics.g7 (2xlarge, 4xlarge, 8xlarge, 12xlarge).

# v1.80.0 (2026-09-09)

* **Feature**: Stop registering the `retry.MetricsHeader` middleware in generated clients. The `Amz-Sdk-Request` header is now set by the retry middleware itself.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.79.0 (2026-09-04)

* **Feature**: Stop registering the `spanRetryLoop` middleware in generated clients. The retry loop's tracing span is now opened by the retry middleware itself.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.78.0 (2026-08-31.2)

* **Feature**: Stop registering the `SetCredentialSourceMiddleware` middleware in generated clients. Credential source user agent features are now set when the client's middleware stack is constructed.

# v1.77.0 (2026-08-31)

* **Feature**: Enable schema-based (de)serialization for this service.

# v1.76.1 (2026-08-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.76.0 (2026-08-27)

* **Feature**: Support connection read timeouts in the SDK. This is currently available on an opt-in basis by setting env `AWS_ENABLE_DEFAULT_SOCKET_TIMEOUT_2026=true`.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.75.0 (2026-08-26)

* **Feature**: Stop registering the `ComputeContentLength` middleware in generated clients. `Content-Length` is now set when the request body is set via `SetStream`.
* **Dependency Update**: Update to smithy-go v1.28.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.74.2 (2026-08-25)

* **Dependency Update**: Update to smithy-go v1.27.10.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.74.1 (2026-08-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.74.0 (2026-08-18)

* **Feature**: Amazon WorkSpaces now supports nested virtualization, allowing you to run hypervisors and virtualization-based workloads within your WorkSpaces. You can enable or disable nested virtualization when creating a WorkSpace or by modifying an existing WorkSpace's properties.

# v1.73.3 (2026-08-14)

* **Dependency Update**: Update to smithy-go v1.27.8.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.73.2 (2026-08-10)

* **Dependency Update**: Update to smithy-go v1.27.7.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.73.1 (2026-08-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.73.0 (2026-08-04)

* **Feature**: Added ClientExperiencePolicy to ClientProperties object for ModifyClientProperties and DescribeClientProperties APIs.

# v1.72.3 (2026-07-31.2)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.27.6 to fix various serde issues in HTTP binding services.

# v1.72.2 (2026-07-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.72.1 (2026-07-28)

* **Dependency Update**: Update to smithy-go v1.27.5.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.72.0 (2026-07-21)

* **Feature**: Add an option to clients to disable clock skew
* **Dependency Update**: Updated to the latest SDK module versions

# v1.71.1 (2026-07-13)

* No change notes available for this release.

# v1.71.0 (2026-07-06)

* **Feature**: Add request serialization snapshot tests.

# v1.70.2 (2026-07-01)

* **Bug Fix**: Bump smithy-go to 1.27.3, fix JSON encorder for document.Number, endpoint host label format validation and CBOR union serialization on new serde
* **Dependency Update**: Updated to the latest SDK module versions

# v1.70.1 (2026-06-29)

* No change notes available for this release.

# v1.70.0 (2026-06-15)

* **Feature**: Added a validation for null check for ImageIds in DescribeWorkspaceImages API request parameters.

# v1.69.1 (2026-06-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.69.0 (2026-06-04)

* **Feature**: Adding new BDD representation of endpoint ruleset
* **Dependency Update**: Update to smithy-go v1.27.1 to fix several union-related deserialization bugs in schema-serde-enabled services.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.68.5 (2026-06-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.68.4 (2026-06-02)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.68.3 (2026-05-29)

* **Dependency Update**: Update to smithy-go v1.26.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.68.2 (2026-05-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.68.1 (2026-04-29)

* **Dependency Update**: Update to smithy-go v1.25.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.68.0 (2026-04-27)

* **Feature**: Added support for Protocol as modified resource and added update failure as modification state

# v1.67.3 (2026-04-17)

* **Dependency Update**: Bump smithy-go to 1.25.0 to support endpointBdd trait
* **Dependency Update**: Updated to the latest SDK module versions

# v1.67.2 (2026-03-26)

* **Bug Fix**: Fix a bug where a recorded clock skew could persist on the client even if the client and server clock ended up realigning.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.67.1 (2026-03-13)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.67.0 (2026-03-11)

* **Feature**: Added WINDOWS SERVER 2025 OperatingSystemName.

# v1.66.2 (2026-03-03)

* **Dependency Update**: Bump minimum Go version to 1.24
* **Dependency Update**: Updated to the latest SDK module versions

# v1.66.1 (2026-02-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.66.0 (2026-02-05)

* **Feature**: Added support for 12 new graphics-optimized compute types - Graphics.g6 (xlarge, 2xlarge, 4xlarge, 8xlarge, 16xlarge), Graphics.gr6 (4xlarge, 8xlarge), Graphics.g6f (large, xlarge, 2xlarge, 4xlarge), and Graphics.gr6f (4xlarge).

# v1.65.1 (2026-01-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.65.0 (2026-01-07)

* **Feature**: Add StateMessage and ProgressPercentage fields to DescribeCustomWorkspaceImageImport API response.

# v1.64.8 (2025-12-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.64.7 (2025-12-02)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.24.0. Notably this version of the library reduces the allocation footprint of the middleware system. We observe a ~10% reduction in allocations per SDK call with this change.

# v1.64.6 (2025-11-25)

* **Bug Fix**: Add error check for endpoint param binding during auth scheme resolution to fix panic reported in #3234

# v1.64.5 (2025-11-19.2)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.64.4 (2025-11-12)

* **Bug Fix**: Further reduce allocation overhead when the metrics system isn't in-use.
* **Bug Fix**: Reduce allocation overhead when the client doesn't have any HTTP interceptors configured.
* **Bug Fix**: Remove blank trace spans towards the beginning of the request that added no additional information. This conveys a slight reduction in overall allocations.

# v1.64.3 (2025-11-11)

* **Bug Fix**: Return validation error if input region is not a valid host label.

# v1.64.2 (2025-11-04)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.23.2 which should convey some passive reduction of overall allocations, especially when not using the metrics system.

# v1.64.1 (2025-10-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.64.0 (2025-10-28)

* **Feature**: Added IPv6 address support for WorkSpaces using Dual-Stack subnets

# v1.63.8 (2025-10-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.63.7 (2025-10-16)

* **Dependency Update**: Bump minimum Go version to 1.23.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.63.6 (2025-09-26)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.63.5 (2025-09-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.63.4 (2025-09-10)

* No change notes available for this release.

# v1.63.3 (2025-09-08)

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

# v1.62.0 (2025-08-14)

* **Feature**: New APIs introduced to import WorkSpaces BYOL image using a new process that leveraged EC2 Image Builder. WorkSpaces tests and fixes your image's compatibility issues and supports customized VM images.

# v1.61.0 (2025-08-11)

* **Feature**: Add support for configuring per-service Options via callback on global config.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.60.0 (2025-08-04)

* **Feature**: Support configurable auth scheme preferences in service clients via AWS_AUTH_SCHEME_PREFERENCE in the environment, auth_scheme_preference in the config file, and through in-code settings on LoadDefaultConfig and client constructor methods.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.59.1 (2025-07-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.59.0 (2025-07-28)

* **Feature**: Add support for HTTP interceptors.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.58.1 (2025-07-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.58.0 (2025-06-26)

* **Feature**: Updated modifyStreamingProperties to support PrivateLink VPC endpoints for directories

# v1.57.2 (2025-06-17)

* **Dependency Update**: Update to smithy-go v1.22.4.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.57.1 (2025-06-10)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.57.0 (2025-05-15)

* **Feature**: Added the new AlwaysOn running mode for WorkSpaces Pools. Customers can now choose between AlwaysOn (for instant access, with hourly usage billing regardless of connection status), or AutoStop (to optimize cost, with a brief startup delay) for their pools.

# v1.56.0 (2025-05-09)

* **Feature**: Remove parameter EnableWorkDocs from WorkSpacesServiceModel due to end of support of Amazon WorkDocs service.

# v1.55.3 (2025-05-08)

* No change notes available for this release.

# v1.55.2 (2025-04-03)

* No change notes available for this release.

# v1.55.1 (2025-03-11)

* No change notes available for this release.

# v1.55.0 (2025-03-06)

* **Feature**: Added a new ModifyEndpointEncryptionMode API for managing endpoint encryption settings.

# v1.54.0 (2025-03-05)

* **Feature**: Added DeviceTypeWorkSpacesThinClient type to allow users to access their WorkSpaces through a WorkSpaces Thin Client.

# v1.53.1 (2025-03-04.2)

* **Bug Fix**: Add assurance test for operation order.

# v1.53.0 (2025-02-27)

* **Feature**: Track credential providers via User-Agent Feature ids
* **Dependency Update**: Updated to the latest SDK module versions

# v1.52.6 (2025-02-18)

* **Bug Fix**: Bump go version to 1.22
* **Dependency Update**: Updated to the latest SDK module versions

# v1.52.5 (2025-02-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.52.4 (2025-01-31)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.52.3 (2025-01-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.52.2 (2025-01-24)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.22.2.

# v1.52.1 (2025-01-17)

* **Bug Fix**: Fix bug where credentials weren't refreshed during retry loop.

# v1.52.0 (2025-01-15)

* **Feature**: Added GeneralPurpose.4xlarge & GeneralPurpose.8xlarge ComputeTypes.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.51.1 (2025-01-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.51.0 (2024-12-19)

* **Feature**: Added AWS Global Accelerator (AGA) support for WorkSpaces Personal.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.50.3 (2024-12-09)

* **Documentation**: Added text to clarify case-sensitivity

# v1.50.2 (2024-12-02)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.50.1 (2024-11-22)

* **Documentation**: While integrating WSP-DCV rebrand, a few mentions were erroneously renamed from WSP to DCV. This release reverts those mentions back to WSP.

# v1.50.0 (2024-11-20)

* **Feature**: Added support for Rocky Linux 8 on Amazon WorkSpaces Personal.

# v1.49.0 (2024-11-19)

* **Feature**: Releasing new ErrorCodes for Image Validation failure during CreateWorkspaceImage process

# v1.48.6 (2024-11-18)

* **Dependency Update**: Update to smithy-go v1.22.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.48.5 (2024-11-07)

* **Bug Fix**: Adds case-insensitive handling of error message fields in service responses

# v1.48.4 (2024-11-06)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.48.3 (2024-10-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.48.2 (2024-10-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.48.1 (2024-10-07)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.48.0 (2024-10-04)

* **Feature**: Add support for HTTP client metrics.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.47.5 (2024-10-03)

* No change notes available for this release.

# v1.47.4 (2024-10-02)

* **Documentation**: WSP is being rebranded to become DCV.

# v1.47.3 (2024-09-27)

* No change notes available for this release.

# v1.47.2 (2024-09-25)

* No change notes available for this release.

# v1.47.1 (2024-09-23)

* No change notes available for this release.

# v1.47.0 (2024-09-20)

* **Feature**: Add tracing and metrics support to service clients.
* **Feature**: Releasing new ErrorCodes for SysPrep failures during ImageImport and CreateImage process
* **Dependency Update**: Updated to the latest SDK module versions

# v1.46.4 (2024-09-17)

* **Bug Fix**: **BREAKFIX**: Only generate AccountIDEndpointMode config for services that use it. This is a compiler break, but removes no actual functionality, as no services currently use the account ID in endpoint resolution.

# v1.46.3 (2024-09-04)

* No change notes available for this release.

# v1.46.2 (2024-09-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.46.1 (2024-08-28)

* **Documentation**: Documentation-only update that clarifies the StartWorkspaces and StopWorkspaces actions, and a few other minor edits.

# v1.46.0 (2024-08-26)

* **Feature**: This release adds support for creating and managing directories that use AWS IAM Identity Center as user identity source. Such directories can be used to create non-Active Directory domain joined WorkSpaces Personal.Updated RegisterWorkspaceDirectory and DescribeWorkspaceDirectories APIs.

# v1.45.1 (2024-08-15)

* **Dependency Update**: Bump minimum Go version to 1.21.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.45.0 (2024-08-06)

* **Feature**: Added support for BYOL_GRAPHICS_G4DN_WSP IngestionProcess

# v1.44.3 (2024-07-30)

* **Documentation**: Removing multi-session as it isn't supported for pools

# v1.44.2 (2024-07-10.2)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.44.1 (2024-07-10)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.44.0 (2024-07-03)

* **Feature**: Fix create workspace bundle RootStorage/UserStorage to accept non null values

# v1.43.0 (2024-06-28)

* **Feature**: Added support for Red Hat Enterprise Linux 8 on Amazon WorkSpaces Personal.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.42.0 (2024-06-27)

* **Feature**: Added support for WorkSpaces Pools.

# v1.41.0 (2024-06-26)

* **Feature**: Support list-of-string endpoint parameter.

# v1.40.1 (2024-06-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.40.0 (2024-06-18)

* **Feature**: Track usage of various AWS SDK features in user-agent string.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.39.7 (2024-06-17)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.39.6 (2024-06-07)

* **Bug Fix**: Add clock skew correction on all service clients
* **Dependency Update**: Updated to the latest SDK module versions

# v1.39.5 (2024-06-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.39.4 (2024-05-23)

* No change notes available for this release.

# v1.39.3 (2024-05-16)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.39.2 (2024-05-15)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.39.1 (2024-05-08)

* **Bug Fix**: GoDoc improvement

# v1.39.0 (2024-04-18)

* **Feature**: Adds new APIs for managing and sharing WorkSpaces BYOL configuration across accounts.

# v1.38.4 (2024-03-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.38.3 (2024-03-18)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.38.2 (2024-03-07)

* **Bug Fix**: Remove dependency on go-cmp.
* **Documentation**: Added note for user decoupling
* **Dependency Update**: Updated to the latest SDK module versions

# v1.38.1 (2024-02-23)

* **Bug Fix**: Move all common, SDK-side middleware stack ops into the service client module to prevent cross-module compatibility issues in the future.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.38.0 (2024-02-22)

* **Feature**: Add middleware stack snapshot tests.

# v1.37.3 (2024-02-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.37.2 (2024-02-20)

* **Bug Fix**: When sourcing values for a service's `EndpointParameters`, the lack of a configured region (i.e. `options.Region == ""`) will now translate to a `nil` value for `EndpointParameters.Region` instead of a pointer to the empty string `""`. This will result in a much more explicit error when calling an operation instead of an obscure hostname lookup failure.

# v1.37.1 (2024-02-15)

* **Bug Fix**: Correct failure to determine the error type in awsJson services that could occur when errors were modeled with a non-string `code` field.

# v1.37.0 (2024-02-13)

* **Feature**: Bump minimum Go version to 1.20 per our language support policy.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.36.0 (2024-02-08)

* **Feature**: This release introduces User-Decoupling feature. This feature allows Workspaces Core customers to provision workspaces without providing users. CreateWorkspaces and DescribeWorkspaces APIs will now take a new optional parameter "WorkspaceName".

# v1.35.9 (2024-02-05)

* **Documentation**: Added definitions of various WorkSpace states

# v1.35.8 (2024-01-11)

* **Documentation**: Added AWS Workspaces RebootWorkspaces API - Extended Reboot documentation update

# v1.35.7 (2024-01-04)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.35.6 (2023-12-14)

* **Documentation**: Updated note to ensure customers understand running modes.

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

* **Feature**: The release introduces Multi-Region Resilience one-way data replication that allows you to replicate data from your primary WorkSpace to a standby WorkSpace in another AWS Region. DescribeWorkspaces now returns the status of data replication.

# v1.33.4 (2023-11-21)

* No change notes available for this release.

# v1.33.3 (2023-11-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.33.2 (2023-11-15)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.33.1 (2023-11-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.33.0 (2023-11-01)

* **Feature**: Adds support for configured endpoints via environment variables and the AWS shared configuration file.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.32.0 (2023-10-31)

* **Feature**: **BREAKING CHANGE**: Bump minimum go version to 1.19 per the revised [go version support policy](https://aws.amazon.com/blogs/developer/aws-sdk-for-go-aligns-with-go-release-policy-on-supported-runtimes/).
* **Dependency Update**: Updated to the latest SDK module versions

# v1.31.3 (2023-10-19)

* **Documentation**: Documentation updates for WorkSpaces

# v1.31.2 (2023-10-12)

* **Documentation**: Updated the CreateWorkspaces action documentation to clarify that the PCoIP protocol is only available for Windows bundles.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.31.1 (2023-10-06)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.31.0 (2023-10-05)

* **Feature**: This release introduces Manage applications. This feature allows users to manage their WorkSpaces applications by associating or disassociating their WorkSpaces with applications. The DescribeWorkspaces API will now additionally return OperatingSystemName in its responses.

# v1.30.0 (2023-09-08)

* **Feature**: A new field "ErrorDetails" will be added to the output of "DescribeWorkspaceImages" API call. This field provides in-depth details about the error occurred during image import process. These details include the possible causes of the errors and troubleshooting information.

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

# v1.28.18 (2023-07-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.28.17 (2023-07-21)

* **Documentation**: Fixed VolumeEncryptionKey descriptions

# v1.28.16 (2023-07-13)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.28.15 (2023-06-15)

* No change notes available for this release.

# v1.28.14 (2023-06-13)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.28.13 (2023-06-05)

* No change notes available for this release.

# v1.28.12 (2023-05-04)

* No change notes available for this release.

# v1.28.11 (2023-04-28)

* **Documentation**: Added Windows 11 to support Microsoft_Office_2019

# v1.28.10 (2023-04-24)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.28.9 (2023-04-10)

* No change notes available for this release.

# v1.28.8 (2023-04-07)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.28.7 (2023-03-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.28.6 (2023-03-10)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.28.5 (2023-02-22)

* **Bug Fix**: Prevent nil pointer dereference when retrieving error codes.

# v1.28.4 (2023-02-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.28.3 (2023-02-15)

* **Announcement**: When receiving an error response in restJson-based services, an incorrect error type may have been returned based on the content of the response. This has been fixed via PR #2012 tracked in issue #1910.
* **Bug Fix**: Correct error type parsing for restJson services.

# v1.28.2 (2023-02-09)

* **Documentation**: Removed Windows Server 2016 BYOL and made changes based on IAM campaign.

# v1.28.1 (2023-02-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.28.0 (2023-01-05)

* **Feature**: Add `ErrorCodeOverride` field to all error structs (aws/smithy-go#401).

# v1.27.2 (2022-12-15)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.27.1 (2022-12-02)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.27.0 (2022-11-17)

* **Feature**: The release introduces CreateStandbyWorkspaces, an API that allows you to create standby WorkSpaces associated with a primary WorkSpace in another Region. DescribeWorkspaces now includes related WorkSpaces properties. DescribeWorkspaceBundles and CreateWorkspaceBundle now return more bundle details.

# v1.26.0 (2022-11-15)

* **Feature**: This release introduces ModifyCertificateBasedAuthProperties, a new API that allows control of certificate-based auth properties associated with a WorkSpaces directory. The DescribeWorkspaceDirectories API will now additionally return certificate-based auth properties in its responses.

# v1.25.0 (2022-11-07)

* **Feature**: This release adds protocols attribute to workspaces properties data type. This enables customers to migrate workspaces from PC over IP (PCoIP) to WorkSpaces Streaming Protocol (WSP) using create and modify workspaces public APIs.

# v1.24.0 (2022-10-25)

* **Feature**: This release adds new enums for supporting Workspaces Core features, including creating Manual running mode workspaces, importing regular Workspaces Core images and importing g4dn Workspaces Core images.

# v1.23.2 (2022-10-24)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.23.1 (2022-10-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.23.0 (2022-09-29)

* **Feature**: This release includes diagnostic log uploading feature. If it is enabled, the log files of WorkSpaces Windows client will be sent to Amazon WorkSpaces automatically for troubleshooting. You can use modifyClientProperty api to enable/disable this feature.

# v1.22.9 (2022-09-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.22.8 (2022-09-15)

* No change notes available for this release.

# v1.22.7 (2022-09-14)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.22.6 (2022-09-02)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.22.5 (2022-08-31)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.22.4 (2022-08-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.22.3 (2022-08-11)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.22.2 (2022-08-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.22.1 (2022-08-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.22.0 (2022-08-01)

* **Feature**: This release introduces ModifySamlProperties, a new API that allows control of SAML properties associated with a WorkSpaces directory. The DescribeWorkspaceDirectories API will now additionally return SAML properties in its responses.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.21.0 (2022-07-27)

* **Feature**: Added CreateWorkspaceImage API to create a new WorkSpace image from an existing WorkSpace.

# v1.20.0 (2022-07-19)

* **Feature**: Increased the character limit of the login message from 850 to 2000 characters.

# v1.19.2 (2022-07-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.19.1 (2022-06-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.19.0 (2022-06-15)

* **Feature**: Added new field "reason" to OperationNotSupportedException. Receiving this exception in the DeregisterWorkspaceDirectory API will now return a reason giving more context on the failure.

# v1.18.4 (2022-06-10)

* No change notes available for this release.

# v1.18.3 (2022-06-07)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.2 (2022-05-17)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.1 (2022-04-25)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.0 (2022-04-11)

* **Feature**: Added API support that allows customers to create GPU-enabled WorkSpaces using EC2 G4dn instances.

# v1.17.0 (2022-03-31)

* **Feature**: Added APIs that allow you to customize the logo, login message, and help links in the WorkSpaces client login page. To learn more, visit https://docs.aws.amazon.com/workspaces/latest/adminguide/customize-branding.html

# v1.16.3 (2022-03-30)

* **Dependency Update**: Updated to the latest SDK module versions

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

* **Feature**: Updated API models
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

# v1.11.0 (2021-11-30)

* **Feature**: API client updated

# v1.10.1 (2021-11-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.0 (2021-11-12)

* **Feature**: Service clients now support custom endpoints that have an initial URI path defined.

# v1.9.0 (2021-11-06)

* **Feature**: The SDK now supports configuration of FIPS and DualStack endpoints using environment variables, shared configuration, or programmatically.
* **Feature**: Updated `github.com/aws/smithy-go` to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.8.0 (2021-10-21)

* **Feature**: Updated  to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.7.1 (2021-10-11)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.7.0 (2021-09-30)

* **Feature**: API client updated

# v1.6.1 (2021-09-17)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.0 (2021-08-27)

* **Feature**: Updated `github.com/aws/smithy-go` to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.5.3 (2021-08-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.5.2 (2021-08-04)

* **Dependency Update**: Updated `github.com/aws/smithy-go` to latest version.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.5.1 (2021-07-15)

* **Dependency Update**: Updated `github.com/aws/smithy-go` to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.5.0 (2021-06-25)

* **Feature**: Updated `github.com/aws/smithy-go` to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.4.0 (2021-05-25)

* **Feature**: API client updated

# v1.3.1 (2021-05-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.3.0 (2021-05-14)

* **Feature**: Constant has been added to modules to enable runtime version inspection for reporting.
* **Dependency Update**: Updated to the latest SDK module versions

