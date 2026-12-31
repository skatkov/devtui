package jsonstruct

import (
	"strings"

	tea "charm.land/bubbletea/v2"

	structgen "github.com/skatkov/devtui/internal/structgen"
	"github.com/skatkov/devtui/internal/ui"
)

const Title = "JSON to Go Struct Converter"

type JsonStructModel struct {
	ui.BasePagerModel
}

func NewJsonStructModel(common *ui.CommonModel) JsonStructModel {
	model := JsonStructModel{
		BasePagerModel: ui.NewBasePagerModel(common, Title),
	}

	return model
}

func (m JsonStructModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	return m, m.RunPager(msg, "json", m.SetContent)
}

func (m JsonStructModel) View() tea.View {
	return m.RenderView(m.helpView)
}

func (m *JsonStructModel) SetContent(content string) error {
	m.Content = content
	converted, err := structgen.JSONToGoStruct(strings.NewReader(content))
	if err != nil {
		return err
	}
	m.SetHighlightedContent(converted, "go")
	return nil
}

func (m JsonStructModel) helpView() string {
	col1 := []string{
		"c              copy Go struct",
		"e              edit JSON",
		"v              paste JSON to convert",
		"q/ctrl+c       quit",
	}

	return m.FormatHelpColumns(col1)
}
