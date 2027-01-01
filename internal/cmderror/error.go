package cmderror

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"miren.dev/proof/constrain"
)

func _() {
	constrain.Needs()
}

var knownExtensions = [...]string{
	".json", ".toml", ".yaml", ".yml", ".xml", ".csv", ".tsv",
	".gql", ".graphql", ".css", ".html", ".htm", ".md", ".txt",
}

func LooksLikeFilePath(input string) bool {
	constrain.Ensures(func(ok bool) bool { return !ok || len(input) <= 500 })
	constrain.NoPanic()
	constrain.NoWrite()
	if len(input) > 500 {
		return false
	}

	trimmed := strings.TrimSpace(input)
	if strings.IndexAny(trimmed, "{[<#") == 0 {
		return false
	}

	if strings.Contains(input, "/") || strings.Contains(input, "\\") {
		return true
	}

	ext := strings.ToLower(filepath.Ext(trimmed))
	return slices.Contains(knownExtensions[:], ext)
}

func FormatParseError(command, input string, err error) error {
	constrain.Requires(func() bool { return err != nil })
	constrain.Ensures(func(res error) bool { return res != nil })
	if !LooksLikeFilePath(input) {
		return err
	}

	return fmt.Errorf("%w\n\nHint: '%s' looks like a file path. \n\n To read from a file, use:\n  devtui %s < %s",
		err, input, command, input)
}
