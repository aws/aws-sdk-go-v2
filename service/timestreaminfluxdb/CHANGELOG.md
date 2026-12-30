# v1.35.6 (2026-12-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.35.5 (2026-12-29)

* **Dependency Update**: Update to smithy-go v1.33.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.35.4 (2026-12-28)

* **Dependency Update**: Update to smithy-go v1.33.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.35.3 (2026-12-22)

* **Dependency Update**: Update to smithy-go v1.32.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.35.2 (2026-12-17)

* **Dependency Update**: Bump minimum Go version to 1.25.
* **Dependency Update**: Update to smithy-go v1.31.2.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.35.1 (2026-12-15)

* **Dependency Update**: Update to smithy-go v1.31.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.35.0 (2026-12-14)

* **Feature**: Add new cred caching refresh/invalidate behavior for in scope credential providers
* **Dependency Update**: Update to smithy-go v1.30.0.
* **Dependency Update**: Update to smithy-go v1.30.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.34.0 (2026-12-09)

* **Feature**: Build the legacy endpoint partition tables and region regular expressions lazily on first use instead of at package initialization, which reduces startup allocations and binary size.
* **Feature**: Reduce the size of generated schema code. This does not change client behavior or the exported API.

# v1.33.8 (2026-12-08)

* **Dependency Update**: Update to smithy-go v1.29.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.33.7 (2026-12-01)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.33.6 (2026-11-27)

* **Dependency Update**: Update smithy-go to v1.28.11
* **Dependency Update**: Updated to the latest SDK module versions

# v1.33.5 (2026-11-25)

* **Dependency Update**: Update to smithy-go v1.28.10.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.33.4 (2026-11-10)

* **Dependency Update**: Update to smithy-go v1.28.9.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.33.3 (2026-11-06)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.33.2 (2026-11-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.33.1 (2026-11-04)

* **Dependency Update**: Update to smithy-go v1.28.8.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.33.0 (2026-10-30)

* **Feature**: Add DeploymentConfiguration field to CreateDbCluster and UpdateDbCluster APIs to support creation of heterogenous InfluxDB v3 Enterprise clusters.
* **Bug Fix**: Fix malformed JSON when serializing nil lists or maps in union members, map values, and list elements.

# v1.32.1 (2026-10-27)

* **Dependency Update**: Update to smithy-go v1.28.7.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.32.0 (2026-10-22)

* **Feature**: Enable schema-based (de)serialization for this service.
* **Bug Fix**: Update smithy-go to v1.28.6
* **Dependency Update**: Updated to the latest SDK module versions

# v1.31.0 (2026-10-20)

* **Feature**: Enable schema-based (de)serialization for this service.

# v1.30.0 (2026-10-19)

* **Feature**: Adds four new parameters to the InfluxDBv3Enterprise parameter group for Amazon Timestream for InfluxDB. The new parameters are upgradePachaTree, walBufferSize, snapshotSize, and snapshotDuration.

# v1.29.4 (2026-10-09.2)

* **Dependency Update**: Update to smithy-go v1.28.5.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.29.3 (2026-10-08)

* **Dependency Update**: Update to smithy-go v1.28.4.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.29.2 (2026-10-06)

* No change notes available for this release.

# v1.29.1 (2026-09-24)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.29.0 (2026-09-09)

* **Feature**: Stop registering the `retry.MetricsHeader` middleware in generated clients. The `Amz-Sdk-Request` header is now set by the retry middleware itself.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.28.0 (2026-09-04)

* **Feature**: Stop registering the `spanRetryLoop` middleware in generated clients. The retry loop's tracing span is now opened by the retry middleware itself.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.27.0 (2026-08-31.2)

* **Feature**: Stop registering the `SetCredentialSourceMiddleware` middleware in generated clients. Credential source user agent features are now set when the client's middleware stack is constructed.

# v1.26.1 (2026-08-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.26.0 (2026-08-27)

* **Feature**: Support connection read timeouts in the SDK. This is currently available on an opt-in basis by setting env `AWS_ENABLE_DEFAULT_SOCKET_TIMEOUT_2026=true`.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.0 (2026-08-26)

* **Feature**: Stop registering the `ComputeContentLength` middleware in generated clients. `Content-Length` is now set when the request body is set via `SetStream`.
* **Dependency Update**: Update to smithy-go v1.28.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.24.1 (2026-08-25)

* **Dependency Update**: Update to smithy-go v1.27.10.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.24.0 (2026-08-24)

* **Feature**: Service-managed parameter groups now only apply optimized defaults to DB Clusters automatically. New field effectiveDbParameterGroupIdentifier surfaces the parameter group actually applied.

# v1.23.4 (2026-08-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.23.3 (2026-08-14)

* **Dependency Update**: Update to smithy-go v1.27.8.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.23.2 (2026-08-10)

* **Dependency Update**: Update to smithy-go v1.27.7.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.23.1 (2026-08-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.23.0 (2026-08-03)

* **Feature**: This release adds support for customer-managed backup restore, and encryption of new DbInstances and DbClusters using customer-managed KMS keys.

# v1.22.3 (2026-07-31.2)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.27.6 to fix various serde issues in HTTP binding services.

# v1.22.2 (2026-07-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.22.1 (2026-07-28)

* **Dependency Update**: Update to smithy-go v1.27.5.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.22.0 (2026-07-21)

* **Feature**: Add an option to clients to disable clock skew
* **Feature**: This release adds support for custom plugins in Amazon Timestream for InfluxDB. InfluxDB 3 Core and Enterprise DB parameter groups now accept a plugin repository URL and optional AWS Secrets Manager secret ARN, so the Processing Engine loads your Python plugins from a public or private repository.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.21.1 (2026-07-13)

* No change notes available for this release.

# v1.21.0 (2026-07-06)

* **Feature**: Add request serialization snapshot tests.

# v1.20.8 (2026-07-01)

* **Bug Fix**: Bump smithy-go to 1.27.3, fix JSON encorder for document.Number, endpoint host label format validation and CBOR union serialization on new serde
* **Dependency Update**: Updated to the latest SDK module versions

# v1.20.7 (2026-06-29)

* No change notes available for this release.

# v1.20.6 (2026-06-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.20.5 (2026-06-05.2)

* **Bug Fix**: Undo the initial wave of schema-serde releases due to several customer-reported regressions.

# v1.20.4 (2026-06-04)

* **Dependency Update**: Update to smithy-go v1.27.1 to fix several union-related deserialization bugs in schema-serde-enabled services.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.20.3 (2026-06-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.20.2 (2026-06-02)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.20.1 (2026-05-29)

* **Dependency Update**: Update to smithy-go v1.26.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.20.0 (2026-05-28)

* **Feature**: Adding new BDD representation of endpoint ruleset
* **Dependency Update**: Updated to the latest SDK module versions

# v1.19.2 (2026-04-29)

* **Dependency Update**: Update to smithy-go v1.25.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.19.1 (2026-04-17)

* **Dependency Update**: Bump smithy-go to 1.25.0 to support endpointBdd trait
* **Dependency Update**: Updated to the latest SDK module versions

# v1.19.0 (2026-03-26)

* **Feature**: Timestream for InfluxDB adds support for customer defined maintenance windows. This allows customers to define maintenance schedule during resource creation and updates
* **Bug Fix**: Fix a bug where a recorded clock skew could persist on the client even if the client and server clock ended up realigning.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.4 (2026-03-13)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.3 (2026-03-03)

* **Dependency Update**: Bump minimum Go version to 1.24
* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.2 (2026-02-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.1 (2026-01-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.0 (2025-12-16)

* **Feature**: This release adds support for rebooting InfluxDB DbInstances and DbClusters

# v1.17.10 (2025-12-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.17.9 (2025-12-02)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.24.0. Notably this version of the library reduces the allocation footprint of the middleware system. We observe a ~10% reduction in allocations per SDK call with this change.

# v1.17.8 (2025-11-25)

* **Bug Fix**: Add error check for endpoint param binding during auth scheme resolution to fix panic reported in #3234

# v1.17.7 (2025-11-19.2)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.17.6 (2025-11-12)

* **Bug Fix**: Further reduce allocation overhead when the metrics system isn't in-use.
* **Bug Fix**: Reduce allocation overhead when the client doesn't have any HTTP interceptors configured.
* **Bug Fix**: Remove blank trace spans towards the beginning of the request that added no additional information. This conveys a slight reduction in overall allocations.

# v1.17.5 (2025-11-11)

* **Bug Fix**: Return validation error if input region is not a valid host label.

# v1.17.4 (2025-11-04)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.23.2 which should convey some passive reduction of overall allocations, especially when not using the metrics system.

# v1.17.3 (2025-10-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.17.2 (2025-10-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.17.1 (2025-10-16)

* **Dependency Update**: Bump minimum Go version to 1.23.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.17.0 (2025-10-15)

* **Feature**: This release adds support for creating and managing InfluxDB 3 Core and Enterprise DbClusters.

# v1.16.6 (2025-09-26)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.16.5 (2025-09-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.16.4 (2025-09-10)

* No change notes available for this release.

# v1.16.3 (2025-09-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.16.2 (2025-08-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.16.1 (2025-08-27)

* **Dependency Update**: Update to smithy-go v1.23.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.16.0 (2025-08-25)

* **Feature**: Add MAINTENANCE status for DbInstance and DbCluster

# v1.15.0 (2025-08-21)

* **Feature**: Remove incorrect endpoint tests
* **Dependency Update**: Updated to the latest SDK module versions

# v1.14.1 (2025-08-20)

* **Bug Fix**: Remove unused deserialization code.

# v1.14.0 (2025-08-11)

* **Feature**: Add support for configuring per-service Options via callback on global config.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.13.0 (2025-08-04)

* **Feature**: Support configurable auth scheme preferences in service clients via AWS_AUTH_SCHEME_PREFERENCE in the environment, auth_scheme_preference in the config file, and through in-code settings on LoadDefaultConfig and client constructor methods.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.12.1 (2025-07-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.12.0 (2025-07-28)

* **Feature**: Add support for HTTP interceptors.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.11.0 (2025-07-21)

* **Feature**: Timestream for InfluxDB adds support for db.influx.24xlarge instance type. This enhancement enables higher compute capacity for demanding workloads through CreateDbInstance, CreateDbCluster, UpdateDbInstance, and UpdateDbCluster APIs.

# v1.10.6 (2025-07-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.5 (2025-06-17)

* **Dependency Update**: Update to smithy-go v1.22.4.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.4 (2025-06-10)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.3 (2025-04-03)

* No change notes available for this release.

# v1.10.2 (2025-03-10)

* **Documentation**: This release updates the default value of pprof-disabled from false to true.

# v1.10.1 (2025-03-04.2)

* **Bug Fix**: Add assurance test for operation order.

# v1.10.0 (2025-02-27)

* **Feature**: Track credential providers via User-Agent Feature ids
* **Dependency Update**: Updated to the latest SDK module versions

# v1.9.1 (2025-02-18)

* **Bug Fix**: Bump go version to 1.22
* **Dependency Update**: Updated to the latest SDK module versions

# v1.9.0 (2025-02-17)

* **Feature**: This release introduces APIs to manage DbClusters and adds support for read replicas

# v1.8.3 (2025-02-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.8.2 (2025-01-31)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.8.1 (2025-01-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.8.0 (2025-01-28)

* **Feature**: Adds 'allocatedStorage' parameter to UpdateDbInstance API that allows increasing the database instance storage size and 'dbStorageType' parameter to UpdateDbInstance API that allows changing the storage type of the database instance

# v1.7.5 (2025-01-24)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.22.2.

# v1.7.4 (2025-01-17)

* **Bug Fix**: Fix bug where credentials weren't refreshed during retry loop.

# v1.7.3 (2025-01-15)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.7.2 (2025-01-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.7.1 (2024-12-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.7.0 (2024-12-11)

* **Feature**: Adds networkType parameter to CreateDbInstance API which allows IPv6 support to the InfluxDB endpoint

# v1.6.7 (2024-12-02)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.6 (2024-11-18)

* **Dependency Update**: Update to smithy-go v1.22.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.5 (2024-11-07)

* **Bug Fix**: Adds case-insensitive handling of error message fields in service responses

# v1.6.4 (2024-11-06)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.3 (2024-10-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.2 (2024-10-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.1 (2024-10-07)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.0 (2024-10-04)

* **Feature**: Add support for HTTP client metrics.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.5.1 (2024-10-03)

* No change notes available for this release.

# v1.5.0 (2024-09-30)

* **Feature**: Timestream for InfluxDB now supports port configuration and additional customer-modifiable InfluxDB v2 parameters. This release adds Port to the CreateDbInstance and UpdateDbInstance API, and additional InfluxDB v2 parameters to the CreateDbParameterGroup API.

# v1.4.3 (2024-09-27)

* No change notes available for this release.

# v1.4.2 (2024-09-25)

* No change notes available for this release.

# v1.4.1 (2024-09-23)

* No change notes available for this release.

# v1.4.0 (2024-09-20)

* **Feature**: Add tracing and metrics support to service clients.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.3.2 (2024-09-17)

* **Bug Fix**: **BREAKFIX**: Only generate AccountIDEndpointMode config for services that use it. This is a compiler break, but removes no actual functionality, as no services currently use the account ID in endpoint resolution.

# v1.3.1 (2024-09-04)

* No change notes available for this release.

# v1.3.0 (2024-09-03)

* **Feature**: Timestream for InfluxDB now supports compute scaling and deployment type conversion. This release adds the DbInstanceType and DeploymentType parameters to the UpdateDbInstance API.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.2.4 (2024-08-15)

* **Dependency Update**: Bump minimum Go version to 1.21.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.2.3 (2024-07-10.2)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.2.2 (2024-07-10)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.2.1 (2024-06-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.2.0 (2024-06-26)

* **Feature**: Support list-of-string endpoint parameter.

# v1.1.1 (2024-06-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.1.0 (2024-06-18)

* **Feature**: Track usage of various AWS SDK features in user-agent string.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.9 (2024-06-17)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.8 (2024-06-07)

* **Bug Fix**: Add clock skew correction on all service clients
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.7 (2024-06-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.6 (2024-05-23)

* No change notes available for this release.

# v1.0.5 (2024-05-16)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.4 (2024-05-15)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.3 (2024-05-08)

* **Bug Fix**: GoDoc improvement

# v1.0.2 (2024-03-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.1 (2024-03-18)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0 (2024-03-14)

* **Release**: New AWS service client module
* **Feature**: This is the initial SDK release for Amazon Timestream for InfluxDB. Amazon Timestream for InfluxDB is a new time-series database engine that makes it easy for application developers and DevOps teams to run InfluxDB databases on AWS for near real-time time-series applications using open source APIs.

