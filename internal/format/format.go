package format

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"charm.land/glamour/v2"
	jsonrepair "github.com/RealAlexandreAI/json-repair"
	"github.com/client9/csstool"
	"github.com/go-xmlfmt/xmlfmt"
	"github.com/pelletier/go-toml/v2"
	"github.com/vektah/gqlparser/v2/ast"
	"github.com/vektah/gqlparser/v2/formatter"
	"github.com/vektah/gqlparser/v2/parser"
	"github.com/yosssi/gohtml"
	"golang.org/x/net/html"
	"miren.dev/proof/constrain"
)

func _() {
	constrain.Needs()
}

// JSON indents JSON with 2 spaces; invalid input is returned unchanged.
func JSON(content string) string {
	var buf bytes.Buffer
	if err := json.Indent(&buf, []byte(content), "", "  "); err != nil {
		return content
	}
	// json.Indent keeps trailing whitespace; end with exactly one newline.
	return strings.TrimRight(buf.String(), " \t\r\n") + "\n"
}

// RepairJSON repairs malformed JSON input.
func RepairJSON(content string) (string, error) {
	repaired, err := jsonrepair.RepairJSON(content)
	if err != nil {
		return "", fmt.Errorf("failed to repair JSON: %w", err)
	}
	return repaired, nil
}

// TOML parses and re-encodes TOML with standard formatting.
func TOML(content string) (string, error) {
	var v any
	if err := toml.Unmarshal([]byte(content), &v); err != nil {
		return "", fmt.Errorf("TOML parsing error: %s", err.Error())
	}

	var buf bytes.Buffer
	if err := toml.NewEncoder(&buf).Encode(v); err != nil {
		return "", fmt.Errorf("TOML encoding error: %s", err.Error())
	}
	return buf.String(), nil
}

// CSS formats CSS with 2-space indentation and trailing semicolons.
func CSS(content string) (string, error) {
	constrain.Needs(constrain.Clock, constrain.Fs)
	return CSSWithOptions(content, 2, false, true)
}

// MinifyCSS minifies CSS by stripping whitespace and optional semicolons.
func MinifyCSS(content string) (string, error) {
	constrain.Needs(constrain.Clock, constrain.Fs)
	return CSSWithOptions(content, 0, false, false)
}

// CSSWithOptions formats CSS with custom indent width, tab mode, and semicolon behavior.
func CSSWithOptions(content string, indent int, tab, alwaysSemicolon bool) (string, error) {
	constrain.Needs(constrain.Clock, constrain.Fs)
	var buf bytes.Buffer
	cssformat := csstool.NewCSSFormat(indent, tab, nil)
	cssformat.AlwaysSemicolon = alwaysSemicolon
	if err := cssformat.Format(strings.NewReader(content), &buf); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// GraphQL parses and formats a GraphQL query document.
func GraphQL(content string) (string, error) {
	return GraphQLWithOptions(content, "", false)
}

// GraphQLWithOptions parses and formats a GraphQL query document with custom indent and comments.
func GraphQLWithOptions(content, indent string, withComments bool) (string, error) {
	query, err := parser.ParseQuery(&ast.Source{Input: content, Name: "stdin"})
	if err != nil {
		return "", err
	}
	var opts []formatter.FormatterOption
	if indent != "" {
		opts = append(opts, formatter.WithIndent(indent))
	}
	if withComments {
		opts = append(opts, formatter.WithComments())
	}
	var buf strings.Builder
	formatter.NewFormatter(&buf, opts...).FormatQueryDocument(query)
	return buf.String(), nil
}

// gohtml shares this hook across calls. Configure it once so the CLI and
// TUI preserve script indentation alongside the default preformatted tags.
func init() {
	isPreformatted := gohtml.IsPreformatted
	gohtml.IsPreformatted = func(token html.Token) bool {
		return token.Data == "script" || isPreformatted(token)
	}
}

// HTML formats HTML while preserving indentation inside scripts.
func HTML(content string) string {
	return gohtml.Format(content)
}

// XML formats XML with a tab prefix and 2-space indentation.
func XML(content string) string {
	return XMLWithOptions(content, "\t", "  ", false)
}

// XMLWithOptions formats XML with custom prefix, indentation, and comment nesting.
func XMLWithOptions(content, prefix, indent string, nested bool) string {
	return xmlfmt.FormatXML(content, prefix, indent, nested)
}

// Markdown renders markdown for dark terminals, returning raw content on error.
func Markdown(content string) string {
	constrain.Needs(constrain.Clock, constrain.Env, constrain.Fs, constrain.Net, constrain.Proc, constrain.Random)
	constrain.Ensures(func(res string) bool { return len(content) > 0 || len(res) == 0 })
	if content == "" {
		return ""
	}
	out, err := glamour.Render(content, "dark")
	if err != nil {
		return content
	}
	return out
}
