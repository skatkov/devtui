package csv2md

import (
	"github.com/alecthomas/chroma/v3"
	"github.com/alecthomas/chroma/v3/lexers"
)

func init() {
	lexers.Register(chroma.MustNewLexer(
		&chroma.Config{
			Name:    "Markdown Table",
			Aliases: []string{"markdown-table"},
		},
		markdownTableRules,
	))
}

func markdownTableRules() chroma.Rules {
	return chroma.Rules{
		// First line is always the table header row.
		"root": {
			{Pattern: `\\\|`, Type: chroma.LiteralStringEscape},
			{Pattern: `\|`, Type: chroma.Punctuation},
			{Pattern: `<br>`, Type: chroma.NameTag},
			{Pattern: `[ \t]+`, Type: chroma.Text},
			{Pattern: `\n`, Type: chroma.Text, Mutator: chroma.Push("body")},
			{Pattern: `(?:\\.|[^|<\n])+`, Type: chroma.GenericHeading},
		},
		// Separator row and data rows.
		"body": {
			{Pattern: `\\\|`, Type: chroma.LiteralStringEscape},
			{Pattern: `\|`, Type: chroma.Punctuation},
			{Pattern: `:?\-{3,}:?(?=[ \t]*\|)`, Type: chroma.LiteralStringDoc},
			{Pattern: `<br>`, Type: chroma.NameTag},
			{Pattern: `\b(?:true|false|null)\b(?=[ \t]*(?:\||$))`, Type: chroma.KeywordConstant},
			{Pattern: `-?\b\d+(?:\.\d+)?(?:[eE][+-]?\d+)?(?=[ \t]*(?:\||$))`, Type: chroma.LiteralNumber},
			{Pattern: `[ \t]+`, Type: chroma.Text},
			{Pattern: `\n`, Type: chroma.Text},
			{Pattern: `(?:\\.|[^|<\n])+`, Type: chroma.LiteralString},
		},
	}
}
