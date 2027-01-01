package ui

import (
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
	return m, m.HandlePagerInput(msg, m.cfg.Ext, m.cfg.PasteStatus, m.cfg.EditStatus, m.SetContent)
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
	return m.FormatKeyBindings(m.cfg.Keys)
}
