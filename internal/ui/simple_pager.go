package ui

import (
	"cmp"
	"fmt"

	tea "charm.land/bubbletea/v2"
)

// PagerConfig configures a SimplePager screen.
type PagerConfig struct {
	Title       string
	Ext         string
	Lexer       string
	PasteStatus string
	EditStatus  string
	MouseMotion bool
	Keys        []KeyBinding
	Transform   func(string) (string, error)
}

// SimplePager is a BasePagerModel driven by a PagerConfig.
type SimplePager struct {
	BasePagerModel
	cfg PagerConfig
}

func NewSimplePager(common *CommonModel, cfg PagerConfig) SimplePager {
	return SimplePager{
		BasePagerModel: NewBasePagerModel(common, cfg.Title),
		cfg:            cfg,
	}
}

func (m SimplePager) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	paste := cmp.Or(m.cfg.PasteStatus, DefaultPasteStatus)
	edit := cmp.Or(m.cfg.EditStatus, DefaultPasteStatus)
	return m, m.HandlePagerInput(msg, m.cfg.Ext, paste, edit, m.SetContent)
}

func (m SimplePager) View() tea.View {
	v := m.RenderView(m.helpView)
	if m.cfg.MouseMotion {
		v.MouseMode = tea.MouseModeCellMotion
	}
	return v
}

func (m *SimplePager) SetContent(content string) error {
	m.Content = content
	formatted, err := m.cfg.Transform(content)
	if err != nil {
		return err
	}
	if m.cfg.Lexer != "" {
		m.SetHighlightedContent(formatted, m.cfg.Lexer)
		return nil
	}
	m.FormattedContent = formatted
	m.Viewport.SetContent(formatted)
	return nil
}

func (m SimplePager) helpView() string {
	col1 := make([]string, len(m.cfg.Keys))
	for i, k := range m.cfg.Keys {
		col1[i] = fmt.Sprintf("%-14s %s", k.Key, k.Description)
	}
	return m.FormatHelpColumns(col1)
}
