package yamlfmt

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"

	"gopkg.in/yaml.v3"
	"miren.dev/proof/constrain"
)

func _() {
	constrain.Needs()
}

// Format formats YAML content with standard indentation, keeping comments, key order and all documents.
func Format(content string) (string, error) {
	documents, err := decodeAll[yaml.Node](content)
	if err != nil {
		return "", err
	}
	if documents == nil {
		// Without a document the output is "null".
		documents = []yaml.Node{{}}
	}

	var buf bytes.Buffer
	encoder := yaml.NewEncoder(&buf)
	for i := range documents {
		if err := encoder.Encode(&documents[i]); err != nil {
			return "", err
		}
	}
	if err := encoder.Close(); err != nil {
		return "", err
	}

	formatted := buf.String()
	if _, err := decodeAll[any](formatted); err != nil {
		return "", fmt.Errorf("formatted YAML is invalid: %w", err)
	}

	return formatted, nil
}

// decodeAll decodes every document in content.
func decodeAll[T any](content string) ([]T, error) {
	var documents []T
	decoder := yaml.NewDecoder(strings.NewReader(content))
	for {
		var document T
		err := decoder.Decode(&document)
		if errors.Is(err, io.EOF) {
			return documents, nil
		}
		if err != nil {
			return nil, err
		}
		documents = append(documents, document)
	}
}
