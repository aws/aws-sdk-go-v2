# v1.29.1 (2026-12-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.29.0 (2026-12-29)

* **Feature**: Adds support for major version upgrades in Amazon Aurora DSQL with UpdateCluster
* **Dependency Update**: Update to smithy-go v1.33.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.28.1 (2026-12-28)

* **Dependency Update**: Update to smithy-go v1.33.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.28.0 (2026-12-22)

* **Feature**: Adds support for ephemeral clusters and early-access features in Amazon Aurora DSQL, including creating a cluster on a preview major version. Adds ephemeral, earlyAccess, and versions to CreateCluster requests and to CreateCluster and GetCluster responses.
* **Dependency Update**: Update to smithy-go v1.32.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.27.0 (2026-12-17)

* **Feature**: Added support for Amazon Aurora DSQL multi-Region clusters across three Regions, with no witness Region. Adds the multiRegionEnabled parameter to multiRegionProperties in CreateCluster and UpdateCluster.
* **Dependency Update**: Bump minimum Go version to 1.25.
* **Dependency Update**: Update to smithy-go v1.31.2.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.26.1 (2026-12-15)

* **Dependency Update**: Update to smithy-go v1.31.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.26.0 (2026-12-14)

* **Feature**: Add new cred caching refresh/invalidate behavior for in scope credential providers
* **Documentation**: Update the documentation of the point-in-time recover feature.
* **Dependency Update**: Update to smithy-go v1.30.0.
* **Dependency Update**: Update to smithy-go v1.30.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.0 (2026-12-10)

* **Feature**: Adds support for point-in-time recovery (PITR) in Amazon Aurora DSQL. Create a new cluster from an existing or deleted cluster at a chosen point in time within the configured retention window of 1-35 days.

# v1.24.0 (2026-12-09)

* **Feature**: Build the legacy endpoint partition tables and region regular expressions lazily on first use instead of at package initialization, which reduces startup allocations and binary size.
* **Feature**: Reduce the size of generated schema code. This does not change client behavior or the exported API.

# v1.23.4 (2026-12-08)

* **Dependency Update**: Update to smithy-go v1.29.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.23.3 (2026-12-01)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.23.2 (2026-11-27)

* **Dependency Update**: Update smithy-go to v1.28.11
* **Dependency Update**: Updated to the latest SDK module versions

# v1.23.1 (2026-11-25)

* **Dependency Update**: Update to smithy-go v1.28.10.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.23.0 (2026-11-16)

* **Feature**: Added support for Amazon Aurora DSQL advanced monitoring metric groups, which publish detailed database metrics and logs to Amazon CloudWatch Database Insights. Adds the metricGroups parameter to CreateCluster, UpdateCluster, and GetCluster.

# v1.22.12 (2026-11-10)

* **Dependency Update**: Update to smithy-go v1.28.9.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.22.11 (2026-11-06)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.22.10 (2026-11-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.22.9 (2026-11-04)

* **Dependency Update**: Update to smithy-go v1.28.8.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.22.8 (2026-10-30)

* **Bug Fix**: Fix malformed JSON when serializing nil lists or maps in union members, map values, and list elements.

# v1.22.7 (2026-10-27)

* **Dependency Update**: Update to smithy-go v1.28.7.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.22.6 (2026-10-22)

* **Bug Fix**: Update smithy-go to v1.28.6
* **Dependency Update**: Updated to the latest SDK module versions

# v1.22.5 (2026-10-19)

* **Bug Fix**: Allow lists with null values to deserialize into its zero value instead of failing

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

# v1.19.0 (2026-08-31)

* **Feature**: Enable schema-based (de)serialization for this service.

# v1.18.1 (2026-08-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.0 (2026-08-27)

* **Feature**: Support connection read timeouts in the SDK. This is currently available on an opt-in basis by setting env `AWS_ENABLE_DEFAULT_SOCKET_TIMEOUT_2026=true`.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.17.0 (2026-08-26)

* **Feature**: Stop registering the `ComputeContentLength` middleware in generated clients. `Content-Length` is now set when the request body is set via `SetStream`.
* **Dependency Update**: Update to smithy-go v1.28.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.16.9 (2026-08-25)

* **Dependency Update**: Update to smithy-go v1.27.10.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.16.8 (2026-08-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.16.7 (2026-08-14)

* **Dependency Update**: Update to smithy-go v1.27.8.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.16.6 (2026-08-10)

* **Dependency Update**: Update to smithy-go v1.27.7.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.16.5 (2026-08-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.16.4 (2026-08-04)

* **Documentation**: UpdateCluster now checks the RemovePeerCluster permission on the specific cluster being removed, not a wildcard and docs now clarify how to set kmsEncryptionKey so the cluster uses the AWS-owned key.

# v1.16.3 (2026-07-31.2)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.27.6 to fix various serde issues in HTTP binding services.

# v1.16.2 (2026-07-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.16.1 (2026-07-28)

* **Dependency Update**: Update to smithy-go v1.27.5.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.16.0 (2026-07-21)

* **Feature**: Add an option to clients to disable clock skew
* **Dependency Update**: Updated to the latest SDK module versions

# v1.15.1 (2026-07-13)

* No change notes available for this release.

# v1.15.0 (2026-07-06)

* **Feature**: Add request serialization snapshot tests.

# v1.14.8 (2026-07-01)

* **Bug Fix**: Bump smithy-go to 1.27.3, fix JSON encorder for document.Number, endpoint host label format validation and CBOR union serialization on new serde
* **Dependency Update**: Updated to the latest SDK module versions

# v1.14.7 (2026-06-29)

* No change notes available for this release.

# v1.14.6 (2026-06-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.14.5 (2026-06-04)

* **Dependency Update**: Update to smithy-go v1.27.1 to fix several union-related deserialization bugs in schema-serde-enabled services.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.14.4 (2026-06-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.14.3 (2026-06-02)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.14.2 (2026-05-29)

* **Dependency Update**: Update to smithy-go v1.26.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.14.1 (2026-05-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.14.0 (2026-05-22)

* **Feature**: Adding new BDD representation of endpoint ruleset

# v1.13.0 (2026-05-13)

* **Feature**: Added support for Amazon Aurora DSQL change data capture (CDC) streams that deliver row-level database changes to Amazon Kinesis in JSON format. Includes CreateStream, GetStream, ListStreams, and DeleteStream operations.

# v1.12.10 (2026-04-29)

* **Dependency Update**: Update to smithy-go v1.25.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.12.9 (2026-04-17)

* **Dependency Update**: Bump smithy-go to 1.25.0 to support endpointBdd trait
* **Dependency Update**: Updated to the latest SDK module versions

# v1.12.8 (2026-03-26)

* **Bug Fix**: Fix a bug where a recorded clock skew could persist on the client even if the client and server clock ended up realigning.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.12.7 (2026-03-13)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.12.6 (2026-03-03)

* **Dependency Update**: Bump minimum Go version to 1.24
* **Dependency Update**: Updated to the latest SDK module versions

# v1.12.5 (2026-02-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.12.4 (2026-01-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.12.3 (2025-12-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.12.2 (2025-12-02)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.24.0. Notably this version of the library reduces the allocation footprint of the middleware system. We observe a ~10% reduction in allocations per SDK call with this change.

# v1.12.1 (2025-11-25)

* **Bug Fix**: Add error check for endpoint param binding during auth scheme resolution to fix panic reported in #3234

# v1.12.0 (2025-11-20)

* **Feature**: Added clusterVpcEndpoint field to GetVpcEndpointServiceName API response, returning the VPC connection endpoint for the cluster

# v1.11.3 (2025-11-19.2)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.11.2 (2025-11-12)

* **Bug Fix**: Further reduce allocation overhead when the metrics system isn't in-use.
* **Bug Fix**: Reduce allocation overhead when the client doesn't have any HTTP interceptors configured.
* **Bug Fix**: Remove blank trace spans towards the beginning of the request that added no additional information. This conveys a slight reduction in overall allocations.

# v1.11.1 (2025-11-11)

* **Bug Fix**: Return validation error if input region is not a valid host label.

# v1.11.0 (2025-11-10)

* **Feature**: Cluster endpoint added to CreateCluster and GetCluster API responses

# v1.10.2 (2025-11-04)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.23.2 which should convey some passive reduction of overall allocations, especially when not using the metrics system.

# v1.10.1 (2025-10-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.0 (2025-10-23)

* **Feature**: Add support for resource-based policies for Aurora DSQL clusters. This will enable you to implement Block Public Access (BPA) which will help restrict access to your Aurora DSQL public or VPC endpoints.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.9.9 (2025-10-16)

* **Dependency Update**: Bump minimum Go version to 1.23.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.9.8 (2025-09-26)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.9.7 (2025-09-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.9.6 (2025-09-10)

* No change notes available for this release.

# v1.9.5 (2025-09-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.9.4 (2025-08-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.9.3 (2025-08-27)

* **Dependency Update**: Update to smithy-go v1.23.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.9.2 (2025-08-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.9.1 (2025-08-20)

* **Bug Fix**: Remove unused deserialization code.

# v1.9.0 (2025-08-11)

* **Feature**: Add support for configuring per-service Options via callback on global config.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.8.0 (2025-08-08)

* **Feature**: Removed incorrect endpoint tests

# v1.7.0 (2025-08-04)

* **Feature**: Support configurable auth scheme preferences in service clients via AWS_AUTH_SCHEME_PREFERENCE in the environment, auth_scheme_preference in the config file, and through in-code settings on LoadDefaultConfig and client constructor methods.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.1 (2025-07-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.0 (2025-07-28)

* **Feature**: Add support for HTTP interceptors.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.5.3 (2025-07-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.5.2 (2025-06-17)

* **Dependency Update**: Update to smithy-go v1.22.4.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.5.1 (2025-06-10)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.5.0 (2025-05-22)

* **Feature**: Features: support for customer managed encryption keys

# v1.4.0 (2025-05-19)

* **Feature**: CreateMultiRegionCluster and DeleteMultiRegionCluster APIs removed

# v1.3.0 (2025-05-13)

* **Feature**: CreateMultiRegionClusters and DeleteMultiRegionClusters APIs marked as deprecated. Introduced new multi-Region clusters creation experience through multiRegionProperties parameter in CreateCluster API.

# v1.2.0 (2025-04-16)

* **Feature**: Added GetClusterEndpointService API. The new API allows retrieving endpoint service name specific to a cluster.

# v1.1.2 (2025-04-03)

* No change notes available for this release.

# v1.1.1 (2025-03-04.2)

* **Bug Fix**: Add assurance test for operation order.

# v1.1.0 (2025-02-27)

* **Feature**: Track credential providers via User-Agent Feature ids
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.10 (2025-02-18)

* **Bug Fix**: Bump go version to 1.22
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.9 (2025-02-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.8 (2025-01-31)

* **Dependency Update**: Switch to code-generated waiter matchers, removing the dependency on go-jmespath.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.7 (2025-01-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.6 (2025-01-24)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.22.2.

# v1.0.5 (2025-01-17)

* **Bug Fix**: Fix bug where credentials weren't refreshed during retry loop.

# v1.0.4 (2025-01-15)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.3 (2025-01-14)

* **Bug Fix**: Fix issue where waiters were not failing on unmatched errors as they should. This may have breaking behavioral changes for users in fringe cases. See [this announcement](https://github.com/aws/aws-sdk-go-v2/discussions/2954) for more information.

# v1.0.2 (2025-01-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.1 (2024-12-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0 (2024-12-03.2)

* **Release**: New AWS service client module
* **Feature**: Add new API operations for Amazon Aurora DSQL. Amazon Aurora DSQL is a serverless, distributed SQL database with virtually unlimited scale, highest availability, and zero infrastructure management.

