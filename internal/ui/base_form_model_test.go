package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
)

func newTestFormModel(quitOnInput bool) (*BaseFormModel, *string) {
	var val string
	common := &CommonModel{Width: 80, Height: 24, Styles: NewStyle()}
	form := huh.NewForm(huh.NewGroup(huh.NewInput().Title("Name").Value(&val)))
	m := NewBaseFormModel(common, "Test Form", form)
	m.QuitOnInput = quitOnInput
	m.Init()
	return &m, &val
}

func TestBaseFormModelKeysAndResize(t *testing.T) {
	t.Parallel()

	m, _ := newTestFormModel(true)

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
	m, val := newTestFormModel(false)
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

	m, _ := newTestFormModel(true)
	view := m.RenderFormView()
	if !view.AltScreen {
		t.Fatal("expected alt screen view")
	}
	for _, want := range []string{AppTitle, "Test Form", "Name"} {
		if !strings.Contains(view.Content, want) {
			t.Fatalf("expected view to contain %q, got %q", want, view.Content)
		}
	}
}
