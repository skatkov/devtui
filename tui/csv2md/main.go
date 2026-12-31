// devtui/tui/csv2md/main.go
package csv2md

import (
	tea "charm.land/bubbletea/v2"

	"github.com/skatkov/devtui/internal/clipboard"
	"github.com/skatkov/devtui/internal/csv2md"
	"github.com/skatkov/devtui/internal/editor"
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
		if cmd, handled := m.HandleCommonKeys(msg); handled {
			return m, cmd
		}

		switch msg.String() {
		case "e":
			return m, editor.OpenEditor(m.Content, "csv")
		case "v":
			return m, m.paste(clipboard.Paste())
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
	case editor.EditorFinishedMsg:
		return m, m.paste(msg.Content, msg.Err)
	}

	return m, m.UpdatePager(msg)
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

func (m *CSV2MDModel) paste(content string, err error) tea.Cmd {
	if err == nil {
		err = m.SetContent(content)
	}

	if err != nil {
		return m.ShowErrorMessage(err.Error())
	}
	return m.ShowStatusMessage("Pasted. Press 'c' to copy result.")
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
