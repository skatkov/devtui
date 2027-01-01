package cmd

import (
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

	extCSS  = "css"
	extCSV  = "csv"
	extGo   = "go"
	extHTML = "html"
	extJSON = "json"
	extTOML = "toml"
	extXML  = "xml"
	extYAML = "yaml"

	sampleYAML = `name: myapp\nversion: 1.0.0`
)

var transformSpecs = []transformSpec{
	{
		name:              "cssmin",
		short:             "Minify CSS files by removing whitespace and unnecessary characters",
		inExt:             extCSS,
		outExt:            "min.css",
		sample:            `body { margin: 0; padding: 0; }`,
		noTrailingNewline: true,
		transform:         format.MinifyCSS,
	},
	{
		name:        "csv2json",
		short:       "Convert CSV to JSON",
		inExt:       extCSV,
		outExt:      extJSON,
		sample:      `name,age\nAlice,30`,
		emptyFormat: formatCSV,
		transform:   csv2json.Convert,
	},
	{
		name:        "htmlfmt",
		short:       "Format and prettify HTML",
		inExt:       extHTML,
		outExt:      extHTML,
		sample:      `<div><span>hello</span></div>`,
		emptyFormat: formatHTML,
		transform:   func(s string) (string, error) { return format.HTML(s), nil },
	},
	{
		name:        "json2toml",
		short:       "Convert JSON to TOML format",
		inExt:       extJSON,
		outExt:      extTOML,
		sample:      `{"name": "myapp", "version": "1.0.0"}`,
		emptyFormat: formatJSON,
		tuiPager:    &root.JSONToTOMLPager,
		transform:   converter.JSONToTOML,
	},
	{
		name:        "json2xml",
		short:       "Convert JSON to XML format",
		inExt:       extJSON,
		outExt:      extXML,
		sample:      `{"item": "value"}`,
		emptyFormat: formatJSON,
		transform:   converter.JSONToXML,
	},
	{
		name:        "json2yaml",
		short:       "Convert JSON to YAML format",
		inExt:       extJSON,
		outExt:      extYAML,
		sample:      `{"name": "myapp", "version": "1.0.0"}`,
		emptyFormat: formatJSON,
		transform:   converter.JSONToYAML,
	},
	{
		name:              "jsonfmt",
		short:             "Format and prettify JSON",
		inExt:             extJSON,
		outExt:            extJSON,
		sample:            `{"name":"John","age":30}`,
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
		inExt:       extJSON,
		outExt:      extJSON,
		sample:      `{"key": "value",}`,
		emptyFormat: formatJSON,
		transform:   format.RepairJSON,
	},
	{
		name:        "jsonstruct",
		short:       "Convert JSON to Go struct",
		inExt:       extJSON,
		outExt:      extGo,
		sample:      `{"name":"Alice","age":30}`,
		emptyFormat: formatJSON,
		transform:   structgen.JSONToGoStruct,
	},
	{
		name:      "toml2json",
		short:     "Convert TOML to JSON format",
		inExt:     extTOML,
		outExt:    extJSON,
		sample:    `[package]\nname = "myapp"`,
		tuiPager:  &root.TOMLToJSONPager,
		transform: converter.TOMLToJSON,
	},
	{
		name:        "toml2yaml",
		short:       "Convert TOML to YAML format",
		inExt:       extTOML,
		outExt:      extYAML,
		sample:      `name = "myapp"\nversion = "1.0.0"`,
		emptyFormat: formatTOML,
		transform:   converter.TOMLToYAML,
	},
	{
		name:      "tomlfmt",
		short:     "Format and prettify TOML files",
		inExt:     extTOML,
		outExt:    extTOML,
		sample:    `[package]\nname = "myapp"`,
		tuiPager:  &root.TOMLPager,
		transform: format.TOML,
	},
	{
		name:        "xml2json",
		short:       "Convert XML to JSON format",
		inExt:       extXML,
		outExt:      extJSON,
		sample:      `<root><item>value</item></root>`,
		emptyFormat: formatXML,
		transform:   converter.XMLToJSON,
	},
	{
		name:        "yaml2json",
		short:       "Convert YAML to JSON format",
		inExt:       extYAML,
		outExt:      extJSON,
		sample:      sampleYAML,
		emptyFormat: formatYAML,
		transform:   converter.YAMLToJSON,
	},
	{
		name:        "yaml2toml",
		short:       "Convert YAML to TOML format",
		inExt:       extYAML,
		outExt:      extTOML,
		sample:      sampleYAML,
		emptyFormat: formatYAML,
		transform:   converter.YAMLToTOML,
	},
	{
		name:        "yamlfmt",
		short:       "Format and prettify YAML",
		inExt:       extYAML,
		outExt:      extYAML,
		sample:      sampleYAML,
		emptyFormat: formatYAML,
		transform:   yamlfmt.Format,
	},
	{
		name:        "yamlstruct",
		short:       "Convert YAML to Go struct",
		inExt:       extYAML,
		outExt:      extGo,
		sample:      `name: Alice\nage: 30`,
		emptyFormat: formatYAML,
		transform:   structgen.YAMLToGoStruct,
	},
}
