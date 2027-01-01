package root

import (
	"strings"

	"github.com/go-xmlfmt/xmlfmt"
	"github.com/skatkov/devtui/internal/base64"
	"github.com/skatkov/devtui/internal/converter"
	"github.com/skatkov/devtui/internal/csv2json"
	"github.com/skatkov/devtui/internal/format"
	"github.com/skatkov/devtui/internal/structgen"
	"github.com/skatkov/devtui/internal/ui"
	"github.com/skatkov/devtui/internal/yamlfmt"
)

const (
	langJSON = "json"
	langYAML = "yaml"
	langTOML = "toml"
	langHTML = "html"
	langXML  = "xml"
	langCSS  = "css"
)

func infallible(fn func(string) string) func(string) (string, error) {
	return func(s string) (string, error) { return fn(s), nil }
}

// Exported pager configurations shared with CLI --tui subcommands.
var (
	CSSPager = ui.PagerConfig{
		Title:       "CSS Formatter",
		Ext:         langCSS,
		Lexer:       langCSS,
		MouseMotion: true,
		Keys:        ui.PagerKeys("copy formatted CSS", "edit CSS", "paste CSS to format"),
		Transform:   format.CSS,
	}
	GraphQLPager = ui.PagerConfig{
		Title:       "GraphQL Query Formatter",
		Ext:         "graphql",
		Lexer:       "graphql",
		MouseMotion: true,
		Keys:        ui.PagerKeys("copy formatted GraphQL", "edit unformatted GraphQL", "paste unformatted GraphQL"),
		Transform:   format.GraphQL,
	}
	JSONToTOMLPager = ui.PagerConfig{
		Title:     "JSON to TOML Converter",
		Ext:       langJSON,
		Lexer:     langTOML,
		Keys:      ui.PagerKeys("copy TOML", "edit JSON", "paste JSON to convert"),
		Transform: converter.JSONToTOML,
	}
	TOMLPager = ui.PagerConfig{
		Title:     "TOML Formatter",
		Ext:       langTOML,
		Lexer:     langTOML,
		Keys:      ui.PagerKeys("copy formatted TOML", "edit TOML", "paste TOML to format"),
		Transform: format.TOML,
	}
	TOMLToJSONPager = ui.PagerConfig{
		Title:     "TOML to JSON Converter",
		Ext:       langTOML,
		Lexer:     langJSON,
		Keys:      ui.PagerKeys("copy JSON", "edit TOML", "paste TOML to convert"),
		Transform: converter.TOMLToJSON,
	}
	XMLPager = ui.PagerConfig{
		Title:     "XML Formatter",
		Ext:       langXML,
		Lexer:     langXML,
		Keys:      ui.PagerKeys("copy formatted XML", "edit XML", "paste XML to format"),
		Transform: infallible(func(s string) string { return xmlfmt.FormatXML(s, "\t", "  ") }),
	}
)

var (
	base64DecoderPager = ui.PagerConfig{
		Title:       "Base64 Decoder",
		Ext:         "base64",
		PasteStatus: "Pasted and decoded. Press 'c' to copy result.",
		EditStatus:  "Content decoded. Press 'c' to copy result.",
		Keys:        ui.PagerKeys("copy text", "edit base64", "paste base64 to decode"),
		Transform:   base64.DecodeToString,
	}
	jsonPager = ui.PagerConfig{
		Title:       "JSON Formatter",
		Ext:         langJSON,
		Lexer:       langJSON,
		PasteStatus: "Pasted. Press 'c' to copy",
		EditStatus:  "Pasted. Press 'c' to copy",
		Keys:        ui.PagerKeys("copy formatted JSON", "edit unformatted JSON", "paste unformatted JSON"),
		Transform:   infallible(format.JSON),
	}
	yamlPager = ui.PagerConfig{
		Title:     "YAML Formatter",
		Ext:       langYAML,
		Lexer:     langYAML,
		Keys:      ui.PagerKeys("copy formatted YAML", "edit unformatted YAML", "paste unformatted YAML"),
		Transform: yamlfmt.Format,
	}
	markdownPager = ui.PagerConfig{
		Title:       "Markdown Renderer",
		Ext:         "md",
		PasteStatus: "Pasted contents",
		EditStatus:  "Markdown content edited",
		Keys:        ui.PagerKeys("copy rendered markdown", "edit markdown", "paste markdown", ui.KeyBinding{Key: "esc", Description: "return to menu"}),
		Transform:   infallible(format.Markdown),
	}
	jsonStructPager = ui.PagerConfig{
		Title:     "JSON to Go Struct Converter",
		Ext:       langJSON,
		Lexer:     "go",
		Keys:      ui.PagerKeys("copy Go struct", "edit JSON", "paste JSON to convert"),
		Transform: func(s string) (string, error) { return structgen.JSONToGoStruct(strings.NewReader(s)) },
	}
	yamlStructPager = ui.PagerConfig{
		Title:     "YAML to Go Struct Converter",
		Ext:       langYAML,
		Lexer:     "go",
		Keys:      ui.PagerKeys("copy Go struct", "edit YAML", "paste YAML to convert"),
		Transform: func(s string) (string, error) { return structgen.YAMLToGoStruct(strings.NewReader(s)) },
	}
	csv2jsonPager = ui.PagerConfig{
		Title:     "CSV to JSON Converter",
		Ext:       "csv",
		Lexer:     langJSON,
		Keys:      ui.PagerKeys("copy JSON", "edit CSV", "paste CSV to convert"),
		Transform: csv2json.Convert,
	}
	htmlPager = ui.PagerConfig{
		Title:     "HTML Formatter",
		Ext:       langHTML,
		Lexer:     langHTML,
		Keys:      ui.PagerKeys("copy formatted HTML", "edit HTML", "paste HTML to format"),
		Transform: infallible(format.HTML),
	}
	jsonRepairPager = ui.PagerConfig{
		Title:       "JSON Repair",
		Ext:         langJSON,
		Lexer:       langJSON,
		PasteStatus: "Repaired. Press 'c' to copy result.",
		EditStatus:  "Repaired. Press 'c' to copy result.",
		Keys:        ui.PagerKeys("copy repaired JSON", "edit broken JSON", "paste broken JSON to repair"),
		Transform:   format.RepairJSON,
	}
)
