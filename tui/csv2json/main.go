package csv2json

import (
	tea "charm.land/bubbletea/v2"

	csv2jsonconv "github.com/skatkov/devtui/internal/csv2json"
	"github.com/skatkov/devtui/internal/ui"
)

const Title = "CSV to JSON Converter"

type CSVJsonModel struct {
	ui.BasePagerModel
}

func NewCSVJsonModel(common *ui.CommonModel) CSVJsonModel {
	model := CSVJsonModel{
		BasePagerModel: ui.NewBasePagerModel(common, Title),
	}

	return model
}

func (m CSVJsonModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	return m, m.RunPager(msg, "csv", m.SetContent)
}

func (m CSVJsonModel) View() tea.View {
	return m.RenderView(m.helpView)
}

func (m *CSVJsonModel) SetContent(content string) error {
	m.Content = content

	jsonStr, err := csv2jsonconv.Convert(content)
	if err != nil {
		return err
	}
	m.SetHighlightedContent(jsonStr, "json")
	return nil
}

func (m CSVJsonModel) helpView() string {
	col1 := []string{
		"c              copy JSON",
		"e              edit CSV",
		"v              paste CSV to convert",
		"q/ctrl+c       quit",
	}

	return m.FormatHelpColumns(col1)
}
