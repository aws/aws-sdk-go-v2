# v1.37.5 (2026-12-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.37.4 (2026-12-29)

* **Dependency Update**: Update to smithy-go v1.33.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.37.3 (2026-12-28)

* **Dependency Update**: Update to smithy-go v1.33.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.37.2 (2026-12-22)

* **Dependency Update**: Update to smithy-go v1.32.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.37.1 (2026-12-17)

* **Dependency Update**: Bump minimum Go version to 1.25.
* **Dependency Update**: Update to smithy-go v1.31.2.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.37.0 (2026-12-15)

* **Feature**: Support for PrincipalPurchaseAgreement type and Commitment term
* **Dependency Update**: Update to smithy-go v1.31.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.36.0 (2026-12-14)

* **Feature**: Add new cred caching refresh/invalidate behavior for in scope credential providers
* **Dependency Update**: Update to smithy-go v1.30.0.
* **Dependency Update**: Update to smithy-go v1.30.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.35.0 (2026-12-10)

* **Feature**: This release adds invoiceDescription and invoiceId to the AWS Marketplace payment request APIs. Variable payment terms now return paymentRequestApprovalStrategies. GetAgreementRequestApprovalPlans returns the policySource of each buyer approval plan, and organization admins can now call it.

# v1.34.0 (2026-12-09)

* **Feature**: Build the legacy endpoint partition tables and region regular expressions lazily on first use instead of at package initialization, which reduces startup allocations and binary size.
* **Feature**: Reduce the size of generated schema code. This does not change client behavior or the exported API.

# v1.33.2 (2026-12-08)

* **Dependency Update**: Update to smithy-go v1.29.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.33.1 (2026-12-01)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.33.0 (2026-11-27)

* **Feature**: This release adds per-Region pricing to AWS Marketplace usage-based pricing terms. Rate card items can now include Region-specific price overrides. When a Regional price is present for an AWS Region, it replaces the default price for that dimension.
* **Dependency Update**: Update smithy-go to v1.28.11
* **Dependency Update**: Updated to the latest SDK module versions

# v1.32.1 (2026-11-25)

* **Dependency Update**: Update to smithy-go v1.28.10.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.32.0 (2026-11-17)

* **Feature**: Adds buyer agreement request and approval APIs. Buyers can get, list and cancel agreement requests and start approvals, which organization administrators approve or reject. Buyers can share a contact when they create an agreement request, and sellers can retrieve it with GetAgreementContacts.

# v1.31.0 (2026-11-10)

* **Feature**: This release adds the freeTrialSummary.trialEndTime field to DescribeAgreement and the freeTrialEndTime field to SearchAgreements results, so you can see when an agreement's free trial ends.
* **Dependency Update**: Update to smithy-go v1.28.9.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.30.8 (2026-11-06)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.30.7 (2026-11-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.30.6 (2026-11-04)

* **Dependency Update**: Update to smithy-go v1.28.8.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.30.5 (2026-10-30)

* **Bug Fix**: Fix malformed JSON when serializing nil lists or maps in union members, map values, and list elements.

# v1.30.4 (2026-10-27)

* **Dependency Update**: Update to smithy-go v1.28.7.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.30.3 (2026-10-22)

* **Bug Fix**: Update smithy-go to v1.28.6
* **Dependency Update**: Updated to the latest SDK module versions

# v1.30.2 (2026-10-19)

* **Bug Fix**: Allow lists with null values to deserialize into its zero value instead of failing

# v1.30.1 (2026-10-09.2)

* **Dependency Update**: Update to smithy-go v1.28.5.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.30.0 (2026-10-08)

* **Feature**: Enable schema-based (de)serialization for this service.
* **Feature**: This release adds Smithy RPC v2 CBOR as an additional protocol alongside the existing AWS JSON 1.0. The SDK will prioritize its most performant protocol.
* **Dependency Update**: Update to smithy-go v1.28.4.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.29.0 (2026-10-06)

* **Feature**: Enable schema-based (de)serialization for this service.

# v1.28.0 (2026-09-24)

* **Feature**: Enable schema-based (de)serialization for this service.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.27.0 (2026-09-21)

* **Feature**: Enable schema-based (de)serialization for this service.

# v1.26.0 (2026-09-09)

* **Feature**: Stop registering the `retry.MetricsHeader` middleware in generated clients. The `Amz-Sdk-Request` header is now set by the retry middleware itself.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.0 (2026-09-04)

* **Feature**: Stop registering the `spanRetryLoop` middleware in generated clients. The retry loop's tracing span is now opened by the retry middleware itself.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.24.0 (2026-09-01)

* **Feature**: This release adds renewal support for AWS Marketplace private offers. Agreements report whether they renew and, if not, why. Renewal terms add price increases, renewal limits, renewal decision deadlines, and payment schedule templates. SearchAgreements adds filters.

# v1.23.0 (2026-08-31.2)

* **Feature**: Stop registering the `SetCredentialSourceMiddleware` middleware in generated clients. Credential source user agent features are now set when the client's middleware stack is constructed.

# v1.22.1 (2026-08-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.22.0 (2026-08-27)

* **Feature**: Support connection read timeouts in the SDK. This is currently available on an opt-in basis by setting env `AWS_ENABLE_DEFAULT_SOCKET_TIMEOUT_2026=true`.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.21.0 (2026-08-26)

* **Feature**: Stop registering the `ComputeContentLength` middleware in generated clients. `Content-Length` is now set when the request body is set via `SetStream`.
* **Dependency Update**: Update to smithy-go v1.28.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.20.4 (2026-08-25)

* **Dependency Update**: Update to smithy-go v1.27.10.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.20.3 (2026-08-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.20.2 (2026-08-14)

* **Dependency Update**: Update to smithy-go v1.27.8.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.20.1 (2026-08-10)

* **Dependency Update**: Update to smithy-go v1.27.7.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.20.0 (2026-08-06)

* **Feature**: GetAgreementTerms now returns a new term variant in AcceptedTerm, netPaymentTerm, with a paymentDuePeriod field (example "P30D").

# v1.19.4 (2026-08-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.19.3 (2026-07-31.2)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.27.6 to fix various serde issues in HTTP binding services.

# v1.19.2 (2026-07-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.19.1 (2026-07-28)

* **Dependency Update**: Update to smithy-go v1.27.5.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.19.0 (2026-07-21)

* **Feature**: Add an option to clients to disable clock skew
* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.1 (2026-07-13)

* No change notes available for this release.

# v1.18.0 (2026-07-06)

* **Feature**: Add request serialization snapshot tests.

# v1.17.8 (2026-07-01)

* **Bug Fix**: Bump smithy-go to 1.27.3, fix JSON encorder for document.Number, endpoint host label format validation and CBOR union serialization on new serde
* **Dependency Update**: Updated to the latest SDK module versions

# v1.17.7 (2026-06-29)

* No change notes available for this release.

# v1.17.6 (2026-06-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.17.5 (2026-06-05.2)

* **Bug Fix**: Undo the initial wave of schema-serde releases due to several customer-reported regressions.

# v1.17.4 (2026-06-04.2)

* **Bug Fix**: Fixed a schema-serde bug where required, default-value input members weren't serialized.

# v1.17.3 (2026-06-04)

* **Dependency Update**: Update to smithy-go v1.27.1 to fix several union-related deserialization bugs in schema-serde-enabled services.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.17.2 (2026-06-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.17.1 (2026-06-02)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.17.0 (2026-06-01)

* **Feature**: Adding Entitlements in SearchAgreements Response

# v1.16.2 (2026-05-29)

* **Dependency Update**: Update to smithy-go v1.26.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.16.1 (2026-05-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.16.0 (2026-05-26)

* **Feature**: Adding new BDD representation of endpoint ruleset

# v1.15.0 (2026-05-05)

* **Feature**: With this release, Agreements API provides a programmatic way to generate quotes, accept offers, track charges and entitlements, manage renewals and cancellations, and streamline operations entirely through APIs without navigating to the AWS Marketplace website or AWS Management Console.

# v1.14.2 (2026-04-29)

* **Dependency Update**: Update to smithy-go v1.25.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.14.1 (2026-04-17)

* **Dependency Update**: Bump smithy-go to 1.25.0 to support endpointBdd trait
* **Dependency Update**: Updated to the latest SDK module versions

# v1.14.0 (2026-03-31)

* **Feature**: This release adds 8 new APIs for AWS Marketplace sellers. 4 APIs for Cancellations (Send, List, Get, Cancel action on AgreementCancellationRequest), 3 APIs for Billing Adjustments (BatchCreate, List, Get action on BillingAdjustmentRequest), and 1 API to List Invoices (ListAgreementInvoiceLineItems)

# v1.13.1 (2026-03-26)

* **Bug Fix**: Fix a bug where a recorded clock skew could persist on the client even if the client and server clock ended up realigning.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.13.0 (2026-03-25)

* **Feature**: The Variable Payments APIs enable AWS Marketplace Sellers to perform manage their payment requests (send, get, list, cancel).

# v1.12.9 (2026-03-13)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.12.8 (2026-03-03)

* **Dependency Update**: Bump minimum Go version to 1.24
* **Dependency Update**: Updated to the latest SDK module versions

# v1.12.7 (2026-02-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.12.6 (2026-01-15)

* No change notes available for this release.

# v1.12.5 (2026-01-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.12.4 (2025-12-19)

* No change notes available for this release.

# v1.12.3 (2025-12-09)

* No change notes available for this release.

# v1.12.2 (2025-12-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.12.1 (2025-12-02)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.24.0. Notably this version of the library reduces the allocation footprint of the middleware system. We observe a ~10% reduction in allocations per SDK call with this change.

# v1.12.0 (2025-12-01)

* **Feature**: This release supports 1/multi-product transactions via offer sets. DescribeAgreement and SearchAgreements APIs now return offer set IDs. SearchAgreements also supports filtering by offer set ID and 2/variable payment pricing terms will be returned through GetAgreementTerms.

# v1.11.14 (2025-11-25)

* **Bug Fix**: Add error check for endpoint param binding during auth scheme resolution to fix panic reported in #3234

# v1.11.13 (2025-11-19.2)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.11.12 (2025-11-12)

* **Bug Fix**: Further reduce allocation overhead when the metrics system isn't in-use.
* **Bug Fix**: Reduce allocation overhead when the client doesn't have any HTTP interceptors configured.
* **Bug Fix**: Remove blank trace spans towards the beginning of the request that added no additional information. This conveys a slight reduction in overall allocations.

# v1.11.11 (2025-11-11)

* **Bug Fix**: Return validation error if input region is not a valid host label.

# v1.11.10 (2025-11-04)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.23.2 which should convey some passive reduction of overall allocations, especially when not using the metrics system.

# v1.11.9 (2025-10-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.11.8 (2025-10-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.11.7 (2025-10-16)

* **Dependency Update**: Bump minimum Go version to 1.23.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.11.6 (2025-09-26)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.11.5 (2025-09-23)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.11.4 (2025-09-10)

* No change notes available for this release.

# v1.11.3 (2025-09-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.11.2 (2025-08-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.11.1 (2025-08-27)

* **Dependency Update**: Update to smithy-go v1.23.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.11.0 (2025-08-21)

* **Feature**: Remove incorrect endpoint tests
* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.1 (2025-08-20)

* **Bug Fix**: Remove unused deserialization code.

# v1.10.0 (2025-08-11)

* **Feature**: Add support for configuring per-service Options via callback on global config.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.9.0 (2025-08-04)

* **Feature**: Support configurable auth scheme preferences in service clients via AWS_AUTH_SCHEME_PREFERENCE in the environment, auth_scheme_preference in the config file, and through in-code settings on LoadDefaultConfig and client constructor methods.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.8.1 (2025-07-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.8.0 (2025-07-28)

* **Feature**: Add support for HTTP interceptors.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.7.6 (2025-07-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.7.5 (2025-06-17)

* **Dependency Update**: Update to smithy-go v1.22.4.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.7.4 (2025-06-10)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.7.3 (2025-04-03)

* No change notes available for this release.

# v1.7.2 (2025-03-18)

* No change notes available for this release.

# v1.7.1 (2025-03-04.2)

* **Bug Fix**: Add assurance test for operation order.

# v1.7.0 (2025-02-27)

* **Feature**: Track credential providers via User-Agent Feature ids
* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.17 (2025-02-18)

* **Bug Fix**: Bump go version to 1.22
* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.16 (2025-02-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.15 (2025-01-31)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.14 (2025-01-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.13 (2025-01-24)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.22.2.

# v1.6.12 (2025-01-17)

* **Bug Fix**: Fix bug where credentials weren't refreshed during retry loop.

# v1.6.11 (2025-01-15)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.10 (2025-01-09)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.9 (2024-12-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.8 (2024-12-10)

* No change notes available for this release.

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

# v1.5.4 (2024-10-03)

* No change notes available for this release.

# v1.5.3 (2024-09-27)

* No change notes available for this release.

# v1.5.2 (2024-09-25)

* No change notes available for this release.

# v1.5.1 (2024-09-23)

* No change notes available for this release.

# v1.5.0 (2024-09-20)

* **Feature**: Add tracing and metrics support to service clients.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.4.7 (2024-09-17)

* **Bug Fix**: **BREAKFIX**: Only generate AccountIDEndpointMode config for services that use it. This is a compiler break, but removes no actual functionality, as no services currently use the account ID in endpoint resolution.

# v1.4.6 (2024-09-04)

* No change notes available for this release.

# v1.4.5 (2024-09-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.4.4 (2024-08-15)

* **Dependency Update**: Bump minimum Go version to 1.21.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.4.3 (2024-07-10.2)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.4.2 (2024-07-10)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.4.1 (2024-06-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.4.0 (2024-06-26)

* **Feature**: Support list-of-string endpoint parameter.

# v1.3.1 (2024-06-19)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.3.0 (2024-06-18)

* **Feature**: Track usage of various AWS SDK features in user-agent string.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.2.11 (2024-06-17)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.2.10 (2024-06-07)

* **Bug Fix**: Add clock skew correction on all service clients
* **Dependency Update**: Updated to the latest SDK module versions

# v1.2.9 (2024-06-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.2.8 (2024-05-23)

* No change notes available for this release.

# v1.2.7 (2024-05-16)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.2.6 (2024-05-15)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.2.5 (2024-05-08)

* **Bug Fix**: GoDoc improvement

# v1.2.4 (2024-03-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.2.3 (2024-03-18)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.2.2 (2024-03-07)

* **Bug Fix**: Remove dependency on go-cmp.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.2.1 (2024-02-23)

* **Bug Fix**: Move all common, SDK-side middleware stack ops into the service client module to prevent cross-module compatibility issues in the future.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.2.0 (2024-02-22)

* **Feature**: Add middleware stack snapshot tests.

# v1.1.3 (2024-02-21)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.1.2 (2024-02-20)

* **Bug Fix**: When sourcing values for a service's `EndpointParameters`, the lack of a configured region (i.e. `options.Region == ""`) will now translate to a `nil` value for `EndpointParameters.Region` instead of a pointer to the empty string `""`. This will result in a much more explicit error when calling an operation instead of an obscure hostname lookup failure.

# v1.1.1 (2024-02-15)

* **Bug Fix**: Correct failure to determine the error type in awsJson services that could occur when errors were modeled with a non-string `code` field.

# v1.1.0 (2024-02-13)

* **Feature**: Bump minimum Go version to 1.20 per our language support policy.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.5 (2024-01-04)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.4 (2023-12-08)

* **Bug Fix**: Reinstate presence of default Retryer in functional options, but still respect max attempts set therein.

# v1.0.3 (2023-12-07)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.2 (2023-12-06)

* **Bug Fix**: Restore pre-refactor auth behavior where all operations could technically be performed anonymously.

# v1.0.1 (2023-12-01)

* **Bug Fix**: Correct wrapping of errors in authentication workflow.
* **Bug Fix**: Correctly recognize cache-wrapped instances of AnonymousCredentials at client construction.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0 (2023-11-30)

* **Release**: New AWS service client module
* **Feature**: The AWS Marketplace Agreement Service provides an API interface that helps AWS Marketplace sellers manage their agreements, including listing, filtering, and viewing details about their agreements.
* **Dependency Update**: Updated to the latest SDK module versions

