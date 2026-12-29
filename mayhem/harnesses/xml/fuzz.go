// Package xmlharness fuzzes the XML response unmarshaler shared by query, ec2query and restxml.
package xmlharness

import (
	"bytes"
	"encoding/xml"
	"time"

	"github.com/aws/aws-sdk-go/private/protocol/xml/xmlutil"
)

type inner struct {
	Name  *string `locationName:"name" type:"string"`
	Value *int64  `locationName:"value" type:"long"`
}

type output struct {
	Str   *string             `locationName:"str" type:"string"`
	Int   *int64              `locationName:"int" type:"long"`
	Float *float64            `locationName:"float" type:"double"`
	Bool  *bool               `locationName:"bool" type:"boolean"`
	Time  *time.Time          `locationName:"time" type:"timestamp"`
	Blob  []byte              `locationName:"blob" type:"blob"`
	List  []*string           `locationName:"list" locationNameList:"member" type:"list"`
	Flat  []*inner            `locationName:"flat" type:"list" flattened:"true"`
	Map   map[string]*string  `locationName:"map" locationNameKey:"key" locationNameValue:"value" type:"map"`
	Attr  *string             `locationName:"attr,attr" type:"string"`
	Sub   *inner              `locationName:"sub" type:"structure"`
	SubM  map[string]*inner   `locationName:"subm" type:"map"`
}

func Fuzz(data []byte) int {
	var out output
	d := xml.NewDecoder(bytes.NewReader(data))
	if err := xmlutil.UnmarshalXML(&out, d, ""); err != nil {
		return 0
	}
	return 1
}
