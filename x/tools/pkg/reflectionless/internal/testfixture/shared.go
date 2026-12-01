package testfixture

type ForeignFields struct {
	ExternalID string `dynamodbav:"external_id"`
}

type RefForeignFields struct {
	ExternalID string `dynamodbav:"external_id"`
}
