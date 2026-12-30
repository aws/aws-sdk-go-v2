# v1.87.6 (2026-12-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.87.5 (2026-12-29)

* **Dependency Update**: Update to smithy-go v1.33.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.87.4 (2026-12-28)

* **Dependency Update**: Update to smithy-go v1.33.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.87.3 (2026-12-22)

* **Dependency Update**: Update to smithy-go v1.32.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.87.2 (2026-12-17)

* **Dependency Update**: Bump minimum Go version to 1.25.
* **Dependency Update**: Update to smithy-go v1.31.2.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.87.1 (2026-12-15)

* **Dependency Update**: Update to smithy-go v1.31.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.87.0 (2026-12-14)

* **Feature**: Add new cred caching refresh/invalidate behavior for in scope credential providers
* **Dependency Update**: Update to smithy-go v1.30.0.
* **Dependency Update**: Update to smithy-go v1.30.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.86.1 (2026-12-10)

* No change notes available for this release.

# v1.86.0 (2026-12-09)

* **Feature**: Adds subscribedLocation (account ID and Region) support for identity-based subscriptions. Adds defaultSubscribedLocation to CreateSubscriptionRequest and subscribedLocation to CreateSubscriptionGrant, and returns them in the subscription, subscription request, and subscription grant APIs.
* **Feature**: Build the legacy endpoint partition tables and region regular expressions lazily on first use instead of at package initialization, which reduces startup allocations and binary size.
* **Feature**: Reduce the size of generated schema code. This does not change client behavior or the exported API.

# v1.85.4 (2026-12-08)

* **Dependency Update**: Update to smithy-go v1.29.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.85.3 (2026-12-01)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.85.2 (2026-11-27)

* **Dependency Update**: Update smithy-go to v1.28.11
* **Dependency Update**: Updated to the latest SDK module versions

# v1.85.1 (2026-11-25)

* **Dependency Update**: Update to smithy-go v1.28.10.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.85.0 (2026-11-20)

* **Feature**: Amazon DataZone now supports detaching a project from its project profile via UpdateProject, specifying the environment blueprint ID in environment configuration user parameters, and transferring asset ownership from a source project to a target project via UpdateAssetOwner.

# v1.84.1 (2026-11-10)

* **Dependency Update**: Update to smithy-go v1.28.9.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.84.0 (2026-11-09)

* **Feature**: Adds support for Workday Data Connect and Workday Live Data Query connection types in Amazon DataZone connection APIs.

# v1.83.0 (2026-11-06)

* **Feature**: Adds support for updating OAuth 2.0 connection settings with UpdateConnection.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.82.4 (2026-11-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.82.3 (2026-11-04)

* **Dependency Update**: Update to smithy-go v1.28.8.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.82.2 (2026-10-30)

* **Bug Fix**: Fix malformed JSON when serializing nil lists or maps in union members, map values, and list elements.

# v1.82.1 (2026-10-27)

* **Dependency Update**: Update to smithy-go v1.28.7.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.82.0 (2026-10-22)

* **Feature**: Enable schema-based (de)serialization for this service.
* **Bug Fix**: Update smithy-go to v1.28.6
* **Dependency Update**: Updated to the latest SDK module versions

# v1.81.0 (2026-10-21)

* **Feature**: Added custom designations support with new CRUD APIs. The designation field in project membership and policy grant APIs supports a new enum for custom designations. These APIs also support a new field for custom designation id.
* **Feature**: Enable schema-based (de)serialization for this service.

# v1.80.0 (2026-10-20)

* **Feature**: Enable schema-based (de)serialization for this service.

# v1.79.0 (2026-10-19)

* **Feature**: Adds SDK and CLI support for the Iceberg REST catalog connection types already available in Amazon SageMaker Unified Studio - ICEBERGRESTCATALOG, SNOWFLAKEICEBERGRESTCATALOG, and DATABRICKSICEBERGRESTCATALOG.

# v1.78.1 (2026-10-09.2)

* **Dependency Update**: Update to smithy-go v1.28.5.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.78.0 (2026-10-08)

* **Feature**: Adds support for multi-file notebook import. StartNotebookImport now accepts an s3Files source location with an ordered list of Amazon S3 objects, creating one notebook cell per file, plus a type field to create either a DATA or SQL notebook.
* **Dependency Update**: Update to smithy-go v1.28.4.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.77.1 (2026-10-06)

* No change notes available for this release.

# v1.77.0 (2026-09-30)

* **Feature**: Support for setting notebook run notification configurations

# v1.76.0 (2026-09-24)

* **Feature**: Amazon DataZone now supports the TOOLING blueprint category on CreateEnvironmentBlueprint, UpdateEnvironmentBlueprint, GetEnvironmentBlueprint, and ListEnvironmentBlueprints, for custom tooling blueprints. CreateConnection now accepts roleArn in iamProperties.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.75.0 (2026-09-18)

* **Feature**: Adds support for specifying Notebook type

# v1.74.0 (2026-09-09)

* **Feature**: Stop registering the `retry.MetricsHeader` middleware in generated clients. The `Amz-Sdk-Request` header is now set by the retry middleware itself.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.73.0 (2026-09-04)

* **Feature**: Stop registering the `spanRetryLoop` middleware in generated clients. The retry loop's tracing span is now opened by the retry middleware itself.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.72.0 (2026-08-31.2)

* **Feature**: Stop registering the `SetCredentialSourceMiddleware` middleware in generated clients. Credential source user agent features are now set when the client's middleware stack is constructed.

# v1.71.1 (2026-08-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.71.0 (2026-08-27)

* **Feature**: Add cascadeDelete to DeleteDomain. When specified, DataZone recursively deletes all projects, environments, subscriptions, and their underlying AWS resources before removing the domain. Deletion progress is reported via deleteProgress and resource failures via failureReasons on GetDomain.
* **Feature**: Support connection read timeouts in the SDK. This is currently available on an opt-in basis by setting env `AWS_ENABLE_DEFAULT_SOCKET_TIMEOUT_2026=true`.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.70.0 (2026-08-26)

* **Feature**: Stop registering the `ComputeContentLength` middleware in generated clients. `Content-Length` is now set when the request body is set via `SetStream`.
* **Dependency Update**: Update to smithy-go v1.28.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.69.3 (2026-08-25)

* **Dependency Update**: Update to smithy-go v1.27.10.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.69.2 (2026-08-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.69.1 (2026-08-14)

* **Dependency Update**: Update to smithy-go v1.27.8.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.69.0 (2026-08-11)

* **Feature**: GetSubscriptionGrant now returns materialized asset scope name for mapping Lake Formation data cell filters or Redshift views to subscription grants.

# v1.68.2 (2026-08-10)

* **Dependency Update**: Update to smithy-go v1.27.7.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.68.1 (2026-08-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.68.0 (2026-07-31.2)

* **Feature**: Adding support for enhanced Git experience in Sagemaker Unified Studio.
* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.27.6 to fix various serde issues in HTTP binding services.

# v1.67.2 (2026-07-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.67.1 (2026-07-28)

* **Dependency Update**: Update to smithy-go v1.27.5.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.67.0 (2026-07-23)

* **Feature**: Adds support for notebook sync with S3 ipynb files

# v1.66.0 (2026-07-21)

* **Feature**: Add an option to clients to disable clock skew
* **Dependency Update**: Updated to the latest SDK module versions

# v1.65.1 (2026-07-13)

* No change notes available for this release.

# v1.65.0 (2026-07-06)

* **Feature**: Add request serialization snapshot tests.

# v1.64.1 (2026-07-01)

* **Bug Fix**: Bump smithy-go to 1.27.3, fix JSON encorder for document.Number, endpoint host label format validation and CBOR union serialization on new serde
* **Dependency Update**: Updated to the latest SDK module versions

# v1.64.0 (2026-06-30)

* **Feature**: Amazon DataZone now supports SNOWFLAKE as a connection type in the CreateConnection API, enabling metadata and lineage retrieval from Snowflake databases. Specify snowflakeProperties with connection details, a Secrets Manager secret, an Athena spill bucket, and an identity mapping for Snowflake.

# v1.63.1 (2026-06-29)

* No change notes available for this release.

# v1.63.0 (2026-06-15)

* **Feature**: Adds support for deleting lineage events in Amazon DataZone.

# v1.62.7 (2026-06-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.62.6 (2026-06-05.2)

* **Bug Fix**: Undo the initial wave of schema-serde releases due to several customer-reported regressions.

# v1.62.5 (2026-06-04)

* **Dependency Update**: Update to smithy-go v1.27.1 to fix several union-related deserialization bugs in schema-serde-enabled services.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.62.4 (2026-06-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.62.3 (2026-06-02)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.62.2 (2026-05-29)

* **Dependency Update**: Update to smithy-go v1.26.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.62.1 (2026-05-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.62.0 (2026-05-26)

* **Feature**: Added resourceConfigurations and allowUserProvidedConfigurations fields to environment blueprint configuration APIs, enabling customers who migrated from V1 to V2 domains to update resource configurations (such as lineage schedules) programmatically via the SDK.

# v1.61.0 (2026-05-22)

* **Feature**: Add support for VPC connection

# v1.60.0 (2026-05-14)

* **Feature**: Adds support for SageMaker Unified Studio notebook operations, including notebook import and export

# v1.59.0 (2026-04-30)

* **Feature**: Adds support for asynchronous notebook runs

# v1.58.1 (2026-04-29)

* **Dependency Update**: Update to smithy-go v1.25.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.58.0 (2026-04-23)

* **Feature**: Releasing For LakehouseProperties attributes in the Connections API's

# v1.57.1 (2026-04-17)

* **Dependency Update**: Bump smithy-go to 1.25.0 to support endpointBdd trait
* **Dependency Update**: Updated to the latest SDK module versions

# v1.57.0 (2026-04-16)

* **Feature**: Launching SMUS IAM domain SDK support

# v1.56.0 (2026-04-07)

* **Feature**: Update Configurations and registerS3AccessGrantLocation as public attributes for cfn

# v1.55.0 (2026-03-31)

* **Feature**: Adds environmentConfigurationName field to CreateEnvironmentInput and UpdateEnvironmentInput, so that Domain Owners can now recover orphaned environments by recreating deleted configurations with the same name, and will auto-recover orphaned environments

# v1.54.2 (2026-03-26)

* **Bug Fix**: Fix a bug where a recorded clock skew could persist on the client even if the client and server clock ended up realigning.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.54.1 (2026-03-13)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.54.0 (2026-03-03)

* **Feature**: Adding QueryGraph operation to DataZone SDK
* **Dependency Update**: Bump minimum Go version to 1.24
* **Dependency Update**: Updated to the latest SDK module versions

# v1.53.0 (2026-02-23)

* **Feature**: Add workflow properties support to connections APIs
* **Dependency Update**: Updated to the latest SDK module versions

# v1.52.1 (2026-02-10)

* No change notes available for this release.

# v1.52.0 (2026-01-23)

* **Feature**: Added api for deleting data export configuration for a domain

# v1.51.0 (2026-01-16)

* **Feature**: This release adds support for numeric filtering and complex free-text searches cases for the Search and SearchListings APIs.

# v1.50.0 (2026-01-13)

* **Feature**: Adds support for IAM role subscriptions to Glue table listings via CreateSubscriptionRequest API. Also adds owningIamPrincipalArn filter to List APIs and subscriptionGrantCreationMode parameter to subscription target APIs for controlling grant creation behavior.

# v1.49.3 (2026-01-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.49.2 (2025-12-09)

* No change notes available for this release.

# v1.49.1 (2025-12-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.49.0 (2025-12-02)

* **Feature**: Amazon DataZone now supports exporting Catalog datasets as Amazon S3 tables, and provides automatic business glossary term suggestions for data assets.
* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.24.0. Notably this version of the library reduces the allocation footprint of the middleware system. We observe a ~10% reduction in allocations per SDK call with this change.

# v1.48.2 (2025-11-25)

* **Bug Fix**: Add error check for endpoint param binding during auth scheme resolution to fix panic reported in #3234

# v1.48.1 (2025-11-19.2)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.48.0 (2025-11-19)

* **Feature**: Amazon DataZone now supports business metadata (readme and metadata forms) at the individual attribute (column) level, a new rule type for glossary terms, and the ability to update the owner of the root domain unit.

# v1.47.0 (2025-11-14)

* **Feature**: Adds support for granting read and write access to Amazon S3 general purpose buckets using CreateSubscriptionRequest and AcceptSubscriptionRequest APIs. Also adds search filters for SSOUser and SSOGroup to ListSubscriptions APIs and deprecates "sortBy" parameter for ListSubscriptions APIs.

# v1.46.2 (2025-11-12)

* **Bug Fix**: Further reduce allocation overhead when the metrics system isn't in-use.
* **Bug Fix**: Reduce allocation overhead when the client doesn't have any HTTP interceptors configured.
* **Bug Fix**: Remove blank trace spans towards the beginning of the request that added no additional information. This conveys a slight reduction in overall allocations.

# v1.46.1 (2025-11-11)

* **Bug Fix**: Return validation error if input region is not a valid host label.

# v1.46.0 (2025-11-10)

* **Feature**: Remove trackingServerName from DataZone Connection MLflowProperties

# v1.45.0 (2025-11-05)

* **Feature**: Added support for Project Resource Tags

# v1.44.2 (2025-11-04)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.23.2 which should convey some passive reduction of overall allocations, especially when not using the metrics system.

# v1.44.1 (2025-10-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.44.0 (2025-10-24)

* **Feature**: This release adds support for MLflow connections Creation in DataZone

# v1.43.2 (2025-10-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.43.1 (2025-10-16)

* **Dependency Update**: Bump minimum Go version to 1.23.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.43.0 (2025-10-14)

* **Feature**: Support creating scoped and trustedIdentityPropagation enabled connections.

# v1.42.0 (2025-09-30)

* **Feature**: This release adds support for creation of EMR on EKS Connections in Amazon DataZone.

# v1.41.3 (2025-09-26)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.41.2 (2025-09-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.41.1 (2025-09-19)

* No change notes available for this release.

# v1.41.0 (2025-09-11)

* **Feature**: adding IAM principal id to IAM user profile details

# v1.40.1 (2025-09-10)

* No change notes available for this release.

# v1.40.0 (2025-09-09)

* **Feature**: Adds support for custom blueprints

# v1.39.3 (2025-09-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.39.2 (2025-08-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.39.1 (2025-08-27)

* **Dependency Update**: Update to smithy-go v1.23.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.39.0 (2025-08-25)

* **Feature**: Releasing the following features - Asset classification that lets users use restricted terms for classifying assets if they have the right permissions. Also adding a new enum value "Moving" to project status.

# v1.38.1 (2025-08-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.38.0 (2025-08-20)

* **Feature**: This release supports policy grant identifier for cloud formation integration
* **Bug Fix**: Remove unused deserialization code.

# v1.37.0 (2025-08-13)

* **Feature**: Adds support for account pools and project profile account decoupling

# v1.36.0 (2025-08-11)

* **Feature**: Add support for configuring per-service Options via callback on global config.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.35.0 (2025-08-04)

* **Feature**: Support configurable auth scheme preferences in service clients via AWS_AUTH_SCHEME_PREFERENCE in the environment, auth_scheme_preference in the config file, and through in-code settings on LoadDefaultConfig and client constructor methods.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.34.1 (2025-07-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.34.0 (2025-07-28)

* **Feature**: Add support for HTTP interceptors.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.33.0 (2025-07-24)

* **Feature**: This release adds support for 1) highlighting relevant text in returned results for Search and SearchListings APIs and 2) returning aggregated counts of values for specified attributes for SearchListings API.

# v1.32.1 (2025-07-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.32.0 (2025-07-15)

* **Feature**: Removing restriction of environment profile identifier as required field, S3 feature release

# v1.31.0 (2025-07-01)

* **Feature**: Add support for the new optional domain-unit-id parameter in the UpdateProject API.

# v1.30.3 (2025-06-17)

* **Dependency Update**: Update to smithy-go v1.22.4.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.30.2 (2025-06-10)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.30.1 (2025-06-06)

* No change notes available for this release.

# v1.30.0 (2025-05-05)

* **Feature**: This release adds a new authorization policy to control the usage of custom AssetType when creating an Asset. Customer can now add new grant(s) of policyType USE_ASSET_TYPE for custom AssetTypes to apply authorization policy to projects members and domain unit owners.

# v1.29.1 (2025-04-03)

* No change notes available for this release.

# v1.29.0 (2025-03-27)

* **Feature**: This release adds new action type of Create Listing Changeset for the Metadata Enforcement Rule feature.

# v1.28.0 (2025-03-21)

* **Feature**: Add support for overriding selection of default AWS IAM Identity Center instance as part of Amazon DataZone domain APIs.

# v1.27.1 (2025-03-20)

* No change notes available for this release.

# v1.27.0 (2025-03-13)

* **Feature**: This release adds support to update projects and environments

# v1.26.1 (2025-03-04.2)

* **Bug Fix**: Add assurance test for operation order.

# v1.26.0 (2025-02-27)

* **Feature**: Track credential providers via User-Agent Feature ids
* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.10 (2025-02-18)

* **Bug Fix**: Bump go version to 1.22
* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.9 (2025-02-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.8 (2025-01-31)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.7 (2025-01-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.6 (2025-01-24)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.22.2.

# v1.25.5 (2025-01-17)

* **Bug Fix**: Fix bug where credentials weren't refreshed during retry loop.

# v1.25.4 (2025-01-15)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.3 (2025-01-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.2 (2025-01-08)

* No change notes available for this release.

# v1.25.1 (2024-12-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.0 (2024-12-03.2)

* **Feature**: Adds support for Connections, ProjectProfiles, and JobRuns APIs. Supports the new Lineage feature at GA. Adjusts optionality of a parameter for DataSource and SubscriptionTarget APIs which may adjust types in some clients.

# v1.24.1 (2024-12-02)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.24.0 (2024-11-20)

* **Feature**: This release supports Metadata Enforcement Rule feature for Create Subscription Request action.

# v1.23.4 (2024-11-18)

* **Dependency Update**: Update to smithy-go v1.22.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.23.3 (2024-11-07)

* **Bug Fix**: Adds case-insensitive handling of error message fields in service responses

# v1.23.2 (2024-11-06)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.23.1 (2024-10-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.23.0 (2024-10-18)

* **Feature**: Adding the following project member designations: PROJECT_CATALOG_VIEWER, PROJECT_CATALOG_CONSUMER and PROJECT_CATALOG_STEWARD in the CreateProjectMembership API and PROJECT_CATALOG_STEWARD designation in the AddPolicyGrant API.

# v1.22.2 (2024-10-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.22.1 (2024-10-07)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.22.0 (2024-10-04)

* **Feature**: Add support for HTTP client metrics.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.21.4 (2024-10-03)

* No change notes available for this release.

# v1.21.3 (2024-09-27)

* No change notes available for this release.

# v1.21.2 (2024-09-25)

* No change notes available for this release.

# v1.21.1 (2024-09-23)

* No change notes available for this release.

# v1.21.0 (2024-09-20)

* **Feature**: Add tracing and metrics support to service clients.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.20.2 (2024-09-17)

* **Bug Fix**: **BREAKFIX**: Only generate AccountIDEndpointMode config for services that use it. This is a compiler break, but removes no actual functionality, as no services currently use the account ID in endpoint resolution.

# v1.20.1 (2024-09-04)

* No change notes available for this release.

# v1.20.0 (2024-09-03)

* **Feature**: Add support to let data publisher specify a subset of the data asset that a subscriber will have access to based on the asset filters provided, when accepting a subscription request.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.19.0 (2024-08-30)

* **Feature**: Amazon DataZone now adds new governance capabilities of Domain Units for organization within your Data Domains, and Authorization Policies for tighter controls.

# v1.18.0 (2024-08-28)

* **Feature**: Update regex to include dot character to be consistent with IAM role creation in the authorized principal field for create and update subscription target.

# v1.17.2 (2024-08-22)

* No change notes available for this release.

# v1.17.1 (2024-08-15)

* **Dependency Update**: Bump minimum Go version to 1.21.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.17.0 (2024-08-05)

* **Feature**: This releases Data Product feature. Data Products allow grouping data assets into cohesive, self-contained units for ease of publishing for data producers, and ease of finding and accessing for data consumers.

# v1.16.0 (2024-07-25)

* **Feature**: Introduces GetEnvironmentCredentials operation to SDK

# v1.15.0 (2024-07-23)

* **Feature**: This release removes the deprecated dataProductItem field from Search API output.

# v1.14.0 (2024-07-22)

* **Feature**: This release adds 1/ support of register S3 locations of assets in AWS Lake Formation hybrid access mode for DefaultDataLake blueprint. 2/ support of CRUD operations for Asset Filters.

# v1.13.2 (2024-07-10.2)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.13.1 (2024-07-10)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.13.0 (2024-07-09)

* **Feature**: This release deprecates dataProductItem field from SearchInventoryResultItem, along with some unused DataProduct shapes

# v1.12.1 (2024-06-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.12.0 (2024-06-27)

* **Feature**: This release supports the data lineage feature of business data catalog in Amazon DataZone.

# v1.11.0 (2024-06-26)

* **Feature**: Support list-of-string endpoint parameter.

# v1.10.1 (2024-06-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.0 (2024-06-18)

* **Feature**: Track usage of various AWS SDK features in user-agent string.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.9.1 (2024-06-17)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.9.0 (2024-06-14)

* **Feature**: This release introduces a new default service blueprint for custom environment creation.

# v1.8.6 (2024-06-07)

* **Bug Fix**: Add clock skew correction on all service clients
* **Dependency Update**: Updated to the latest SDK module versions

# v1.8.5 (2024-06-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.8.4 (2024-05-23)

* No change notes available for this release.

# v1.8.3 (2024-05-16)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.8.2 (2024-05-15)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.8.1 (2024-05-08)

* **Bug Fix**: GoDoc improvement

# v1.8.0 (2024-04-03)

* **Feature**: This release supports the feature of dataQuality to enrich asset with dataQualityResult in Amazon DataZone.

# v1.7.0 (2024-04-01)

* **Feature**: This release supports the feature of AI recommendations for descriptions to enrich the business data catalog in Amazon DataZone.

# v1.6.4 (2024-03-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.3 (2024-03-18)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.2 (2024-03-07)

* **Bug Fix**: Remove dependency on go-cmp.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.1 (2024-02-23)

* **Bug Fix**: Move all common, SDK-side middleware stack ops into the service client module to prevent cross-module compatibility issues in the future.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.0 (2024-02-22)

* **Feature**: Add middleware stack snapshot tests.

# v1.5.2 (2024-02-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.5.1 (2024-02-20)

* **Bug Fix**: When sourcing values for a service's `EndpointParameters`, the lack of a configured region (i.e. `options.Region == ""`) will now translate to a `nil` value for `EndpointParameters.Region` instead of a pointer to the empty string `""`. This will result in a much more explicit error when calling an operation instead of an obscure hostname lookup failure.

# v1.5.0 (2024-02-13)

* **Feature**: Bump minimum Go version to 1.20 per our language support policy.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.4.0 (2024-01-30)

* **Feature**: Add new skipDeletionCheck to DeleteDomain. Add new skipDeletionCheck to DeleteProject which also automatically deletes dependent objects

# v1.3.7 (2024-01-04)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.3.6 (2023-12-20)

* No change notes available for this release.

# v1.3.5 (2023-12-08)

* **Bug Fix**: Reinstate presence of default Retryer in functional options, but still respect max attempts set therein.

# v1.3.4 (2023-12-07)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.3.3 (2023-12-06)

* **Bug Fix**: Restore pre-refactor auth behavior where all operations could technically be performed anonymously.

# v1.3.2 (2023-12-01)

* **Bug Fix**: Correct wrapping of errors in authentication workflow.
* **Bug Fix**: Correctly recognize cache-wrapped instances of AnonymousCredentials at client construction.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.3.1 (2023-11-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.3.0 (2023-11-29)

* **Feature**: Expose Options() accessor on service clients.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.2.5 (2023-11-28.2)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.2.4 (2023-11-28)

* **Bug Fix**: Respect setting RetryMaxAttempts in functional options at client construction.

# v1.2.3 (2023-11-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.2.2 (2023-11-15)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.2.1 (2023-11-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.2.0 (2023-11-01)

* **Feature**: Adds support for configured endpoints via environment variables and the AWS shared configuration file.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.1.0 (2023-10-31)

* **Feature**: **BREAKING CHANGE**: Bump minimum go version to 1.19 per the revised [go version support policy](https://aws.amazon.com/blogs/developer/aws-sdk-for-go-aligns-with-go-release-policy-on-supported-runtimes/).
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.3 (2023-10-12)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.2 (2023-10-06)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.1 (2023-10-05)

* No change notes available for this release.

# v1.0.0 (2023-10-04)

* **Release**: New AWS service client module
* **Feature**: Initial release of Amazon DataZone

