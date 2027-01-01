// devtui/tui/url-extractor/main.go
package urlextractor

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/skatkov/devtui/internal/ui"
	"mvdan.cc/xurls/v2"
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

	// Extract URLs based on mode
	var urls []string
	if m.StrictMode {
		urls = xurls.Strict().FindAllString(content, -1)
	} else {
		urls = xurls.Relaxed().FindAllString(content, -1)
	}

	// Remove duplicates while preserving order
	seen := make(map[string]bool)
	uniqueURLs := make([]string, 0, len(urls))
	for _, url := range urls {
		if !seen[url] {
			seen[url] = true
			uniqueURLs = append(uniqueURLs, url)
		}
	}

	m.FormattedContent = strings.Join(uniqueURLs, "\n")
	m.Viewport.SetContent(m.FormattedContent)
}

func (m URLExtractorModel) helpView() string {
	mode := ModeRelaxed
	if m.StrictMode {
		mode = ModeStrict
	}

	return m.FormatKeyBindings(keyBindings(fmt.Sprintf("toggle mode (current: %s)", mode)))
}
