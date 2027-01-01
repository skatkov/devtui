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

	cmd, handled = m.UpdateForm(tea.KeyPressMsg(tea.Key{Code: 'c', Mod: tea.ModCtrl}))
	if !handled || cmd == nil {
		t.Fatal("expected quit for ctrl+c")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatalf("expected QuitMsg for ctrl+c, got %T", cmd())
	}
}

func TestBaseFormModelQKeyHandling(t *testing.T) {
	t.Parallel()

	// Focused on active huh.Input: 'q' is typed instead of quitting.
	m, val := newTestFormModel()
	_, handled := m.UpdateForm(tea.KeyPressMsg(tea.Key{Code: 'q', Text: "q"}))
	if handled {
		t.Fatal("expected 'q' not to quit while typing into huh.Input")
	}
	if *val != "q" {
		t.Fatalf("expected input to receive 'q', got %q", *val)
	}

	// Completed form whose last field was huh.Input: 'q' quits.
	m.Form.State = huh.StateCompleted
	cmd, handled := m.UpdateForm(tea.KeyPressMsg(tea.Key{Code: 'q', Text: "q"}))
	if !handled || cmd == nil {
		t.Fatal("expected 'q' to quit once form is completed")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatalf("expected QuitMsg on completed form, got %T", cmd())
	}

	// Focused on huh.Select: 'q' quits.
	var choice string
	common := &CommonModel{Width: 80, Height: 24, Styles: NewStyle()}
	form := huh.NewForm(huh.NewGroup(huh.NewSelect[string]().Options(huh.NewOption("A", "a")).Value(&choice)))
	sel := NewBaseFormModel(common, "Select", form)
	sel.Init()
	cmd, handled = sel.UpdateForm(tea.KeyPressMsg(tea.Key{Code: 'q', Text: "q"}))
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

func TestResultTableAndRenderFormResult(t *testing.T) {
	t.Parallel()

	plain := ResultTable([][]string{{"Key", "Value"}})
	if got := lipgloss.Width(plain); got != 100 {
		t.Fatalf("expected width 100, got %d", got)
	}
	if strings.Contains(plain, "├") {
		t.Fatalf("expected no header separator without headers, got %q", plain)
	}

	withHeaders := ResultTable([][]string{{"10", "255"}}, "Base", "Value")
	if got := lipgloss.Width(withHeaders); got != 100 {
		t.Fatalf("expected width 100 with headers, got %d", got)
	}
	if !strings.Contains(withHeaders, "Base") || !strings.Contains(withHeaders, "├") {
		t.Fatalf("expected headers and separator, got %q", withHeaders)
	}

	m, _ := newTestFormModel()
	view := m.RenderFormResult("done")
	if !view.AltScreen || !strings.Contains(view.Content, "done") {
		t.Fatalf("unexpected RenderFormResult: alt=%v content=%q", view.AltScreen, view.Content)
	}
}
