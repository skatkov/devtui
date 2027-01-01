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
	model = uitest.Update(model, uitest.Key(tea.KeyEnter))
	model = uitest.Type(model, "255")
	model = uitest.Update(model, uitest.Key(tea.KeyEnter))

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
		model = uitest.Update(model, uitest.Key(tea.KeyUp))
	}
	model = uitest.Update(model, uitest.Key(tea.KeyEnter))
	model = uitest.Type(model, "ff")
	model = uitest.Update(model, uitest.Key(tea.KeyEnter))

	m := model.(NumbersModel)
	if m.result.Base != 16 || m.result.Value != 255 {
		t.Fatalf("expected hexadecimal 255, got base %d value %d", m.result.Base, m.result.Value)
	}
}

func TestNumbersPlaceholderNamesSelectedBase(t *testing.T) {
	t.Parallel()

	model := uitest.Update(newTestModel(30), tea.WindowSizeMsg{Width: 80, Height: 30})
	model = uitest.Update(model, uitest.Key(tea.KeyUp))
	model = uitest.Update(model, uitest.Key(tea.KeyEnter))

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
			model = uitest.Update(model, uitest.Key(tea.KeyEnter))
			model = uitest.Type(model, tt.input)
			model = uitest.Update(model, uitest.Key(tea.KeyEnter))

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
