package ui

import (
	"os"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/table"
	"miren.dev/proof/constrain"
)

// BaseFormModel provides shared lifecycle, key handling, and layout for huh-based TUI screens.
type BaseFormModel struct {
	Common *CommonModel
	Form   *huh.Form
	Title  string
}

// NewBaseFormModel configures form with DevTUI's theme, accessibility env, and hidden inline help.
func NewBaseFormModel(common *CommonModel, title string, form *huh.Form) BaseFormModel {
	constrain.Requires(func() bool { return form != nil })
	accessible, _ := strconv.ParseBool(os.Getenv("ACCESSIBLE"))
	return BaseFormModel{
		Common: common,
		Form:   form.WithTheme(huh.ThemeFunc(huh.ThemeCharm)).WithAccessible(accessible).WithShowHelp(false),
		Title:  title,
	}
}

func (m BaseFormModel) Init() tea.Cmd {
	return m.Form.Init()
}

// UpdateForm handles window resize, esc/q/ctrl+c, and forwards other messages to Form.
// handled is true when a navigation or quit key short-circuited form processing.
func (m *BaseFormModel) UpdateForm(msg tea.Msg) (tea.Cmd, bool) {
	constrain.Needs(constrain.Clock, constrain.Fs, constrain.Net, constrain.Env, constrain.Random, constrain.Proc)
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.Common.Width = msg.Width
		m.Common.Height = msg.Height
	case tea.KeyPressMsg:
		switch msg.String() {
		case "esc":
			return func() tea.Msg { return ReturnToListMsg{Common: m.Common} }, true
		case "ctrl+c":
			return tea.Quit, true
		case "q":
			if !m.typingInInput() {
				return tea.Quit, true
			}
		}
	}

	form, cmd := m.Form.Update(msg)
	if f, ok := form.(*huh.Form); ok {
		m.Form = f
	}
	return cmd, false
}

func (m BaseFormModel) typingInInput() bool {
	switch m.Form.State {
	case huh.StateNormal:
		_, typing := m.Form.GetFocusedField().(*huh.Input)
		return typing
	default:
		return false
	}
}

// FormHeader renders the standard "DevTUI :: <Title>" header bar.
func (m BaseFormModel) FormHeader() string {
	return m.Common.Styles.Title.Render(lipgloss.JoinHorizontal(lipgloss.Left,
		AppTitle,
		" :: ",
		lipgloss.NewStyle().Bold(true).Render(m.Title),
	))
}

// RenderFormView renders the standard header, form body, and bottom-pinned short help.
func (m BaseFormModel) RenderFormView() tea.View {
	header := m.FormHeader()
	v := strings.TrimSuffix(m.Form.View(), "\n\n")
	form := lipgloss.NewStyle().Margin(1, 0).Render(v)
	body := lipgloss.JoinVertical(
		lipgloss.Top,
		form,
		lipgloss.PlaceVertical(
			m.Common.Height-lipgloss.Height(header)-lipgloss.Height(form)-2,
			lipgloss.Bottom,
			m.Form.Help().ShortHelpView(m.Form.KeyBinds()),
		),
	)
	return AltScreenView(m.Common.Styles.Base.Render(header + "\n" + body))
}

// RenderFormResult renders body inside DevTUI's base layout padding and alt screen.
func (m BaseFormModel) RenderFormResult(body string) tea.View {
	return AltScreenView(m.Common.Styles.Base.Render(body))
}

// ResultTable formats rows in DevTUI's standard 100-column rounded table.
func ResultTable(rows [][]string, headers ...string) string {
	return table.New().
		Border(lipgloss.RoundedBorder()).
		Width(100).
		Headers(headers...).
		Rows(rows...).
		String()
}
