package yamlstruct

import (
	"strings"

	tea "charm.land/bubbletea/v2"

	structgen "github.com/skatkov/devtui/internal/structgen"
	"github.com/skatkov/devtui/internal/ui"
)

const Title = "YAML to Go Struct Converter"

type YamlStructModel struct {
	ui.BasePagerModel
}

func NewYamlStructModel(common *ui.CommonModel) YamlStructModel {
	model := YamlStructModel{
		BasePagerModel: ui.NewBasePagerModel(common, Title),
	}

	return model
}

func (m YamlStructModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	return m, m.RunPager(msg, "yaml", m.SetContent)
}

func (m YamlStructModel) View() tea.View {
	return m.RenderView(m.helpView)
}

func (m *YamlStructModel) SetContent(content string) error {
	m.Content = content
	converted, err := structgen.YAMLToGoStruct(strings.NewReader(content))
	if err != nil {
		return err
	}
	m.SetHighlightedContent(converted, "go")
	return nil
}

func (m YamlStructModel) helpView() string {
	col1 := []string{
		"c              copy Go struct",
		"e              edit YAML",
		"v              paste YAML to convert",
		"q/ctrl+c       quit",
	}

	return m.FormatHelpColumns(col1)
}
