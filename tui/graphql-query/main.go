package graphqlquery

import (
	"bytes"

	tea "charm.land/bubbletea/v2"

	"github.com/skatkov/devtui/internal/clipboard"
	"github.com/skatkov/devtui/internal/editor"
	"github.com/skatkov/devtui/internal/ui"
	"github.com/vektah/gqlparser/v2/ast"
	"github.com/vektah/gqlparser/v2/formatter"
	"github.com/vektah/gqlparser/v2/parser"
)

const Title = "GraphQL Query Formatter"

type GraphQLQueryModel struct {
	ui.BasePagerModel
}

func NewGraphQLQueryModel(common *ui.CommonModel) GraphQLQueryModel {
	model := GraphQLQueryModel{
		BasePagerModel: ui.NewBasePagerModel(common, Title),
	}

	return model
}

func (m GraphQLQueryModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if cmd, handled := m.HandleCommonKeys(msg); handled {
			return m, cmd
		}
		switch msg.String() {
		case "e":
			return m, editor.OpenEditor(m.Content, "graphql")
		case "v":
			return m, m.loadContent(clipboard.Paste())
		}
	case editor.EditorFinishedMsg:
		return m, m.loadContent(msg.Content, msg.Err)
	}

	return m, m.UpdatePager(msg)
}

func (m GraphQLQueryModel) View() tea.View {
	v := m.RenderView(m.helpView)
	v.MouseMode = tea.MouseModeCellMotion
	return v
}

func (m *GraphQLQueryModel) SetContent(content string) error {
	m.Content = content
	formatted, err := parseAndFormatGraphQL(content)
	if err != nil {
		m.FormattedContent = content
		return err
	}
	m.SetHighlightedContent(formatted, "graphql")
	return nil
}

func (m *GraphQLQueryModel) loadContent(content string, err error) tea.Cmd {
	if err == nil {
		err = m.SetContent(content)
	}
	if err != nil {
		return m.ShowErrorMessage(err.Error())
	}
	return m.ShowStatusMessage("Pasted. Press 'c' to copy result.")
}

func (m GraphQLQueryModel) helpView() string {
	col1 := []string{
		"c              copy formatted GraphQL",
		"e              edit unformatted GraphQL",
		"v              paste unformatted GraphQL",
		"q/ctrl+c       quit",
	}

	return m.FormatHelpColumns(col1)
}

func formatGraphQL(content string) string {
	formatted, err := parseAndFormatGraphQL(content)
	if err != nil {
		return content
	}
	return formatted
}

func parseAndFormatGraphQL(content string) (string, error) {
	query, err := parser.ParseQuery(&ast.Source{Input: content})
	if err != nil {
		return "", err
	}

	var buf bytes.Buffer
	formatter.NewFormatter(&buf).FormatQueryDocument(query)
	return buf.String(), nil
}
