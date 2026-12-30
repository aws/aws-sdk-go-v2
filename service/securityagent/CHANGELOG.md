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

* **Feature**: This release exposes additional per-job metadata within code remediation tasks.

# v1.30.0 (2026-11-18)

* **Feature**: This release adds support for resuming a paused penetration test job from its last saved checkpoint.

# v1.29.0 (2026-11-12)

* **Feature**: Adds support for cleanup strategy in CreatePentestInput and UpdatePentestInput.

# v1.28.2 (2026-11-10)

* **Dependency Update**: Update to smithy-go v1.28.9.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.28.1 (2026-11-06)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.28.0 (2026-11-05)

* **Feature**: Adds support for IAM Identity Center groups as Agent Space members. CreateMembership, DeleteMembership, and ListMemberships now accept the GROUP member type. ListMemberships can filter by USER, GROUP, or ALL, and returns group display name and description.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.27.2 (2026-11-04)

* **Dependency Update**: Update to smithy-go v1.28.8.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.27.1 (2026-10-30)

* **Bug Fix**: Fix malformed JSON when serializing nil lists or maps in union members, map values, and list elements.

# v1.27.0 (2026-10-28)

* **Feature**: Adds support for attaching client certificates for mutual TLS (mTLS) authentication to penetration test target endpoints via the new ClientCertificates field on Assets, enabling pentesting of endpoints that require client certificate authentication.

# v1.26.0 (2026-10-27)

* **Feature**: Enable schema-based (de)serialization for this service.
* **Dependency Update**: Update to smithy-go v1.28.7.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.1 (2026-10-22)

* **Bug Fix**: Update smithy-go to v1.28.6
* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.0 (2026-10-12)

* **Feature**: Adds support for Jira integration provider in AWS Security Agent.

# v1.24.1 (2026-10-09.2)

* **Dependency Update**: Update to smithy-go v1.28.5.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.24.0 (2026-10-09)

* **Feature**: Adds a test scope field to specify whether a pentest targets a web application or a generative AI application.

# v1.23.0 (2026-10-08)

* **Feature**: Include model field for suggested remediation steps as part of findings
* **Dependency Update**: Update to smithy-go v1.28.4.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.22.1 (2026-10-06)

* No change notes available for this release.

# v1.22.0 (2026-10-02)

* **Feature**: Adds trigger filters that control which pull request events, target branches, and labels start an automatic code review.

# v1.21.0 (2026-09-29)

* **Feature**: Adds support for Azure DevOps and Bitbucket Data Center integration providers.

# v1.20.0 (2026-09-28)

* **Feature**: Run automated penetration tests directly from your CI-CD pipeline to scan code changes before they ship, gating deployments on the findings

# v1.19.0 (2026-09-25)

* **Feature**: This release adds the ListActorMessages operation, which returns the multi-factor authentication messages received at an actor's server-generated email address

# v1.18.0 (2026-09-24)

* **Feature**: Added support for Confluence export, enabling customers to publish security findings to Confluence pages.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.17.0 (2026-09-09)

* **Feature**: Stop registering the `retry.MetricsHeader` middleware in generated clients. The `Amz-Sdk-Request` header is now set by the retry middleware itself.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.16.0 (2026-09-04)

* **Feature**: Stop registering the `spanRetryLoop` middleware in generated clients. The retry loop's tracing span is now opened by the retry middleware itself.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.15.0 (2026-08-31.2)

* **Feature**: Stop registering the `SetCredentialSourceMiddleware` middleware in generated clients. Credential source user agent features are now set when the client's middleware stack is constructed.

# v1.14.1 (2026-08-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.14.0 (2026-08-27)

* **Feature**: Support connection read timeouts in the SDK. This is currently available on an opt-in basis by setting env `AWS_ENABLE_DEFAULT_SOCKET_TIMEOUT_2026=true`.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.13.0 (2026-08-26)

* **Feature**: Stop registering the `ComputeContentLength` middleware in generated clients. `Content-Length` is now set when the request body is set via `SetStream`.
* **Dependency Update**: Update to smithy-go v1.28.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.12.1 (2026-08-25)

* **Dependency Update**: Update to smithy-go v1.27.10.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.12.0 (2026-08-24)

* **Feature**: Adding private and self-signed certificate configuration support for penetration tests

# v1.11.2 (2026-08-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.11.1 (2026-08-14)

* **Dependency Update**: Update to smithy-go v1.27.8.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.11.0 (2026-08-13)

* **Feature**: Add support for setting a maximum task-hour budget cap on penetration tests and code reviews, and for revalidating previously reported findings via a new REVALIDATION job type.

# v1.10.1 (2026-08-10)

* **Dependency Update**: Update to smithy-go v1.27.7.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.0 (2026-08-07)

* **Feature**: Added enableEmailMfa input field on Actor to enable email-based MFA during penetration tests. When enabled, a server-generated mfaForwardingAddress is returned. Set up a forwarding rule in your email provider to forward MFA emails to this address so the agent can complete email-based MFA login flows

# v1.9.2 (2026-08-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.9.1 (2026-07-31.2)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.27.6 to fix various serde issues in HTTP binding services.

# v1.9.0 (2026-07-30)

* **Feature**: Adds support for providing a branch override when configured integrated repositories

# v1.8.2 (2026-07-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.8.1 (2026-07-28)

* **Dependency Update**: Update to smithy-go v1.27.5.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.8.0 (2026-07-27)

* **Feature**: AWS Security Agent adds a new task hours field that reflects the active work done for a task.

# v1.7.0 (2026-07-21)

* **Feature**: Add an option to clients to disable clock skew
* **Dependency Update**: Updated to the latest SDK module versions

# v1.6.1 (2026-07-13)

* No change notes available for this release.

# v1.6.0 (2026-07-06)

* **Feature**: Add request serialization snapshot tests.

# v1.5.2 (2026-07-01)

* **Bug Fix**: Bump smithy-go to 1.27.3, fix JSON encorder for document.Number, endpoint host label format validation and CBOR union serialization on new serde
* **Dependency Update**: Updated to the latest SDK module versions

# v1.5.1 (2026-06-29)

* No change notes available for this release.

# v1.5.0 (2026-06-17)

* **Feature**: Updated AWS Security Agent SDK model with new APIs for threat modeling, code review, security requirements, and additional integration providers.

# v1.4.6 (2026-06-08)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.4.5 (2026-06-05.2)

* **Bug Fix**: Undo the initial wave of schema-serde releases due to several customer-reported regressions.

# v1.4.4 (2026-06-04)

* **Dependency Update**: Update to smithy-go v1.27.1 to fix several union-related deserialization bugs in schema-serde-enabled services.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.4.3 (2026-06-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.4.2 (2026-06-02)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.4.1 (2026-05-29)

* **Dependency Update**: Update to smithy-go v1.26.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.4.0 (2026-05-28)

* **Feature**: Adding new BDD representation of endpoint ruleset
* **Dependency Update**: Updated to the latest SDK module versions

# v1.3.0 (2026-05-22)

* **Feature**: Adds support for verification scripts on penetration test findings. Customers can now download executable scripts to independently reproduce confirmed vulnerabilities, with instructions and required environment variables provided for each finding.

# v1.2.0 (2026-05-13)

* **Feature**: Add support for code reviews, a new resource type that enables automated security-focused static analysis of source code repositories.

# v1.1.0 (2026-05-04)

* **Feature**: AWS Security Agent is adding a new target domain verification method for private VPC penetration testing. Additionally, the target domain resource will now have a verification status reason field to surface additional details about domain verification

# v1.0.2 (2026-04-29)

* **Dependency Update**: Update to smithy-go v1.25.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.1 (2026-04-17)

* **Dependency Update**: Bump smithy-go to 1.25.0 to support endpointBdd trait
* **Dependency Update**: Updated to the latest SDK module versions

# v1.0.0 (2026-03-31)

* **Release**: New AWS service client module
* **Feature**: AWS Security Agent is a service that proactively secures applications throughout the development lifecycle with automated security reviews and on-demand penetration testing.

