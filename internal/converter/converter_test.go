package converter

import (
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestJSONToXMLInvalidElementName(t *testing.T) {
	t.Parallel()

	_, err := JSONToXML(`{"0":""}`)
	if err == nil {
		t.Fatal("expected error for invalid XML element name")
	}
}

func TestJSONToXMLEscapesText(t *testing.T) {
	t.Parallel()

	out, err := JSONToXML(`{"name":"A & B","title":"<t>"}`)
	if err != nil {
		t.Fatalf("JSONToXML() error = %v", err)
	}
	for _, want := range []string{"<name>A &amp; B</name>", "<title>&lt;t&gt;</title>"} {
		if !strings.Contains(out, want) {
			t.Errorf("JSONToXML() = %q, want it to contain %q", out, want)
		}
	}
}

func TestConvertersKeepLargeIntegers(t *testing.T) {
	t.Parallel()

	for name, convert := range map[string]func(string) (string, error){
		"JSONToYAML": JSONToYAML,
		"JSONToXML":  JSONToXML,
	} {
		out, err := convert(`{"ts":1700000000000}`)
		if err != nil {
			t.Fatalf("%s() error = %v", name, err)
		}
		if !strings.Contains(out, "1700000000000") {
			t.Errorf("%s() = %q, want 1700000000000", name, out)
		}
	}
}

func TestConvertersRejectOutOfRangeNumbers(t *testing.T) {
	t.Parallel()

	for name, convert := range map[string]func(string) (string, error){
		"JSONToYAML": JSONToYAML,
		"JSONToXML":  JSONToXML,
	} {
		for _, input := range []string{`{"value":1e400}`, `{"a":{"b":[1,-1e400]}}`, `[[1e400]]`} {
			if out, err := convert(input); err == nil {
				t.Errorf("%s(%q) = %q, want error", name, input, out)
			}
		}
	}
}

func TestTOMLToYAMLKeepsNumericTypes(t *testing.T) {
	t.Parallel()

	out, err := TOMLToYAML("ratio = 1000000.0\nid = 9007199254740993\nsteps = [0.5, 1000000.0]\n")
	if err != nil {
		t.Fatal(err)
	}

	var got map[string]any
	if err := yaml.Unmarshal([]byte(out), &got); err != nil {
		t.Fatal(err)
	}
	if ratio, ok := got["ratio"].(float64); !ok || ratio != 1000000 {
		t.Errorf("ratio = %#v, want float64 1000000 (output %q)", got["ratio"], out)
	}
	if id, ok := got["id"].(int); !ok || id != 9007199254740993 {
		t.Errorf("id = %#v, want int 9007199254740993 (output %q)", got["id"], out)
	}
	if steps, ok := got["steps"].([]any); !ok || len(steps) != 2 || steps[1] != 1000000.0 {
		t.Errorf("steps = %#v, want [0.5 1000000.0] as floats (output %q)", got["steps"], out)
	}
}

func TestJSONToTOMLTopLevelArrayReturnsError(t *testing.T) {
	t.Parallel()

	_, err := JSONToTOML(`[]`)
	if err == nil {
		t.Fatal("expected error for top-level array TOML encoding")
	}
}

func TestYAMLToTOMLScalarReturnsError(t *testing.T) {
	t.Parallel()

	_, err := YAMLToTOML("00")
	if err == nil {
		t.Fatal("expected error for scalar TOML encoding")
	}
}

func TestJSONToTOMLNumberOverflowReturnsError(t *testing.T) {
	t.Parallel()

	if out, err := JSONToTOML(`{"value":1e400}`); err == nil {
		t.Fatalf("expected error for out-of-range number, got %q", out)
	}
}

func TestJSONToTOMLRejectsTrailingData(t *testing.T) {
	t.Parallel()

	for _, input := range []string{`{"port":8080} {"port":9090}`, `{"port":8080} trailing garbage`} {
		if out, err := JSONToTOML(input); err == nil {
			t.Errorf("JSONToTOML(%q) = %q, want error", input, out)
		}
	}
}

func TestYAMLToTOMLKeepsNumericTypes(t *testing.T) {
	t.Parallel()

	got, err := YAMLToTOML("int: 1\nfloat: 1.0\n")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "int = 1\n") || !strings.Contains(got, "float = 1.0\n") {
		t.Errorf("YAMLToTOML() = %q, want int = 1 and float = 1.0", got)
	}
}

func TestTOMLKeepsLargeIntegers(t *testing.T) {
	t.Parallel()

	// 9007199254740993 is not exactly representable as float64.
	const want = "id = 9007199254740993\n"

	got, err := JSONToTOML(`{"id":9007199254740993}`)
	if err != nil || got != want {
		t.Errorf("JSONToTOML() = %q, %v; want %q", got, err, want)
	}

	got, err = YAMLToTOML("id: 9007199254740993\n")
	if err != nil || got != want {
		t.Errorf("YAMLToTOML() = %q, %v; want %q", got, err, want)
	}
}

func TestConvertValidInput(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		convert func(string) (string, error)
		input   string
		want    string
	}{
		{"yaml to json", YAMLToJSON, "name: x\nn: 1\n", "{\n  \"n\": 1,\n  \"name\": \"x\"\n}\n"},
		{"json to yaml", JSONToYAML, `{"name":"x","n":[1,2]}`, "\"n\":\n    - 1\n    - 2\nname: x\n"},
		{"toml to json", TOMLToJSON, "name = \"x\"\n[t]\nn = 1\n", "{\n  \"name\": \"x\",\n  \"t\": {\n    \"n\": 1\n  }\n}\n"},
		{"json to toml", JSONToTOML, `{"name":"x","t":{"n":1}}`, "name = 'x'\n\n[t]\nn = 1\n"},
		{"xml to json", XMLToJSON, `<root><name>x</name></root>`, "{\n  \"root\": {\n    \"name\": \"x\"\n  }\n}"},
		{"json to xml", JSONToXML, `{"root":{"name":"x","n":1}}`, "<root>\n  <n>1</n>\n  <name>x</name>\n</root>"},
		{"yaml to toml", YAMLToTOML, "name: x\nt:\n  n: 1\n", "name = 'x'\n\n[t]\nn = 1\n"},
		{"toml to yaml", TOMLToYAML, "name = \"x\"\n[t]\nn = 1\n", "name: x\nt:\n    \"n\": 1\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := tt.convert(tt.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestConvertInvalidInputReturnsError(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		convert func(string) (string, error)
		input   string
	}{
		{"yaml to json syntax", YAMLToJSON, "{not: valid"},
		{"yaml to json non-string key", YAMLToJSON, "1: a"},
		{"json to yaml syntax", JSONToYAML, "{"},
		{"toml to json syntax", TOMLToJSON, "name = "},
		{"toml to json nan", TOMLToJSON, "x = nan"},
		{"json to toml syntax", JSONToTOML, "{"},
		{"xml to json syntax", XMLToJSON, "<root>"},
		{"json to xml syntax", JSONToXML, "{"},
		{"json to xml without element", JSONToXML, `{"?x":{"-v":"?>"}}`},
		{"yaml to toml syntax", YAMLToTOML, "{not: valid"},
		{"toml to yaml syntax", TOMLToYAML, "name = "},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := tt.convert(tt.input)
			if err == nil {
				t.Fatalf("expected error, got %q", got)
			}
			if got != "" {
				t.Fatalf("expected empty output on error, got %q", got)
			}
		})
	}
}

func TestXMLHasElement(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   string
		want    bool
		wantErr bool
	}{
		{"element", "<a/>", true, false},
		{"single character text", "x", false, false},
		{"empty input", "", false, false},
		{"processing instruction only", `<?x v="?>"/>`, false, false},
		{"invalid first token", "<0/>", false, true},
		{"unclosed element", "<a>", false, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := xmlHasElement([]byte(tt.input))
			if (err != nil) != tt.wantErr {
				t.Fatalf("xmlHasElement(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
			}
			if got != tt.want {
				t.Fatalf("xmlHasElement(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestYAMLToTOMLWritesIntegersAboveInt64AsFloats(t *testing.T) {
	t.Parallel()

	const want = "id = 18446744073709552000.0\n"
	if got, err := YAMLToTOML("id: 18446744073709551615\n"); err != nil || got != want {
		t.Errorf("YAMLToTOML() = %q, %v; want %q", got, err, want)
	}
}

func TestJSONToYAMLKeepsUnsignedIntegersAndFloats(t *testing.T) {
	t.Parallel()

	out, err := JSONToYAML(`{"id":18446744073709551615,"ratio":1.5}`)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"id: 18446744073709551615", "ratio: 1.5"} {
		if !strings.Contains(out, want) {
			t.Errorf("JSONToYAML() = %q, want it to contain %q", out, want)
		}
	}
}

func TestJSONToXMLTopLevelArray(t *testing.T) {
	t.Parallel()

	out, err := JSONToXML(`[1700000000000]`)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "<object>1700000000000</object>") {
		t.Errorf("JSONToXML() = %q, want <object>1700000000000</object>", out)
	}
}

func TestJSONToXMLScalarReturnsError(t *testing.T) {
	t.Parallel()

	if out, err := JSONToXML(`123`); err == nil {
		t.Errorf("JSONToXML() = %q, want error", out)
	}
}
