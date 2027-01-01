package numbers

import (
	"errors"
	"fmt"

	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/table"
	"github.com/skatkov/devtui/internal/numbers"
	"github.com/skatkov/devtui/internal/ui"

	tea "charm.land/bubbletea/v2"
)

const Title = "Number Base Converter"

type NumbersModel struct {
	ui.BaseFormModel
	base   numbers.Base
	input  string
	result numbers.Result
}

func NewNumberModel(common *ui.CommonModel) NumbersModel {
	m := NumbersModel{
		base: numbers.DefaultBase(),
	}

	options := make([]huh.Option[numbers.Base], 0, len(numbers.Bases))
	for _, base := range numbers.Bases {
		options = append(options, huh.NewOption(base.Label, base))
	}

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[numbers.Base]().
				Key("base").
				Options(options...).
				Title("Select Base").Value(&m.base),
			huh.NewInput().
				Key("input").
				PlaceholderFunc(func() string { return fmt.Sprintf("Enter a %s number", m.base.Label) }, &m.base).
				Title("Enter a number").
				Validate(func(s string) error {
					if len(s) == 0 {
						return errors.New("number cannot be empty")
					}
					if _, err := numbers.Parse(s, m.base.Base); err != nil {
						return fmt.Errorf("please enter a valid %s number", m.base.Label)
					}
					return nil
				}).Value(&m.input),
		),
	)
	m.BaseFormModel = ui.NewBaseFormModel(common, Title, form)

	return m
}

func (m NumbersModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmd, handled := m.UpdateForm(msg)
	if handled {
		return m, cmd
	}

	if base, ok := m.Form.Get("base").(numbers.Base); ok {
		result, err := numbers.Convert(m.Form.GetString("input"), base.Base)
		if err == nil {
			m.result = result
		}
	}

	return m, cmd
}

func (m NumbersModel) View() tea.View {
	switch m.Form.State {
	case huh.StateCompleted:
		rows := make([][]string, len(m.result.Conversions))
		for i, conversion := range m.result.Conversions {
			rows[i] = []string{
				conversion.Label,
				conversion.Value,
			}
		}
		t := table.New().
			Border(lipgloss.RoundedBorder()).
			Width(100).
			Headers("Base", "Value").
			Rows(rows...)
		return ui.AltScreenView(m.Common.Styles.Base.Render(t.String()))
	default:
		return m.RenderFormView()
	}
}
