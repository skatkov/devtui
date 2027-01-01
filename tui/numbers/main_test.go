package numbers

import (
	"regexp"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
	"github.com/skatkov/devtui/internal/ui"
	"github.com/skatkov/devtui/internal/uitest"
)

var ansiPattern = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func TestNumbersConvertsDecimalByDefault(t *testing.T) {
	t.Parallel()

	model := newTestModel(30)
	model = updateModel(model, codeKeypress(tea.KeyEnter))
	model = typeText(model, "255")
	model = updateModel(model, codeKeypress(tea.KeyEnter))

	m := model.(NumbersModel)
	if m.Form.State != huh.StateCompleted {
		t.Fatalf("expected completed form, got state %v", m.Form.State)
	}
	if m.result.Base != 10 || m.result.Value != 255 {
		t.Fatalf("expected decimal 255, got base %d value %d", m.result.Base, m.result.Value)
	}

	view := m.View().Content
	if !strings.Contains(view, "11111111") || !strings.Contains(view, "ff") {
		t.Fatalf("expected conversions in view, got %q", view)
	}
	if got := lipgloss.Width(view); got != 106 {
		t.Fatalf("expected 100 column table inside padding, got width %d", got)
	}
}

func TestNumbersBaseSelectionWrapsToHexadecimal(t *testing.T) {
	t.Parallel()

	model := newTestModel(30)
	for range 3 {
		model = updateModel(model, codeKeypress(tea.KeyUp))
	}
	model = updateModel(model, codeKeypress(tea.KeyEnter))
	model = typeText(model, "ff")
	model = updateModel(model, codeKeypress(tea.KeyEnter))

	m := model.(NumbersModel)
	if m.result.Base != 16 || m.result.Value != 255 {
		t.Fatalf("expected hexadecimal 255, got base %d value %d", m.result.Base, m.result.Value)
	}
}

func TestNumbersPlaceholderNamesSelectedBase(t *testing.T) {
	t.Parallel()

	model := updateModel(newTestModel(30), tea.WindowSizeMsg{Width: 80, Height: 30})
	model = updateModel(model, codeKeypress(tea.KeyUp))
	model = updateModel(model, codeKeypress(tea.KeyEnter))

	view := ansiPattern.ReplaceAllString(model.View().Content, "")
	if !strings.Contains(view, "Enter a Base 8 (octal) number") {
		t.Fatalf("expected octal placeholder, got %q", view)
	}
}

func TestNumbersInputValidation(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   string
		wantMsg string
	}{
		{"empty input", "", "number cannot be empty"},
		{"invalid digits", "12a", "please enter a valid Base 10 (decimal) number"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			model := newTestModel(30)
			model = updateModel(model, codeKeypress(tea.KeyEnter))
			model = typeText(model, tt.input)
			model = updateModel(model, codeKeypress(tea.KeyEnter))

			m := model.(NumbersModel)
			if m.Form.State == huh.StateCompleted {
				t.Fatal("expected form to stay open")
			}
			if !strings.Contains(m.View().Content, tt.wantMsg) {
				t.Fatalf("expected %q in view, got %q", tt.wantMsg, m.View().Content)
			}
		})
	}
}

func newTestModel(height int) tea.Model {
	model := NewNumberModel(&ui.CommonModel{Width: 80, Height: height, Styles: ui.NewStyle()})
	return uitest.Batch(model, model.Init())
}

func updateModel(model tea.Model, msg tea.Msg) tea.Model { return uitest.Update(model, msg) }
func codeKeypress(code rune) tea.KeyPressMsg             { return uitest.Key(code) }
func typeText(model tea.Model, text string) tea.Model    { return uitest.Type(model, text) }
