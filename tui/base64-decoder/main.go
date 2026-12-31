// devtui/tui/base64-decoder/main.go
package base64decoder

import (
	tea "charm.land/bubbletea/v2"
	"github.com/skatkov/devtui/internal/base64"
	"github.com/skatkov/devtui/internal/ui"
)

const Title = "Base64 Decoder"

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
	return m, m.HandlePagerInput(
		msg, "base64",
		"Pasted and decoded. Press 'c' to copy result.",
		"Content decoded. Press 'c' to copy result.",
		m.SetContent,
	)
}

func (m Base64Model) View() tea.View {
	return m.RenderView(m.helpView)
}

func (m *Base64Model) SetContent(content string) error {
	m.Content = content

	// Decode from base64
	result, err := base64.DecodeToString(content)
	if err != nil {
		return err
	}

	m.FormattedContent = result
	m.Viewport.SetContent(m.FormattedContent)

	return nil
}

func (m Base64Model) helpView() string {
	col1 := []string{
		"c              copy text",
		"e              edit base64",
		"v              paste base64 to decode",
		"q/ctrl+c       quit",
	}

	return m.FormatHelpColumns(col1)
}
