// devtui/tui/base64-encoder/main.go
package base64encoder

import (
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/skatkov/devtui/internal/base64"
	"github.com/skatkov/devtui/internal/clipboard"
	"github.com/skatkov/devtui/internal/editor"
	"github.com/skatkov/devtui/internal/ui"
)

const Title = "Base64 Encoder"

type Base64Model struct {
	ui.BasePagerModel
}

func NewBase64Model(common *ui.CommonModel) Base64Model {
	model := Base64Model{
		BasePagerModel: ui.NewBasePagerModel(common, Title),
	}

	return model
}

func (m Base64Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if cmd, handled := m.HandleCommonKeys(msg); handled {
			return m, cmd
		}

		switch msg.String() {
		case "e":
			return m, editor.OpenEditor(m.Content, "txt")
		case "v":
			return m, m.paste(clipboard.Paste())
		}
	case editor.EditorFinishedMsg:
		if msg.Err != nil {
			return m, m.ShowErrorMessage(msg.Err.Error())
		}
		m.SetContent(msg.Content)
		return m, m.ShowStatusMessage("Content encoded. Press 'c' to copy result.")
	case tea.WindowSizeMsg:
		cmd := m.HandleWindowSizeMsg(msg)
		m.SetContent(m.Content)
		return m, cmd
	}

	return m, m.UpdatePager(msg)
}

func (m Base64Model) View() tea.View {
	return m.RenderView(m.helpView)
}

func (m *Base64Model) SetContent(content string) {
	m.Content = content

	// Encode to base64
	result := base64.EncodeString(content)

	// Wrap the base64 output to fit the screen width
	// Use common width minus some padding for readability
	// Minimum width of 20 to ensure readability on very narrow screens
	wrapWidth := max(m.Common.Width-4, 20)

	// Hard wrap the base64 string at character boundaries
	var lines []string
	rest := result
	for len(rest) > wrapWidth {
		lines = append(lines, rest[:wrapWidth])
		rest = rest[wrapWidth:]
	}
	lines = append(lines, rest)

	m.FormattedContent = result // Keep original unwrapped for copying

	m.Viewport.SetContent(strings.Join(lines, "\n"))
}

func (m *Base64Model) paste(content string, err error) tea.Cmd {
	if err != nil {
		return m.ShowErrorMessage(err.Error())
	}
	m.SetContent(content)
	return m.ShowStatusMessage("Pasted and encoded. Press 'c' to copy result.")
}

func (m Base64Model) helpView() string {
	col1 := []string{
		"c              copy base64",
		"e              edit text",
		"v              paste text to encode",
		"q/ctrl+c       quit",
	}

	return m.FormatHelpColumns(col1)
}
