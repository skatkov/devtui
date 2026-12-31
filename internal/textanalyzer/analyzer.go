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
func Analyze(text string) (TextStats, error) {
	constrain.Fails()
	constrain.NoPanic()
	constrain.Terminates()
	stats := TextStats{}

	stats.Characters = len([]rune(text))

	// Count spaces
	for _, r := range text {
		if unicode.IsSpace(r) {
			stats.Spaces++
		}
	}

	// Count words
	fields := strings.Fields(text)
	stats.Words = len(fields)

	return stats, nil
}
