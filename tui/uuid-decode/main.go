package uuiddecode

import (
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/table"
	"github.com/google/uuid"
	"github.com/skatkov/devtui/internal/ui"
	"github.com/skatkov/devtui/internal/uuidutil"

	tea "charm.land/bubbletea/v2"
)

const Title = "UUID Decoder"

type UUIDDecode struct {
	ui.BaseFormModel
	uuid string
}

func NewUUIDDecodeModel(common *ui.CommonModel) *UUIDDecode {
	m := &UUIDDecode{}
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title("UUID").
				Placeholder("Enter a UUID").
				Validate(func(value string) error {
					_, err := uuid.Parse(value)
					return err
				}).Value(&m.uuid),
		),
	)
	m.BaseFormModel = ui.NewBaseFormModel(common, Title, form)
	return m
}

func (m *UUIDDecode) View() tea.View {
	switch m.Form.State {
	case huh.StateCompleted:
		result, _ := uuid.Parse(m.uuid)
		fields := uuidutil.Decode(result)
		tableOutput := table.New().
			Border(lipgloss.RoundedBorder()).
			Width(100).
			Rows(uuidutil.FieldsToRows(fields)...)

		return ui.AltScreenView(m.Common.Styles.Base.Render(tableOutput.String()))
	default:
		return m.RenderFormView()
	}
}

func (m *UUIDDecode) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmd, _ := m.UpdateForm(msg)
	return m, cmd
}
