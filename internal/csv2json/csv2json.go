package csv2json

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"miren.dev/proof/constrain"
)

// maxArrayIndex caps sparse array padding to prevent integer overflow and excessive allocation.
const maxArrayIndex = 10000

var errMaxArrayIndex = errors.New("array index exceeds maximum 10000")

type arrayIndex int

func _() {
	constrain.Needs()
	constrain.Where(func(i arrayIndex) bool { return 0 <= i && i <= maxArrayIndex })
}

type step struct {
	key     string
	idx     arrayIndex
	isArray bool
}

// Convert converts CSV content to JSON.
func Convert(content string) (string, error) {
	rows, err := csv.NewReader(strings.NewReader(content)).ReadAll()
	if err != nil {
		return "", err
	}
	if len(rows) == 0 {
		return "", errors.New("empty CSV file")
	}

	attributes := rows[0]
	headers, err := parseHeaders(attributes)
	if err != nil {
		return "", err
	}

	entries := make([]map[string]any, len(rows)-1)
	for r, row := range rows[1:] {
		entry := map[string]any{}
		for i, value := range row {
			if err := setValue(entry, attributes[i], headers[i], value); err != nil {
				return "", err
			}
		}
		entries[r] = entry
	}

	var buf strings.Builder
	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(entries); err != nil {
		return "", fmt.Errorf("marshal error: %w", err)
	}

	return strings.TrimSuffix(buf.String(), "\n"), nil
}

func parseHeaders(attributes []string) ([][]step, error) {
	constrain.Ensures(func(res [][]step, err error) bool { return err != nil || len(res) == len(attributes) })
	headers := make([][]step, len(attributes))
	schema := map[string]any{}
	for i, attribute := range attributes {
		parts := strings.Split(attribute, ".")
		steps := make([]step, len(parts))
		for j, part := range parts {
			key, idx, isArray, err := arrayContentMatch(part)
			if err != nil {
				return nil, fmt.Errorf("invalid CSV header %q: %w", attribute, err)
			}
			steps[j] = step{key: key, idx: idx, isArray: isArray}
		}
		if err := setValue(schema, attribute, steps, ""); err != nil {
			return nil, err
		}
		headers[i] = steps
	}
	return headers, nil
}

// setValue stores value in internal under the compiled header steps for attribute.
func setValue(internal map[string]any, attribute string, steps []step, value string) error {
	constrain.Requires(func() bool { return internal != nil })
	for i, s := range steps {
		hasMore := i != len(steps)-1
		var cur any
		var arr []any
		if s.isArray {
			var ok bool
			arr, ok = internal[s.key].([]any)
			if !ok && internal[s.key] != nil {
				return fmt.Errorf("invalid CSV header %q: key %q is used as both object and array", attribute, s.key)
			}
			arr = padArray(arr, s.idx, hasMore)
			cur = arr[s.idx]
		} else {
			cur = internal[s.key]
		}
		updated, next, reason := resolveSlot(cur, hasMore, value)
		if reason != "" {
			return fmt.Errorf("invalid CSV header %q: %s", attribute, reason)
		}
		if s.isArray {
			arr[s.idx] = updated
			internal[s.key] = arr
		} else {
			internal[s.key] = updated
		}
		internal = next
	}
	return nil
}

func resolveSlot(cur any, hasMore bool, value string) (any, map[string]any, string) {
	constrain.NoPanic()
	constrain.Terminates()
	if !hasMore {
		switch v := cur.(type) {
		case []any:
			return nil, nil, "array used as scalar"
		case map[string]any:
			if len(v) != 0 {
				return nil, nil, "object used as scalar"
			}
		}
		return value, nil, ""
	}
	if cur == nil {
		m := map[string]any{}
		return m, m, ""
	}
	m, ok := cur.(map[string]any)
	if !ok {
		return nil, nil, "scalar used as object"
	}
	return m, m, ""
}

// padArray grows arr until idx is in range, filling new object slots when padObj is true.
func padArray(arr []any, idx arrayIndex, padObj bool) []any {
	constrain.Ensures(func(res []any) bool { return int(idx) < len(res) })
	constrain.NoPanic()
	constrain.NoOverflow()
	constrain.Terminates()
	if int(idx) < len(arr) {
		return arr
	}
	grown := make([]any, int(idx)+1)
	copy(grown, arr)
	if padObj {
		tail := grown[len(arr):]
		for i := range tail {
			tail[i] = map[string]any{}
		}
	}
	return grown
}

// arrayContentMatch splits "key[index]" into key and index; ok is false for plain keys.
func arrayContentMatch(str string) (string, arrayIndex, bool, error) {
	constrain.Ensures(func(_ string, _ arrayIndex, ok bool, err error) bool { return !ok || err == nil })
	constrain.Fails(errMaxArrayIndex)
	constrain.NoPanic()
	constrain.NoOverflow()
	constrain.Terminates()
	var none arrayIndex
	key, rest, opened := strings.Cut(str, "[")
	digits, _, closed := strings.Cut(rest, "]")
	if !opened || !closed || digits == "" || strings.Contains(key, "]") {
		return str, none, false, nil
	}

	index := 0
	for i := range len(digits) {
		c := digits[i]
		if c < '0' || c > '9' {
			return str, none, false, nil
		}
		if index <= maxArrayIndex {
			index = index*10 + int(c)
			index -= '0'
		}
	}
	if index > maxArrayIndex {
		return "", none, false, errMaxArrayIndex
	}
	return key, arrayIndex(index), true, nil
}
