package root

import (
	"fmt"
	"strings"

	"github.com/go-xmlfmt/xmlfmt"
	"github.com/skatkov/devtui/internal/base64"
	"github.com/skatkov/devtui/internal/converter"
	"github.com/skatkov/devtui/internal/csv2json"
	"github.com/skatkov/devtui/internal/format"
	"github.com/skatkov/devtui/internal/htmlfmt"
	"github.com/skatkov/devtui/internal/structgen"
	"github.com/skatkov/devtui/internal/ui"
	"github.com/skatkov/devtui/internal/yamlfmt"
)

func infallible(fn func(string) string) func(string) (string, error) {
	return func(s string) (string, error) { return fn(s), nil }
}

var simplePagers = map[string]ui.PagerConfig{
	"base64-decoder": {
		Title:       "Base64 Decoder",
		Ext:         "base64",
		PasteStatus: "Pasted and decoded. Press 'c' to copy result.",
		EditStatus:  "Content decoded. Press 'c' to copy result.",
		Keys: []ui.KeyBinding{
			{Key: "c", Description: "copy text"},
			{Key: "e", Description: "edit base64"},
			{Key: "v", Description: "paste base64 to decode"},
			{Key: "q/ctrl+c", Description: "quit"},
		},
		Transform: base64.DecodeToString,
	},
	"json": {
		Title:       "JSON Formatter",
		Ext:         "json",
		Lexer:       "json",
		PasteStatus: "Pasted. Press 'c' to copy",
		EditStatus:  "Pasted. Press 'c' to copy",
		Keys: []ui.KeyBinding{
			{Key: "c", Description: "copy formatted JSON"},
			{Key: "e", Description: "edit unformatted JSON"},
			{Key: "v", Description: "paste unformatted JSON"},
			{Key: "q/ctrl+c", Description: "quit"},
		},
		Transform: infallible(format.JSON),
	},
	"yaml": {
		Title: "YAML Formatter",
		Ext:   "yaml",
		Lexer: "yaml",
		Keys: []ui.KeyBinding{
			{Key: "c", Description: "copy formatted YAML"},
			{Key: "e", Description: "edit unformatted YAML"},
			{Key: "v", Description: "paste unformatted YAML"},
			{Key: "q/ctrl+c", Description: "quit"},
		},
		Transform: yamlfmt.Format,
	},
	"markdown": {
		Title:       "Markdown Renderer",
		Ext:         "md",
		PasteStatus: "Pasted contents",
		EditStatus:  "Markdown content edited",
		Keys: []ui.KeyBinding{
			{Key: "c", Description: "copy rendered markdown"},
			{Key: "e", Description: "edit markdown"},
			{Key: "v", Description: "paste markdown"},
			{Key: "q/ctrl+c", Description: "quit"},
			{Key: "esc", Description: "return to menu"},
		},
		Transform: infallible(format.Markdown),
	},
	"jsonstruct": {
		Title: "JSON to Go Struct Converter",
		Ext:   "json",
		Lexer: "go",
		Keys: []ui.KeyBinding{
			{Key: "c", Description: "copy Go struct"},
			{Key: "e", Description: "edit JSON"},
			{Key: "v", Description: "paste JSON to convert"},
			{Key: "q/ctrl+c", Description: "quit"},
		},
		Transform: func(s string) (string, error) { return structgen.JSONToGoStruct(strings.NewReader(s)) },
	},
	"yamlstruct": {
		Title: "YAML to Go Struct Converter",
		Ext:   "yaml",
		Lexer: "go",
		Keys: []ui.KeyBinding{
			{Key: "c", Description: "copy Go struct"},
			{Key: "e", Description: "edit YAML"},
			{Key: "v", Description: "paste YAML to convert"},
			{Key: "q/ctrl+c", Description: "quit"},
		},
		Transform: func(s string) (string, error) { return structgen.YAMLToGoStruct(strings.NewReader(s)) },
	},
	"csv2json": {
		Title: "CSV to JSON Converter",
		Ext:   "csv",
		Lexer: "json",
		Keys: []ui.KeyBinding{
			{Key: "c", Description: "copy JSON"},
			{Key: "e", Description: "edit CSV"},
			{Key: "v", Description: "paste CSV to convert"},
			{Key: "q/ctrl+c", Description: "quit"},
		},
		Transform: csv2json.Convert,
	},
	"toml2json": {
		Title: "TOML to JSON Converter",
		Ext:   "toml",
		Lexer: "json",
		Keys: []ui.KeyBinding{
			{Key: "c", Description: "copy JSON"},
			{Key: "e", Description: "edit TOML"},
			{Key: "v", Description: "paste TOML to convert"},
			{Key: "q/ctrl+c", Description: "quit"},
		},
		Transform: converter.TOMLToJSON,
	},
	"json2toml": {
		Title: "JSON to TOML Converter",
		Ext:   "json",
		Lexer: "TOML",
		Keys: []ui.KeyBinding{
			{Key: "c", Description: "copy TOML"},
			{Key: "e", Description: "edit JSON"},
			{Key: "v", Description: "paste JSON to convert"},
			{Key: "q/ctrl+c", Description: "quit"},
		},
		Transform: func(s string) (string, error) {
			out, err := converter.JSONToTOML(s)
			if err != nil {
				return "", fmt.Errorf("error converting JSON to TOML: %v", err)
			}
			return out, nil
		},
	},
	"toml": {
		Title: "TOML Formatter",
		Ext:   "toml",
		Lexer: "TOML",
		Keys: []ui.KeyBinding{
			{Key: "c", Description: "copy formatted TOML"},
			{Key: "e", Description: "edit TOML"},
			{Key: "v", Description: "paste TOML to format"},
			{Key: "q/ctrl+c", Description: "quit"},
		},
		Transform: format.TOML,
	},
	"html": {
		Title: "HTML Formatter",
		Ext:   "html",
		Lexer: "html",
		Keys: []ui.KeyBinding{
			{Key: "c", Description: "copy formatted HTML"},
			{Key: "e", Description: "edit HTML"},
			{Key: "v", Description: "paste HTML to format"},
			{Key: "q/ctrl+c", Description: "quit"},
		},
		Transform: infallible(htmlfmt.Format),
	},
	"xml": {
		Title: "XML Formatter",
		Ext:   "xml",
		Lexer: "xml",
		Keys: []ui.KeyBinding{
			{Key: "c", Description: "copy formatted XML"},
			{Key: "e", Description: "edit XML"},
			{Key: "v", Description: "paste XML to format"},
			{Key: "q/ctrl+c", Description: "quit"},
		},
		Transform: infallible(func(s string) string { return xmlfmt.FormatXML(s, "\t", "  ") }),
	},
	"css": {
		Title:       "CSS Formatter",
		Ext:         "css",
		Lexer:       "css",
		MouseMotion: true,
		Keys: []ui.KeyBinding{
			{Key: "c", Description: "copy formatted CSS"},
			{Key: "e", Description: "edit CSS"},
			{Key: "v", Description: "paste CSS to format"},
			{Key: "q/ctrl+c", Description: "quit"},
		},
		Transform: format.CSS,
	},
	"graphql-query": {
		Title:       "GraphQL Query Formatter",
		Ext:         "graphql",
		Lexer:       "graphql",
		MouseMotion: true,
		Keys: []ui.KeyBinding{
			{Key: "c", Description: "copy formatted GraphQL"},
			{Key: "e", Description: "edit unformatted GraphQL"},
			{Key: "v", Description: "paste unformatted GraphQL"},
			{Key: "q/ctrl+c", Description: "quit"},
		},
		Transform: format.GraphQL,
	},
	"jsonrepair": {
		Title:       "JSON Repair",
		Ext:         "json",
		Lexer:       "json",
		PasteStatus: "Repaired. Press 'c' to copy result.",
		EditStatus:  "Repaired. Press 'c' to copy result.",
		Keys: []ui.KeyBinding{
			{Key: "c", Description: "copy repaired JSON"},
			{Key: "e", Description: "edit broken JSON"},
			{Key: "v", Description: "paste broken JSON to repair"},
			{Key: "q/ctrl+c", Description: "quit"},
		},
		Transform: format.RepairJSON,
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
