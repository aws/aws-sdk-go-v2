# v1.144.6 (2026-12-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.144.5 (2026-12-29)

* **Dependency Update**: Update to smithy-go v1.33.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.144.4 (2026-12-28)

* **Dependency Update**: Update to smithy-go v1.33.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.144.3 (2026-12-22)

* **Dependency Update**: Update to smithy-go v1.32.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.144.2 (2026-12-17)

* **Dependency Update**: Bump minimum Go version to 1.25.
* **Dependency Update**: Update to smithy-go v1.31.2.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.144.1 (2026-12-15)

* **Dependency Update**: Update to smithy-go v1.31.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.144.0 (2026-12-14)

* **Feature**: Add new cred caching refresh/invalidate behavior for in scope credential providers
* **Dependency Update**: Update to smithy-go v1.30.0.
* **Dependency Update**: Update to smithy-go v1.30.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.143.0 (2026-12-09)

* **Feature**: Build the legacy endpoint partition tables and region regular expressions lazily on first use instead of at package initialization, which reduces startup allocations and binary size.
* **Feature**: Reduce the size of generated schema code. This does not change client behavior or the exported API.

# v1.142.1 (2026-12-08)

* **Dependency Update**: Update to smithy-go v1.29.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.142.0 (2026-12-04)

* **Feature**: Adds support for new capability configurations.

# v1.141.1 (2026-12-01)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.141.0 (2026-11-30)

* **Feature**: This release adds Kiro identity propagation support for AWS Quick customers using IAM Identity Center

# v1.140.2 (2026-11-27)

* **Dependency Update**: Update smithy-go to v1.28.11
* **Dependency Update**: Updated to the latest SDK module versions

# v1.140.1 (2026-11-25)

* **Dependency Update**: Update to smithy-go v1.28.10.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.140.0 (2026-11-21)

* **Feature**: Quicksight public SDK release for November 20

# v1.139.2 (2026-11-10)

* **Dependency Update**: Update to smithy-go v1.28.9.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.139.1 (2026-11-06)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.139.0 (2026-11-05)

* **Feature**: Amazon QuickSight adds APIs to view account service role settings and switch to or replace a customer-managed IAM role.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.138.4 (2026-11-04)

* **Dependency Update**: Update to smithy-go v1.28.8.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.138.3 (2026-10-30)

* **Bug Fix**: Fix malformed JSON when serializing nil lists or maps in union members, map values, and list elements.

# v1.138.2 (2026-10-27)

* **Dependency Update**: Update to smithy-go v1.28.7.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.138.1 (2026-10-22)

* **Bug Fix**: Update smithy-go to v1.28.6
* **Dependency Update**: Updated to the latest SDK module versions

# v1.138.0 (2026-10-21)

* **Feature**: Adds support for SharePoint and OneDrive two-legged OAuth certificate credentials and Google Workspace service account credentials when creating data sources

# v1.137.2 (2026-10-19)

* **Bug Fix**: Allow lists with null values to deserialize into its zero value instead of failing

# v1.137.1 (2026-10-09.2)

* **Dependency Update**: Update to smithy-go v1.28.5.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.137.0 (2026-10-09)

* **Feature**: Adds granular custom permissions for the Gong action connector (GongAction, CreateAndUpdateGongAction, ShareGongAction, UseGongAction) and for create, update, and share operations on 45 data source connectors, such as Amazon S3 and Snowflake, through the Custom Permissions APIs.
* **Feature**: Enable schema-based (de)serialization for this service.

# v1.136.0 (2026-10-08)

* **Feature**: Enable schema-based (de)serialization for this service.
* **Dependency Update**: Update to smithy-go v1.28.4.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.135.0 (2026-10-06)

* **Feature**: Enable schema-based (de)serialization for this service.

# v1.134.0 (2026-10-01)

* **Feature**: Enable schema-based (de)serialization for this service.
* **Feature**: This release adds HierarchyFilter support for Amazon QuickSight analysis and dashboard and 2 legged OAuth for databricks datasources.

# v1.133.0 (2026-09-24)

* **Feature**: Enable schema-based (de)serialization for this service.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.132.0 (2026-09-22)

* **Feature**: Adds support for granular custom permissions on 28 action connectors, including Gmail, Google Drive, Google Sheets, Airtable, and Dropbox. Administrators can now allow or deny individual connector operations instead of all action connectors at once.
* **Feature**: Enable schema-based (de)serialization for this service.

# v1.131.0 (2026-09-21)

* **Feature**: Enable schema-based (de)serialization for this service.

# v1.130.0 (2026-09-09)

* **Feature**: Stop registering the `retry.MetricsHeader` middleware in generated clients. The `Amz-Sdk-Request` header is now set by the retry middleware itself.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.129.0 (2026-09-04)

* **Feature**: Stop registering the `spanRetryLoop` middleware in generated clients. The retry loop's tracing span is now opened by the retry middleware itself.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.128.0 (2026-08-31.2)

* **Feature**: Stop registering the `SetCredentialSourceMiddleware` middleware in generated clients. Credential source user agent features are now set when the client's middleware stack is constructed.

# v1.127.0 (2026-08-31)

* **Feature**: This release adds support for managing apps in Amazon QuickSight with ListApps, SearchApps, DescribeApp, DescribeAppPermissions, UpdateAppPermissions, and DeleteApp

# v1.126.1 (2026-08-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.126.0 (2026-08-27)

* **Feature**: Support connection read timeouts in the SDK. This is currently available on an opt-in basis by setting env `AWS_ENABLE_DEFAULT_SOCKET_TIMEOUT_2026=true`.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.125.0 (2026-08-26)

* **Feature**: Stop registering the `ComputeContentLength` middleware in generated clients. `Content-Length` is now set when the request body is set via `SetStream`.
* **Dependency Update**: Update to smithy-go v1.28.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.124.3 (2026-08-25)

* **Dependency Update**: Update to smithy-go v1.27.10.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.124.2 (2026-08-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.124.1 (2026-08-14)

* **Dependency Update**: Update to smithy-go v1.27.8.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.124.0 (2026-08-12)

* **Feature**: Added APIs for DLP with Microsoft Purview (manage configs with label enforcement across Spaces, Chat, Knowledge Bases), Approval Workflows (CRUD for policies on asset sharing for Agents, Knowledge Bases, Spaces), and Limits Management (limit profiles for index storage and agent hours per user).

# v1.123.2 (2026-08-10)

* **Dependency Update**: Update to smithy-go v1.27.7.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.123.1 (2026-08-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.123.0 (2026-07-31.2)

* **Feature**: Adding TopicV2 management APIs, adding possibility to use Topics in Analysis
* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.27.6 to fix various serde issues in HTTP binding services.

# v1.122.2 (2026-07-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.122.1 (2026-07-28)

* **Dependency Update**: Update to smithy-go v1.27.5.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.122.0 (2026-07-27)

* **Feature**: Added new Governance fields to Custom Permissions API to support Deny By Default functionality.

# v1.121.0 (2026-07-23)

* **Feature**: Added new capabilities to custom permissions profiles to control access to Amazon Quick through the browser extension and Microsoft Word, Outlook, Excel, and PowerPoint add-ins.

# v1.120.0 (2026-07-21)

* **Feature**: Add an option to clients to disable clock skew
* **Dependency Update**: Updated to the latest SDK module versions

# v1.119.0 (2026-07-20)

* **Feature**: Adds support for custom permissions for Triggers, allowing administrators to control user access to Schedule, Inbound Email and Quick Event triggers.

# v1.118.1 (2026-07-13)

* No change notes available for this release.

# v1.118.0 (2026-07-10)

* **Feature**: Provides CreateKnowledgeBase and UpdateKnowledgeBase APIs

# v1.117.0 (2026-07-06)

* **Feature**: Add request serialization snapshot tests.

# v1.116.0 (2026-07-01)

* **Feature**: Adding support for FileSource PhysicalTables.  This adds support for datasets with file sources.
* **Bug Fix**: Bump smithy-go to 1.27.3, fix JSON encorder for document.Number, endpoint host label format validation and CBOR union serialization on new serde
* **Dependency Update**: Updated to the latest SDK module versions

# v1.115.1 (2026-06-29)

* No change notes available for this release.

# v1.115.0 (2026-06-22)

* **Feature**: Updated the Amazon Quick Spaces API to remove unsupported SPACE and ARTIFACT values from the SpaceQuickSightResourceType enum.

# v1.114.1 (2026-06-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.114.0 (2026-06-05)

* **Feature**: Adds support for Knowledge Base APIs and Index Capacity API

# v1.113.3 (2026-06-04)

* **Dependency Update**: Update to smithy-go v1.27.1 to fix several union-related deserialization bugs in schema-serde-enabled services.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.113.2 (2026-06-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.113.1 (2026-06-02)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.113.0 (2026-06-01)

* **Feature**: This release adds public APIs for Amazon QuickSight Spaces, Agents, and Flows. Spaces APIs enable management of curated resource collections. Agents APIs provide lifecycle control over AI-powered agents that leverage Spaces. Flows APIs add CRUDL APIs for automated workflows.

# v1.112.0 (2026-05-29)

* **Feature**: Adds support for creating, updating, describing, listing, and deleting an OAuthClientApplication resource, a new quicksight resource that allows customers to store OAuth configurations to connect to their databases via 3 Legged OAuth.
* **Dependency Update**: Update to smithy-go v1.26.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.111.1 (2026-05-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.111.0 (2026-05-21)

* **Feature**: Adding new BDD representation of endpoint ruleset

# v1.110.0 (2026-05-18)

* **Feature**: Support for dataset enrichment and geo spatial in new data preparation experience

# v1.109.0 (2026-05-13)

* **Feature**: Adds five new custom permission option for Quick Apps so that these capabilities can be controlled by public SDK and CLI.

# v1.108.0 (2026-05-01)

* **Feature**: Add IdentityProviderCACertificatesBundleS3Uri for private CA certs with OAuth datasources. 256-char limit for FontFamily in themes. ControlTitleFormatText on all 13 filters. ControlTitleFontConfiguration. ContextRegion for cross-region identity context. Story,scenario in CreateCustomCapability API.

# v1.107.1 (2026-04-29)

* **Dependency Update**: Update to smithy-go v1.25.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.107.0 (2026-04-17)

* **Feature**: Public release of dashboard customization summary, S3 Tables data source type, Athena cross-account connector, custom sorting for controls, and AI-powered analysis generation.
* **Dependency Update**: Bump smithy-go to 1.25.0 to support endpointBdd trait
* **Dependency Update**: Updated to the latest SDK module versions

# v1.106.0 (2026-03-31)

* **Feature**: Adds StartAutomationJob and DescribeAutomationJob APIs for automation jobs. Adds three custom permission capabilities that allow admins to control whether users can manage Spaces and chat agents. Adds an OAuthClientCredentials structure to provide OAuth 2.0 client credentials inline to data sources.

# v1.105.1 (2026-03-26)

* **Bug Fix**: Fix a bug where a recorded clock skew could persist on the client even if the client and server clock ended up realigning.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.105.0 (2026-03-13)

* **Feature**: The change adds a new capability named ManageSharedFolders in Custom Permissions
* **Dependency Update**: Updated to the latest SDK module versions

# v1.104.1 (2026-03-11)

* No change notes available for this release.

# v1.104.0 (2026-03-04)

* **Feature**: Added several new values for Capabilities, increased visual limit per sheet from previous limit to 75, renamed Quick Suite to Quick in several places.

# v1.103.1 (2026-03-03)

* **Dependency Update**: Bump minimum Go version to 1.24
* **Dependency Update**: Updated to the latest SDK module versions

# v1.103.0 (2026-02-23)

* **Feature**: Adds support for SEMISTRUCT to InputColumn Type
* **Dependency Update**: Updated to the latest SDK module versions

# v1.102.0 (2026-01-30)

* **Feature**: Improve SessionTag usage guidelines in the GenerateEmbedURLForAnonymousUser API documentation. Update the GetIdentityContext document with the region support context.

# v1.101.0 (2026-01-21)

* **Feature**: Added documentation and model for sheet layout groups - allows sheet elements to be grouped, Added documentation and the feature enables admins to have granular control over connectors under actions, Updated API documentation for PDF Export in Snapshot Export APIs

# v1.100.1 (2026-01-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.100.0 (2025-12-29)

* **Feature**: This release adds support for quick users to be able to perform role upgrades on their own. Additionally it allows admins to make this feature admin or auto approval along with new self upgrade capability that can be restricted by Admins.

# v1.99.0 (2025-12-11)

* **Feature**: This release adds new GetIdentityContext API, Dashboard customization options for tables and pivot tables, Visual styling options- borders and decals, map GeocodingPreferences, KeyPairCredentials for DataSourceCredentials. Snapshot APIs now support registered users. Parameters limit increased to 400

# v1.98.3 (2025-12-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.98.2 (2025-12-02)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.24.0. Notably this version of the library reduces the allocation footprint of the middleware system. We observe a ~10% reduction in allocations per SDK call with this change.

# v1.98.1 (2025-11-25)

* **Bug Fix**: Add error check for endpoint param binding during auth scheme resolution to fix panic reported in #3234

# v1.98.0 (2025-11-21)

* **Feature**: Amazon Quick Suite now supports QuickChat as an embedding type when calling the GenerateEmbedUrlForRegisteredUser API, enabling developers to embed conversational AI agents directly into their applications.

# v1.97.0 (2025-11-20)

* **Feature**: Introducing comprehensive theme styling controls. New features include border customization (radius, width, color), flexible padding controls, background styling for cards and sheets, centralized typography management, and visual-level override support across layouts.

# v1.96.3 (2025-11-19.2)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.96.2 (2025-11-12)

* **Bug Fix**: Further reduce allocation overhead when the metrics system isn't in-use.
* **Bug Fix**: Reduce allocation overhead when the client doesn't have any HTTP interceptors configured.
* **Bug Fix**: Remove blank trace spans towards the beginning of the request that added no additional information. This conveys a slight reduction in overall allocations.

# v1.96.1 (2025-11-11)

* **Bug Fix**: Return validation error if input region is not a valid host label.

# v1.96.0 (2025-11-06)

* **Feature**: Support for New Data Prep Experience

# v1.95.4 (2025-11-04)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.23.2 which should convey some passive reduction of overall allocations, especially when not using the metrics system.

# v1.95.3 (2025-10-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.95.2 (2025-10-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.95.1 (2025-10-16)

* **Dependency Update**: Bump minimum Go version to 1.23.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.95.0 (2025-10-09)

* **Feature**: This release adds support for ActionConnector and Flow, which are new resources associated with Amazon Quick Suite. Additional updates include expanded Data Source options, further branding customization, and new capabilities that can be restricted by Admins.

# v1.94.4 (2025-10-06)

* **Documentation**: Documentation improvements for QuickSight API documentation to clarify that delete operation APIs are global.

# v1.94.3 (2025-09-30)

* **Documentation**: added warnings to a few CLI pages

# v1.94.2 (2025-09-26)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.94.1 (2025-09-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.94.0 (2025-09-11)

* **Feature**: This release adds support for Account level custom permissions, additional Dashboard Options, and Null support for Q&A.

# v1.93.4 (2025-09-10)

* No change notes available for this release.

# v1.93.3 (2025-09-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.93.2 (2025-09-02)

* No change notes available for this release.

# v1.93.1 (2025-08-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.93.0 (2025-08-28)

* **Feature**: Remove incorrect endpoint tests

# v1.92.3 (2025-08-27)

* **Dependency Update**: Update to smithy-go v1.23.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.92.2 (2025-08-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.92.1 (2025-08-20)

* **Bug Fix**: Remove unused deserialization code.

# v1.92.0 (2025-08-11)

* **Feature**: Add RowAxisDisplayOptions and ColumnAxisDisplayOptions to HeatMapConfiguration, add Actions to PluginVisual, increase limit for CalculatedFields list
* **Feature**: Add support for configuring per-service Options via callback on global config.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.91.0 (2025-08-04)

* **Feature**: Support configurable auth scheme preferences in service clients via AWS_AUTH_SCHEME_PREFERENCE in the environment, auth_scheme_preference in the config file, and through in-code settings on LoadDefaultConfig and client constructor methods.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.90.0 (2025-07-31)

* **Feature**: Added Impala connector support

# v1.89.1 (2025-07-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.89.0 (2025-07-28)

* **Feature**: Add support for HTTP interceptors.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.88.1 (2025-07-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.88.0 (2025-07-15)

* **Feature**: Introduced custom instructions for topics.

# v1.87.0 (2025-06-30)

* **Feature**: Introduced custom permission capabilities for reporting content. Added menu option in exploration to preserve configuration data when textbox menu option is used. Added support for Athena trusted identity propagation.

# v1.86.2 (2025-06-17)

* **Dependency Update**: Update to smithy-go v1.22.4.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.86.1 (2025-06-10)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.86.0 (2025-04-10)

* **Feature**: Add support to analysis and sheet level highlighting in QuickSight.

# v1.85.1 (2025-04-03)

* No change notes available for this release.

# v1.85.0 (2025-03-28)

* **Feature**: RLS permission dataset with userAs: RLS_RULES flag, Q in QuickSight/Threshold Alerts/Schedules/Snapshots in QS embedding, toggle dataset refresh email alerts via API, transposed table with options: column width, type and index, toggle Q&A on dashboards, Oracle Service Name when creating data source.

# v1.84.3 (2025-03-13)

* No change notes available for this release.

# v1.84.2 (2025-03-04.2)

* **Bug Fix**: Add assurance test for operation order.

# v1.84.1 (2025-03-04)

* No change notes available for this release.

# v1.84.0 (2025-02-27)

* **Feature**: Track credential providers via User-Agent Feature ids
* **Dependency Update**: Updated to the latest SDK module versions

# v1.83.7 (2025-02-18)

* **Bug Fix**: Bump go version to 1.22
* **Dependency Update**: Updated to the latest SDK module versions

# v1.83.6 (2025-02-06)

* No change notes available for this release.

# v1.83.5 (2025-02-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.83.4 (2025-02-04)

* No change notes available for this release.

# v1.83.3 (2025-01-31)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.83.2 (2025-01-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.83.1 (2025-01-24)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.22.2.

# v1.83.0 (2025-01-21)

* **Feature**: Added `DigitGroupingStyle` in ThousandsSeparator to allow grouping by `LAKH`( Indian Grouping system ) currency. Support LAKH and `CRORE` currency types in Column Formatting.

# v1.82.4 (2025-01-17)

* **Bug Fix**: Fix bug where credentials weren't refreshed during retry loop.

# v1.82.3 (2025-01-15)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.82.2 (2025-01-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.82.1 (2024-12-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.82.0 (2024-12-18)

* **Feature**: Add support for PerformanceConfiguration attribute to Dataset entity. Allow PerformanceConfiguration specification in CreateDataset and UpdateDataset APIs.

# v1.81.0 (2024-12-03.2)

* **Feature**: This release includes API needed to support for Unstructured Data in Q in QuickSight Q&A (IDC).

# v1.80.1 (2024-12-02)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.80.0 (2024-11-22)

* **Feature**: This release includes: Update APIs to support Image, Layer Map, font customization, and Plugin Visual. Add Identity center related information in ListNamsespace API. Update API for restrictedFolder support in topics and add API for SearchTopics, Describe/Update DashboardsQA Configration.

# v1.79.1 (2024-11-18)

* **Dependency Update**: Update to smithy-go v1.22.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.79.0 (2024-11-14)

* **Feature**: This release adds APIs for Custom Permissions management in QuickSight, and APIs to support QuickSight Branding.

# v1.78.0 (2024-11-07)

* **Feature**: Add Client Credentials based OAuth support for Snowflake and Starburst
* **Bug Fix**: Adds case-insensitive handling of error message fields in service responses

# v1.77.2 (2024-11-06)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.77.1 (2024-10-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.77.0 (2024-10-17)

* **Feature**: Add StartDashboardSnapshotJobSchedule API. RestoreAnalysis now supports restoring analysis to folders.

# v1.76.2 (2024-10-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.76.1 (2024-10-07)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.76.0 (2024-10-04)

* **Feature**: Add support for HTTP client metrics.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.75.0 (2024-10-03)

* **Feature**: QuickSight: Add support for exporting and importing folders in AssetBundle APIs

# v1.74.0 (2024-09-27)

* **Feature**: Adding personalization in QuickSight data stories. Admins can enable or disable personalization through QuickSight settings.

# v1.73.2 (2024-09-25)

* No change notes available for this release.

# v1.73.1 (2024-09-23)

* No change notes available for this release.

# v1.73.0 (2024-09-20)

* **Feature**: Add tracing and metrics support to service clients.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.72.0 (2024-09-19)

* **Feature**: QuickSight: 1. Add new API - ListFoldersForResource. 2. Commit mode adds visibility configuration of Apply button on multi-select controls for authors.

# v1.71.3 (2024-09-17)

* **Bug Fix**: **BREAKFIX**: Only generate AccountIDEndpointMode config for services that use it. This is a compiler break, but removes no actual functionality, as no services currently use the account ID in endpoint resolution.

# v1.71.2 (2024-09-04)

* No change notes available for this release.

# v1.71.1 (2024-09-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.71.0 (2024-08-29)

* **Feature**: Increased Character Limit for Dataset Calculation Field expressions

# v1.70.0 (2024-08-22)

* **Feature**: Explicit query for authors and dashboard viewing sharing for embedded users

# v1.69.0 (2024-08-16)

* **Feature**: Amazon QuickSight launches Customer Managed Key (CMK) encryption for Data Source metadata

# v1.68.1 (2024-08-15)

* **Dependency Update**: Bump minimum Go version to 1.21.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.68.0 (2024-07-12)

* **Feature**: Vega ally control options and Support for Reviewed Answers in Topics

# v1.67.3 (2024-07-10.2)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.67.2 (2024-07-10)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.67.1 (2024-06-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.67.0 (2024-06-27)

* **Feature**: Adding support for Repeating Sections, Nested Filters

# v1.66.0 (2024-06-26)

* **Feature**: Support list-of-string endpoint parameter.

# v1.65.1 (2024-06-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.65.0 (2024-06-18)

* **Feature**: Track usage of various AWS SDK features in user-agent string.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.64.5 (2024-06-17)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.64.4 (2024-06-07)

* **Bug Fix**: Add clock skew correction on all service clients
* **Dependency Update**: Updated to the latest SDK module versions

# v1.64.3 (2024-06-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.64.2 (2024-05-29)

* No change notes available for this release.

# v1.64.1 (2024-05-23)

* No change notes available for this release.

# v1.64.0 (2024-05-16)

* **Feature**: This release adds DescribeKeyRegistration and UpdateKeyRegistration APIs to manage QuickSight Customer Managed Keys (CMK).
* **Dependency Update**: Updated to the latest SDK module versions

# v1.63.2 (2024-05-15)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.63.1 (2024-05-08)

* **Bug Fix**: GoDoc improvement

# v1.63.0 (2024-04-30)

* **Feature**: New Q embedding supporting Generative Q&A

# v1.62.0 (2024-04-18)

* **Feature**: This release adds support for the Cross Sheet Filter and Control features, and support for warnings in asset imports for any permitted errors encountered during execution

# v1.61.0 (2024-04-05)

* **Feature**: Adding IAMIdentityCenterInstanceArn parameter to CreateAccountSubscription

# v1.60.1 (2024-03-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.60.0 (2024-03-28)

* **Feature**: Amazon QuickSight: Adds support for setting up VPC Endpoint restrictions for accessing QuickSight Website.

# v1.59.2 (2024-03-18)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.59.1 (2024-03-07)

* **Bug Fix**: Remove dependency on go-cmp.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.59.0 (2024-02-29)

* **Feature**: TooltipTarget for Combo chart visuals; ColumnConfiguration limit increase to 2000; Documentation Update

# v1.58.1 (2024-02-23)

* **Bug Fix**: Move all common, SDK-side middleware stack ops into the service client module to prevent cross-module compatibility issues in the future.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.58.0 (2024-02-22)

* **Feature**: Add middleware stack snapshot tests.

# v1.57.2 (2024-02-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.57.1 (2024-02-20)

* **Bug Fix**: When sourcing values for a service's `EndpointParameters`, the lack of a configured region (i.e. `options.Region == ""`) will now translate to a `nil` value for `EndpointParameters.Region` instead of a pointer to the empty string `""`. This will result in a much more explicit error when calling an operation instead of an obscure hostname lookup failure.

# v1.57.0 (2024-02-13)

* **Feature**: Bump minimum Go version to 1.20 per our language support policy.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.56.0 (2024-02-08)

* **Feature**: General Interactions for Visuals; Waterfall Chart Color Configuration; Documentation Update

# v1.55.2 (2024-01-29)

* No change notes available for this release.

# v1.55.1 (2024-01-04)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.55.0 (2023-12-29)

* **Feature**: Add LinkEntityArn support for different partitions; Add UnsupportedUserEditionException in UpdateDashboardLinks API; Add support for New Reader Experience Topics

# v1.54.1 (2023-12-18)

* **Documentation**: A docs-only release to add missing entities to the API reference.

# v1.54.0 (2023-12-14)

* **Feature**: Update Dashboard Links support; SingleAxisOptions support; Scatterplot Query limit support.

# v1.53.5 (2023-12-08)

* **Bug Fix**: Reinstate presence of default Retryer in functional options, but still respect max attempts set therein.

# v1.53.4 (2023-12-07)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.53.3 (2023-12-06)

* **Bug Fix**: Restore pre-refactor auth behavior where all operations could technically be performed anonymously.

# v1.53.2 (2023-12-01)

* **Bug Fix**: Correct wrapping of errors in authentication workflow.
* **Bug Fix**: Correctly recognize cache-wrapped instances of AnonymousCredentials at client construction.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.53.1 (2023-11-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.53.0 (2023-11-29)

* **Feature**: Expose Options() accessor on service clients.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.52.2 (2023-11-28.2)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.52.1 (2023-11-28)

* **Bug Fix**: Respect setting RetryMaxAttempts in functional options at client construction.

# v1.52.0 (2023-11-27)

* **Feature**: This release launches new APIs for trusted identity propagation setup and supports creating datasources using trusted identity propagation as authentication method for QuickSight accounts configured with IAM Identity Center.

# v1.51.1 (2023-11-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.51.0 (2023-11-16)

* **Feature**: Custom permission support for QuickSight roles; Three new datasources STARBURST, TRINO, BIGQUERY; Lenient mode changes the default behavior to allow for exporting and importing with certain UI allowed errors, Support for permissions and tags export and import.

# v1.50.2 (2023-11-15)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.50.1 (2023-11-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.50.0 (2023-11-02)

* **Feature**: This release introduces Float Decimal Type as SubType in QuickSight SPICE datasets and Custom week start and Custom timezone options in Analysis and Dashboard

# v1.49.0 (2023-11-01)

* **Feature**: Adds support for configured endpoints via environment variables and the AWS shared configuration file.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.48.0 (2023-10-31)

* **Feature**: **BREAKING CHANGE**: Bump minimum go version to 1.19 per the revised [go version support policy](https://aws.amazon.com/blogs/developer/aws-sdk-for-go-aligns-with-go-release-policy-on-supported-runtimes/).
* **Dependency Update**: Updated to the latest SDK module versions

# v1.47.0 (2023-10-24)

* **Feature**: **BREAKFIX**: Correct nullability and default value representation of various input fields across a large number of services. Calling code that references one or more of the affected fields will need to update usage accordingly. See [2162](https://github.com/aws/aws-sdk-go-v2/issues/2162).

# v1.46.0 (2023-10-19)

* **Feature**: This release adds the following: 1) Trino and Starburst Database Connectors 2) Custom total for tables and pivot tables 3) Enable restricted folders 4) Add rolling dates for time equality filters 5) Refine DataPathValue and introduce DataPathType 6) Add SeriesType to ReferenceLineDataConfiguration

# v1.45.1 (2023-10-12)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.45.0 (2023-10-06)

* **Feature**: NullOption in FilterListConfiguration; Dataset schema/table max length increased; Support total placement for pivot table visual; Lenient mode relaxes the validation to create resources with definition; Data sources can be added to folders; Redshift data sources support IAM Role-based authentication
* **Dependency Update**: Updated to the latest SDK module versions

# v1.44.0 (2023-09-25)

* **Feature**: Added ability to tag users upon creation.

# v1.43.0 (2023-09-11)

* **Feature**: This release launches new updates to QuickSight KPI visuals - support for sparklines, new templated layout and new targets for conditional formatting rules.

# v1.42.0 (2023-08-24)

* **Feature**: Excel support in Snapshot Export APIs. Removed Required trait for some insight Computations. Namespace-shared Folders support. Global Filters support. Table pin Column support.

# v1.41.3 (2023-08-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.41.2 (2023-08-18)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.41.1 (2023-08-17)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.41.0 (2023-08-11)

* **Feature**: New Authentication method for Account subscription - IAM Identity Center. Hierarchy layout support, default column width support and related style properties for pivot table visuals. Non-additive topic field aggregations for Topic API

# v1.40.2 (2023-08-07)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.40.1 (2023-08-01)

* No change notes available for this release.

# v1.40.0 (2023-07-31)

* **Feature**: Adds support for smithy-modeled endpoint resolution. A new rules-based endpoint resolution will be added to the SDK which will supercede and deprecate existing endpoint resolution. Specifically, EndpointResolver will be deprecated while BaseEndpoint and EndpointResolverV2 will take its place. For more information, please see the Endpoints section in our Developer Guide.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.39.1 (2023-07-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.39.0 (2023-07-24)

* **Feature**: This release launches new Snapshot APIs for CSV and PDF exports, adds support for info icon for filters and parameters in Exploration APIs, adds modeled exception to the DeleteAccountCustomization API, and introduces AttributeAggregationFunction's ability to add UNIQUE_VALUE aggregation in tooltips.

# v1.38.1 (2023-07-13)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.38.0 (2023-07-06)

* **Feature**: This release includes below three changes: small multiples axes improvement, field based coloring, removed required trait from Aggregation function for TopBottomFilter.

# v1.37.2 (2023-06-15)

* No change notes available for this release.

# v1.37.1 (2023-06-13)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.37.0 (2023-06-06)

* **Feature**: QuickSight support for pivot table field collapse state, radar chart range scale and multiple scope options in conditional formatting.

# v1.36.0 (2023-05-22)

* **Feature**: Add support for Asset Bundle, Geospatial Heatmaps.

# v1.35.0 (2023-05-04)

* **Feature**: Add support for Topic, Dataset parameters and VPC

# v1.34.2 (2023-04-24)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.34.1 (2023-04-10)

* No change notes available for this release.

# v1.34.0 (2023-04-07)

* **Feature**: This release has two changes: adding the OR condition to tag-based RLS rules in CreateDataSet and UpdateDataSet; adding RefreshSchedule and Incremental RefreshProperties operations for users to programmatically configure SPICE dataset ingestions.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.33.2 (2023-03-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.33.1 (2023-03-10)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.33.0 (2023-03-09)

* **Feature**: This release has two changes: add state persistence feature for embedded dashboard and console in GenerateEmbedUrlForRegisteredUser API; add properties for hidden collapsed row dimensions in PivotTableOptions.

# v1.32.2 (2023-03-03)

* No change notes available for this release.

# v1.32.1 (2023-02-22)

* **Bug Fix**: Prevent nil pointer dereference when retrieving error codes.

# v1.32.0 (2023-02-21)

* **Feature**: S3 data sources now accept a custom IAM role.

# v1.31.3 (2023-02-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.31.2 (2023-02-15)

* **Announcement**: When receiving an error response in restJson-based services, an incorrect error type may have been returned based on the content of the response. This has been fixed via PR #2012 tracked in issue #1910.
* **Bug Fix**: Correct error type parsing for restJson services.

# v1.31.1 (2023-02-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.31.0 (2023-02-02)

* **Feature**: QuickSight support for Radar Chart and Dashboard Publish Options

# v1.30.0 (2023-01-20)

* **Feature**: This release adds support for data bars in QuickSight table and increases pivot table field well limit.

# v1.29.0 (2023-01-05)

* **Feature**: Add `ErrorCodeOverride` field to all error structs (aws/smithy-go#401).

# v1.28.3 (2022-12-16)

* No change notes available for this release.

# v1.28.2 (2022-12-15)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.28.1 (2022-12-02)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.28.0 (2022-11-29)

* **Feature**: This release adds new Describe APIs and updates Create and Update APIs to support the data model for Dashboards, Analyses, and Templates.

# v1.27.0 (2022-11-18)

* **Feature**: This release adds the following: 1) Asset management for centralized assets governance 2) QuickSight Q now supports public embedding 3) New Termination protection flag to mitigate accidental deletes 4) Athena data sources now accept a custom IAM role 5) QuickSight supports connectivity to Databricks

# v1.26.2 (2022-10-24)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.26.1 (2022-10-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.26.0 (2022-10-07)

* **Feature**: Amazon QuickSight now supports SecretsManager Secret ARN in place of CredentialPair for DataSource creation and update. This release also has some minor documentation updates and removes CountryCode as a required parameter in GeoSpatialColumnGroup

# v1.25.1 (2022-09-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.0 (2022-09-14)

* **Feature**: Fixed a bug in the API client generation which caused some operation parameters to be incorrectly generated as value types instead of pointer types. The service API always required these affected parameters to be nilable. This fixes the SDK client to match the expectations of the the service API.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.24.3 (2022-09-02)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.24.2 (2022-08-31)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.24.1 (2022-08-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.24.0 (2022-08-24)

* **Feature**: Added a new optional property DashboardVisual under ExperienceConfiguration parameter of GenerateEmbedUrlForAnonymousUser and GenerateEmbedUrlForRegisteredUser API operations. This supports embedding of specific visuals in QuickSight dashboards.

# v1.23.4 (2022-08-11)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.23.3 (2022-08-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.23.2 (2022-08-08)

* **Documentation**: A series of documentation updates to the QuickSight API reference.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.23.1 (2022-08-01)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.23.0 (2022-07-05)

* **Feature**: This release allows customers to programmatically create QuickSight accounts with Enterprise and Enterprise + Q editions. It also releases allowlisting domains for embedding QuickSight dashboards at runtime through the embedding APIs.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.22.2 (2022-06-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.22.1 (2022-06-07)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.22.0 (2022-05-18)

* **Feature**: API UpdatePublicSharingSettings enables IAM admins to enable/disable account level setting for public access of dashboards. When enabled, owners/co-owners for dashboards can enable public access on their dashboards. These dashboards can only be accessed through share link or embedding.

# v1.21.5 (2022-05-17)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.21.4 (2022-04-25)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.21.3 (2022-03-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.21.2 (2022-03-24)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.21.1 (2022-03-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.21.0 (2022-03-21)

* **Feature**: AWS QuickSight Service Features - Expand public API support for group management.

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

* **Feature**: Updated `github.com/aws/smithy-go` to latest version
* **Documentation**: API client updated
* **Dependency Update**: Updated to the latest SDK module versions

# v1.16.0 (2021-12-21)

* **Feature**: API Paginators now support specifying the initial starting token, and support stopping on empty string tokens.

# v1.15.1 (2021-12-02)

* **Bug Fix**: Fixes a bug that prevented aws.EndpointResolverWithOptions from being used by the service client. ([#1514](https://github.com/aws/aws-sdk-go-v2/pull/1514))
* **Dependency Update**: Updated to the latest SDK module versions

# v1.15.0 (2021-11-30)

* **Feature**: API client updated

# v1.14.1 (2021-11-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.14.0 (2021-11-06)

* **Feature**: The SDK now supports configuration of FIPS and DualStack endpoints using environment variables, shared configuration, or programmatically.
* **Feature**: Updated `github.com/aws/smithy-go` to latest version
* **Feature**: Updated service to latest API model.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.13.0 (2021-10-21)

* **Feature**: API client updated
* **Feature**: Updated  to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.12.1 (2021-10-11)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.12.0 (2021-09-24)

* **Feature**: API client updated

# v1.11.0 (2021-09-17)

* **Feature**: Updated API client and endpoints to latest revision.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.0 (2021-09-02)

* **Feature**: API client updated

# v1.9.0 (2021-08-27)

* **Feature**: Updated `github.com/aws/smithy-go` to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.8.0 (2021-08-19)

* **Feature**: API client updated
* **Dependency Update**: Updated to the latest SDK module versions

# v1.7.0 (2021-08-04)

* **Feature**: Updated to latest API model.
* **Dependency Update**: Updated `github.com/aws/smithy-go` to latest version.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.1 (2021-07-15)

* **Dependency Update**: Updated `github.com/aws/smithy-go` to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.0 (2021-06-25)

* **Feature**: API client updated
* **Feature**: Updated `github.com/aws/smithy-go` to latest version
* **Dependency Update**: Updated to the latest SDK module versions

# v1.5.0 (2021-05-25)

* **Feature**: API client updated

# v1.4.0 (2021-05-20)

* **Feature**: API client updated
* **Dependency Update**: Updated to the latest SDK module versions

# v1.3.0 (2021-05-14)

* **Feature**: Constant has been added to modules to enable runtime version inspection for reporting.
* **Dependency Update**: Updated to the latest SDK module versions

