package dynamock

import (
	"testing"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/service/dynamodb"
)

func TestPutItemMissingTableName(t *testing.T) {
	client, expectations := New()
	for _, withContext := range []bool{true, false} {
		put := client.PutItem
		if withContext {
			put = func(input *dynamodb.PutItemInput) (*dynamodb.PutItemOutput, error) {
				return client.PutItemWithContext(aws.BackgroundContext(), input)
			}
		}

		expectations.ExpectPutItem().ToTable("items").WillReturns(dynamodb.PutItemOutput{})
		if _, err := put(nil); err == nil {
			t.Error("expected an error for a missing input")
		}
		if _, err := put(&dynamodb.PutItemInput{}); err == nil {
			t.Error("expected an error for a missing table name")
		}
		if _, err := put(&dynamodb.PutItemInput{TableName: aws.String("items")}); err != nil {
			t.Errorf("expected a matching retry to succeed: %v", err)
		}
	}
}
