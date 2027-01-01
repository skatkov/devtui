package cron

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
	"github.com/lnquy/cron"
	"github.com/skatkov/devtui/internal/ui"

	tea "charm.land/bubbletea/v2"
)

const Title = "Cron Job Parser"

// cronField matches one field of a cron expression: one entry or a comma-separated list of them.
// Names of months and days are replaced by numbers before the match.
//
// @see https://gist.github.com/Aterfax/401875eb3d45c9c114bbef69364dd045
// @see https://regexr.com/4jp54
var cronField = regexp.MustCompile(`(?i)^` + cronEntry + `(,` + cronEntry + `)*$`)

const cronEntry = `(\d+(\/|-|#)\d+(\/\d+)?|\d+L?|\*(\/\d+)?|L(-\d+)?|\?)`

var (
	cronYear  = regexp.MustCompile(`\d{4}$`)
	cronMonth = regexp.MustCompile(`(?i)\b(JAN|FEB|MAR|APR|MAY|JUN|JUL|AUG|SEP|OCT|NOV|DEC)\b`)
	cronDay   = regexp.MustCompile(`(?i)\b(SUN|MON|TUE|WED|THU|FRI|SAT)(L?)\b`)
)

var (
	months = []string{"", "JAN", "FEB", "MAR", "APR", "MAY", "JUN", "JUL", "AUG", "SEP", "OCT", "NOV", "DEC"}
	days   = []string{"SUN", "MON", "TUE", "WED", "THU", "FRI", "SAT"}
)

var errCronFormat = errors.New("invalid cron expression format")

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
	_, err := describeCron(str)
	if err != nil && !errors.Is(err, errCronFormat) {
		return fmt.Errorf("invalid cron expression: %w", err)
	}
	return err
}

// normalizeCron checks the format of an expression and replaces the names of months and days by numbers.
func normalizeCron(expression string) (string, error) {
	fields := strings.Fields(expression)
	if len(fields) < 5 || len(fields) > 7 {
		return "", errCronFormat
	}

	// The last of six fields is the year if it ends in four digits. Otherwise, the first one is for seconds.
	month := 3
	if len(fields) == 7 || len(fields) == 6 && !cronYear.MatchString(fields[5]) {
		month = 4
	}
	day := month + 1

	fields[month] = cronMonth.ReplaceAllStringFunc(fields[month], func(name string) string {
		return strconv.Itoa(slices.Index(months, strings.ToUpper(name)))
	})
	fields[day] = cronDay.ReplaceAllStringFunc(fields[day], func(name string) string {
		return strconv.Itoa(slices.Index(days, strings.ToUpper(name[:3]))) + name[3:]
	})

	for _, field := range fields {
		if !cronField.MatchString(field) {
			return "", errCronFormat
		}
	}
	return strings.Join(fields, " "), nil
}

func describeCron(expression string, options ...cron.Option) (string, error) {
	normalized, err := normalizeCron(expression)
	if err != nil {
		return "", err
	}
	expr, err := cron.NewDescriptor(options...)
	if err != nil {
		return "", err
	}
	return toDescription(expr, normalized)
}

// toDescription reports an expression as invalid if the descriptor panics, as it does on a month such as "L".
func toDescription(expr *cron.ExpressionDescriptor, expression string) (desc string, err error) {
	defer func() {
		if recover() != nil {
			desc, err = "", errCronFormat
		}
	}()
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
