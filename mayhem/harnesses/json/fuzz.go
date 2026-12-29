// Package jsonharness fuzzes the JSON response unmarshaler shared by jsonrpc and restjson.
package jsonharness

import (
	"bytes"
	"time"

	"github.com/aws/aws-sdk-go/private/protocol/json/jsonutil"
)

type inner struct {
	Name  *string `locationName:"name" type:"string"`
	Value *int64  `locationName:"value" type:"long"`
}

type output struct {
	Str   *string            `locationName:"str" type:"string"`
	Int   *int64             `locationName:"int" type:"long"`
	Float *float64           `locationName:"float" type:"double"`
	Bool  *bool              `locationName:"bool" type:"boolean"`
	Time  *time.Time         `locationName:"time" type:"timestamp"`
	Blob  []byte             `locationName:"blob" type:"blob"`
	List  []*string          `locationName:"list" type:"list"`
	Maps  map[string]*string `locationName:"maps" type:"map"`
	Sub   *inner             `locationName:"sub" type:"structure"`
	Subs  []*inner           `locationName:"subs" type:"list"`
	SubM  map[string]*inner  `locationName:"subm" type:"map"`
}

func Fuzz(data []byte) int {
	var out output
	if err := jsonutil.UnmarshalJSON(&out, bytes.NewReader(data)); err != nil {
		return 0
	}
	return 1
}
