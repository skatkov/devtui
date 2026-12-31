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
	entries := make([]map[string]any, 0, len(rows))
	for _, row := range rows[1:] {
		entry := map[string]any{}
		for i, value := range row {
			if err := setValue(entry, attributes[i], value); err != nil {
				return "", err
			}
		}
		entries = append(entries, entry)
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

// setValue stores value in internal under the dotted, optionally indexed path in attribute.
func setValue(internal map[string]any, attribute, value string) error {
	for path := attribute; ; {
		part, rest, hasMore := strings.Cut(path, ".")
		key, idx, isArray, err := arrayContentMatch(part)
		if err != nil {
			return fmt.Errorf("invalid CSV header %q: %w", attribute, err)
		}
		var cur any
		var arr []any
		if isArray {
			var ok bool
			arr, ok = internal[key].([]any)
			if !ok && internal[key] != nil {
				return fmt.Errorf("invalid CSV header %q: key %q is used as both object and array", attribute, key)
			}
			arr = padArray(arr, idx, hasMore)
			cur = arr[idx]
		} else {
			cur = internal[key]
		}
		updated, next, reason := resolveSlot(cur, hasMore, value)
		if reason != "" {
			return fmt.Errorf("invalid CSV header %q: %s", attribute, reason)
		}
		if isArray {
			arr[idx] = updated
			internal[key] = arr
		} else {
			internal[key] = updated
		}
		if !hasMore {
			return nil
		}
		internal, path = next, rest
	}
}

func resolveSlot(cur any, hasMore bool, value string) (any, map[string]any, string) {
	constrain.NoPanic()
	constrain.Terminates()
	if !hasMore {
		switch v := cur.(type) {
		case []any:
			return nil, nil, "array used as scalar"
		case map[string]any:
			if len(v) > 0 {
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
	constrain.NoPanic()
	constrain.NoOverflow()
	constrain.Terminates()
	key, rest, opened := strings.Cut(str, "[")
	digits, _, closed := strings.Cut(rest, "]")
	if !opened || !closed || digits == "" || strings.Contains(key, "]") {
		return str, 0, false, nil
	}

	index := 0
	for i := range len(digits) {
		c := digits[i]
		if c < '0' || c > '9' {
			return str, 0, false, nil
		}
		if index <= maxArrayIndex {
			index = index*10 + int(c-'0')
		}
	}
	if index > maxArrayIndex {
		return "", 0, false, errMaxArrayIndex
	}
	return key, arrayIndex(index), true, nil
}
