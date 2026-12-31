package json

import (
	"bytes"
	"encoding/json"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/alecthomas/chroma/quick"
	"github.com/skatkov/devtui/internal/clipboard"
	"github.com/skatkov/devtui/internal/editor"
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
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if cmd, handled := m.HandleCommonKeys(msg); handled {
			return m, cmd
		}
		switch msg.String() {
		case "e":
			return m, editor.OpenEditor(m.Content, "json")
		case "v":
			return m, m.loadContent(clipboard.Paste())
		}
	case editor.EditorFinishedMsg:
		return m, m.loadContent(msg.Content, msg.Err)
	}

	return m, m.UpdatePager(msg)
}

// loadContent shows content from the clipboard or editor, or the error that came with it.
func (m *JsonModel) loadContent(content string, err error) tea.Cmd {
	if err == nil {
		err = m.SetContent(content)
	}
	if err != nil {
		return m.ShowErrorMessage(err.Error())
	}
	return m.ShowStatusMessage("Pasted. Press 'c' to copy")
}

func (m JsonModel) View() tea.View {
	return m.RenderView(m.helpView)
}

func (m *JsonModel) SetContent(content string) error {
	m.Content = content
	m.FormattedContent = FormatJSON(content)

	var buf bytes.Buffer
	err := quick.Highlight(&buf, m.FormattedContent, "json", "terminal", "nord")
	if err != nil {
		return err
	}
	m.Viewport.SetContent(buf.String())

	return nil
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
