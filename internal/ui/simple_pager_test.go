package ui

import (
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/skatkov/devtui/internal/editor"
)

func TestSimplePagerHighlightedAndHelp(t *testing.T) {
	t.Parallel()

	cfg := PagerConfig{
		Title: "Demo Formatter",
		Ext:   "json",
		Lexer: "json",
		Keys: []KeyBinding{
			{Key: "c", Description: "copy JSON"},
			{Key: "q/ctrl+c", Description: "quit"},
		},
		Transform: func(s string) (string, error) {
			if s == "bad" {
				return "", errors.New("parse error")
			}
			return `{"ok": true}`, nil
		},
	}

	m := NewSimplePager(&CommonModel{Width: 80, Height: 24}, cfg)
	if m.Title != cfg.Title || m.Init() != nil {
		t.Fatalf("unexpected initial state: title=%q init=%v", m.Title, m.Init())
	}

	next, _ := m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m = next.(SimplePager)

	next, cmd := m.Update(editor.EditorFinishedMsg{Content: "good"})
	m = next.(SimplePager)
	if cmd == nil || m.State != PagerStateStatusMessage || m.StatusMessage != DefaultPasteStatus {
		t.Fatalf("unexpected status after edit: state=%v msg=%q cmd=%v", m.State, m.StatusMessage, cmd)
	}
	if m.Content != "good" || m.FormattedContent != `{"ok": true}` {
		t.Fatalf("unexpected content=%q formatted=%q", m.Content, m.FormattedContent)
	}
	if !strings.Contains(m.Viewport.GetContent(), "\x1b[") {
		t.Fatalf("expected highlighted content, got %q", m.Viewport.GetContent())
	}

	if err := m.SetContent("bad"); err == nil {
		t.Fatal("expected error from transform")
	}

	next, _ = m.Update(tea.KeyPressMsg(tea.Key{Code: '?', Text: "?"}))
	m = next.(SimplePager)
	view := m.View()
	if !view.AltScreen || view.MouseMode != tea.MouseModeNone {
		t.Fatalf("unexpected view flags: alt=%v mouse=%v", view.AltScreen, view.MouseMode)
	}
	if !strings.Contains(view.Content, "c              copy JSON") {
		t.Fatalf("expected aligned help binding, got %q", view.Content)
	}
}

func TestSimplePagerPlainCustomStatusAndMouseMotion(t *testing.T) {
	t.Parallel()

	cfg := PagerConfig{
		Title:       "Plain Viewer",
		Ext:         "txt",
		PasteStatus: "Custom paste",
		EditStatus:  "Custom edit",
		MouseMotion: true,
		Transform:   func(s string) (string, error) { return s, nil },
	}

	raw := "#!/bin/sh\necho hi"
	m := NewSimplePager(&CommonModel{Width: 80, Height: 24}, cfg)
	next, _ := m.Update(editor.EditorFinishedMsg{Content: raw})
	m = next.(SimplePager)

	if m.StatusMessage != "Custom edit" {
		t.Fatalf("expected custom edit status, got %q", m.StatusMessage)
	}
	if m.FormattedContent != raw || m.Viewport.GetContent() != raw {
		t.Fatalf("expected plain content without highlight, got formatted=%q viewport=%q", m.FormattedContent, m.Viewport.GetContent())
	}
	if view := m.View(); view.MouseMode != tea.MouseModeCellMotion {
		t.Fatalf("expected MouseModeCellMotion, got %v", view.MouseMode)
	}
}
