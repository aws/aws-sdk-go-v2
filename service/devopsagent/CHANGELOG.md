# v1.30.4 (2026-12-30)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.30.3 (2026-12-29)

* **Dependency Update**: Update to smithy-go v1.33.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.30.2 (2026-12-28)

* **Dependency Update**: Update to smithy-go v1.33.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.30.1 (2026-12-22)

* **Dependency Update**: Update to smithy-go v1.32.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.30.0 (2026-12-17)

* **Feature**: AWS DevOps Agent is now AWS Ops Agent. This release updates the service name in the SDK and API documentation. Service identifiers, endpoints, and SDK client names are unchanged.
* **Dependency Update**: Bump minimum Go version to 1.25.
* **Dependency Update**: Update to smithy-go v1.31.2.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.29.0 (2026-12-15)

* **Feature**: Adds notification policies. Set notificationPolicy on AssociateService or UpdateAssociation to turn off an integration's notifications or filter them by priority, triage outcome and source.
* **Dependency Update**: Update to smithy-go v1.31.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.28.0 (2026-12-14)

* **Feature**: Add new cred caching refresh/invalidate behavior for in scope credential providers
* **Dependency Update**: Update to smithy-go v1.30.0.
* **Dependency Update**: Update to smithy-go v1.30.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.27.0 (2026-12-09)

* **Feature**: Build the legacy endpoint partition tables and region regular expressions lazily on first use instead of at package initialization, which reduces startup allocations and binary size.
* **Feature**: Reduce the size of generated schema code. This does not change client behavior or the exported API.

# v1.26.1 (2026-12-08)

* **Dependency Update**: Update to smithy-go v1.29.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.26.0 (2026-12-02)

* **Feature**: AWS DevOps Agent adds Agent Space constellations, letting you link Agent Spaces as lead, member, dependency, or consumer so their agents can coordinate investigations across teams.

# v1.25.3 (2026-12-01)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.2 (2026-11-27)

* **Dependency Update**: Update smithy-go to v1.28.11
* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.1 (2026-11-25)

* **Dependency Update**: Update to smithy-go v1.28.10.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.25.0 (2026-11-19)

* **Feature**: AWS DevOps Agent adds AWS Organizations support so that agent spaces can monitor member accounts across an organizational unit.

# v1.24.0 (2026-11-17)

* **Feature**: AWS DevOps Agent adds Code Change Risk Analysis capability and task types, and GetChat and UpdateChat operations to rename, archive, and unarchive chats and filter ListChats by archive status.

# v1.23.0 (2026-11-13)

* **Feature**: AWS DevOps Agent adds bidirectional communication for Microsoft Teams associations. Set msteams.bidirectional with an IAM role so the agent answers mentions in your Teams channels.

# v1.22.6 (2026-11-10)

* **Dependency Update**: Update to smithy-go v1.28.9.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.22.5 (2026-11-06)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.22.4 (2026-11-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.22.3 (2026-11-04)

* **Dependency Update**: Update to smithy-go v1.28.8.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.22.2 (2026-10-30)

* **Bug Fix**: Fix malformed JSON when serializing nil lists or maps in union members, map values, and list elements.

# v1.22.1 (2026-10-27)

* **Dependency Update**: Update to smithy-go v1.28.7.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.22.0 (2026-10-22)

* **Feature**: Enable schema-based (de)serialization for this service.
* **Bug Fix**: Update smithy-go to v1.28.6
* **Dependency Update**: Updated to the latest SDK module versions

# v1.21.0 (2026-10-21)

* **Feature**: Adds support for Microsoft Teams as a notification service. Associations can now be created and updated with a Microsoft Teams team and channel configuration using the DevOps Agent API and SDKs.
* **Feature**: Enable schema-based (de)serialization for this service.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.20.0 (2026-10-20)

* **Feature**: Enable schema-based (de)serialization for this service.

# v1.19.0 (2026-10-12)

* **Feature**: Adds support for the includedData field in GetAgentSpace and ListAgentSpaces APIs

# v1.18.1 (2026-10-09.2)

* **Dependency Update**: Update to smithy-go v1.28.5.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.18.0 (2026-10-08)

* **Feature**: Adds release management associations with private network access to AWS DevOps Agent, and a releaseManagementAssociationId field on GitHub and GitLab associations. This helps release management agents (Release-readiness review and Release Testing) access customer resources that are behind a VPC.
* **Dependency Update**: Update to smithy-go v1.28.4.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.17.2 (2026-10-06)

* No change notes available for this release.

# v1.17.1 (2026-09-24)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.17.0 (2026-09-09)

* **Feature**: Stop registering the `retry.MetricsHeader` middleware in generated clients. The `Amz-Sdk-Request` header is now set by the retry middleware itself.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.16.0 (2026-09-04)

* **Feature**: Stop registering the `spanRetryLoop` middleware in generated clients. The retry loop's tracing span is now opened by the retry middleware itself.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.15.0 (2026-08-31.2)

* **Feature**: Stop registering the `SetCredentialSourceMiddleware` middleware in generated clients. Credential source user agent features are now set when the client's middleware stack is constructed.

# v1.14.0 (2026-08-31)

* **Feature**: Adds support for Slack bidirectional communication configuration in AWS DevOps Agent agent spaces.

# v1.13.1 (2026-08-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.13.0 (2026-08-27)

* **Feature**: Support connection read timeouts in the SDK. This is currently available on an opt-in basis by setting env `AWS_ENABLE_DEFAULT_SOCKET_TIMEOUT_2026=true`.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.12.0 (2026-08-26)

* **Feature**: AWS DevOps Agent now supports trigger filter groups for Release Readiness Review, letting you control when the capability auto-triggers based on webhook events and target branches.
* **Feature**: Stop registering the `ComputeContentLength` middleware in generated clients. `Content-Length` is now set when the request body is set via `SetStream`.
* **Dependency Update**: Update to smithy-go v1.28.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.11.0 (2026-08-25)

* **Feature**: Adds the UpdateApprovalAction API for resolving agent action approvals in AWS DevOps Agent agent spaces.
* **Dependency Update**: Update to smithy-go v1.27.10.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.7 (2026-08-20)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.6 (2026-08-14)

* **Dependency Update**: Update to smithy-go v1.27.8.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.5 (2026-08-10)

* **Dependency Update**: Update to smithy-go v1.27.7.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.4 (2026-08-05)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.3 (2026-07-31.2)

* **Dependency Update**: Updated to the latest SDK module versions
* **Dependency Update**: Upgrade to smithy-go v1.27.6 to fix various serde issues in HTTP binding services.

# v1.10.2 (2026-07-29)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.1 (2026-07-28)

* **Dependency Update**: Update to smithy-go v1.27.5.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.10.0 (2026-07-21)

* **Feature**: Add an option to clients to disable clock skew
* **Dependency Update**: Updated to the latest SDK module versions

# v1.9.1 (2026-07-13)

* No change notes available for this release.

# v1.9.0 (2026-07-06)

* **Feature**: Add request serialization snapshot tests.

# v1.8.2 (2026-07-01)

* **Bug Fix**: Bump smithy-go to 1.27.3, fix JSON encorder for document.Number, endpoint host label format validation and CBOR union serialization on new serde
* **Dependency Update**: Updated to the latest SDK module versions

# v1.8.1 (2026-06-29)

* No change notes available for this release.

# v1.8.0 (2026-06-17)

* **Feature**: Adds support for Remote A2A (Agent-to-Agent) agent registration and management. Adds new Release Readiness Review and Release Testing capabilities. Adds support for Git managed skills in AWS DevOps Agent.

# v1.7.0 (2026-06-12)

* **Feature**: Adds support for Trigger CRUD APIs (CreateTrigger, GetTrigger, UpdateTrigger, DeleteTrigger, ListTriggers) for managing schedule-based automation triggers in DevOps Agent agent spaces.

# v1.6.0 (2026-06-08)

* **Feature**: Add Asset APIs for managing versioned assets and asset files in AWS DevOps Agent agent spaces.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.5.6 (2026-06-05.2)

* **Bug Fix**: Undo the initial wave of schema-serde releases due to several customer-reported regressions.

# v1.5.5 (2026-06-04)

* **Dependency Update**: Update to smithy-go v1.27.1 to fix several union-related deserialization bugs in schema-serde-enabled services.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.5.4 (2026-06-03)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.5.3 (2026-06-02)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.5.2 (2026-05-29)

* **Dependency Update**: Update to smithy-go v1.26.0.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.5.1 (2026-05-28)

* **Dependency Update**: Updated to the latest SDK module versions

# v1.5.0 (2026-05-27)

* **Feature**: Adding new BDD representation of endpoint ruleset

# v1.4.0 (2026-05-19)

* **Feature**: Added a new serviceType mcpserversigv4 service and association. This provides feature to register MCP sigv4 authorization based MCPs

# v1.3.2 (2026-04-29)

* **Dependency Update**: Update to smithy-go v1.25.1.
* **Dependency Update**: Updated to the latest SDK module versions

# v1.3.1 (2026-04-17)

* **Dependency Update**: Bump smithy-go to 1.25.0 to support endpointBdd trait
* **Dependency Update**: Updated to the latest SDK module versions

# v1.3.0 (2026-04-16)

* **Feature**: Deprecate the userId from the Chat operations. This update also removes  support of AllowVendedLogDeliveryForResource API from AWS SDKs.

# v1.2.0 (2026-04-10)

* **Feature**: Devops Agent now supports associate Splunk, Datadog and custom MCP server to an Agent Space.

# v1.1.0 (2026-03-31)

* **Feature**: AWS DevOps Agent service General Availability release.

# v1.0.0 (2026-03-30)

* **Release**: New AWS service client module
* **Feature**: AWS DevOps Agent General Availability.

