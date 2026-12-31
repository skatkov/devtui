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
	AlignColumns bool
	comma        rune
	ext          string
}

func NewDelimitedModel(common *ui.CommonModel, title string, comma rune, ext string) CSV2MDModel {
	return CSV2MDModel{
		BasePagerModel: ui.NewBasePagerModel(common, title),
		AlignColumns:   true,
		comma:          comma,
		ext:            ext,
	}
}

func NewCSV2MDModel(common *ui.CommonModel) CSV2MDModel {
	return NewDelimitedModel(common, Title, ',', "csv")
}

func (m CSV2MDModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmd := m.UpdateDelimited(msg)
	return m, cmd
}

func (m *CSV2MDModel) UpdateDelimited(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "a":
			m.AlignColumns = !m.AlignColumns
			if m.Content == "" {
				return nil
			}
			if err := m.SetContent(m.Content); err != nil {
				return m.ShowErrorMessage(err.Error())
			}
			if m.AlignColumns {
				return m.ShowStatusMessage("Columns aligned")
			}
			return m.ShowStatusMessage("Columns unaligned")
		}
	}

	return m.RunPager(msg, m.ext, m.SetContent)
}

func (m CSV2MDModel) View() tea.View {
	return m.RenderView(m.helpView)
}

func (m *CSV2MDModel) SetContent(content string) error {
	m.Content = content

	formatted, err := csv2md.ConvertDelimited(content, m.comma, m.AlignColumns)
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
