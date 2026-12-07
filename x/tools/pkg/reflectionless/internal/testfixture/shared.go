package testfixture

// ForeignFields is embedded by a model declared in a separate source file.
type ForeignFields struct {
	ExternalID string `dynamodbav:"external_id"`
}

// RefForeignFields is the SDK-only oracle for ForeignFields.
type RefForeignFields struct {
	ExternalID string `dynamodbav:"external_id"`
}
