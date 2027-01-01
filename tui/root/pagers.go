package root

import (
	"fmt"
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

func pagerKeys(copyDesc, editDesc, pasteDesc string, extra ...ui.KeyBinding) []ui.KeyBinding {
	keys := []ui.KeyBinding{
		{Key: "c", Description: copyDesc},
		{Key: "e", Description: editDesc},
		{Key: "v", Description: pasteDesc},
	}
	keys = append(keys, extra...)
	return append(keys, ui.KeyBinding{Key: "q/ctrl+c", Description: "quit"})
}

var simplePagers = map[string]ui.PagerConfig{
	"base64-decoder": {
		Title:       "Base64 Decoder",
		Ext:         "base64",
		PasteStatus: "Pasted and decoded. Press 'c' to copy result.",
		EditStatus:  "Content decoded. Press 'c' to copy result.",
		Keys:        pagerKeys("copy text", "edit base64", "paste base64 to decode"),
		Transform:   base64.DecodeToString,
	},
	langJSON: {
		Title:       "JSON Formatter",
		Ext:         langJSON,
		Lexer:       langJSON,
		PasteStatus: "Pasted. Press 'c' to copy",
		EditStatus:  "Pasted. Press 'c' to copy",
		Keys:        pagerKeys("copy formatted JSON", "edit unformatted JSON", "paste unformatted JSON"),
		Transform:   infallible(format.JSON),
	},
	langYAML: {
		Title:     "YAML Formatter",
		Ext:       langYAML,
		Lexer:     langYAML,
		Keys:      pagerKeys("copy formatted YAML", "edit unformatted YAML", "paste unformatted YAML"),
		Transform: yamlfmt.Format,
	},
	"markdown": {
		Title:       "Markdown Renderer",
		Ext:         "md",
		PasteStatus: "Pasted contents",
		EditStatus:  "Markdown content edited",
		Keys:        append(pagerKeys("copy rendered markdown", "edit markdown", "paste markdown"), ui.KeyBinding{Key: "esc", Description: "return to menu"}),
		Transform:   infallible(format.Markdown),
	},
	"jsonstruct": {
		Title:     "JSON to Go Struct Converter",
		Ext:       langJSON,
		Lexer:     "go",
		Keys:      pagerKeys("copy Go struct", "edit JSON", "paste JSON to convert"),
		Transform: func(s string) (string, error) { return structgen.JSONToGoStruct(strings.NewReader(s)) },
	},
	"yamlstruct": {
		Title:     "YAML to Go Struct Converter",
		Ext:       langYAML,
		Lexer:     "go",
		Keys:      pagerKeys("copy Go struct", "edit YAML", "paste YAML to convert"),
		Transform: func(s string) (string, error) { return structgen.YAMLToGoStruct(strings.NewReader(s)) },
	},
	"csv2json": {
		Title:     "CSV to JSON Converter",
		Ext:       "csv",
		Lexer:     langJSON,
		Keys:      pagerKeys("copy JSON", "edit CSV", "paste CSV to convert"),
		Transform: csv2json.Convert,
	},
	"toml2json": {
		Title:     "TOML to JSON Converter",
		Ext:       langTOML,
		Lexer:     langJSON,
		Keys:      pagerKeys("copy JSON", "edit TOML", "paste TOML to convert"),
		Transform: converter.TOMLToJSON,
	},
	"json2toml": {
		Title: "JSON to TOML Converter",
		Ext:   langJSON,
		Lexer: "TOML",
		Keys:  pagerKeys("copy TOML", "edit JSON", "paste JSON to convert"),
		Transform: func(s string) (string, error) {
			out, err := converter.JSONToTOML(s)
			if err != nil {
				return "", fmt.Errorf("error converting JSON to TOML: %v", err)
			}
			return out, nil
		},
	},
	langTOML: {
		Title:     "TOML Formatter",
		Ext:       langTOML,
		Lexer:     "TOML",
		Keys:      pagerKeys("copy formatted TOML", "edit TOML", "paste TOML to format"),
		Transform: format.TOML,
	},
	langHTML: {
		Title:     "HTML Formatter",
		Ext:       langHTML,
		Lexer:     langHTML,
		Keys:      pagerKeys("copy formatted HTML", "edit HTML", "paste HTML to format"),
		Transform: infallible(format.HTML),
	},
	langXML: {
		Title:     "XML Formatter",
		Ext:       langXML,
		Lexer:     langXML,
		Keys:      pagerKeys("copy formatted XML", "edit XML", "paste XML to format"),
		Transform: infallible(func(s string) string { return xmlfmt.FormatXML(s, "\t", "  ") }),
	},
	langCSS: {
		Title:       "CSS Formatter",
		Ext:         langCSS,
		Lexer:       langCSS,
		MouseMotion: true,
		Keys:        pagerKeys("copy formatted CSS", "edit CSS", "paste CSS to format"),
		Transform:   format.CSS,
	},
	"graphql-query": {
		Title:       "GraphQL Query Formatter",
		Ext:         "graphql",
		Lexer:       "graphql",
		MouseMotion: true,
		Keys:        pagerKeys("copy formatted GraphQL", "edit unformatted GraphQL", "paste unformatted GraphQL"),
		Transform:   format.GraphQL,
	},
	"jsonrepair": {
		Title:       "JSON Repair",
		Ext:         langJSON,
		Lexer:       langJSON,
		PasteStatus: "Repaired. Press 'c' to copy result.",
		EditStatus:  "Repaired. Press 'c' to copy result.",
		Keys:        pagerKeys("copy repaired JSON", "edit broken JSON", "paste broken JSON to repair"),
		Transform:   format.RepairJSON,
	},
}

// NewPager returns a configured SimplePager for a registered pager tool ID.
func NewPager(id string, common *ui.CommonModel) ui.SimplePager {
	cfg, ok := simplePagers[id]
	if !ok {
		panic("unknown pager: " + id)
	}
	return ui.NewSimplePager(common, cfg)
}
