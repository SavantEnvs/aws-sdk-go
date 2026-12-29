// Package ddbharness fuzzes DynamoDB AttributeValue JSON decoding into Go values.
package ddbharness

import (
	"encoding/json"

	"github.com/aws/aws-sdk-go/service/dynamodb"
	"github.com/aws/aws-sdk-go/service/dynamodb/dynamodbattribute"
)

type rec struct {
	A string
	B []byte
	C map[string]interface{}
	D []string
	E *int
}

func Fuzz(data []byte) int {
	var av dynamodb.AttributeValue
	if err := json.Unmarshal(data, &av); err != nil {
		return 0
	}
	var i interface{}
	_ = dynamodbattribute.Unmarshal(&av, &i)
	var r rec
	_ = dynamodbattribute.Unmarshal(&av, &r)
	if av.M != nil {
		var m map[string]interface{}
		_ = dynamodbattribute.UnmarshalMap(av.M, &m)
		_ = dynamodbattribute.UnmarshalMap(av.M, &r)
	}
	return 1
}
