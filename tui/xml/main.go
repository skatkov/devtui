package xml

import (
	tea "charm.land/bubbletea/v2"
	"github.com/go-xmlfmt/xmlfmt"

	"github.com/skatkov/devtui/internal/ui"
)

const Title = "XML Formatter"

type XMLFormatterModel struct {
	ui.BasePagerModel
}

func NewXMLFormatterModel(common *ui.CommonModel) XMLFormatterModel {
	model := XMLFormatterModel{
		BasePagerModel: ui.NewBasePagerModel(common, Title),
	}

	return model
}

func (m XMLFormatterModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	return m, m.RunInfalliblePager(msg, "xml", ui.DefaultPasteStatus, ui.DefaultPasteStatus, m.SetContent)
}

func (m XMLFormatterModel) View() tea.View {
	return m.RenderView(m.helpView)
}

func (m *XMLFormatterModel) SetContent(content string) {
	m.Content = content
	m.SetHighlightedContent(xmlfmt.FormatXML(content, "\t", "  "), "xml")
}

func (m XMLFormatterModel) helpView() string {
	col1 := []string{
		"c              copy formatted XML",
		"e              edit XML",
		"v              paste XML to format",
		"q/ctrl+c       quit",
	}

	return m.FormatHelpColumns(col1)
}
