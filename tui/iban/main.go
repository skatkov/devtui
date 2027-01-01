package iban

import (
	"fmt"
	"strings"

	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/table"
	"github.com/jacoelho/banking/iban"
	"github.com/skatkov/devtui/internal/ui"

	tea "charm.land/bubbletea/v2"
)

const Title = "IBAN Generator"

type submittedMsg struct{}

type IBANGenerate struct {
	ui.BaseFormModel
	countryCode   string
	generatedIBAN string
	formattedIBAN string
	error         string
}

type CountryOption struct {
	Code string
	Name string
}

func getCountryOptions() []huh.Option[string] {
	countries := []CountryOption{
		{"AD", "Andorra"},
		{"AE", "United Arab Emirates"},
		{"AL", "Albania"},
		{"AT", "Austria"},
		{"AZ", "Azerbaijan"},
		{"BA", "Bosnia and Herzegovina"},
		{"BE", "Belgium"},
		{"BG", "Bulgaria"},
		{"BH", "Bahrain"},
		{"BI", "Burundi"},
		{"BR", "Brazil"},
		{"BY", "Belarus"},
		{"CH", "Switzerland"},
		{"CR", "Costa Rica"},
		{"CY", "Cyprus"},
		{"CZ", "Czech Republic"},
		{"DE", "Germany"},
		{"DJ", "Djibouti"},
		{"DK", "Denmark"},
		{"DO", "Dominican Republic"},
		{"EE", "Estonia"},
		{"EG", "Egypt"},
		{"ES", "Spain"},
		{"FI", "Finland"},
		{"FK", "Falkland Islands"},
		{"FO", "Faroe Islands"},
		{"FR", "France"},
		{"GB", "United Kingdom"},
		{"GE", "Georgia"},
		{"GI", "Gibraltar"},
		{"GL", "Greenland"},
		{"GR", "Greece"},
		{"GT", "Guatemala"},
		{"HN", "Honduras"},
		{"HR", "Croatia"},
		{"HU", "Hungary"},
		{"IE", "Ireland"},
		{"IL", "Israel"},
		{"IQ", "Iraq"},
		{"IS", "Iceland"},
		{"IT", "Italy"},
		{"JO", "Jordan"},
		{"KW", "Kuwait"},
		{"KZ", "Kazakhstan"},
		{"LB", "Lebanon"},
		{"LC", "Saint Lucia"},
		{"LI", "Liechtenstein"},
		{"LT", "Lithuania"},
		{"LU", "Luxembourg"},
		{"LV", "Latvia"},
		{"LY", "Libya"},
		{"MC", "Monaco"},
		{"MD", "Moldova"},
		{"ME", "Montenegro"},
		{"MK", "Macedonia"},
		{"MN", "Mongolia"},
		{"MR", "Mauritania"},
		{"MT", "Malta"},
		{"MU", "Mauritius"},
		{"NI", "Nicaragua"},
		{"NL", "Netherlands"},
		{"NO", "Norway"},
		{"OM", "Oman"},
		{"PK", "Pakistan"},
		{"PL", "Poland"},
		{"PS", "Palestine"},
		{"PT", "Portugal"},
		{"QA", "Qatar"},
		{"RO", "Romania"},
		{"RS", "Serbia"},
		{"RU", "Russia"},
		{"SA", "Saudi Arabia"},
		{"SC", "Seychelles"},
		{"SD", "Sudan"},
		{"SE", "Sweden"},
		{"SI", "Slovenia"},
		{"SK", "Slovakia"},
		{"SM", "San Marino"},
		{"SO", "Somalia"},
		{"ST", "Sao Tome and Principe"},
		{"SV", "El Salvador"},
		{"TL", "Timor-Leste"},
		{"TN", "Tunisia"},
		{"TR", "Turkey"},
		{"UA", "Ukraine"},
		{"VA", "Vatican City"},
		{"VG", "British Virgin Islands"},
		{"XK", "Kosovo"},
		{"GF", "French Guyana"},
		{"GP", "Guadeloupe"},
		{"MQ", "Martinique"},
		{"RE", "Reunion"},
		{"PF", "French Polynesia"},
		{"TF", "French Southern Territories"},
		{"YT", "Mayotte"},
		{"NC", "New Caledonia"},
		{"BL", "Saint Barthelemy"},
		{"MF", "Saint Martin"},
		{"PM", "Saint Pierre et Miquelon"},
		{"WF", "Wallis and Futuna Islands"},
		{"YE", "Yemen"},
	}

	options := make([]huh.Option[string], len(countries))
	for i, country := range countries {
		options[i] = huh.NewOption(fmt.Sprintf("%s - %s", country.Code, country.Name), country.Code)
	}

	return options
}

func NewIBANGenerateModel(common *ui.CommonModel) *IBANGenerate {
	m := &IBANGenerate{}
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("Select Country").
				Options(getCountryOptions()...).
				Height(10).
				Value(&m.countryCode),
		),
	)
	m.BaseFormModel = ui.NewBaseFormModel(common, Title, form)
	m.Form.SubmitCmd = func() tea.Msg { return submittedMsg{} }

	return m
}

func (m *IBANGenerate) View() tea.View {
	switch m.Form.State {
	case huh.StateCompleted:
		var rows [][]string
		countryName := ""
		for _, option := range getCountryOptions() {
			if option.Value == m.countryCode {
				countryName = strings.TrimPrefix(option.Key, m.countryCode+" - ")
				break
			}
		}

		rows = append(rows, []string{"Country", fmt.Sprintf("%s (%s)", countryName, m.countryCode)})

		if m.error != "" {
			rows = append(rows, []string{"Error", m.error})
		} else {
			rows = append(rows, []string{"IBAN", m.generatedIBAN})
			rows = append(rows, []string{"IBAN (Formatted)", m.formattedIBAN})
		}

		tableOutput := table.New().
			Border(lipgloss.RoundedBorder()).
			Width(100).
			Rows(rows...)

		results := lipgloss.NewStyle().Margin(1, 0).Render(tableOutput.String())
		return ui.AltScreenView(m.Common.Styles.Base.Render(m.FormHeader() + "\n" + results))
	default:
		return m.RenderFormView()
	}
}

func (m *IBANGenerate) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if _, ok := msg.(submittedMsg); ok {
		m.generateIBAN()
		return m, nil
	}
	cmd, _ := m.UpdateForm(msg)
	return m, cmd
}

func (m *IBANGenerate) generateIBAN() {
	if m.countryCode == "" {
		m.error = "Country code is required"
		return
	}

	generatedIban, err := iban.Generate(m.countryCode)
	if err != nil {
		m.error = fmt.Sprintf("Failed to generate IBAN: %v", err)
		return
	}

	m.error = ""
	m.generatedIBAN = generatedIban
	m.formattedIBAN = iban.PaperFormat(generatedIban)
}
