# v1.33.6 (2026-12-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.33.5 (2026-12-29)

* **Dependency Update**: Update to smithy-go v1.33.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.33.4 (2026-12-28)

* **Dependency Update**: Update to smithy-go v1.33.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.33.3 (2026-12-22)

* **Dependency Update**: Update to smithy-go v1.32.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.33.2 (2026-12-17)

* **Dependency Update**: Bump minimum Go version to 1.25.
* **Dependency Update**: Update to smithy-go v1.31.2.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.33.1 (2026-12-15)

* **Dependency Update**: Update to smithy-go v1.31.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.33.0 (2026-12-14)

* **Feature**: Add new cred caching refresh/invalidate behavior for in scope credential providers
* **Dependency Update**: Update to smithy-go v1.30.0.
* **Dependency Update**: Update to smithy-go v1.30.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.32.0 (2026-12-09)

* **Feature**: Build the legacy endpoint partition tables and region regular expressions lazily on first use instead of at package initialization, which reduces startup allocations and binary size.
* **Feature**: Reduce the size of generated schema code. This does not change client behavior or the exported API.

# v1.31.4 (2026-12-08)

* **Dependency Update**: Update to smithy-go v1.29.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.31.3 (2026-12-01)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.31.2 (2026-11-27)

* **Dependency Update**: Update smithy-go to v1.28.11
* **Dependency Update**: Updated to the latest SDK module versions

# v1.31.1 (2026-11-25)

* **Dependency Update**: Update to smithy-go v1.28.10.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.31.0 (2026-11-19)

* **Feature**: Adds the Leads APIs (SearchEngagements, ListEngagementGroups), customer account APIs with statistics and bulk jobs, SearchOpportunities, opportunity bulk jobs, account planning invitations, co-sell motion reason on AWS opportunity summaries, and channel recommendations on lead insights.

# v1.30.12 (2026-11-10)

* **Dependency Update**: Update to smithy-go v1.28.9.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.30.11 (2026-11-06)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.30.10 (2026-11-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.30.9 (2026-11-04)

* **Dependency Update**: Update to smithy-go v1.28.8.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.30.8 (2026-10-30)

* **Bug Fix**: Fix malformed JSON when serializing nil lists or maps in union members, map values, and list elements.

# v1.30.7 (2026-10-27)

* **Dependency Update**: Update to smithy-go v1.28.7.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.30.6 (2026-10-22)

* **Bug Fix**: Update smithy-go to v1.28.6
* **Dependency Update**: Updated to the latest SDK module versions

# v1.30.5 (2026-10-19)

* **Bug Fix**: Allow lists with null values to deserialize into its zero value instead of failing

# v1.30.4 (2026-10-09.2)

* **Dependency Update**: Update to smithy-go v1.28.5.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.30.3 (2026-10-08)

* **Dependency Update**: Update to smithy-go v1.28.4.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.30.2 (2026-10-06)

* No change notes available for this release.

# v1.30.1 (2026-09-24)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.30.0 (2026-09-09)

* **Feature**: Stop registering the `retry.MetricsHeader` middleware in generated clients. The `Amz-Sdk-Request` header is now set by the retry middleware itself.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.29.0 (2026-09-04)

* **Feature**: Stop registering the `spanRetryLoop` middleware in generated clients. The retry loop's tracing span is now opened by the retry middleware itself.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.28.0 (2026-08-31.2)

* **Feature**: Stop registering the `SetCredentialSourceMiddleware` middleware in generated clients. Credential source user agent features are now set when the client's middleware stack is constructed.

# v1.27.0 (2026-08-31)

* **Feature**: Enable schema-based (de)serialization for this service.

# v1.26.0 (2026-08-28.2)

* **Feature**: Releasing PARC, new APN Program that lets sellers add solftware revenue details to aws opportunity summary

# v1.25.1 (2026-08-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.0 (2026-08-27)

* **Feature**: Support connection read timeouts in the SDK. This is currently available on an opt-in basis by setting env `AWS_ENABLE_DEFAULT_SOCKET_TIMEOUT_2026=true`.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.24.0 (2026-08-26)

* **Feature**: Stop registering the `ComputeContentLength` middleware in generated clients. `Content-Length` is now set when the request body is set via `SetStream`.
* **Dependency Update**: Update to smithy-go v1.28.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.23.5 (2026-08-25)

* **Dependency Update**: Update to smithy-go v1.27.10.
* **Dependency Update**: Updated to the latest SDK module versions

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

# v1.23.0 (2026-08-04)

* **Feature**: Partners can now create leads with only 5 required fields and free-text values for all other fields, reducing import friction. Engagement invitations now include enrichment data (propensity scores, lead readiness) directly in the response.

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
* **Dependency Update**: Updated to the latest SDK module versions

# v1.21.1 (2026-07-13)

* No change notes available for this release.

# v1.21.0 (2026-07-06)

* **Feature**: Add request serialization snapshot tests.

# v1.20.1 (2026-07-01)

* **Bug Fix**: Bump smithy-go to 1.27.3, fix JSON encorder for document.Number, endpoint host label format validation and CBOR union serialization on new serde
* **Dependency Update**: Updated to the latest SDK module versions

# v1.20.0 (2026-06-30)

* **Feature**: This release adds AwsMarketplaceSolutions and AwsMarketplaceProducts entity types to the Associate and Disassociate APIs, returns them in GetOpportunity, and adds AwsMarketplaceSolutionArn to ListSolutions ,letting partners link Marketplace listings directly to opportunities.

# v1.19.1 (2026-06-29)

* No change notes available for this release.

# v1.19.0 (2026-06-16)

* **Feature**: Added Prospecting APIs to convert engagements into AI-enriched leads with scoring insights. Extended Engagement APIs with ProspectingResult and Lead contexts. Added CoSell Scoring to GetAwsOpportunitySummary- quality score, trend, agent-driven recommendations, and engagement classification.

# v1.18.6 (2026-06-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.5 (2026-06-04)

* **Dependency Update**: Update to smithy-go v1.27.1 to fix several union-related deserialization bugs in schema-serde-enabled services.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.4 (2026-06-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.3 (2026-06-02)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.2 (2026-05-29)

* **Dependency Update**: Update to smithy-go v1.26.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.1 (2026-05-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.0 (2026-05-27)

* **Feature**: Adding new BDD representation of endpoint ruleset

# v1.17.0 (2026-05-15)

* **Feature**: Enable TCV intake on Opportunity to improve Opportunities Hygiene and downstream revenue attribution.

# v1.16.2 (2026-04-29)

* **Dependency Update**: Update to smithy-go v1.25.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.16.1 (2026-04-17)

* **Dependency Update**: Bump smithy-go to 1.25.0 to support endpointBdd trait
* **Dependency Update**: Updated to the latest SDK module versions

# v1.16.0 (2026-03-31)

* **Feature**: Adding EURO Currency for MRR Amount

# v1.15.3 (2026-03-26)

* **Bug Fix**: Fix a bug where a recorded clock skew could persist on the client even if the client and server clock ended up realigning.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.15.2 (2026-03-13)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.15.1 (2026-03-03)

* **Dependency Update**: Bump minimum Go version to 1.24
* **Dependency Update**: Updated to the latest SDK module versions

# v1.15.0 (2026-02-24)

* **Feature**: Added support for filtering opportunities by target close date in the ListOpportunities API. You can now filter results to return opportunities with a target close date before or after a specified date, enabling more precise opportunity searches based on expected closure timelines.

# v1.14.1 (2026-02-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.14.0 (2026-02-06)

* **Feature**: Releasing AWS Opportunity Snapshots for SDK release.

# v1.13.1 (2026-01-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.13.0 (2025-12-10)

* **Feature**: Adds support for the new Project.AwsPartition field on Opportunity and AWS Opportunity Summary. Use this field to specify the AWS partition where the opportunity will be deployed.

# v1.12.0 (2025-12-08)

* **Feature**: Deal Sizing Service for AI-based deal size estimation with AWS service-level breakdown, supporting Expansion and Migration deals across Technology, and Reseller partner cohorts, including Pricing Calculator AddOn for MAP deals and funding incentives.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.11.1 (2025-12-02)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.24.0. Notably this version of the library reduces the allocation footprint of the middleware system. We observe a ~10% reduction in allocations per SDK call with this change.

# v1.11.0 (2025-12-01)

* **Feature**: New Features:
Lead Management APIs for capturing and nurturing leads
Lead invitation support for partner collaboration
Lead-to-opportunity conversion operations
AWS Marketplace OfferSets support for opportunities

# v1.10.16 (2025-11-25)

* **Bug Fix**: Add error check for endpoint param binding during auth scheme resolution to fix panic reported in #3234

# v1.10.15 (2025-11-19.2)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.14 (2025-11-12)

* **Bug Fix**: Further reduce allocation overhead when the metrics system isn't in-use.
* **Bug Fix**: Reduce allocation overhead when the client doesn't have any HTTP interceptors configured.
* **Bug Fix**: Remove blank trace spans towards the beginning of the request that added no additional information. This conveys a slight reduction in overall allocations.

# v1.10.13 (2025-11-11)

* **Bug Fix**: Return validation error if input region is not a valid host label.

# v1.10.12 (2025-11-04)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.23.2 which should convey some passive reduction of overall allocations, especially when not using the metrics system.

# v1.10.11 (2025-10-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.10 (2025-10-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.9 (2025-10-16)

* **Dependency Update**: Bump minimum Go version to 1.23.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.8 (2025-09-26)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.7 (2025-09-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.6 (2025-09-10)

* No change notes available for this release.

# v1.10.5 (2025-09-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.4 (2025-08-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.3 (2025-08-27)

* **Dependency Update**: Update to smithy-go v1.23.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.2 (2025-08-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.1 (2025-08-20)

* **Bug Fix**: Remove unused deserialization code.

# v1.10.0 (2025-08-13)

* **Feature**: Add Tagging Support for Opportunity resources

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

# v1.5.0 (2025-05-21)

* **Feature**: Modified validation to allow expectedCustomerSpend array with zero elements in Partner Opportunity operations.

# v1.4.2 (2025-04-03)

* No change notes available for this release.

# v1.4.1 (2025-03-04.2)

* **Bug Fix**: Add assurance test for operation order.

# v1.4.0 (2025-02-27)

* **Feature**: Track credential providers via User-Agent Feature ids
* **Dependency Update**: Updated to the latest SDK module versions

# v1.3.6 (2025-02-18)

* **Bug Fix**: Bump go version to 1.22
* **Dependency Update**: Updated to the latest SDK module versions

# v1.3.5 (2025-02-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.3.4 (2025-01-31)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.3.3 (2025-01-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.3.2 (2025-01-24)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.22.2.

# v1.3.1 (2025-01-17)

* **Bug Fix**: Fix bug where credentials weren't refreshed during retry loop.

# v1.3.0 (2025-01-15)

* **Feature**: Add Tagging support for ResourceSnapshotJob resources
* **Dependency Update**: Updated to the latest SDK module versions

# v1.2.2 (2025-01-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.2.1 (2024-12-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.2.0 (2024-12-05)

* **Feature**: Introducing the preview of new partner central selling APIs designed to transform how AWS partners collaborate and co-sell with multiple partners. This enables multiple partners to seamlessly engage and jointly pursue customer opportunities, fostering a new era of collaborative selling.

# v1.1.2 (2024-12-02)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.1.1 (2024-11-18)

* **Dependency Update**: Update to smithy-go v1.22.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.1.0 (2024-11-15)

* **Feature**: Announcing AWS Partner Central API for Selling: This service launch Introduces new APIs for co-selling opportunity management and related functions. Key features include notifications, a dynamic sandbox for testing, and streamlined validations.

# v1.0.0 (2024-11-14)

* **Release**: New AWS service client module
* **Feature**: Announcing AWS Partner Central API for Selling: This service launch Introduces new APIs for co-selling opportunity management and related functions. Key features include notifications, a dynamic sandbox for testing, and streamlined validations.

