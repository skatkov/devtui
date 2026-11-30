package csv2md

import (
	"fmt"
	"regexp"
	"strings"
)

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

// Convert formats data from file or stdin as markdown
func Convert(header string, records [][]string, aligned bool) []string {
	// Preallocate result slice to reduce allocations
	// Size estimate: header (if exists) + empty line + records + separator line
	resultSize := len(records) + 1 // +1 for the separator after header row
	if len(header) > 0 {
		resultSize += 2 // Add 2 for header title and blank line
	}
	result := make([]string, 0, resultSize)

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
				length := len(escapeCell(col))
				if len(widths) == 0 || widths[col_idx] < length {
					widths[col_idx] = length
				}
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
				if !aligned || widths[col_idx] < 3 {
					sepBuilder.WriteString("--- | ")
				} else {
					sepBuilder.WriteString(strings.Repeat("-", widths[col_idx]) + " | ")
				}
			}
			result = append(result, sepBuilder.String())
		}
	}
	return result
}

func Print(data []string) {
	for _, row := range data {
		fmt.Println(row)
	}
}
