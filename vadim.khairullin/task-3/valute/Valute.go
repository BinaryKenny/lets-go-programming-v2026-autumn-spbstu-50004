package valute

import (
	"encoding/xml"
	"fmt"
	"strconv"
	"strings"
)

type Valute struct {
	NumCode  int         `json:"num_code"  xml:"NumCode"`
	CharCode string      `json:"char_code" xml:"CharCode"`
	Value    CustomFloat `json:"value"     xml:"Value"`
}

type CustomFloat float64

func (f *CustomFloat) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	var value string
	if err := d.DecodeElement(&value, &start); err != nil {
		err = fmt.Errorf("failed to decode" + err.Error())

		return err
	}

	value = strings.ReplaceAll(value, ",", ".")

	result, err := strconv.ParseFloat(value, 64)
	if err != nil {
		err = fmt.Errorf("failed to parse float value " + err.Error())

		return err
	}

	*f = CustomFloat(result)

	return nil
}
