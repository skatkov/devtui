package csv2md

import (
	"encoding/csv"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"miren.dev/proof/constrain"
)

func _() {
	constrain.Needs()
}

// lineBreak matches a line break and the backslashes right before it
var lineBreak = regexp.MustCompile(`(\\*)(\r\n|\r|\n)`)

// escapeCell keeps a cell inside its table cell: a "|" would end it and a line
// break would end the row. A backslash before the <br> would escape its "<",
// so backslashes there are doubled.
func escapeCell(cell string) string {
	cell = strings.ReplaceAll(cell, "|", `\|`)
	if !strings.ContainsAny(cell, "\r\n") {
		return cell
	}
	return lineBreak.ReplaceAllStringFunc(cell, func(m string) string {
		backslashes := len(m) - len(strings.TrimLeft(m, `\`))
		return strings.Repeat(`\`, 2*backslashes) + "<br>"
	})
}

// ConvertDelimited parses delimited content and formats it as a markdown table.
func ConvertDelimited(content string, comma rune, aligned bool) (string, error) {
	reader := csv.NewReader(strings.NewReader(content))
	reader.Comma = comma
	rows, err := reader.ReadAll()
	if err != nil {
		return "", err
	}
	if rows == nil {
		return "", errors.New("empty content")
	}
	return strings.Join(Convert("", rows, aligned), "\n"), nil
}

// Convert formats data from file or stdin as markdown
func Convert(header string, records [][]string, aligned bool) []string {
	var result []string

	// add h1 if passed
	header = strings.Trim(header, "\t\r\n ")
	if len(header) != 0 {
		result = append(result, "# "+header)
		result = append(result, "")
	}

	// if user wants aligned columns width then we
	// count max length of every value in every column
	widths := make(map[int]int)
	if aligned {
		for _, row := range records {
			for col_idx, col := range row {
				widths[col_idx] = max(widths[col_idx], len(escapeCell(col)))
			}
		}
	}

	// build markdown table
	for row_idx, row := range records {
		// table content
		var builder strings.Builder
		builder.WriteString("| ")
		for col_idx, col := range row {
			if aligned {
				fmt.Fprintf(&builder, "%-*s | ", widths[col_idx], escapeCell(col))
			} else {
				builder.WriteString(escapeCell(col) + " | ")
			}
		}
		result = append(result, builder.String())

		// content separator only after first row (header)
		if row_idx == 0 {
			var sepBuilder strings.Builder
			sepBuilder.WriteString("| ")
			for col_idx := range row {
				if aligned {
					// A separator needs at least three dashes.
					sepBuilder.WriteString(strings.Repeat("-", max(widths[col_idx], 3)) + " | ")
				} else {
					sepBuilder.WriteString("--- | ")
				}
			}
			result = append(result, sepBuilder.String())
		}
	}
	return result
}
