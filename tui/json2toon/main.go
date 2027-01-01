package json2toon

import (
	"encoding/json"
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/hannes-sistemica/toon"
	"github.com/skatkov/devtui/internal/ui"
)

const Title = "JSON to TOON Converter"

var KeyBindings = keyBindings("toggle indent", "toggle length marker")

func keyBindings(indentDesc, lengthDesc string) []ui.KeyBinding {
	return ui.PagerKeys("copy TOON", "edit JSON", "paste JSON to convert",
		ui.KeyBinding{Key: "i", Description: indentDesc},
		ui.KeyBinding{Key: "l", Description: lengthDesc},
	)
}

type JsonToonModel struct {
	ui.BasePagerModel
	indent       int
	lengthMarker string
}

func NewJsonToonModel(common *ui.CommonModel) JsonToonModel {
	model := JsonToonModel{
		BasePagerModel: ui.NewBasePagerModel(common, Title),
		indent:         2,
		lengthMarker:   "",
	}

	return model
}

func (m JsonToonModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "i":
			// Toggle indent between 2 and 4
			m.indent = 6 - m.indent
			if m.Content == "" {
				return m, nil
			}
			if err := m.SetContent(m.Content); err != nil {
				return m, m.ShowErrorMessage(err.Error())
			}
			return m, m.ShowStatusMessage(fmt.Sprintf("Indent: %d spaces", m.indent))
		case "l":
			// Toggle length marker: "" or "#"
			if m.lengthMarker == "" {
				m.lengthMarker = "#"
			} else {
				m.lengthMarker = ""
			}
			if m.Content == "" {
				return m, nil
			}
			if err := m.SetContent(m.Content); err != nil {
				return m, m.ShowErrorMessage(err.Error())
			}
			status := "off"
			if m.lengthMarker != "" {
				status = "on"
			}
			return m, m.ShowStatusMessage("Length marker: " + status)
		}
	}

	return m, m.HandlePagerInput(msg, "json", "", "", m.SetContent)
}

func (m JsonToonModel) View() tea.View {
	return m.RenderView(m.helpView)
}

func (m *JsonToonModel) SetContent(content string) error {
	m.Content = content

	opts := toon.EncodeOptions{
		Indent:       m.indent,
		Delimiter:    ",",
		LengthMarker: m.lengthMarker,
	}

	toonStr, err := ConvertWithOptions(content, opts)
	if err != nil {
		return fmt.Errorf("error converting JSON to TOON: %v", err)
	}
	m.FormattedContent = toonStr
	m.Viewport.SetContent(m.FormattedContent)
	return nil
}

func (m JsonToonModel) helpView() string {
	lengthStatus := "off"
	if m.lengthMarker != "" {
		lengthStatus = "on"
	}

	return m.FormatKeyBindings(keyBindings(
		fmt.Sprintf("toggle indent (current: %d)", m.indent),
		fmt.Sprintf("toggle length marker (current: %s)", lengthStatus),
	))
}

func Convert(jsonContent string) (string, error) {
	// toon fills in its defaults: two-space indent and comma delimiter
	return ConvertWithOptions(jsonContent, toon.EncodeOptions{})
}

func ConvertWithOptions(jsonContent string, opts toon.EncodeOptions) (string, error) {
	// Parse JSON using toon's ParseJSON which preserves key order
	data, err := toon.ParseJSON(strings.NewReader(jsonContent))
	if err != nil {
		// Try to provide more helpful error message
		var syntaxErr *json.SyntaxError
		if e, ok := err.(*json.SyntaxError); ok {
			syntaxErr = e
			return "", fmt.Errorf("JSON syntax error at offset %d: %v", syntaxErr.Offset, err)
		}
		return "", fmt.Errorf("JSON parsing error: %s", err.Error())
	}

	// Encode to TOON format with specified options
	toonStr, err := toon.EncodeWithOptions(data, opts)
	if err != nil {
		return "", fmt.Errorf("TOON encoding error: %s", err.Error())
	}

	return toonStr, nil
}
