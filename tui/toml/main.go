package toml

import (
	"bytes"
	"fmt"

	tea "charm.land/bubbletea/v2"
	"github.com/pelletier/go-toml/v2"

	"github.com/skatkov/devtui/internal/ui"
)

const Title = "TOML Formatter"

type TomlFormatModel struct {
	ui.BasePagerModel
}

func NewTomlFormatModel(common *ui.CommonModel) TomlFormatModel {
	model := TomlFormatModel{
		BasePagerModel: ui.NewBasePagerModel(common, Title),
	}

	return model
}

func (m TomlFormatModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	return m, m.RunPager(msg, "toml", m.SetContent)
}

func (m TomlFormatModel) View() tea.View {
	return m.RenderView(m.helpView)
}

func (m *TomlFormatModel) SetContent(content string) error {
	m.Content = content
	formattedStr, err := Convert(content)
	if err != nil {
		return err
	}
	m.SetHighlightedContent(formattedStr, "TOML")
	return nil
}

func (m TomlFormatModel) helpView() string {
	col1 := []string{
		"c              copy formatted TOML",
		"e              edit TOML",
		"v              paste TOML to format",
		"q/ctrl+c       quit",
	}

	return m.FormatHelpColumns(col1)
}

func Convert(tomlContent string) (string, error) {
	var v any

	// Parse the TOML content
	err := toml.Unmarshal([]byte(tomlContent), &v)
	if err != nil {
		return "", fmt.Errorf("TOML parsing error: %s", err.Error())
	}

	// Create a buffer to hold the formatted TOML output
	var buf bytes.Buffer

	// Create a TOML encoder
	encoder := toml.NewEncoder(&buf)

	// Encode back to TOML (formatting happens during this process)
	err = encoder.Encode(v)
	if err != nil {
		return "", fmt.Errorf("TOML encoding error: %s", err.Error())
	}

	return buf.String(), nil
}
