package textanalyzer

import (
	"strings"
	"unicode"

	"miren.dev/proof/constrain"
)

func _() {
	constrain.Needs()
}

// TextStats represents the statistical information extracted from a text
type TextStats struct {
	Characters int
	Words      int
	Spaces     int
}

// Analyze processes the given text and returns statistical information
func Analyze(text string) TextStats {
	constrain.NoPanic()
	constrain.NoWrite()
	constrain.Terminates()
	stats := TextStats{}

	for _, r := range text {
		stats.Characters++
		if unicode.IsSpace(r) {
			stats.Spaces++
		}
	}

	stats.Words = len(strings.Fields(text))

	return stats
}
