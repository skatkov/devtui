package css

import (
	"bytes"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/client9/csstool"

	"github.com/skatkov/devtui/internal/ui"
)

const Title = "CSS Formatter"

type CSSFormatterModel struct {
	ui.BasePagerModel
}

func NewCSSFormatterModel(common *ui.CommonModel) CSSFormatterModel {
	model := CSSFormatterModel{
		BasePagerModel: ui.NewBasePagerModel(common, Title),
	}

	return model
}

func (m CSSFormatterModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	return m, m.RunPager(msg, "css", m.SetContent)
}

func (m CSSFormatterModel) View() tea.View {
	v := m.RenderView(m.helpView)
	v.MouseMode = tea.MouseModeCellMotion
	return v
}

func (m *CSSFormatterModel) SetContent(content string) error {
	m.Content = content

	reader := strings.NewReader(content)
	var outputBuf bytes.Buffer

	// Create CSS formatter with 2 spaces for indentation and always including semicolons
	cssformat := csstool.NewCSSFormat(2, false, nil)
	cssformat.AlwaysSemicolon = true

	// Format the CSS
	if err := cssformat.Format(reader, &outputBuf); err != nil {
		return err
	}
	m.SetHighlightedContent(outputBuf.String(), "css")
	return nil
}

func (m CSSFormatterModel) helpView() string {
	col1 := []string{
		"c              copy formatted CSS",
		"e              edit CSS",
		"v              paste CSS to format",
		"q/ctrl+c       quit",
	}

	return m.FormatHelpColumns(col1)
}
