package html

import (
	tea "charm.land/bubbletea/v2"

	"github.com/skatkov/devtui/internal/htmlfmt"
	"github.com/skatkov/devtui/internal/ui"
)

const Title = "HTML Formatter"

type HTMLFormatterModel struct {
	ui.BasePagerModel
}

func NewHTMLFormatterModel(common *ui.CommonModel) HTMLFormatterModel {
	model := HTMLFormatterModel{
		BasePagerModel: ui.NewBasePagerModel(common, Title),
	}

	return model
}

func (m HTMLFormatterModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	return m, m.RunInfalliblePager(msg, "html", ui.DefaultPasteStatus, ui.DefaultPasteStatus, m.SetContent)
}

func (m HTMLFormatterModel) View() tea.View {
	return m.RenderView(m.helpView)
}

func (m *HTMLFormatterModel) SetContent(content string) {
	m.Content = content
	m.SetHighlightedContent(htmlfmt.Format(content), "html")
}

func (m HTMLFormatterModel) helpView() string {
	col1 := []string{
		"c              copy formatted HTML",
		"e              edit HTML",
		"v              paste HTML to format",
		"q/ctrl+c       quit",
	}

	return m.FormatHelpColumns(col1)
}
