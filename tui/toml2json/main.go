package toml2json

import (
	tea "charm.land/bubbletea/v2"

	"github.com/skatkov/devtui/internal/converter"
	"github.com/skatkov/devtui/internal/ui"
)

const Title = "TOML to JSON Converter"

type TomlJsonModel struct {
	ui.BasePagerModel
}

func NewTomlJsonModel(common *ui.CommonModel) TomlJsonModel {
	model := TomlJsonModel{
		BasePagerModel: ui.NewBasePagerModel(common, Title),
	}

	return model
}

func (m TomlJsonModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	return m, m.RunPager(msg, "toml", m.SetContent)
}

func (m TomlJsonModel) View() tea.View {
	return m.RenderView(m.helpView)
}

func (m *TomlJsonModel) SetContent(content string) error {
	m.Content = content
	jsonStr, err := Convert(content)
	if err != nil {
		return err
	}
	m.SetHighlightedContent(jsonStr, "json")
	return nil
}

func (m TomlJsonModel) helpView() string {
	col1 := []string{
		"c              copy JSON",
		"e              edit TOML",
		"v              paste TOML to convert",
		"q/ctrl+c       quit",
	}

	return m.FormatHelpColumns(col1)
}

func Convert(tomlContent string) (string, error) {
	return converter.TOMLToJSON(tomlContent)
}
