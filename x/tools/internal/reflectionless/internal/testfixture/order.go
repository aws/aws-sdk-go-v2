package testfixture

//go:generate go run ../../../../cmd/reflectionless/main.go

// Order embeds a struct generated from parity.go.
type Order struct {
	EmbedBase
	Total int `dynamodbav:"total"`
}
