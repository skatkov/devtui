package cmd

import (
	"strings"

	"github.com/skatkov/devtui/internal/converter"
	"github.com/skatkov/devtui/internal/csv2json"
	"github.com/skatkov/devtui/internal/format"
	"github.com/skatkov/devtui/internal/structgen"
	"github.com/skatkov/devtui/internal/yamlfmt"
	"github.com/skatkov/devtui/tui/root"
)

const (
	formatCSV  = "CSV"
	formatHTML = "HTML"
	formatJSON = "JSON"
	formatTOML = "TOML"
	formatXML  = "XML"
	formatYAML = "YAML"
)

var transformSpecs = []transformSpec{
	{
		name:  "cssmin",
		short: "Minify CSS files by removing whitespace and unnecessary characters",
		long: `Minify CSS files by removing whitespace, line breaks, and unnecessary characters.

This reduces file size for production use while maintaining CSS functionality.
Input can be a string argument or piped from stdin.`,
		example: `  # Minify CSS from stdin
  devtui cssmin < styles.css
  cat source.css | devtui cssmin

  # Minify CSS string argument
  devtui cssmin 'body { margin: 0; padding: 0; }'

  # Output to file
  devtui cssmin < input.css > minified.css
  cat styles.css | devtui cssmin > styles.min.css

  # Chain with other commands
  curl -s https://example.com/styles.css | devtui cssmin
  devtui cssfmt < messy.css | devtui cssmin`,
		noTrailingNewline: true,
		transform:         format.MinifyCSS,
	},
	{
		name:  "csv2json",
		short: "Convert CSV to JSON",
		long: `Convert CSV into formatted JSON.

Input can be a string argument or piped from stdin.`,
		example: `  # Convert CSV from stdin
  devtui csv2json < data.csv
  cat data.csv | devtui csv2json

  # Convert CSV string argument
  devtui csv2json 'name,age\nAlice,30'

  # Output to file
  devtui csv2json < input.csv > output.json`,
		emptyFormat: formatCSV,
		transform:   csv2json.Convert,
	},
	{
		name:  "htmlfmt",
		short: "Format and prettify HTML",
		long: `Format and prettify HTML input with consistent indentation.

Input can be a string argument, piped from stdin, or read from a file.`,
		example: `  # Format HTML from stdin
  devtui htmlfmt < page.html
  cat page.html | devtui htmlfmt

  # Format HTML string argument
  devtui htmlfmt '<div><span>hello</span></div>'

  # Output to file
  devtui htmlfmt < input.html > formatted.html`,
		emptyFormat: formatHTML,
		transform:   func(s string) (string, error) { return format.HTML(s), nil },
	},
	{
		name:  "json2toml",
		short: "Convert JSON to TOML format",
		long: `Convert JSON to TOML format.

Input can be a string argument or piped from stdin. JSON numbers are preserved
as integers when appropriate (not converted to floats). Use --tui flag to view
results in an interactive terminal interface.`,
		example: `  # Convert JSON from stdin
  devtui json2toml < config.json
  cat app.json | devtui json2toml

  # Convert JSON string argument
  devtui json2toml '{"name": "myapp", "version": "1.0.0"}'

  # Output to file
  devtui json2toml < input.json > output.toml
  cat config.json | devtui json2toml > config.toml

  # Show results in interactive TUI
  devtui json2toml --tui < config.json
  devtui json2toml -t < config.json

  # Chain with other commands
  curl -s https://api.example.com/config | devtui json2toml`,
		emptyFormat: formatJSON,
		tuiPager:    &root.JSONToTOMLPager,
		transform:   converter.JSONToTOML,
	},
	{
		name:  "json2xml",
		short: "Convert JSON to XML format",
		long: `Convert JSON to XML format.

Input can be a string argument or piped from stdin.`,
		example: `  # Convert JSON from stdin
  devtui json2xml < data.json
  cat feed.json | devtui json2xml

  # Convert JSON string argument
  devtui json2xml '{"item": "value"}'

  # Output to file
  devtui json2xml < input.json > output.xml

  # Chain with other commands
  curl -s https://api.example.com/data.json | devtui json2xml`,
		emptyFormat: formatJSON,
		transform:   converter.JSONToXML,
	},
	{
		name:  "json2yaml",
		short: "Convert JSON to YAML format",
		long: `Convert JSON to YAML format.

Input can be a string argument or piped from stdin.`,
		example: `  # Convert JSON from stdin
  devtui json2yaml < config.json
  cat app.json | devtui json2yaml

  # Convert JSON string argument
  devtui json2yaml '{"name": "myapp", "version": "1.0.0"}'

  # Output to file
  devtui json2yaml < input.json > output.yaml

  # Chain with other commands
  curl -s https://api.example.com/config | devtui json2yaml`,
		emptyFormat: formatJSON,
		transform:   converter.JSONToYAML,
	},
	{
		name:  "jsonfmt",
		short: "Format and prettify JSON",
		long: `Format and prettify JSON input with proper indentation and syntax highlighting.

Input can be a string argument, piped from stdin, or read from a file.
The output is always valid, properly indented JSON.`,
		example: `  # Format JSON from stdin
  devtui jsonfmt < example.json
  echo '{"name":"John","age":30}' | devtui jsonfmt

  # Format JSON string argument
  devtui jsonfmt '{"name":"John","age":30}'

  # Output to file
  devtui jsonfmt < input.json > formatted.json
  cat compact.json | devtui jsonfmt > pretty.json

  # Chain with other commands
  curl -s https://api.example.com/data | devtui jsonfmt
  devtui jsonrepair < broken.json | devtui jsonfmt`,
		noTrailingNewline: true,
		transform:         func(s string) (string, error) { return format.JSON(s), nil },
	},
	{
		name:  "jsonrepair",
		short: "Repair malformed JSON",
		long: `Repair malformed JSON, particularly useful for fixing JSON output from LLMs.

This tool can fix various JSON issues including:
- Single quotes instead of double quotes
- Unclosed arrays and objects
- Mixed quotes
- Uppercase TRUE/FALSE/Null values
- Trailing commas
- JSON wrapped in markdown code blocks
- And many more LLM-specific JSON issues`,
		example: `
	# Repair JSON from stdin
	echo "{'key': 'value'}" | devtui jsonrepair

	# Repair JSON from file
	devtui jsonrepair < broken.json

	# Output to file
	devtui jsonrepair < broken.json > fixed.json

	# Chain with other commands
	cat llm-output.txt | devtui jsonrepair | devtui jsonfmt
	`,
		emptyFormat: formatJSON,
		transform:   format.RepairJSON,
	},
	{
		name:  "jsonstruct",
		short: "Convert JSON to Go struct",
		long: `Convert JSON input into a Go struct definition.

Input can be a string argument or piped from stdin.`,
		example: `  # Convert JSON from stdin
  devtui jsonstruct < data.json
  cat data.json | devtui jsonstruct

  # Convert JSON string argument
  devtui jsonstruct '{"name":"Alice","age":30}'

  # Output to file
  devtui jsonstruct < input.json > struct.go`,
		emptyFormat: formatJSON,
		transform:   func(s string) (string, error) { return structgen.JSONToGoStruct(strings.NewReader(s)) },
	},
	{
		name:  "toml2json",
		short: "Convert TOML to JSON format",
		long: `Convert TOML to JSON format.

Input can be a string argument or piped from stdin. Use --tui flag to view results
in an interactive terminal interface.`,
		example: `  # Convert TOML from stdin
  devtui toml2json < config.toml
  cat app.toml | devtui toml2json

  # Convert TOML string argument
  devtui toml2json '[package]\nname = "myapp"'

  # Output to file
  devtui toml2json < input.toml > output.json
  cat config.toml | devtui toml2json > data.json

  # Show results in interactive TUI
  devtui toml2json --tui < config.toml
  devtui toml2json -t < config.toml

  # Chain with other commands
  curl -s https://example.com/config.toml | devtui toml2json`,
		tuiPager:  &root.TOMLToJSONPager,
		transform: converter.TOMLToJSON,
	},
	{
		name:  "toml2yaml",
		short: "Convert TOML to YAML format",
		long: `Convert TOML to YAML format.

Input can be a string argument or piped from stdin.`,
		example: `  # Convert TOML from stdin
  devtui toml2yaml < config.toml
  cat app.toml | devtui toml2yaml

  # Convert TOML string argument
  devtui toml2yaml 'name = "myapp"\nversion = "1.0.0"'

  # Output to file
  devtui toml2yaml < input.toml > output.yaml

  # Chain with other commands
  curl -s https://api.example.com/config.toml | devtui toml2yaml`,
		emptyFormat: formatTOML,
		transform:   converter.TOMLToYAML,
	},
	{
		name:  "tomlfmt",
		short: "Format and prettify TOML files",
		long: `Format and prettify TOML files with proper indentation.

Input can be a string argument or piped from stdin. Use --tui flag to view results
in an interactive terminal interface.`,
		example: `  # Format TOML from stdin
  devtui tomlfmt < config.toml
  cat app.toml | devtui tomlfmt

  # Format TOML string argument
  devtui tomlfmt '[package]\nname = "myapp"'

  # Output to file
  devtui tomlfmt < input.toml > formatted.toml
  cat config.toml | devtui tomlfmt > pretty.toml

  # Show results in interactive TUI
  devtui tomlfmt --tui < config.toml
  devtui tomlfmt -t < config.toml

  # Chain with other commands
  curl -s https://example.com/config.toml | devtui tomlfmt`,
		tuiPager:  &root.TOMLPager,
		transform: format.TOML,
	},
	{
		name:  "xml2json",
		short: "Convert XML to JSON format",
		long: `Convert XML to JSON format.

Input can be a string argument or piped from stdin.`,
		example: `  # Convert XML from stdin
  devtui xml2json < data.xml
  cat feed.xml | devtui xml2json

  # Convert XML string argument
  devtui xml2json '<root><item>value</item></root>'

  # Output to file
  devtui xml2json < input.xml > output.json

  # Chain with other commands
  curl -s https://api.example.com/data.xml | devtui xml2json`,
		emptyFormat: formatXML,
		transform:   converter.XMLToJSON,
	},
	{
		name:  "yaml2json",
		short: "Convert YAML to JSON format",
		long: `Convert YAML to JSON format.

Input can be a string argument or piped from stdin.`,
		example: `  # Convert YAML from stdin
  devtui yaml2json < config.yaml
  cat app.yaml | devtui yaml2json

  # Convert YAML string argument
  devtui yaml2json 'name: myapp\nversion: 1.0.0'

  # Output to file
  devtui yaml2json < input.yaml > output.json

  # Chain with other commands
  curl -s https://api.example.com/config.yaml | devtui yaml2json`,
		emptyFormat: formatYAML,
		transform:   converter.YAMLToJSON,
	},
	{
		name:  "yaml2toml",
		short: "Convert YAML to TOML format",
		long: `Convert YAML to TOML format.

Input can be a string argument or piped from stdin.`,
		example: `  # Convert YAML from stdin
  devtui yaml2toml < config.yaml
  cat app.yaml | devtui yaml2toml

  # Convert YAML string argument
  devtui yaml2toml 'name: myapp\nversion: 1.0.0'

  # Output to file
  devtui yaml2toml < input.yaml > output.toml

  # Chain with other commands
  curl -s https://api.example.com/config.yaml | devtui yaml2toml`,
		emptyFormat: formatYAML,
		transform:   converter.YAMLToTOML,
	},
	{
		name:  "yamlfmt",
		short: "Format and prettify YAML",
		long: `Format and prettify YAML input with proper indentation.

Input can be a string argument, piped from stdin, or read from a file.`,
		example: `  # Format YAML from stdin
  devtui yamlfmt < config.yaml
  cat config.yaml | devtui yamlfmt

  # Format YAML string argument
  devtui yamlfmt 'name: myapp\nversion: 1.0.0'

  # Output to file
  devtui yamlfmt < input.yaml > formatted.yaml`,
		emptyFormat: formatYAML,
		transform:   yamlfmt.Format,
	},
	{
		name:  "yamlstruct",
		short: "Convert YAML to Go struct",
		long: `Convert YAML input into a Go struct definition.

Input can be a string argument or piped from stdin.`,
		example: `  # Convert YAML from stdin
  devtui yamlstruct < config.yaml
  cat config.yaml | devtui yamlstruct

  # Convert YAML string argument
  devtui yamlstruct 'name: Alice\nage: 30'

  # Output to file
  devtui yamlstruct < input.yaml > struct.go`,
		emptyFormat: formatYAML,
		transform:   func(s string) (string, error) { return structgen.YAMLToGoStruct(strings.NewReader(s)) },
	},
}
