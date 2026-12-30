# v1.92.6 (2026-12-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.92.5 (2026-12-29)

* **Dependency Update**: Update to smithy-go v1.33.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.92.4 (2026-12-28)

* **Dependency Update**: Update to smithy-go v1.33.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.92.3 (2026-12-22)

* **Dependency Update**: Update to smithy-go v1.32.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.92.2 (2026-12-17)

* **Dependency Update**: Bump minimum Go version to 1.25.
* **Dependency Update**: Update to smithy-go v1.31.2.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.92.1 (2026-12-15)

* **Dependency Update**: Update to smithy-go v1.31.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.92.0 (2026-12-14)

* **Feature**: Add new cred caching refresh/invalidate behavior for in scope credential providers
* **Dependency Update**: Update to smithy-go v1.30.0.
* **Dependency Update**: Update to smithy-go v1.30.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.91.0 (2026-12-10)

* **Feature**: Adds APIs to create, get, list, and cancel ingestion jobs, and to create, get, list, and delete ingestion streams, for ingesting data from Amazon S3 into Amazon OpenSearch Service.

# v1.90.0 (2026-12-09)

* **Feature**: Build the legacy endpoint partition tables and region regular expressions lazily on first use instead of at package initialization, which reduces startup allocations and binary size.
* **Feature**: Reduce the size of generated schema code. This does not change client behavior or the exported API.

# v1.89.2 (2026-12-08)

* **Dependency Update**: Update to smithy-go v1.29.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.89.1 (2026-12-01)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.89.0 (2026-11-27)

* **Feature**: Catalog APIs for Optimized engine domains
* **Dependency Update**: Update smithy-go to v1.28.11
* **Dependency Update**: Updated to the latest SDK module versions

# v1.88.2 (2026-11-25)

* **Dependency Update**: Update to smithy-go v1.28.10.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.88.1 (2026-11-10)

* **Dependency Update**: Update to smithy-go v1.28.9.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.88.0 (2026-11-09)

* **Feature**: Adds cloned blue-green upgrades for Amazon OpenSearch Service domains. UpgradeDomain accepts DeploymentStrategyOptions to upgrade on a cloned cluster, the new UpdateClone API shifts search traffic, cuts over and sets retention, and DescribeDomainChangeProgress reports the upgrade details.

# v1.87.4 (2026-11-06)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.87.3 (2026-11-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.87.2 (2026-11-04)

* **Dependency Update**: Update to smithy-go v1.28.8.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.87.1 (2026-10-30)

* **Bug Fix**: Fix malformed JSON when serializing nil lists or maps in union members, map values, and list elements.

# v1.87.0 (2026-10-28)

* **Feature**: This release adds APIs to simplify setting up a replication relationship between OpenSearch clusters. The APIs include new Switchover and Failover actions for planned switchovers and unplanned failovers to ensure high availability for OpenSearch in the event of disaster in a single region.

# v1.86.2 (2026-10-27)

* **Dependency Update**: Update to smithy-go v1.28.7.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.86.1 (2026-10-22)

* **Bug Fix**: Update smithy-go to v1.28.6
* **Dependency Update**: Updated to the latest SDK module versions

# v1.86.0 (2026-10-19)

* **Feature**: Amazon OpenSearch Service adds a new TLS security policy to support FIPS policy and post-quantum cryptography
* **Bug Fix**: Allow lists with null values to deserialize into its zero value instead of failing

# v1.85.1 (2026-10-09.2)

* **Dependency Update**: Update to smithy-go v1.28.5.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.85.0 (2026-10-08)

* **Feature**: Enable schema-based (de)serialization for this service.
* **Feature**: This release adds a new EncryptionMode option (DISK or NATIVE) to EncryptionAtRestOptions for the CreateDomain and UpdateDomainConfig operations, enabling selection of engine-native index-level encryption on supported Amazon OpenSearch Service domains.
* **Dependency Update**: Update to smithy-go v1.28.4.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.84.0 (2026-10-06)

* **Feature**: Enable schema-based (de)serialization for this service.

# v1.83.0 (2026-09-29)

* **Feature**: Amazon OpenSearch Service now supports advisory pre-validations for domain config changes. Non-critical checks now surface as warnings you can acknowledge (via the new AcceptedWarnings parameter) and proceed, instead of hard-blocking. Severity is reported in change-progress and dry-run results.
* **Feature**: Enable schema-based (de)serialization for this service.

# v1.82.0 (2026-09-24)

* **Feature**: Enable schema-based (de)serialization for this service.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.81.0 (2026-09-21)

* **Feature**: Enable schema-based (de)serialization for this service.

# v1.80.0 (2026-09-09)

* **Feature**: Stop registering the `retry.MetricsHeader` middleware in generated clients. The `Amz-Sdk-Request` header is now set by the retry middleware itself.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.79.0 (2026-09-04)

* **Feature**: Stop registering the `spanRetryLoop` middleware in generated clients. The retry loop's tracing span is now opened by the retry middleware itself.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.78.0 (2026-08-31.2)

* **Feature**: Stop registering the `SetCredentialSourceMiddleware` middleware in generated clients. Credential source user agent features are now set when the client's middleware stack is constructed.

# v1.77.1 (2026-08-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.77.0 (2026-08-27)

* **Feature**: Support connection read timeouts in the SDK. This is currently available on an opt-in basis by setting env `AWS_ENABLE_DEFAULT_SOCKET_TIMEOUT_2026=true`.
* **Documentation**: Updating SDK and CLI documentation for AttachDataSource API.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.76.0 (2026-08-26)

* **Feature**: Stop registering the `ComputeContentLength` middleware in generated clients. `Content-Length` is now set when the request body is set via `SetStream`.
* **Dependency Update**: Update to smithy-go v1.28.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.75.8 (2026-08-25)

* **Dependency Update**: Update to smithy-go v1.27.10.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.75.7 (2026-08-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.75.6 (2026-08-14)

* **Dependency Update**: Update to smithy-go v1.27.8.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.75.5 (2026-08-10)

* **Dependency Update**: Update to smithy-go v1.27.7.
* **Dependency Update**: Updated to the latest SDK module versions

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
* **Dependency Update**: Updated to the latest SDK module versions

# v1.74.1 (2026-07-13)

* No change notes available for this release.

# v1.74.0 (2026-07-06)

* **Feature**: Add request serialization snapshot tests.
* **Feature**: This release introduces Saved Object Migration APIs, enabling users to migrate dashboards, visualizations, index patterns, and other saved objects from a data source into an Amazon OpenSearch Service application workspace with configurable export filters and conflict resolution strategies.

# v1.73.0 (2026-07-01)

* **Feature**: To create a Mustang domain via the AWS CLI, you must pass EngineMode OPTIMIZED (along with UseCase OBSERVABILITY or MIXED)  without it, the domain defaults to a regular (GENERAL) domain. Also this release includes Insights Feedback API which user can use to provide feedback for Insight API.
* **Bug Fix**: Bump smithy-go to 1.27.3, fix JSON encorder for document.Number, endpoint host label format validation and CBOR union serialization on new serde
* **Dependency Update**: Updated to the latest SDK module versions

# v1.72.1 (2026-06-29)

* No change notes available for this release.

# v1.72.0 (2026-06-19)

* **Feature**: This release introduces data source attachment APIs, enabling users to attach and detach Amazon OpenSearch Service domains and Amazon OpenSearch Serverless collections to an OpenSearch application.

# v1.71.0 (2026-06-17)

* **Feature**: Adds support for configuring IAM Identity Center options on existing OpenSearch applications via the UpdateApplication API.

# v1.70.8 (2026-06-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.70.7 (2026-06-05.2)

* **Bug Fix**: Undo the initial wave of schema-serde releases due to several customer-reported regressions.

# v1.70.6 (2026-06-04.2)

* **Bug Fix**: Fixed a schema-serde bug where required, default-value input members weren't serialized.

# v1.70.5 (2026-06-04)

* **Dependency Update**: Update to smithy-go v1.27.1 to fix several union-related deserialization bugs in schema-serde-enabled services.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.70.4 (2026-06-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.70.3 (2026-06-02)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.70.2 (2026-05-29)

* **Dependency Update**: Update to smithy-go v1.26.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.70.1 (2026-05-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.70.0 (2026-05-27)

* **Feature**: OpenSearch will now support multi-segment paths in JWKS URLs.

# v1.69.0 (2026-05-13)

* **Feature**: Adds support for AutomatedSnapshotPauseOptions.

# v1.68.0 (2026-05-05)

* **Feature**: Amazon OpenSearch Service now supports VPC egress, enabling outbound traffic from your OpenSearch domain to route privately through your VPC instead of the public internet.

# v1.67.1 (2026-04-29)

* **Dependency Update**: Update to smithy-go v1.25.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.67.0 (2026-04-27)

* **Feature**: Amazon OpenSearch Service now supports JWKS URL configuration for JWT authentication

# v1.66.0 (2026-04-23)

* **Feature**: Amazon OpenSearch UI applications now support cross-Region domain association, enabling you to connect OpenSearch Dashboards in one AWS Region to OpenSearch domains in other Regions within the same partition for centralized data visualization.

# v1.65.0 (2026-04-22)

* **Feature**: Adds support for RollbackServiceSoftwareUpdate API

# v1.64.1 (2026-04-17)

* **Dependency Update**: Bump smithy-go to 1.25.0 to support endpointBdd trait
* **Dependency Update**: Updated to the latest SDK module versions

# v1.64.0 (2026-04-01)

* **Feature**: Adding Policy-Min-TLS-1-2-RFC9151-FIPS-2024-08 as TLS Policy in Supported Regions

# v1.63.0 (2026-03-31)

* **Feature**: Support RegisterCapability, GetCapability, DeregisterCapability API for AI Assistant feature management for OpenSearch UI Applications

# v1.62.0 (2026-03-30)

* **Feature**: Added Cluster Insights API's In OpenSearch Service SDK.

# v1.61.1 (2026-03-26)

* **Bug Fix**: Fix a bug where a recorded clock skew could persist on the client even if the client and server clock ended up realigning.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.61.0 (2026-03-20)

* **Feature**: Added support for Amazon Managed Service for Prometheus (AMP) as a connected data source in OpenSearch UI. Now users can analyze Prometheus metrics in OpenSearch UI without data copy.

# v1.60.1 (2026-03-13)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.60.0 (2026-03-09)

* **Feature**: This change enables cross-account and cross-region access for DataSources. Customers can now define access policies on their datasources to allow other AWS accounts to access and query their data.

# v1.59.0 (2026-03-04)

* **Feature**: Adding support for DeploymentStrategyOptions

# v1.58.1 (2026-03-03)

* **Dependency Update**: Bump minimum Go version to 1.24
* **Dependency Update**: Updated to the latest SDK module versions

# v1.58.0 (2026-02-24)

* **Feature**: Fixed HTTP binding for DescribeDomainAutoTunes API to correctly pass request parameters as query parameters in the HTTP request.

# v1.57.2 (2026-02-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.57.1 (2026-01-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.57.0 (2025-12-18)

* **Feature**: Amazon OpenSearch Service adds support for warm nodes, enabling new multi-tier architecture.

# v1.56.0 (2025-12-10)

* **Feature**: The CreateApplication API now supports an optional kms key arn parameter to allow customers to specify a CMK for application encryption.

# v1.55.2 (2025-12-09)

* No change notes available for this release.

# v1.55.1 (2025-12-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.55.0 (2025-12-02)

* **Feature**: GPU-acceleration helps you build large-scale vector databases faster and more efficiently. You can enable this feature on new OpenSearch domains and OpenSearch Serverless collections. This feature uses GPU-acceleration to reduce the time needed to index data into vector indexes.
* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.24.0. Notably this version of the library reduces the allocation footprint of the middleware system. We observe a ~10% reduction in allocations per SDK call with this change.

# v1.54.2 (2025-11-25)

* **Bug Fix**: Add error check for endpoint param binding during auth scheme resolution to fix panic reported in #3234

# v1.54.1 (2025-11-19.2)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.54.0 (2025-11-17)

* **Feature**: This release adds index operation APIs to support Automatic Semantic Enrichment feature

# v1.53.2 (2025-11-12)

* **Bug Fix**: Further reduce allocation overhead when the metrics system isn't in-use.
* **Bug Fix**: Reduce allocation overhead when the client doesn't have any HTTP interceptors configured.
* **Bug Fix**: Remove blank trace spans towards the beginning of the request that added no additional information. This conveys a slight reduction in overall allocations.

# v1.53.1 (2025-11-11)

* **Bug Fix**: Return validation error if input region is not a valid host label.

# v1.53.0 (2025-11-07)

* **Feature**: This release introduces the Default Application feature, allowing users to set, change, or unset a preferred OpenSearch UI application on a per-region basis for a streamlined and consistent user experience.

# v1.52.10 (2025-11-04)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.23.2 which should convey some passive reduction of overall allocations, especially when not using the metrics system.

# v1.52.9 (2025-10-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.52.8 (2025-10-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.52.7 (2025-10-22)

* No change notes available for this release.

# v1.52.6 (2025-10-16)

* **Dependency Update**: Bump minimum Go version to 1.23.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.52.5 (2025-09-26)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.52.4 (2025-09-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.52.3 (2025-09-10)

* No change notes available for this release.

# v1.52.2 (2025-09-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.52.1 (2025-08-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.52.0 (2025-08-28)

* **Feature**: Remove incorrect endpoint tests

# v1.51.3 (2025-08-27)

* **Dependency Update**: Update to smithy-go v1.23.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.51.2 (2025-08-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.51.1 (2025-08-20)

* **Bug Fix**: Remove unused deserialization code.

# v1.51.0 (2025-08-11)

* **Feature**: Add support for configuring per-service Options via callback on global config.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.50.0 (2025-08-04)

* **Feature**: Support configurable auth scheme preferences in service clients via AWS_AUTH_SCHEME_PREFERENCE in the environment, auth_scheme_preference in the config file, and through in-code settings on LoadDefaultConfig and client constructor methods.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.49.0 (2025-07-31)

* **Feature**: Granular access control support for NEO-SAML with IAMFederation for AOS data source

# v1.48.1 (2025-07-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.48.0 (2025-07-28)

* **Feature**: Add support for HTTP interceptors.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.47.1 (2025-07-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.47.0 (2025-07-15)

* **Feature**: AWS Opensearch adds support for enabling s3 vector engine options. After enabling this option, customers will be able to create indices with s3 vector engine.

# v1.46.6 (2025-06-17)

* **Dependency Update**: Update to smithy-go v1.22.4.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.46.5 (2025-06-10)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.46.4 (2025-06-06)

* No change notes available for this release.

# v1.46.3 (2025-04-10)

* No change notes available for this release.

# v1.46.2 (2025-04-03)

* **Documentation**: Improve descriptions for various API commands and data types.

# v1.46.1 (2025-03-04.2)

* **Bug Fix**: Add assurance test for operation order.

# v1.46.0 (2025-02-27)

* **Feature**: Track credential providers via User-Agent Feature ids
* **Dependency Update**: Updated to the latest SDK module versions

# v1.45.12 (2025-02-18)

* **Bug Fix**: Bump go version to 1.22
* **Dependency Update**: Updated to the latest SDK module versions

# v1.45.11 (2025-02-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.45.10 (2025-02-04)

* No change notes available for this release.

# v1.45.9 (2025-01-31)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.45.8 (2025-01-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.45.7 (2025-01-24)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.22.2.

# v1.45.6 (2025-01-17)

* **Bug Fix**: Fix bug where credentials weren't refreshed during retry loop.

# v1.45.5 (2025-01-15)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.45.4 (2025-01-14)

* No change notes available for this release.

# v1.45.3 (2025-01-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.45.2 (2025-01-08)

* No change notes available for this release.

# v1.45.1 (2024-12-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.45.0 (2024-12-02)

* **Feature**: This feature introduces support for CRUDL APIs, enabling the creation and management of Connected data sources.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.44.1 (2024-11-18)

* **Dependency Update**: Update to smithy-go v1.22.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.44.0 (2024-11-11)

* **Feature**: Adds Support for new AssociatePackages and DissociatePackages API in Amazon OpenSearch Service that allows association and dissociation operations to be carried out on multiple packages at the same time.

# v1.43.2 (2024-11-07)

* **Bug Fix**: Adds case-insensitive handling of error message fields in service responses

# v1.43.1 (2024-11-06)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.43.0 (2024-10-30)

* **Feature**: This release introduces the new OpenSearch user interface (Dashboards), a new web-based application that can be associated with multiple data sources across OpenSearch managed clusters, serverless collections, and Amazon S3, so that users can gain a comprehensive insights in an unified interface.

# v1.42.0 (2024-10-28)

* **Feature**: Adds support for provisioning dedicated coordinator nodes. Coordinator nodes can be specified using the new NodeOptions parameter in ClusterConfig.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.41.2 (2024-10-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.41.1 (2024-10-07)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.41.0 (2024-10-04)

* **Feature**: Add support for HTTP client metrics.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.40.4 (2024-10-03)

* No change notes available for this release.

# v1.40.3 (2024-09-27)

* No change notes available for this release.

# v1.40.2 (2024-09-25)

* No change notes available for this release.

# v1.40.1 (2024-09-23)

* No change notes available for this release.

# v1.40.0 (2024-09-20)

* **Feature**: Add tracing and metrics support to service clients.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.39.7 (2024-09-17)

* **Bug Fix**: **BREAKFIX**: Only generate AccountIDEndpointMode config for services that use it. This is a compiler break, but removes no actual functionality, as no services currently use the account ID in endpoint resolution.

# v1.39.6 (2024-09-04)

* No change notes available for this release.

# v1.39.5 (2024-09-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.39.4 (2024-08-22)

* No change notes available for this release.

# v1.39.3 (2024-08-15)

* **Dependency Update**: Bump minimum Go version to 1.21.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.39.2 (2024-07-10.2)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.39.1 (2024-07-10)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.39.0 (2024-07-09)

* **Feature**: This release adds support for enabling or disabling Natural Language Query Processing feature for Amazon OpenSearch Service domains, and provides visibility into the current state of the setup or tear-down.

# v1.38.0 (2024-06-28)

* **Feature**: This release removes support for enabling or disabling Natural Language Query Processing feature for Amazon OpenSearch Service domains.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.37.0 (2024-06-26)

* **Feature**: Support list-of-string endpoint parameter.
* **Feature**: This release adds support for enabling or disabling Natural Language Query Processing feature for Amazon OpenSearch Service domains, and provides visibility into the current state of the setup or tear-down.

# v1.36.0 (2024-06-19)

* **Feature**: This release enables customers to use JSON Web Tokens (JWT) for authentication on their Amazon OpenSearch Service domains.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.35.0 (2024-06-18)

* **Feature**: Track usage of various AWS SDK features in user-agent string.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.34.4 (2024-06-17)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.34.3 (2024-06-07)

* **Bug Fix**: Add clock skew correction on all service clients
* **Dependency Update**: Updated to the latest SDK module versions

# v1.34.2 (2024-06-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.34.1 (2024-05-23)

* No change notes available for this release.

# v1.34.0 (2024-05-22)

* **Feature**: This release adds support for enabling or disabling a data source configured as part of Zero-ETL integration with Amazon S3, by setting its status.

# v1.33.3 (2024-05-16)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.33.2 (2024-05-15)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.33.1 (2024-05-08)

* **Bug Fix**: GoDoc improvement

# v1.33.0 (2024-04-30)

* **Feature**: This release enables customers to create Route53 A and AAAA alias record types to point custom endpoint domain to OpenSearch domain's dualstack search endpoint.

# v1.32.4 (2024-03-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.32.3 (2024-03-18)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.32.2 (2024-03-07)

* **Bug Fix**: Remove dependency on go-cmp.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.32.1 (2024-02-23)

* **Bug Fix**: Move all common, SDK-side middleware stack ops into the service client module to prevent cross-module compatibility issues in the future.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.32.0 (2024-02-22)

* **Feature**: Add middleware stack snapshot tests.

# v1.31.2 (2024-02-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.31.1 (2024-02-20)

* **Bug Fix**: When sourcing values for a service's `EndpointParameters`, the lack of a configured region (i.e. `options.Region == ""`) will now translate to a `nil` value for `EndpointParameters.Region` instead of a pointer to the empty string `""`. This will result in a much more explicit error when calling an operation instead of an obscure hostname lookup failure.

# v1.31.0 (2024-02-15)

* **Feature**: Adds additional supported instance types.

# v1.30.0 (2024-02-13)

* **Feature**: Bump minimum Go version to 1.20 per our language support policy.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.29.0 (2024-02-06)

* **Feature**: This release adds clear visibility to the customers on the changes that they make on the domain.

# v1.28.0 (2024-01-04)

* **Feature**: This release adds support for new or existing Amazon OpenSearch domains to enable TLS 1.3 or TLS 1.2 with perfect forward secrecy cipher suites for domain endpoints.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.27.1 (2023-12-20)

* No change notes available for this release.

# v1.27.0 (2023-12-14)

* **Feature**: Updating documentation for Amazon OpenSearch Service support for new zero-ETL integration with Amazon S3.

# v1.26.5 (2023-12-08)

* **Bug Fix**: Reinstate presence of default Retryer in functional options, but still respect max attempts set therein.

# v1.26.4 (2023-12-07)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.26.3 (2023-12-06)

* **Bug Fix**: Restore pre-refactor auth behavior where all operations could technically be performed anonymously.

# v1.26.2 (2023-12-01)

* **Bug Fix**: Correct wrapping of errors in authentication workflow.
* **Bug Fix**: Correctly recognize cache-wrapped instances of AnonymousCredentials at client construction.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.26.1 (2023-11-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.26.0 (2023-11-29)

* **Feature**: Expose Options() accessor on service clients.
* **Feature**: Launching Amazon OpenSearch Service support for new zero-ETL integration with Amazon S3. Customers can now manage their direct query data sources to Amazon S3 programatically
* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.5 (2023-11-28.2)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.4 (2023-11-28)

* **Bug Fix**: Respect setting RetryMaxAttempts in functional options at client construction.

# v1.25.3 (2023-11-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.2 (2023-11-15)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.1 (2023-11-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.0 (2023-11-01)

* **Feature**: Adds support for configured endpoints via environment variables and the AWS shared configuration file.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.24.0 (2023-10-31)

* **Feature**: **BREAKING CHANGE**: Bump minimum go version to 1.19 per the revised [go version support policy](https://aws.amazon.com/blogs/developer/aws-sdk-for-go-aligns-with-go-release-policy-on-supported-runtimes/).
* **Dependency Update**: Updated to the latest SDK module versions

# v1.23.0 (2023-10-26)

* **Feature**: You can specify ipv4 or dualstack IPAddressType for cluster endpoints. If you specify IPAddressType as dualstack, the new endpoint will be visible under the 'EndpointV2' parameter and will support IPv4 and IPv6 requests. Whereas, the 'Endpoint' will continue to serve IPv4 requests.

# v1.22.0 (2023-10-24)

* **Feature**: **BREAKFIX**: Correct nullability and default value representation of various input fields across a large number of services. Calling code that references one or more of the affected fields will need to update usage accordingly. See [2162](https://github.com/aws/aws-sdk-go-v2/issues/2162).

# v1.21.0 (2023-10-19)

* **Feature**: Added Cluster Administrative options for node restart, opensearch process restart and opensearch dashboard restart for Multi-AZ without standby domains

# v1.20.0 (2023-10-16)

* **Feature**: This release allows customers to list and associate optional plugin packages with compatible Amazon OpenSearch Service clusters for enhanced functionality.

# v1.19.8 (2023-10-12)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.19.7 (2023-10-06)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.19.6 (2023-09-06)

* No change notes available for this release.

# v1.19.5 (2023-08-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.19.4 (2023-08-18)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.19.3 (2023-08-17)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.19.2 (2023-08-07)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.19.1 (2023-08-01)

* No change notes available for this release.

# v1.19.0 (2023-07-31)

* **Feature**: Adds support for smithy-modeled endpoint resolution. A new rules-based endpoint resolution will be added to the SDK which will supercede and deprecate existing endpoint resolution. Specifically, EndpointResolver will be deprecated while BaseEndpoint and EndpointResolverV2 will take its place. For more information, please see the Endpoints section in our Developer Guide.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.4 (2023-07-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.3 (2023-07-13)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.2 (2023-06-15)

* No change notes available for this release.

# v1.18.1 (2023-06-13)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.0 (2023-06-12)

* **Feature**: This release adds support for SkipUnavailable connection property for cross cluster search

# v1.17.0 (2023-05-04)

* **Feature**: DescribeDomainNodes: A new API that provides configuration information for nodes part of the domain

# v1.16.0 (2023-05-03)

* **Feature**: Amazon OpenSearch Service adds the option to deploy a domain across multiple Availability Zones, with each AZ containing a complete copy of data and with nodes in one AZ acting as a standby. This option provides 99.99% availability and consistent performance in the event of infrastructure failure.

# v1.15.5 (2023-04-24)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.15.4 (2023-04-10)

* No change notes available for this release.

# v1.15.3 (2023-04-07)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.15.2 (2023-03-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.15.1 (2023-03-10)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.15.0 (2023-02-22)

* **Feature**: This release lets customers configure Off-peak window and software update related properties for a new/existing domain. It enhances the capabilities of StartServiceSoftwareUpdate API; adds 2 new APIs - ListScheduledActions & UpdateScheduledAction; and allows Auto-tune to make use of Off-peak window.
* **Bug Fix**: Prevent nil pointer dereference when retrieving error codes.

# v1.14.3 (2023-02-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.14.2 (2023-02-15)

* **Announcement**: When receiving an error response in restJson-based services, an incorrect error type may have been returned based on the content of the response. This has been fixed via PR #2012 tracked in issue #1910.
* **Bug Fix**: Correct error type parsing for restJson services.

# v1.14.1 (2023-02-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.14.0 (2023-01-31)

* **Feature**: Amazon OpenSearch Service adds the option for a VPC endpoint connection between two domains when the local domain uses OpenSearch version 1.3 or 2.3. You can now use remote reindex to copy indices from one VPC domain to another without a reverse proxy.

# v1.13.1 (2023-01-23)

* No change notes available for this release.

# v1.13.0 (2023-01-19)

* **Feature**: This release adds the enhanced dry run option, that checks for validation errors that might occur when deploying configuration changes and provides a summary of these errors, if any. The feature will also indicate whether a blue/green deployment will be required to apply a change.

# v1.12.0 (2023-01-05)

* **Feature**: Add `ErrorCodeOverride` field to all error structs (aws/smithy-go#401).

# v1.11.5 (2022-12-15)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.11.4 (2022-12-02)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.11.3 (2022-11-22)

* No change notes available for this release.

# v1.11.2 (2022-11-16)

* No change notes available for this release.

# v1.11.1 (2022-11-10)

* No change notes available for this release.

# v1.11.0 (2022-11-08)

* **Feature**: Amazon OpenSearch Service now offers managed VPC endpoints to connect to your Amazon OpenSearch Service VPC-enabled domain in a Virtual Private Cloud (VPC). This feature allows you to privately access OpenSearch Service domain without using public IPs or requiring traffic to traverse the Internet.

# v1.10.12 (2022-10-24)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.11 (2022-10-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.10 (2022-09-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.9 (2022-09-14)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.8 (2022-09-02)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.7 (2022-08-31)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.6 (2022-08-30)

* No change notes available for this release.

# v1.10.5 (2022-08-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.4 (2022-08-11)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.3 (2022-08-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.2 (2022-08-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.1 (2022-08-01)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.0 (2022-07-28)

* **Feature**: This release adds support for gp3 EBS (Elastic Block Store) storage.

# v1.9.9 (2022-07-11)

* No change notes available for this release.

# v1.9.8 (2022-07-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.9.7 (2022-06-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.9.6 (2022-06-07)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.9.5 (2022-05-17)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.9.4 (2022-04-25)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.9.3 (2022-03-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.9.2 (2022-03-24)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.9.1 (2022-03-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.9.0 (2022-03-08)

* **Feature**: Updated `github.com/aws/smithy-go` to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.8.0 (2022-02-24)

* **Feature**: API client updated
* **Feature**: Adds RetryMaxAttempts and RetryMod to API client Options. This allows the API clients' default Retryer to be configured from the shared configuration files or environment variables. Adding a new Retry mode of `Adaptive`. `Adaptive` retry mode is an experimental mode, adding client rate limiting when throttles reponses are received from an API. See [retry.AdaptiveMode](https://pkg.go.dev/github.com/aws/aws-sdk-go-v2/aws/retry#AdaptiveMode) for more details, and configuration options.
* **Feature**: Updated `github.com/aws/smithy-go` to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.7.0 (2022-01-14)

* **Feature**: Updated API models
* **Feature**: Updated `github.com/aws/smithy-go` to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.0 (2022-01-07)

* **Feature**: Updated `github.com/aws/smithy-go` to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.5.0 (2021-12-21)

* **Feature**: API Paginators now support specifying the initial starting token, and support stopping on empty string tokens.
* **Feature**: Updated to latest service endpoints

# v1.4.1 (2021-12-02)

* **Bug Fix**: Fixes a bug that prevented aws.EndpointResolverWithOptions from being used by the service client. ([#1514](https://github.com/aws/aws-sdk-go-v2/pull/1514))
* **Dependency Update**: Updated to the latest SDK module versions

# v1.4.0 (2021-11-30)

* **Feature**: API client updated

# v1.3.1 (2021-11-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.3.0 (2021-11-06)

* **Feature**: The SDK now supports configuration of FIPS and DualStack endpoints using environment variables, shared configuration, or programmatically.
* **Feature**: Updated `github.com/aws/smithy-go` to latest version
* **Feature**: Updated service to latest API model.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.2.0 (2021-10-21)

* **Feature**: Updated  to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.1.1 (2021-10-11)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.1.0 (2021-09-24)

* **Feature**: API client updated

# v1.0.1 (2021-09-17)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0 (2021-09-10)

* **Release**: New AWS service client module
* **Feature**: API client updated

