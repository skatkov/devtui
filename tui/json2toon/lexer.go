package json2toon

import (
	"github.com/alecthomas/chroma/v3"
	"github.com/alecthomas/chroma/v3/lexers"
)

func init() {
	lexers.Register(chroma.MustNewLexer(
		&chroma.Config{
			Name:      "TOON",
			Aliases:   []string{"toon"},
			Filenames: []string{"*.toon"},
		},
		toonRules,
	))
}

func toonRules() chroma.Rules {
	return chroma.Rules{
		"root": {
			// Leading list-item dash: - ...
			{
				Pattern: `^([ \t]*)(-)([ \t]+)`,
				Type:    chroma.ByGroups(chroma.Text, chroma.Punctuation, chroma.Text),
			},
			// Key with tabular array header: key[#2]{id,name}:
			{
				Pattern: `([ \t]*)("(?:\\.|[^"\\])*"|[^ \t:\[\]{},\n][^:\[\]{},\n]*?)(\[)(#?)(\d+)(\])(\{)`,
				Type:    chroma.ByGroups(chroma.Text, chroma.NameTag, chroma.Punctuation, chroma.Operator, chroma.LiteralNumberInteger, chroma.Punctuation, chroma.Punctuation),
				Mutator: chroma.Push("fields"),
			},
			// Key with inline/list array header: key[#2]:
			{
				Pattern: `([ \t]*)("(?:\\.|[^"\\])*"|[^ \t:\[\]{},\n][^:\[\]{},\n]*?)(\[)(#?)(\d+)(\])(:)`,
				Type:    chroma.ByGroups(chroma.Text, chroma.NameTag, chroma.Punctuation, chroma.Operator, chroma.LiteralNumberInteger, chroma.Punctuation, chroma.Punctuation),
				Mutator: chroma.Push("line_value"),
			},
			// Anonymous array header: [#2]{id,name}: or [2]:
			{
				Pattern: `([ \t]*)(\[)(#?)(\d+)(\])(\{)`,
				Type:    chroma.ByGroups(chroma.Text, chroma.Punctuation, chroma.Operator, chroma.LiteralNumberInteger, chroma.Punctuation, chroma.Punctuation),
				Mutator: chroma.Push("fields"),
			},
			{
				Pattern: `([ \t]*)(\[)(#?)(\d+)(\])(:)`,
				Type:    chroma.ByGroups(chroma.Text, chroma.Punctuation, chroma.Operator, chroma.LiteralNumberInteger, chroma.Punctuation, chroma.Punctuation),
				Mutator: chroma.Push("line_value"),
			},
			// Standard key: value
			{
				Pattern: `([ \t]*)("(?:\\.|[^"\\])*"|[^ \t:\[\]{},\n][^:\[\]{},\n]*?)(:)`,
				Type:    chroma.ByGroups(chroma.Text, chroma.NameTag, chroma.Punctuation),
				Mutator: chroma.Push("line_value"),
			},
			// Tabular data row or bare value line
			chroma.Include("values"),
			{Pattern: `\n`, Type: chroma.Text},
		},
		"fields": {
			{Pattern: `(\})(:?)`, Type: chroma.ByGroups(chroma.Punctuation, chroma.Punctuation)},
			{Pattern: `,`, Type: chroma.Punctuation},
			{Pattern: `"(?:\\.|[^"\\])*"|[^,}\n]+`, Type: chroma.NameAttribute},
		},
		"line_value": {
			chroma.Include("values"),
		},
		"values": {
			{Pattern: `,`, Type: chroma.Punctuation},
			{Pattern: `"(?:\\.|[^"\\])*"`, Type: chroma.LiteralStringDouble},
			{Pattern: `\b(?:true|false|null)\b(?=[,\s]|$)`, Type: chroma.KeywordConstant},
			{Pattern: `-?\b\d+(?:\.\d+)?(?:[eE][+-]?\d+)?(?=[,\s]|$)`, Type: chroma.LiteralNumber},
			{Pattern: `[ \t]+`, Type: chroma.Text},
			{Pattern: `[^,\n"]+`, Type: chroma.LiteralString},
		},
	}
}
