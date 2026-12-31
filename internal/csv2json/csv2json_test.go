package csv2json

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func addCSVSeedsFromFiles(f *testing.F, fileNames ...string) {
	for _, fileName := range fileNames {
		content, err := os.ReadFile(filepath.Join("../../testdata", fileName))
		if err != nil {
			continue
		}

		f.Add(string(content))
	}
}

func TestConvert(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"rows_in_order", "name,age\nAlice,30\nBob,25\n", "[\n  {\n    \"age\": \"30\",\n    \"name\": \"Alice\"\n  },\n  {\n    \"age\": \"25\",\n    \"name\": \"Bob\"\n  }\n]"},
		{"header_only", "a,b\n", "[]"},
		{"html_characters", "a\n<b> & c\n", "[\n  {\n    \"a\": \"<b> & c\"\n  }\n]"},
		{"nested_keys", "a.b,a.c\n1,2\n", "[\n  {\n    \"a\": {\n      \"b\": \"1\",\n      \"c\": \"2\"\n    }\n  }\n]"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := Convert(tt.input)
			if err != nil {
				t.Fatalf("Convert(%q) returned error: %v", tt.input, err)
			}
			if got != tt.want {
				t.Fatalf("Convert(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestConvertArrayIndexes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"indexes_in_column_order", "a[0],a[1]\nx,y\n", `[{"a":["x","y"]}]`},
		{"indexes_out_of_column_order", "a[1],a[0]\nx,y\n", `[{"a":["y","x"]}]`},
		{"sparse_index_pads_with_null", "a[2]\nx\n", `[{"a":[null,null,"x"]}]`},
		{"negative_index_is_a_plain_key", "a[-2].b\nx\n", `[{"a[-2]":{"b":"x"}}]`},
		{"minus_one_index_is_a_plain_key", "a[-1]\nx\n", `[{"a[-1]":"x"}]`},
		{"negative_overflow_index_is_a_plain_key", "a[-99999999999999999999]\nx\n", `[{"a[-99999999999999999999]":"x"}]`},
		{"sparse_object_index_pads_with_empty_objects", "items[2].name\nhello\n", `[{"items":[{},{},{"name":"hello"}]}]`},
		{"object_indexes_out_of_column_order", "a[1].b,a[0].c\nx,y\n", `[{"a":[{"c":"y"},{"b":"x"}]}]`},
		{"object_in_null_padded_slot", "a[2],a[0].b\nx,y\n", `[{"a":[{"b":"y"},null,"x"]}]`},
		{"scalar_replaces_empty_padded_object", "a[1].b,a[0]\nx,y\n", `[{"a":["y",{"b":"x"}]}]`},
		{"index_without_key", "[0]\nx\n", `[{"":["x"]}]`},
		{"text_after_index_is_ignored", "a[0]x\nv\n", `[{"a":["v"]}]`},
		{"unclosed_index_is_a_plain_key", "a[0\nx\n", `[{"a[0":"x"}]`},
		{"closing_bracket_before_opening_is_a_plain_key", "a]b[0]\nx\n", `[{"a]b[0]":"x"}]`},
		{"malformed_brackets_is_a_plain_key", "][\n0\n", `[{"][":"0"}]`},
		{"empty_brackets_is_a_plain_key", "a[]\nx\n", `[{"a[]":"x"}]`},
		{"non_numeric_index_is_a_plain_key", "a[x]\nv\n", `[{"a[x]":"v"}]`},
		{"overflow_with_trailing_letters_is_a_plain_key", "a[999999999999999999999abc]\nv\n", `[{"a[999999999999999999999abc]":"v"}]`},
		{"max_allowed_index", "a[10000]\nx\n", `[{"a":[` + strings.Repeat("null,", 10000) + `"x"]}]`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			output, err := Convert(tt.input)
			if err != nil {
				t.Fatalf("Convert(%q) returned error: %v", tt.input, err)
			}

			var got, want any
			if err := json.Unmarshal([]byte(output), &got); err != nil {
				t.Fatalf("invalid JSON output %q: %v", output, err)
			}
			if err := json.Unmarshal([]byte(tt.want), &want); err != nil {
				t.Fatalf("invalid want JSON %q: %v", tt.want, err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("Convert(%q) = %s, want %s", tt.input, output, tt.want)
			}
		})
	}
}

func TestConvertErrors(t *testing.T) {
	t.Parallel()

	inputs := []string{
		"",
		"a,b\n1\n",
		"\"a\n",
		"a,a.b\n",
		"a,a.b\n1,2\n",
		"a.b,a\n1,2\n",
		"a[0],a.b\n1,2\n",
		"a[0],a\n1,2\n",
		"a,a[0]\n1,2\n",
		"a[0],a[0].b\n1,2\n",
		"a[0].b,a[0]\n1,2\n",
		"a.b,a[0]\n1,2\n",
		"a[10001]\n",
		"a[10001]\nx\n",
		"a[10001].b\nx\n",
		"a[100000]\nx\n",
		"a[9223372036854775807]\nx\n",
		"a[9223372036854775807].b\nx\n",
		"a[9223372036854775808]\nx\n",
		"a[99999999999999999999].b\nx\n",
	}

	for _, input := range inputs {
		if _, err := Convert(input); err == nil {
			t.Fatalf("Convert(%q) expected error", input)
		}
	}
}

func FuzzConvertDoesNotPanic(f *testing.F) {
	f.Add("name,age\nAlice,30\n")
	f.Add("a,a.b\n1,2\n")
	f.Add("items[2].name\nhello\n")
	f.Add("a[-2].b\nx\n")
	f.Add("a[9223372036854775807]\nx\n")
	f.Add("a[9223372036854775808]\nx\n")
	f.Add("")
	addCSVSeedsFromFiles(f, "example.csv")

	f.Fuzz(func(t *testing.T, input string) {
		_, _ = Convert(input)
	})
}
