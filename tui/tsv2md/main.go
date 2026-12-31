package tsv2md

import (
	tea "charm.land/bubbletea/v2"

	"github.com/skatkov/devtui/internal/ui"
	"github.com/skatkov/devtui/tui/csv2md"
)

const Title = "TSV to Markdown Table Converter"

type TSV2MDModel struct {
	csv2md.CSV2MDModel
}

func NewTSV2MDModel(common *ui.CommonModel) TSV2MDModel {
	return TSV2MDModel{
		CSV2MDModel: csv2md.NewDelimitedModel(common, Title, '\t', "tsv"),
	}
}

func (m TSV2MDModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmd := m.UpdateDelimited(msg)
	return m, cmd
}

func (m TSV2MDModel) View() tea.View {
	return m.RenderView(m.helpView)
}

func (m TSV2MDModel) helpView() string {
	col1 := []string{
		"c              copy markdown",
		"e              edit",
		"v              paste to convert",
		"a              toggle column alignment",
		"q/ctrl+c       quit",
	}

	return m.FormatHelpColumns(col1)
}
