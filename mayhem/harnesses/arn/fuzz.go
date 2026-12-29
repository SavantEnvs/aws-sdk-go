// Package arnharness fuzzes ARN parsing: aws/arn and the S3 access point / outpost resource parsers
// built on it (the same dispatch service/s3 uses for endpoint ARNs).
package arnharness

import (
	"github.com/aws/aws-sdk-go/aws/arn"
	s3arn "github.com/aws/aws-sdk-go/internal/s3shared/arn"
)

func resolve(a arn.ARN) (s3arn.Resource, error) {
	parts := s3arn.SplitResource(a.Resource)
	if len(parts) == 0 {
		return nil, s3arn.InvalidARNError{ARN: a, Reason: "empty resource"}
	}
	switch parts[0] {
	case "accesspoint":
		return s3arn.ParseAccessPointResource(a, parts[1:])
	case "outpost":
		return s3arn.ParseOutpostARNResource(a, parts[1:])
	}
	return nil, s3arn.InvalidARNError{ARN: a, Reason: "unknown resource type"}
}

func Fuzz(data []byte) int {
	s := string(data)
	_ = arn.IsARN(s)
	_ = s3arn.IsARN(s)
	a, err := arn.Parse(s)
	if err != nil {
		return 0
	}
	_ = a.String()
	if r, err := s3arn.ParseResource(s, resolve); err == nil {
		_ = r.String()
	}
	return 1
}
