# v1.57.4 (2026-12-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.57.3 (2026-12-29)

* **Dependency Update**: Update to smithy-go v1.33.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.57.2 (2026-12-28)

* **Dependency Update**: Update to smithy-go v1.33.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.57.1 (2026-12-22)

* **Dependency Update**: Update to smithy-go v1.32.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.57.0 (2026-12-17)

* **Feature**: This release lets you use names in place of IDs for fields, templates, layouts, and case rules, and reference IDs in place of case IDs. CreateCase and UpdateCase now accept top-level title, status, and customerId, GetCase can return all fields, and SLAs can have up to 50 target values.
* **Dependency Update**: Bump minimum Go version to 1.25.
* **Dependency Update**: Update to smithy-go v1.31.2.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.56.1 (2026-12-15)

* **Dependency Update**: Update to smithy-go v1.31.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.56.0 (2026-12-14)

* **Feature**: Add new cred caching refresh/invalidate behavior for in scope credential providers
* **Dependency Update**: Update to smithy-go v1.30.0.
* **Dependency Update**: Update to smithy-go v1.30.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.55.0 (2026-12-09)

* **Feature**: Build the legacy endpoint partition tables and region regular expressions lazily on first use instead of at package initialization, which reduces startup allocations and binary size.
* **Feature**: Reduce the size of generated schema code. This does not change client behavior or the exported API.

# v1.54.4 (2026-12-08)

* **Dependency Update**: Update to smithy-go v1.29.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.54.3 (2026-12-01)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.54.2 (2026-11-27)

* **Dependency Update**: Update smithy-go to v1.28.11
* **Dependency Update**: Updated to the latest SDK module versions

# v1.54.1 (2026-11-25)

* **Dependency Update**: Update to smithy-go v1.28.10.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.54.0 (2026-11-19)

* **Feature**: This release adds support for SLAs that track any single-select field, including custom fields, and for updating the target duration of an SLA with the UpdateRelatedItem API.

# v1.53.0 (2026-11-17)

* **Feature**: PutCaseEventConfiguration now supports an optional autoIncludeFields attribute on case event included data. Set it to All, System, or Custom to automatically include a category of case fields in case event data, combined as a union with any fields you list explicitly.

# v1.52.0 (2026-11-11)

* **Feature**: This release adds APIs that allow customers to merge cases to consolidate case history, and get the status of an ongoing case merge operation.

# v1.51.1 (2026-11-10)

* **Dependency Update**: Update to smithy-go v1.28.9.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.51.0 (2026-11-06)

* **Feature**: Amazon Connect Cases adds two Bulk Case Actions operations. BatchCreateRelatedItem adds a Comment-type related item to up to 100 cases per request, BatchUpdateCase updates fields (title, status, customer ID, custom) on up to 100 cases. Same domain, per-case success and failure results returned.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.50.10 (2026-11-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.50.9 (2026-11-04)

* **Dependency Update**: Update to smithy-go v1.28.8.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.50.8 (2026-10-30)

* **Bug Fix**: Fix malformed JSON when serializing nil lists or maps in union members, map values, and list elements.

# v1.50.7 (2026-10-27)

* **Dependency Update**: Update to smithy-go v1.28.7.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.50.6 (2026-10-22)

* **Bug Fix**: Update smithy-go to v1.28.6
* **Dependency Update**: Updated to the latest SDK module versions

# v1.50.5 (2026-10-19)

* **Bug Fix**: Allow lists with null values to deserialize into its zero value instead of failing

# v1.50.4 (2026-10-09.2)

* **Dependency Update**: Update to smithy-go v1.28.5.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.50.3 (2026-10-08)

* **Dependency Update**: Update to smithy-go v1.28.4.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.50.2 (2026-10-06)

* No change notes available for this release.

# v1.50.1 (2026-09-24)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.50.0 (2026-09-09)

* **Feature**: Stop registering the `retry.MetricsHeader` middleware in generated clients. The `Amz-Sdk-Request` header is now set by the retry middleware itself.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.49.0 (2026-09-04)

* **Feature**: Stop registering the `spanRetryLoop` middleware in generated clients. The retry loop's tracing span is now opened by the retry middleware itself.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.48.0 (2026-08-31.2)

* **Feature**: Stop registering the `SetCredentialSourceMiddleware` middleware in generated clients. Credential source user agent features are now set when the client's middleware stack is constructed.

# v1.47.1 (2026-08-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.47.0 (2026-08-27)

* **Feature**: Support connection read timeouts in the SDK. This is currently available on an opt-in basis by setting env `AWS_ENABLE_DEFAULT_SOCKET_TIMEOUT_2026=true`.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.46.0 (2026-08-26)

* **Feature**: Stop registering the `ComputeContentLength` middleware in generated clients. `Content-Length` is now set when the request body is set via `SetStream`.
* **Dependency Update**: Update to smithy-go v1.28.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.45.3 (2026-08-25)

* **Dependency Update**: Update to smithy-go v1.27.10.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.45.2 (2026-08-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.45.1 (2026-08-14)

* **Dependency Update**: Update to smithy-go v1.27.8.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.45.0 (2026-08-11)

* **Feature**: Enable schema-based (de)serialization for this service.

# v1.44.5 (2026-08-10)

* **Dependency Update**: Update to smithy-go v1.27.7.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.44.4 (2026-08-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.44.3 (2026-07-31.2)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.27.6 to fix various serde issues in HTTP binding services.

# v1.44.2 (2026-07-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.44.1 (2026-07-28)

* **Dependency Update**: Update to smithy-go v1.27.5.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.44.0 (2026-07-21)

* **Feature**: Add an option to clients to disable clock skew
* **Dependency Update**: Updated to the latest SDK module versions

# v1.43.1 (2026-07-13)

* No change notes available for this release.

# v1.43.0 (2026-07-06)

* **Feature**: Add request serialization snapshot tests.

# v1.42.8 (2026-07-01)

* **Bug Fix**: Bump smithy-go to 1.27.3, fix JSON encorder for document.Number, endpoint host label format validation and CBOR union serialization on new serde
* **Dependency Update**: Updated to the latest SDK module versions

# v1.42.7 (2026-06-29)

* No change notes available for this release.

# v1.42.6 (2026-06-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.42.5 (2026-06-04)

* **Dependency Update**: Update to smithy-go v1.27.1 to fix several union-related deserialization bugs in schema-serde-enabled services.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.42.4 (2026-06-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.42.3 (2026-06-02)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.42.2 (2026-05-29)

* **Dependency Update**: Update to smithy-go v1.26.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.42.1 (2026-05-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.42.0 (2026-05-27)

* **Feature**: Adding new BDD representation of endpoint ruleset

# v1.41.0 (2026-05-13)

* **Feature**: Amazon Connect Cases now supports SLA durations of up to 2 years (1,051,200 minutes), increased from the previous maximum of 90 days (129,600 minutes). This enables you to track long-running service level agreements for cases that require extended resolution timelines.

# v1.40.2 (2026-04-29)

* **Dependency Update**: Update to smithy-go v1.25.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.40.1 (2026-04-17)

* **Dependency Update**: Bump smithy-go to 1.25.0 to support endpointBdd trait
* **Dependency Update**: Updated to the latest SDK module versions

# v1.40.0 (2026-04-16)

* **Feature**: Added error handling for service quota limits

# v1.39.1 (2026-03-26)

* **Bug Fix**: Fix a bug where a recorded clock skew could persist on the client even if the client and server clock ended up realigning.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.39.0 (2026-03-23)

* **Feature**: You can now use the UpdateRelatedItem API to update the content of comments and custom related items associated with a case.

# v1.38.1 (2026-03-13)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.38.0 (2026-03-10)

* **Feature**: Added functionality for the Required and Hidden case rule types to be conditionally evaluated on up to 5 conditions.

# v1.37.1 (2026-03-03)

* **Dependency Update**: Bump minimum Go version to 1.24
* **Dependency Update**: Updated to the latest SDK module versions

# v1.37.0 (2026-02-23)

* **Feature**: SearchCases API can now accept 25 fields in the request and response as opposed to the previous limit of 10. DeleteField's hard limit of 100 fields per domain has been lifted.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.36.0 (2026-02-04)

* **Feature**: Amazon Connect Cases now supports larger, multi-line text fields with up to 4,100 characters. Administrators can use the Admin UI to select the appropriate configuration (single-line or multi-line) on a per-field basis, improving case documentation capabilities.

# v1.35.0 (2026-01-26)

* **Feature**: Amazon Connect now enables you to use tag-based access controls to define who can access specific cases. You can associate tags with case templates and configure security profiles to determine which users can access cases with those tags.

# v1.34.9 (2026-01-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.34.8 (2025-12-19)

* No change notes available for this release.

# v1.34.7 (2025-12-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.34.6 (2025-12-02)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.24.0. Notably this version of the library reduces the allocation footprint of the middleware system. We observe a ~10% reduction in allocations per SDK call with this change.

# v1.34.5 (2025-11-25)

* **Bug Fix**: Add error check for endpoint param binding during auth scheme resolution to fix panic reported in #3234

# v1.34.4 (2025-11-19.2)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.34.3 (2025-11-12)

* **Bug Fix**: Further reduce allocation overhead when the metrics system isn't in-use.
* **Bug Fix**: Reduce allocation overhead when the client doesn't have any HTTP interceptors configured.
* **Bug Fix**: Remove blank trace spans towards the beginning of the request that added no additional information. This conveys a slight reduction in overall allocations.

# v1.34.2 (2025-11-11)

* **Bug Fix**: Return validation error if input region is not a valid host label.

# v1.34.1 (2025-11-04)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.23.2 which should convey some passive reduction of overall allocations, especially when not using the metrics system.

# v1.34.0 (2025-10-31)

* **Feature**: Added two new case rule types: Parent Child Field Options (restricts child field options based on parent field value) and Hidden (controls child field visibility based on parent field value). Both enable dynamic field behavior within templates.

# v1.33.0 (2025-10-30)

* **Feature**: Update endpoint ruleset parameters casing
* **Dependency Update**: Updated to the latest SDK module versions

# v1.32.2 (2025-10-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.32.1 (2025-10-16)

* **Dependency Update**: Bump minimum Go version to 1.23.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.32.0 (2025-10-02)

* **Feature**: New Search All Related Items API enables searching related items across cases

# v1.31.0 (2025-09-30)

* **Feature**: This release adds support for two new related item types: ConnectCase for linking Amazon Connect cases and Custom for user-defined related items with configurable fields.

# v1.30.6 (2025-09-26)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.30.5 (2025-09-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.30.4 (2025-09-10)

* No change notes available for this release.

# v1.30.3 (2025-09-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.30.2 (2025-08-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.30.1 (2025-08-27)

* **Dependency Update**: Update to smithy-go v1.23.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.30.0 (2025-08-21)

* **Feature**: Remove incorrect endpoint tests
* **Dependency Update**: Updated to the latest SDK module versions

# v1.29.1 (2025-08-20)

* **Bug Fix**: Remove unused deserialization code.

# v1.29.0 (2025-08-11)

* **Feature**: Add support for configuring per-service Options via callback on global config.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.28.0 (2025-08-04)

* **Feature**: Support configurable auth scheme preferences in service clients via AWS_AUTH_SCHEME_PREFERENCE in the environment, auth_scheme_preference in the config file, and through in-code settings on LoadDefaultConfig and client constructor methods.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.27.1 (2025-07-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.27.0 (2025-07-28)

* **Feature**: Add support for HTTP interceptors.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.26.1 (2025-07-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.26.0 (2025-07-02)

* **Feature**: This release adds DeleteCase and DeleteRelatedItem APIs, which enable deleting cases and comments, undoing contact association, and removing service level agreements (SLAs) from cases. Contact center admins can use these APIs to delete cases when requested by customers and correct agent errors.

# v1.25.2 (2025-06-17)

* **Dependency Update**: Update to smithy-go v1.22.4.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.1 (2025-06-10)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.0 (2025-04-29)

* **Feature**: Introduces CustomEntity as part of the UserUnion data type. This field is used to indicate the entity who is performing the API action.

# v1.24.0 (2025-04-16)

* **Feature**: This feature provides capabilities to help track and meet service level agreements (SLAs) on cases programmatically. It allows configuring a new related item of type `Sla` on a case using CreateRelatedItem API and provides the ability to search for this new related item using SearchRelatedItems API.

# v1.23.2 (2025-04-03)

* No change notes available for this release.

# v1.23.1 (2025-03-04.2)

* **Bug Fix**: Add assurance test for operation order.

# v1.23.0 (2025-02-27)

* **Feature**: Track credential providers via User-Agent Feature ids
* **Dependency Update**: Updated to the latest SDK module versions

# v1.22.1 (2025-02-18)

* **Bug Fix**: Bump go version to 1.22
* **Dependency Update**: Updated to the latest SDK module versions

# v1.22.0 (2025-02-06)

* **Feature**: This release adds the ability to conditionally require fields on a template. Check public documentation for more information.

# v1.21.15 (2025-02-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.21.14 (2025-01-31)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.21.13 (2025-01-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.21.12 (2025-01-24)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.22.2.

# v1.21.11 (2025-01-17)

* **Bug Fix**: Fix bug where credentials weren't refreshed during retry loop.

# v1.21.10 (2025-01-15)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.21.9 (2025-01-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.21.8 (2024-12-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.21.7 (2024-12-02)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.21.6 (2024-11-18)

* **Dependency Update**: Update to smithy-go v1.22.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.21.5 (2024-11-07)

* **Bug Fix**: Adds case-insensitive handling of error message fields in service responses

# v1.21.4 (2024-11-06)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.21.3 (2024-10-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.21.2 (2024-10-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.21.1 (2024-10-07)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.21.0 (2024-10-04)

* **Feature**: Add support for HTTP client metrics.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.20.4 (2024-10-03)

* No change notes available for this release.

# v1.20.3 (2024-09-27)

* No change notes available for this release.

# v1.20.2 (2024-09-25)

* No change notes available for this release.

# v1.20.1 (2024-09-23)

* No change notes available for this release.

# v1.20.0 (2024-09-20)

* **Feature**: Add tracing and metrics support to service clients.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.19.7 (2024-09-17)

* **Bug Fix**: **BREAKFIX**: Only generate AccountIDEndpointMode config for services that use it. This is a compiler break, but removes no actual functionality, as no services currently use the account ID in endpoint resolution.

# v1.19.6 (2024-09-04)

* No change notes available for this release.

# v1.19.5 (2024-09-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.19.4 (2024-08-15)

* **Dependency Update**: Bump minimum Go version to 1.21.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.19.3 (2024-07-10.2)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.19.2 (2024-07-10)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.19.1 (2024-06-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.19.0 (2024-06-26)

* **Feature**: Support list-of-string endpoint parameter.

# v1.18.1 (2024-06-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.0 (2024-06-18)

* **Feature**: Track usage of various AWS SDK features in user-agent string.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.17.7 (2024-06-17)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.17.6 (2024-06-07)

* **Bug Fix**: Add clock skew correction on all service clients
* **Dependency Update**: Updated to the latest SDK module versions

# v1.17.5 (2024-06-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.17.4 (2024-05-23)

* No change notes available for this release.

# v1.17.3 (2024-05-16)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.17.2 (2024-05-15)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.17.1 (2024-05-08)

* **Bug Fix**: GoDoc improvement

# v1.17.0 (2024-05-03)

* **Feature**: This feature supports the release of Files related items

# v1.16.0 (2024-04-29)

* **Feature**: This feature releases DeleteField, DeletedLayout, and DeleteTemplate API's

# v1.15.4 (2024-03-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.15.3 (2024-03-18)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.15.2 (2024-03-07)

* **Bug Fix**: Remove dependency on go-cmp.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.15.1 (2024-02-23)

* **Bug Fix**: Move all common, SDK-side middleware stack ops into the service client module to prevent cross-module compatibility issues in the future.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.15.0 (2024-02-22)

* **Feature**: Add middleware stack snapshot tests.

# v1.14.2 (2024-02-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.14.1 (2024-02-20)

* **Bug Fix**: When sourcing values for a service's `EndpointParameters`, the lack of a configured region (i.e. `options.Region == ""`) will now translate to a `nil` value for `EndpointParameters.Region` instead of a pointer to the empty string `""`. This will result in a much more explicit error when calling an operation instead of an obscure hostname lookup failure.

# v1.14.0 (2024-02-13)

* **Feature**: Bump minimum Go version to 1.20 per our language support policy.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.13.0 (2024-01-22)

* **Feature**: This release adds the ability to view audit history on a case and introduces a new parameter, performedBy, for CreateCase and UpdateCase API's.

# v1.12.6 (2024-01-04)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.12.5 (2023-12-08)

* **Bug Fix**: Reinstate presence of default Retryer in functional options, but still respect max attempts set therein.

# v1.12.4 (2023-12-07)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.12.3 (2023-12-06)

* **Bug Fix**: Restore pre-refactor auth behavior where all operations could technically be performed anonymously.

# v1.12.2 (2023-12-01)

* **Bug Fix**: Correct wrapping of errors in authentication workflow.
* **Bug Fix**: Correctly recognize cache-wrapped instances of AnonymousCredentials at client construction.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.12.1 (2023-11-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.12.0 (2023-11-29)

* **Feature**: Expose Options() accessor on service clients.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.11.5 (2023-11-28.2)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.11.4 (2023-11-28)

* **Bug Fix**: Respect setting RetryMaxAttempts in functional options at client construction.

# v1.11.3 (2023-11-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.11.2 (2023-11-15)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.11.1 (2023-11-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.11.0 (2023-11-08)

* **Feature**: This release adds the ability to add/view comment authors through CreateRelatedItem and SearchRelatedItems API. For more information see https://docs.aws.amazon.com/cases/latest/APIReference/Welcome.html

# v1.10.0 (2023-11-01)

* **Feature**: Adds support for configured endpoints via environment variables and the AWS shared configuration file.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.9.0 (2023-10-31)

* **Feature**: **BREAKING CHANGE**: Bump minimum go version to 1.19 per the revised [go version support policy](https://aws.amazon.com/blogs/developer/aws-sdk-for-go-aligns-with-go-release-policy-on-supported-runtimes/).
* **Dependency Update**: Updated to the latest SDK module versions

# v1.8.0 (2023-10-25)

* **Feature**: Increase maximum length of CommentBody to 3000, and increase maximum length of StringValue to 1500

# v1.7.2 (2023-10-12)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.7.1 (2023-10-06)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.7.0 (2023-09-18)

* **Announcement**: [BREAKFIX] Change in MaxResults datatype from value to pointer type in cognito-sync service.
* **Feature**: Adds several endpoint ruleset changes across all models: smaller rulesets, removed non-unique regional endpoints, fixes FIPS and DualStack endpoints, and make region not required in SDK::Endpoint. Additional breakfix to cognito-sync field.

# v1.6.5 (2023-08-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.4 (2023-08-18)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.3 (2023-08-17)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.2 (2023-08-07)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.1 (2023-08-01)

* No change notes available for this release.

# v1.6.0 (2023-07-31)

* **Feature**: Adds support for smithy-modeled endpoint resolution. A new rules-based endpoint resolution will be added to the SDK which will supercede and deprecate existing endpoint resolution. Specifically, EndpointResolver will be deprecated while BaseEndpoint and EndpointResolverV2 will take its place. For more information, please see the Endpoints section in our Developer Guide.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.5.1 (2023-07-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.5.0 (2023-07-20.2)

* **Feature**: This release adds the ability to assign a case to a queue or user.

# v1.4.3 (2023-07-13)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.4.2 (2023-06-15)

* No change notes available for this release.

# v1.4.1 (2023-06-13)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.4.0 (2023-05-19)

* **Feature**: This release adds the ability to create fields with type Url through the CreateField API. For more information see https://docs.aws.amazon.com/cases/latest/APIReference/Welcome.html

# v1.3.6 (2023-05-04)

* No change notes available for this release.

# v1.3.5 (2023-04-24)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.3.4 (2023-04-10)

* No change notes available for this release.

# v1.3.3 (2023-04-07)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.3.2 (2023-03-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.3.1 (2023-03-10)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.3.0 (2023-02-24)

* **Feature**: This release adds the ability to delete domains through the DeleteDomain API. For more information see https://docs.aws.amazon.com/cases/latest/APIReference/Welcome.html

# v1.2.6 (2023-02-22)

* **Bug Fix**: Prevent nil pointer dereference when retrieving error codes.

# v1.2.5 (2023-02-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.2.4 (2023-02-16)

* No change notes available for this release.

# v1.2.3 (2023-02-15)

* **Announcement**: When receiving an error response in restJson-based services, an incorrect error type may have been returned based on the content of the response. This has been fixed via PR #2012 tracked in issue #1910.
* **Bug Fix**: Correct error type parsing for restJson services.

# v1.2.2 (2023-02-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.2.1 (2023-01-26)

* No change notes available for this release.

# v1.2.0 (2023-01-05)

* **Feature**: Add `ErrorCodeOverride` field to all error structs (aws/smithy-go#401).

# v1.1.2 (2022-12-15)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.1.1 (2022-12-02)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.1.0 (2022-11-09)

* **Feature**: This release adds the ability to disable templates through the UpdateTemplate API. Disabling templates prevents customers from creating cases using the template. For more information see https://docs.aws.amazon.com/cases/latest/APIReference/Welcome.html

# v1.0.2 (2022-10-24)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.1 (2022-10-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0 (2022-10-04)

* **Release**: New AWS service client module
* **Feature**: This release adds APIs for Amazon Connect Cases. Cases allows your agents to quickly track and manage customer issues that require multiple interactions, follow-up tasks, and teams in your contact center.  For more information, see https://docs.aws.amazon.com/cases/latest/APIReference/Welcome.html

