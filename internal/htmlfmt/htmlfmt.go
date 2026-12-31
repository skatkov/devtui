package htmlfmt

import (
	"github.com/yosssi/gohtml"
	"miren.dev/proof/constrain"
)

func _() {
	constrain.Needs()
}

// Format formats HTML content with consistent indentation.
func Format(content string) string {
	return gohtml.Format(content)
}
