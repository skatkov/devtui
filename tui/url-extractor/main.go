// devtui/tui/url-extractor/main.go
package urlextractor

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/skatkov/devtui/internal/ui"
	"github.com/skatkov/devtui/internal/urlextractor"
)

const (
	Title       = "URL Extractor"
	ModeStrict  = "strict"
	ModeRelaxed = "relaxed"
)

var KeyBindings = keyBindings("toggle mode (strict/relaxed)")

func keyBindings(modeDesc string) []ui.KeyBinding {
	return ui.PagerKeys("copy URLs", "edit text", "paste text to extract",
		ui.KeyBinding{Key: "s", Description: modeDesc},
	)
}

type URLExtractorModel struct {
	ui.BasePagerModel
	StrictMode bool
}

func NewURLExtractorModel(common *ui.CommonModel) URLExtractorModel {
	model := URLExtractorModel{
		BasePagerModel: ui.NewBasePagerModel(common, Title),
		StrictMode:     false, // relaxed by default
	}

	return model
}

func (m URLExtractorModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "s":
			m.StrictMode = !m.StrictMode
			mode := ModeRelaxed
			if m.StrictMode {
				mode = ModeStrict
			}
			if m.Content != "" {
				m.SetContent(m.Content)
				return m, m.ShowStatusMessage(fmt.Sprintf("Switched to %s mode. Press 'c' to copy result.", mode))
			}
			return m, m.ShowStatusMessage(fmt.Sprintf("Switched to %s mode.", mode))
		}
	}

	return m, m.HandlePagerInput(
		msg, "txt",
		"Pasted and extracted URLs. Press 'c' to copy result.",
		"URLs extracted. Press 'c' to copy result.",
		func(s string) error { m.SetContent(s); return nil },
	)
}

func (m URLExtractorModel) View() tea.View {
	return m.RenderView(m.helpView)
}

func (m *URLExtractorModel) SetContent(content string) {
	m.Content = content
	m.FormattedContent = strings.Join(urlextractor.Extract(content, m.StrictMode), "\n")
	m.Viewport.SetContent(m.FormattedContent)
}

func (m URLExtractorModel) helpView() string {
	mode := ModeRelaxed
	if m.StrictMode {
		mode = ModeStrict
	}

	return m.FormatKeyBindings(keyBindings(fmt.Sprintf("toggle mode (current: %s)", mode)))
}
