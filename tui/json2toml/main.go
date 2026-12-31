package json2toml

import (
	"fmt"

	tea "charm.land/bubbletea/v2"

	"github.com/skatkov/devtui/internal/converter"
	"github.com/skatkov/devtui/internal/ui"
)

const Title = "JSON to TOML Converter"

type JsonTomlModel struct {
	ui.BasePagerModel
}

func NewJsonTomlModel(common *ui.CommonModel) JsonTomlModel {
	model := JsonTomlModel{
		BasePagerModel: ui.NewBasePagerModel(common, Title),
	}

	return model
}

func (m JsonTomlModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	return m, m.RunPager(msg, "json", m.SetContent)
}

func (m JsonTomlModel) View() tea.View {
	return m.RenderView(m.helpView)
}

func (m *JsonTomlModel) SetContent(content string) error {
	m.Content = content

	tomlStr, err := Convert(content)
	if err != nil {
		return fmt.Errorf("error converting JSON to TOML: %v", err)
	}
	m.SetHighlightedContent(tomlStr, "TOML")
	return nil
}

func (m JsonTomlModel) helpView() string {
	col1 := []string{
		"c              copy TOML",
		"e              edit JSON",
		"v              paste JSON to convert",
		"q/ctrl+c       quit",
	}

	return m.FormatHelpColumns(col1)
}

func Convert(jsonContent string) (string, error) {
	return converter.JSONToTOML(jsonContent)
}
