package json2toon

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/hannes-sistemica/toon"
	"miren.dev/proof/constrain"
)

func _() {
	constrain.Needs(constrain.Net)
}

// Convert converts JSON to TOON using toon's default two-space indent and comma delimiter.
func Convert(jsonContent string) (string, error) {
	return ConvertWithOptions(jsonContent, toon.EncodeOptions{})
}

// ConvertWithOptions converts JSON to TOON with the given encoding options.
func ConvertWithOptions(jsonContent string, opts toon.EncodeOptions) (string, error) {
	data, err := toon.ParseJSON(strings.NewReader(jsonContent))
	if err != nil {
		if syntaxErr, ok := err.(*json.SyntaxError); ok {
			return "", fmt.Errorf("JSON syntax error at offset %d: %v", syntaxErr.Offset, err)
		}
		return "", fmt.Errorf("JSON parsing error: %s", err.Error())
	}

	toonStr, err := toon.EncodeWithOptions(data, opts)
	if err != nil {
		return "", fmt.Errorf("TOON encoding error: %s", err.Error())
	}

	return toonStr, nil
}
