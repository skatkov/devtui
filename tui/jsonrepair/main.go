package jsonrepair

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	jsonrepair "github.com/RealAlexandreAI/json-repair"

	"github.com/skatkov/devtui/internal/ui"
)

const Title = "JSON Repair"

type JSONRepairModel struct {
	ui.BasePagerModel
}

func NewJSONRepairModel(common *ui.CommonModel) JSONRepairModel {
	model := JSONRepairModel{
		BasePagerModel: ui.NewBasePagerModel(common, Title),
	}

	return model
}

func (m JSONRepairModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	const status = "Repaired. Press 'c' to copy result."
	return m, m.HandlePagerInput(msg, "json", status, status, m.SetContent)
}

func (m JSONRepairModel) View() tea.View {
	return m.RenderView(m.helpView)
}

func (m *JSONRepairModel) SetContent(content string) error {
	m.Content = content

	// Repair the JSON
	repairedJSON, err := jsonrepair.RepairJSON(content)
	if err != nil {
		return fmt.Errorf("failed to repair JSON: %w", err)
	}

	m.SetHighlightedContent(repairedJSON, "json")
	return nil
}

func (m JSONRepairModel) helpView() string {
	col1 := []string{
		"c              copy repaired JSON",
		"e              edit broken JSON",
		"v              paste broken JSON to repair",
		"q/ctrl+c       quit",
	}

	return m.FormatHelpColumns(col1)
}

// RepairJSON repairs malformed JSON string and returns the repaired version.
// This function is used by the CLI command.
func RepairJSON(content string) (string, error) {
	repairedJSON, err := jsonrepair.RepairJSON(content)
	if err != nil {
		return "", fmt.Errorf("failed to repair JSON: %w", err)
	}
	return repairedJSON, nil
}
