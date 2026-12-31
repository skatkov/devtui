package markdown

import (
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/glamour"
	"github.com/skatkov/devtui/internal/clipboard"
	"github.com/skatkov/devtui/internal/editor"
	"github.com/skatkov/devtui/internal/ui"
)

const Title = "Markdown Renderer"

type MarkdownModel struct {
	ui.BasePagerModel
}

func NewMarkdownModel(common *ui.CommonModel) MarkdownModel {
	return MarkdownModel{
		BasePagerModel: ui.NewBasePagerModel(common, Title),
	}
}

func (m MarkdownModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if cmd, handled := m.HandleCommonKeys(msg); handled {
			return m, cmd
		}

		switch msg.String() {
		case "e":
			return m, editor.OpenEditor(m.Content, "md")
		case "v":
			content, err := clipboard.Paste()
			return m, m.applyContent(content, err, "Pasted contents")
		}
	case editor.EditorFinishedMsg:
		return m, m.applyContent(msg.Content, msg.Err, "Markdown content edited")
	}

	return m, m.UpdatePager(msg)
}

// applyContent shows content read from the clipboard or editor, or the error that occurred.
func (m *MarkdownModel) applyContent(content string, err error, status string) tea.Cmd {
	if err != nil {
		return m.ShowErrorMessage(err.Error())
	}
	m.SetContent(content)
	return m.ShowStatusMessage(status)
}

func (m MarkdownModel) View() tea.View {
	return m.RenderView(m.helpView)
}

func (m *MarkdownModel) SetContent(content string) {
	m.Content = content

	if content == "" {
		m.FormattedContent = ""
		m.Viewport.SetContent("")
		return
	}

	// Render markdown with glamour
	out, err := glamour.Render(content, "dark")
	if err != nil {
		// If rendering fails, just show the raw content
		out = content
	}

	m.FormattedContent = out
	m.Viewport.SetContent(m.FormattedContent)
}

func (m MarkdownModel) helpView() string {
	col1 := []string{
		"c              copy rendered markdown",
		"e              edit markdown",
		"v              paste markdown",
		"q/ctrl+c       quit",
		"esc            return to menu",
	}

	return m.FormatHelpColumns(col1)
}
