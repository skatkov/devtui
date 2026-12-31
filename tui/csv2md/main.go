// devtui/tui/csv2md/main.go
package csv2md

import (
	tea "charm.land/bubbletea/v2"

	"github.com/skatkov/devtui/internal/csv2md"
	"github.com/skatkov/devtui/internal/ui"
)

const Title = "CSV to Markdown Table Converter"

type CSV2MDModel struct {
	ui.BasePagerModel
	alignColumns bool
}

func NewCSV2MDModel(common *ui.CommonModel) CSV2MDModel {
	model := CSV2MDModel{
		BasePagerModel: ui.NewBasePagerModel(common, Title),
		alignColumns:   true, // default to aligned columns
	}

	return model
}

func (m CSV2MDModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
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

	return m, m.RunPager(msg, "csv", m.SetContent)
}

func (m CSV2MDModel) View() tea.View {
	return m.RenderView(m.helpView)
}

func (m *CSV2MDModel) SetContent(content string) error {
	m.Content = content

	formatted, err := csv2md.ConvertDelimited(content, ',', m.alignColumns)
	if err != nil {
		return err
	}
	m.FormattedContent = formatted
	m.Viewport.SetContent(formatted)
	return nil
}

func (m CSV2MDModel) helpView() string {
	col1 := []string{
		"c              copy markdown",
		"e              edit",
		"v              paste to convert",
		"a              toggle column alignment",
		"q/ctrl+c       quit",
	}

	return m.FormatHelpColumns(col1)
}
