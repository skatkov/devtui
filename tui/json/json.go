package json

import (
	"bytes"
	"encoding/json"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/skatkov/devtui/internal/ui"
)

const Title = "JSON Formatter"

type JsonModel struct {
	ui.BasePagerModel
}

func NewJsonModel(common *ui.CommonModel) JsonModel {
	model := JsonModel{
		BasePagerModel: ui.NewBasePagerModel(common, Title),
	}

	return model
}

func (m JsonModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	const status = "Pasted. Press 'c' to copy"
	return m, m.RunInfalliblePager(msg, "json", status, status, m.SetContent)
}

func (m JsonModel) View() tea.View {
	return m.RenderView(m.helpView)
}

func (m *JsonModel) SetContent(content string) {
	m.Content = content
	m.SetHighlightedContent(FormatJSON(content), "json")
}

func (m JsonModel) helpView() string {
	col1 := []string{
		"c              copy formatted JSON",
		"e              edit unformatted JSON",
		"v              paste unformatted JSON",
		"q/ctrl+c       quit",
	}

	return m.FormatHelpColumns(col1)
}

func FormatJSON(content string) string {
	var buf bytes.Buffer
	if err := json.Indent(&buf, []byte(content), "", "  "); err != nil {
		return content
	}
	// json.Indent keeps trailing whitespace; end with exactly one newline.
	return strings.TrimRight(buf.String(), " \t\r\n") + "\n"
}
