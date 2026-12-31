package csv2json

import (
	"bytes"

	tea "charm.land/bubbletea/v2"
	"github.com/alecthomas/chroma/quick"

	"github.com/skatkov/devtui/internal/clipboard"
	csv2jsonconv "github.com/skatkov/devtui/internal/csv2json"
	"github.com/skatkov/devtui/internal/editor"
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
		}
	case editor.EditorFinishedMsg:
		return m, m.paste(msg.Content, msg.Err)
	}

	return m, m.UpdatePager(msg)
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
	m.FormattedContent = jsonStr

	var buf bytes.Buffer
	_ = quick.Highlight(&buf, m.FormattedContent, "json", "terminal", "nord")
	m.Viewport.SetContent(buf.String())
	return nil
}

func (m *CSVJsonModel) paste(content string, err error) tea.Cmd {
	if err == nil {
		err = m.SetContent(content)
	}

	if err != nil {
		return m.ShowErrorMessage(err.Error())
	}
	return m.ShowStatusMessage("Pasted. Press 'c' to copy result.")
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
