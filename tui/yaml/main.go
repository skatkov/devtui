package yaml

import (
	tea "charm.land/bubbletea/v2"

	"github.com/skatkov/devtui/internal/ui"
	"github.com/skatkov/devtui/internal/yamlfmt"
)

const Title = "YAML Formatter"

type YamlModel struct {
	ui.BasePagerModel
}

func NewYamlModel(common *ui.CommonModel) YamlModel {
	model := YamlModel{
		BasePagerModel: ui.NewBasePagerModel(common, Title),
	}

	return model
}

func (m YamlModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	return m, m.RunPager(msg, "yaml", m.SetContent)
}

func (m YamlModel) View() tea.View {
	return m.RenderView(m.helpView)
}

func (m *YamlModel) SetContent(content string) error {
	m.Content = content
	formattedContent, err := yamlfmt.Format(content)
	if err != nil {
		return err
	}
	m.SetHighlightedContent(formattedContent, "yaml")
	return nil
}

func (m YamlModel) helpView() string {
	col1 := []string{
		"c              copy formatted YAML",
		"e              edit unformatted YAML",
		"v              paste unformatted YAML",
		"q/ctrl+c       quit",
	}

	return m.FormatHelpColumns(col1)
}
