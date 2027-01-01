package uuidgenerate

import (
	"fmt"
	"strconv"

	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/table"
	"github.com/google/uuid"
	"github.com/skatkov/devtui/internal/ui"
	"github.com/skatkov/devtui/internal/uuidutil"

	tea "charm.land/bubbletea/v2"
)

const Title = "UUID Generator"

type submittedMsg struct{}

type UUIDGenerate struct {
	ui.BaseFormModel
	version       int
	namespace     string
	generatedUUID uuid.UUID
	error         string
}

func NewUUIDGenerateModel(common *ui.CommonModel) *UUIDGenerate {
	m := &UUIDGenerate{}
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[int]().
				Title("UUID Version").
				Options(
					huh.NewOption("Version 1 (Time-based)", 1),
					huh.NewOption("Version 2 (Time-based)", 2),
					huh.NewOption("Version 3 (MD5 hash-based)", 3),
					huh.NewOption("Version 4 (Random)", 4),
					huh.NewOption("Version 5 (SHA1 hash-based)", 5),
					huh.NewOption("Version 6 (Time-based)", 6),
					huh.NewOption("Version 7 (Time-based)", 7),
				).
				Value(&m.version),
		),
		huh.NewGroup(
			huh.NewInput().
				Title("Namespace").
				Value(&m.namespace),
		).WithHideFunc(func() bool { return m.hideNamespace() }),
	)
	m.BaseFormModel = ui.NewBaseFormModel(common, Title, form)
	m.QuitOnInput = false
	m.Form.SubmitCmd = func() tea.Msg { return submittedMsg{} }

	return m
}

func (m *UUIDGenerate) hideNamespace() bool {
	switch m.version {
	case 3, 5:
		return false
	default:
		return true
	}
}

func (m *UUIDGenerate) View() tea.View {
	switch m.Form.State {
	case huh.StateCompleted:
		rows := [][]string{{"Version", strconv.Itoa(m.version)}}
		if m.namespace != "" {
			rows = append(rows, []string{"Namespace", m.namespace})
		}
		if m.error != "" {
			rows = append(rows, []string{"Error", m.error})
		} else {
			rows = append(rows, []string{"Generated UUID", m.generatedUUID.String()})
		}

		tableOutput := table.New().
			Border(lipgloss.RoundedBorder()).
			Width(100).
			Rows(rows...)

		return ui.AltScreenView(m.Common.Styles.Base.Render(tableOutput.String()))
	default:
		return m.RenderFormView()
	}
}

func (m *UUIDGenerate) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if _, ok := msg.(submittedMsg); ok {
		m.generateUUID()
		return m, nil
	}
	cmd, _ := m.UpdateForm(msg)
	return m, cmd
}

func (m *UUIDGenerate) generateUUID() {
	generated, err := uuidutil.Generate(m.version, m.namespace)
	if err != nil {
		m.error = fmt.Sprintf("Failed to generate UUID: %v", err)
		return
	}

	m.generatedUUID = generated
}
