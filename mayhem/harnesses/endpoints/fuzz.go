// Package endpointsharness fuzzes endpoints model (endpoints.json) decoding and resolution.
package endpointsharness

import (
	"bytes"

	"github.com/aws/aws-sdk-go/aws/endpoints"
)

func Fuzz(data []byte) int {
	r, err := endpoints.DecodeModel(bytes.NewReader(data))
	if err != nil {
		return 0
	}
	for _, c := range [][2]string{{"s3", "us-east-1"}, {"ec2", "cn-north-1"}, {"sts", "eu-west-1"}} {
		_, _ = r.EndpointFor(c[0], c[1])
	}
	if l, ok := r.(endpoints.EnumPartitions); ok {
		for _, p := range l.Partitions() {
			_ = p.Services()
			_ = p.Regions()
		}
	}
	return 1
}
