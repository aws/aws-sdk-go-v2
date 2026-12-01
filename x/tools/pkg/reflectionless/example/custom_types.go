package example

import "time"

//go:generate go run ../../../cmd/reflectionless/main.go

// AccountID is a named string type used to demonstrate SDK fallback.
type AccountID string

// AccountState is a named string type used to demonstrate SDK fallback.
type AccountState string

// Credit is a named integer type used to demonstrate SDK fallback.
type Credit int64

// CustomTypes demonstrates fields whose named or library types are handled by
// the AWS SDK attributevalue package from generated fallback code.
type CustomTypes struct {
	ID        AccountID    `dynamodbav:"id"`
	State     AccountState `dynamodbav:"state"`
	Available Credit       `dynamodbav:"available"`
	CreatedAt time.Time    `dynamodbav:"created_at"`
}
