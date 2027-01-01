package ui

import (
	"regexp"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
)

var formANSIPattern = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func newTestFormModel() (*BaseFormModel, *string) {
	var val string
	common := &CommonModel{Width: 80, Height: 24, Styles: NewStyle()}
	form := huh.NewForm(huh.NewGroup(huh.NewInput().Title("Name").Value(&val)))
	m := NewBaseFormModel(common, "Test Form", form)
	m.Init()
	return &m, &val
}

func TestBaseFormModelKeysAndResize(t *testing.T) {
	t.Parallel()

	m, _ := newTestFormModel()

	_, handled := m.UpdateForm(tea.WindowSizeMsg{Width: 100, Height: 30})
	if handled || m.Common.Width != 100 || m.Common.Height != 30 {
		t.Fatalf("unexpected resize state: handled=%v size=%dx%d", handled, m.Common.Width, m.Common.Height)
	}

	cmd, handled := m.UpdateForm(tea.KeyPressMsg(tea.Key{Code: tea.KeyEscape}))
	if !handled || cmd == nil {
		t.Fatal("expected esc to return ReturnToListMsg")
	}
	if msg, ok := cmd().(ReturnToListMsg); !ok || msg.Common != m.Common {
		t.Fatalf("expected ReturnToListMsg for common, got %#v", cmd())
	}

	for _, key := range []tea.Key{
		{Code: 'q', Text: "q"},
		{Code: 'c', Mod: tea.ModCtrl},
	} {
		cmd, handled := m.UpdateForm(tea.KeyPressMsg(key))
		if !handled || cmd == nil {
			t.Fatalf("expected quit for %v", key)
		}
		if _, ok := cmd().(tea.QuitMsg); !ok {
			t.Fatalf("expected QuitMsg for %v, got %T", key, cmd())
		}
	}
}

func TestBaseFormModelQuitOnInputFalse(t *testing.T) {
	t.Parallel()

	// Focused on huh.Input: 'q' is forwarded to the input instead of quitting.
	m, val := newTestFormModel()
	m.QuitOnInput = false
	_, handled := m.UpdateForm(tea.KeyPressMsg(tea.Key{Code: 'q', Text: "q"}))
	if handled {
		t.Fatal("expected 'q' not to quit while typing into huh.Input")
	}
	if *val != "q" {
		t.Fatalf("expected input to receive 'q', got %q", *val)
	}

	// Focused on huh.Select: 'q' quits.
	var choice string
	common := &CommonModel{Width: 80, Height: 24, Styles: NewStyle()}
	form := huh.NewForm(huh.NewGroup(huh.NewSelect[string]().Options(huh.NewOption("A", "a")).Value(&choice)))
	sel := NewBaseFormModel(common, "Select", form)
	sel.QuitOnInput = false
	sel.Init()
	cmd, handled := sel.UpdateForm(tea.KeyPressMsg(tea.Key{Code: 'q', Text: "q"}))
	if !handled || cmd == nil {
		t.Fatal("expected 'q' to quit on select field")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatalf("expected QuitMsg, got %T", cmd())
	}
}

func TestBaseFormModelRenderFormView(t *testing.T) {
	t.Parallel()

	m, _ := newTestFormModel()
	view := m.RenderFormView()
	if !view.AltScreen {
		t.Fatal("expected alt screen view")
	}
	if got := lipgloss.Height(view.Content); got != 24 {
		t.Fatalf("expected view height 24, got %d", got)
	}
	if !strings.Contains(view.Content, "\x1b[1mTest Form") {
		t.Fatalf("expected bold title, got %q", view.Content)
	}
	if count := strings.Count(view.Content, "submit"); count != 1 {
		t.Fatalf("expected help to be shown once, got %d times", count)
	}
	lines := strings.Split(formANSIPattern.ReplaceAllString(view.Content, ""), "\n")
	if strings.TrimSpace(lines[2]) != "" {
		t.Fatalf("expected blank line above form, got %q", lines[2])
	}
	if !strings.HasPrefix(lines[3], "  ┃ Name") {
		t.Fatalf("expected form at left edge without horizontal margin, got %q", lines[3])
	}
}
