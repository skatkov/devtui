package cron

import (
	"errors"
	"fmt"
	"regexp"

	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
	"github.com/lnquy/cron"
	"github.com/skatkov/devtui/internal/ui"

	tea "charm.land/bubbletea/v2"
)

const Title = "Cron Job Parser"

// cronValue matches one entry of a cron field. A field is one entry or a comma-separated list of them.
const cronValue = `(\d+(\/|-|#)\d+(\/\d+)?|\d+L?|\*(\/\d+)?|L(-\d+)?|\?|[A-Z]{3}(-[A-Z]{3})?)`

// @see https://gist.github.com/Aterfax/401875eb3d45c9c114bbef69364dd045
// @see https://regexr.com/4jp54
var cronPattern = regexp.MustCompile(`^(` + cronValue + `(,` + cronValue + `)* ?){5,7}$`)

// displayOptions configure the descriptions shown to the user.
var displayOptions = []cron.Option{cron.Use24HourTimeFormat(true)}

type CronModel struct {
	ui.BaseFormModel
	cronExpression string
}

func NewCronModel(common *ui.CommonModel) *CronModel {
	m := &CronModel{
		cronExpression: "*/5 * * * *",
	}

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title("Cron Expression").
				Value(&m.cronExpression).
				Placeholder("*/5 * * * *").
				Validate(validateCronExpression).
				DescriptionFunc(m.description, &m.cronExpression),
		),
	)
	m.BaseFormModel = ui.NewBaseFormModel(common, Title, form)

	return m
}

func validateCronExpression(str string) error {
	// First validate with regexp
	if !cronPattern.MatchString(str) {
		return errors.New("invalid cron expression format")
	}

	// Then validate with cron descriptor
	if _, err := describeCron(str); err != nil {
		return fmt.Errorf("invalid cron expression: %v", err)
	}
	return nil
}

func describeCron(expression string, options ...cron.Option) (string, error) {
	expr, err := cron.NewDescriptor(options...)
	if err != nil {
		return "", err
	}
	return expr.ToDescription(expression, cron.Locale_en)
}

func (m *CronModel) description() string {
	desc, err := describeCron(m.cronExpression, displayOptions...)
	if err != nil {
		return ""
	}

	valueStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#87CEEB")).PaddingLeft(20)

	return valueStyle.Render(desc)
}

func (m *CronModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmd, _ := m.UpdateForm(msg)
	return m, cmd
}

func (m *CronModel) View() tea.View {
	switch m.Form.State {
	case huh.StateCompleted:
		desc, err := describeCron(m.cronExpression, displayOptions...)
		if err != nil {
			return ui.AltScreenView(lipgloss.NewStyle().Padding(2).
				Render(fmt.Sprintf("Error parsing cron expression: %v", err)))
		}
		titleStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF69B4")).
			Bold(true)

		valueStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("#87CEEB"))

		output := titleStyle.Render(m.cronExpression) + " \n\n" + valueStyle.Render(desc)

		return m.RenderFormResult(output)
	default:
		return m.RenderFormView()
	}
}
