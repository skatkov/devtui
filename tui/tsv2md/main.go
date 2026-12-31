package tsv2md

import (
	tea "charm.land/bubbletea/v2"

	"github.com/skatkov/devtui/internal/csv2md"
	"github.com/skatkov/devtui/internal/ui"
)

const Title = "TSV to Markdown Table Converter"

type TSV2MDModel struct {
	ui.BasePagerModel
	alignColumns bool
}

func NewTSV2MDModel(common *ui.CommonModel) TSV2MDModel {
	model := TSV2MDModel{
		BasePagerModel: ui.NewBasePagerModel(common, Title),
		alignColumns:   true,
	}

	return model
}

func (m TSV2MDModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "a":
			m.alignColumns = !m.alignColumns
			if m.Content == "" {
				return m, nil
			}
			if err := m.SetContent(m.Content); err != nil {
				return m, m.ShowErrorMessage(err.Error())
			}
			if m.alignColumns {
				return m, m.ShowStatusMessage("Columns aligned")
			}
			return m, m.ShowStatusMessage("Columns unaligned")
		}
	}

	return m, m.RunPager(msg, "tsv", m.SetContent)
}

func (m TSV2MDModel) View() tea.View {
	return m.RenderView(m.helpView)
}

func (m *TSV2MDModel) SetContent(content string) error {
	m.Content = content

	formatted, err := csv2md.ConvertDelimited(content, '\t', m.alignColumns)
	if err != nil {
		return err
	}
	m.FormattedContent = formatted
	m.Viewport.SetContent(formatted)
	return nil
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
