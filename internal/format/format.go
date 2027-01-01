package format

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	jsonrepair "github.com/RealAlexandreAI/json-repair"
	"github.com/charmbracelet/glamour"
	"github.com/client9/csstool"
	"github.com/pelletier/go-toml/v2"
	"github.com/vektah/gqlparser/v2/ast"
	"github.com/vektah/gqlparser/v2/formatter"
	"github.com/vektah/gqlparser/v2/parser"
	"github.com/yosssi/gohtml"
)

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
	return formatCSS(content, 2, true)
}

// MinifyCSS minifies CSS by stripping whitespace and optional semicolons.
func MinifyCSS(content string) (string, error) {
	return formatCSS(content, 0, false)
}

func formatCSS(content string, indent int, alwaysSemicolon bool) (string, error) {
	var buf bytes.Buffer
	cssformat := csstool.NewCSSFormat(indent, false, nil)
	cssformat.AlwaysSemicolon = alwaysSemicolon
	if err := cssformat.Format(strings.NewReader(content), &buf); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// GraphQL parses and formats a GraphQL query document.
func GraphQL(content string) (string, error) {
	query, err := parser.ParseQuery(&ast.Source{Input: content})
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	formatter.NewFormatter(&buf).FormatQueryDocument(query)
	return buf.String(), nil
}

// HTML formats HTML content with consistent indentation.
func HTML(content string) string {
	return gohtml.Format(content)
}

// Markdown renders markdown for dark terminals, returning raw content on error.
func Markdown(content string) string {
	if content == "" {
		return ""
	}
	out, err := glamour.Render(content, "dark")
	if err != nil {
		return content
	}
	return out
}
