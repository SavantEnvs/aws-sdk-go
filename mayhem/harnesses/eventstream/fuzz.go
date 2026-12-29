// Package eventstreamharness fuzzes the binary event-stream frame decoder.
package eventstreamharness

import (
	"bytes"

	"github.com/aws/aws-sdk-go/private/protocol/eventstream"
)

func Fuzz(data []byte) int {
	dec := eventstream.NewDecoder(bytes.NewReader(data))
	n := 0
	for {
		// Decode reads one frame per call; the stream is finite, so this ends at EOF or the first error.
		if _, err := dec.Decode(nil); err != nil {
			break
		}
		n++
	}
	if n == 0 {
		return 0
	}
	return 1
}
