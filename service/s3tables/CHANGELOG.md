# v1.31.6 (2026-12-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.31.5 (2026-12-29)

* **Dependency Update**: Update to smithy-go v1.33.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.31.4 (2026-12-28)

* **Dependency Update**: Update to smithy-go v1.33.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.31.3 (2026-12-22)

* **Dependency Update**: Update to smithy-go v1.32.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.31.2 (2026-12-17)

* **Dependency Update**: Bump minimum Go version to 1.25.
* **Dependency Update**: Update to smithy-go v1.31.2.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.31.1 (2026-12-15)

* **Dependency Update**: Update to smithy-go v1.31.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.31.0 (2026-12-14)

* **Feature**: Add new cred caching refresh/invalidate behavior for in scope credential providers
* **Dependency Update**: Update to smithy-go v1.30.0.
* **Dependency Update**: Update to smithy-go v1.30.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.30.0 (2026-12-09)

* **Feature**: Build the legacy endpoint partition tables and region regular expressions lazily on first use instead of at package initialization, which reduces startup allocations and binary size.
* **Feature**: Reduce the size of generated schema code. This does not change client behavior or the exported API.

# v1.29.0 (2026-12-08)

* **Feature**: Adds support for Amazon CloudWatch metrics for S3 Tables replication. PutTableBucketReplication and PutTableReplication now support a metrics configuration for each replication destination, and GetTableBucketReplication and GetTableReplication return it.
* **Dependency Update**: Update to smithy-go v1.29.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.28.1 (2026-12-01)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.28.0 (2026-11-29)

* **Feature**: Adds support for S3 Tables metrics in S3 Storage Lens and adds support for direct streaming ingestion with PutRows

# v1.27.2 (2026-11-27)

* **Dependency Update**: Update smithy-go to v1.28.11
* **Dependency Update**: Updated to the latest SDK module versions

# v1.27.1 (2026-11-25)

* **Dependency Update**: Update to smithy-go v1.28.10.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.27.0 (2026-11-19)

* **Feature**: Adds support for disassociating replica tables in S3 Tables replication with the new DisassociateTableReplication API, which promotes a read-only replica table to a standalone table.

# v1.26.0 (2026-11-10)

* **Feature**: Adds support for server access logging for Amazon S3 table buckets with the new PutTableBucketLogging and GetTableBucketLogging APIs.
* **Dependency Update**: Update to smithy-go v1.28.9.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.2 (2026-11-06)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.1 (2026-11-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.0 (2026-11-04)

* **Feature**: Amazon S3 Tables now supports migrating AWS Glue Data Catalog tables into S3 Table buckets. This release adds the StartTableMigration, SyncTableMigration, UpdateTableMigration, CompleteTableMigration, GetTableMigration, and ListTableMigrations APIs.
* **Dependency Update**: Update to smithy-go v1.28.8.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.24.1 (2026-10-30)

* **Bug Fix**: Fix malformed JSON when serializing nil lists or maps in union members, map values, and list elements.

# v1.24.0 (2026-10-27)

* **Feature**: Enable schema-based (de)serialization for this service.
* **Dependency Update**: Update to smithy-go v1.28.7.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.23.5 (2026-10-22)

* **Bug Fix**: Update smithy-go to v1.28.6
* **Dependency Update**: Updated to the latest SDK module versions

# v1.23.4 (2026-10-09.2)

* **Dependency Update**: Update to smithy-go v1.28.5.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.23.3 (2026-10-08)

* **Dependency Update**: Update to smithy-go v1.28.4.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.23.2 (2026-10-06)

* No change notes available for this release.

# v1.23.1 (2026-09-24)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.23.0 (2026-09-09)

* **Feature**: Stop registering the `retry.MetricsHeader` middleware in generated clients. The `Amz-Sdk-Request` header is now set by the retry middleware itself.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.22.0 (2026-09-04)

* **Feature**: Stop registering the `spanRetryLoop` middleware in generated clients. The retry loop's tracing span is now opened by the retry middleware itself.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.21.0 (2026-08-31.2)

* **Feature**: Stop registering the `SetCredentialSourceMiddleware` middleware in generated clients. Credential source user agent features are now set when the client's middleware stack is constructed.

# v1.20.1 (2026-08-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.20.0 (2026-08-27)

* **Feature**: Support connection read timeouts in the SDK. This is currently available on an opt-in basis by setting env `AWS_ENABLE_DEFAULT_SOCKET_TIMEOUT_2026=true`.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.19.0 (2026-08-26)

* **Feature**: Stop registering the `ComputeContentLength` middleware in generated clients. `Content-Length` is now set when the request body is set via `SetStream`.
* **Dependency Update**: Update to smithy-go v1.28.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.8 (2026-08-25)

* **Dependency Update**: Update to smithy-go v1.27.10.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.7 (2026-08-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.6 (2026-08-14)

* **Dependency Update**: Update to smithy-go v1.27.8.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.5 (2026-08-10)

* **Dependency Update**: Update to smithy-go v1.27.7.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.4 (2026-08-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.3 (2026-07-31.2)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.27.6 to fix various serde issues in HTTP binding services.

# v1.18.2 (2026-07-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.1 (2026-07-28)

* **Dependency Update**: Update to smithy-go v1.27.5.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.0 (2026-07-21)

* **Feature**: Add an option to clients to disable clock skew
* **Dependency Update**: Updated to the latest SDK module versions

# v1.17.1 (2026-07-13)

* No change notes available for this release.

# v1.17.0 (2026-07-06)

* **Feature**: Add request serialization snapshot tests.

# v1.16.8 (2026-07-01)

* **Bug Fix**: Bump smithy-go to 1.27.3, fix JSON encorder for document.Number, endpoint host label format validation and CBOR union serialization on new serde
* **Dependency Update**: Updated to the latest SDK module versions

# v1.16.7 (2026-06-29)

* No change notes available for this release.

# v1.16.6 (2026-06-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.16.5 (2026-06-04)

* **Dependency Update**: Update to smithy-go v1.27.1 to fix several union-related deserialization bugs in schema-serde-enabled services.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.16.4 (2026-06-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.16.3 (2026-06-02)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.16.2 (2026-05-29)

* **Dependency Update**: Update to smithy-go v1.26.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.16.1 (2026-05-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.16.0 (2026-05-26)

* **Feature**: Adding new BDD representation of endpoint ruleset

# v1.15.2 (2026-04-29)

* **Dependency Update**: Update to smithy-go v1.25.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.15.1 (2026-04-17)

* **Dependency Update**: Bump smithy-go to 1.25.0 to support endpointBdd trait
* **Dependency Update**: Updated to the latest SDK module versions

# v1.15.0 (2026-03-31)

* **Feature**: S3 Tables now supports nested types when creating tables. Users can define complex column schemas using struct, list, and map types. These types can be composed together to model complex, hierarchical data structures within table schemas.

# v1.14.4 (2026-03-26)

* **Bug Fix**: Fix a bug where a recorded clock skew could persist on the client even if the client and server clock ended up realigning.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.14.3 (2026-03-13)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.14.2 (2026-03-03)

* **Dependency Update**: Bump minimum Go version to 1.24
* **Dependency Update**: Updated to the latest SDK module versions

# v1.14.1 (2026-02-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.14.0 (2026-02-11)

* **Feature**: S3 Tables now supports setting partition specifications and sort orders on tables. Partition specs allow users to define how data is organized using transform functions. Sort order configurations enable users to specify sort directions and null ordering preferences for optimized data layout.

# v1.13.2 (2026-01-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.13.1 (2025-12-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.13.0 (2025-12-02)

* **Feature**: Add storage class, replication, and table record expiration features to S3 Tables.
* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.24.0. Notably this version of the library reduces the allocation footprint of the middleware system. We observe a ~10% reduction in allocations per SDK call with this change.

# v1.12.2 (2025-11-25)

* **Bug Fix**: Add error check for endpoint param binding during auth scheme resolution to fix panic reported in #3234

# v1.12.1 (2025-11-19.2)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.12.0 (2025-11-12)

* **Feature**: Adds support for request metrics metrics APIs for S3 Tables
* **Bug Fix**: Further reduce allocation overhead when the metrics system isn't in-use.
* **Bug Fix**: Reduce allocation overhead when the client doesn't have any HTTP interceptors configured.
* **Bug Fix**: Remove blank trace spans towards the beginning of the request that added no additional information. This conveys a slight reduction in overall allocations.

# v1.11.1 (2025-11-11)

* **Bug Fix**: Return validation error if input region is not a valid host label.

# v1.11.0 (2025-11-06)

* **Feature**: Adds support for tagging APIs for S3 Tables

# v1.10.9 (2025-11-04)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.23.2 which should convey some passive reduction of overall allocations, especially when not using the metrics system.

# v1.10.8 (2025-10-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.7 (2025-10-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.6 (2025-10-16)

* **Dependency Update**: Bump minimum Go version to 1.23.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.5 (2025-09-26)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.4 (2025-09-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.3 (2025-09-10)

* No change notes available for this release.

# v1.10.2 (2025-09-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.1 (2025-08-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.0 (2025-08-27)

* **Feature**: Remove incorrect endpoint tests
* **Dependency Update**: Update to smithy-go v1.23.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.9.2 (2025-08-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.9.1 (2025-08-20)

* **Bug Fix**: Remove unused deserialization code.

# v1.9.0 (2025-08-11)

* **Feature**: Add support for configuring per-service Options via callback on global config.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.8.0 (2025-08-04)

* **Feature**: Support configurable auth scheme preferences in service clients via AWS_AUTH_SCHEME_PREFERENCE in the environment, auth_scheme_preference in the config file, and through in-code settings on LoadDefaultConfig and client constructor methods.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.7.1 (2025-07-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.7.0 (2025-07-28)

* **Feature**: Add support for HTTP interceptors.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.1 (2025-07-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.0 (2025-07-15)

* **Feature**: Adds table bucket type to ListTableBucket and GetTableBucket API operations

# v1.5.0 (2025-06-23)

* **Feature**: S3 Tables now supports sort and z-order compaction strategies for Iceberg tables in addition to binpack.

# v1.4.2 (2025-06-17)

* **Dependency Update**: Update to smithy-go v1.22.4.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.4.1 (2025-06-10)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.4.0 (2025-06-06)

* **Feature**: S3 Tables now supports getting details about a table via its table ARN.

# v1.3.0 (2025-04-16)

* **Feature**: S3 Tables now supports setting encryption configurations on table buckets and tables. Encryption configurations can use server side encryption using AES256 or KMS customer-managed keys.

# v1.2.2 (2025-04-03)

* No change notes available for this release.

# v1.2.1 (2025-03-04.2)

* **Bug Fix**: Add assurance test for operation order.

# v1.2.0 (2025-02-27)

* **Feature**: Track credential providers via User-Agent Feature ids
* **Dependency Update**: Updated to the latest SDK module versions

# v1.1.3 (2025-02-18)

* **Bug Fix**: Bump go version to 1.22
* **Dependency Update**: Updated to the latest SDK module versions

# v1.1.2 (2025-02-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.1.1 (2025-01-31)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.1.0 (2025-01-30)

* **Feature**: You can now use the CreateTable API operation to create tables with schemas by adding an optional metadata argument.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.5 (2025-01-24)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.22.2.

# v1.0.4 (2025-01-17)

* **Bug Fix**: Fix bug where credentials weren't refreshed during retry loop.

# v1.0.3 (2025-01-15)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.2 (2025-01-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.1 (2024-12-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0 (2024-12-03.2)

* **Release**: New AWS service client module
* **Feature**: Amazon S3 Tables deliver the first cloud object store with built-in open table format support, and the easiest way to store tabular data at scale.

